package presentation

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
	oauthdomain "github.com/u-huey/elc-go/internal/oauth/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/ratelimit"
)

type callGuard struct {
	access  *oauthapplication.Service
	limiter *ratelimit.Limiter
	tools   []Tool
	log     *zap.Logger
}

func (g callGuard) wrap(next sdk.MethodHandler) sdk.MethodHandler {
	next = recoverPanic(next)
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		call, isToolCall := req.(*sdk.CallToolRequest)
		if !isToolCall {
			return next(ctx, method, req)
		}
		start := time.Now()
		identity := IdentityFrom(ctx)
		if attempt := g.limiter.Hit(identity.UserID); attempt > callsPerMinute {
			result := &sdk.CallToolResult{}
			result.SetError(apperr.NewTooManyRequestsError("quá 60 lần gọi mỗi phút, chờ một phút rồi thử lại"))
			if attempt == callsPerMinute+1 {
				g.record(ctx, identity, call.Params.Name, ChangeRef{}, result.GetError(), time.Since(start))
			}
			return result, nil
		}
		callCtx, cancel := context.WithTimeout(ctx, callTimeout)
		defer cancel()
		callCtx, ref := withChangeRef(callCtx)
		result, err := next(callCtx, method, req)
		var protocolErr *jsonrpc.Error
		if err != nil && !errors.As(err, &protocolErr) {
			err = safeError(err)
		}
		g.record(ctx, identity, call.Params.Name, *ref, failureOf(result, err), time.Since(start))
		return result, err
	}
}

func recoverPanic(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (result sdk.Result, err error) {
		defer func() {
			if cause := recover(); cause != nil {
				result, err = nil, apperr.NewInternalError(fmt.Errorf("panic: %v\n%s", cause, debug.Stack()))
			}
		}()
		return next(ctx, method, req)
	}
}

func safeError(err error) *apperr.AppError {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &apperr.AppError{
			Code: "TIMEOUT", Message: "công cụ chạy quá 15 giây, thu hẹp câu hỏi rồi thử lại",
			Status: http.StatusGatewayTimeout, Err: err,
		}
	}
	return apperr.NewInternalError(err)
}

func failureOf(result sdk.Result, err error) error {
	if err != nil {
		return err
	}
	if toolResult, ok := result.(*sdk.CallToolResult); ok {
		return toolResult.GetError()
	}
	return nil
}

func (g callGuard) record(ctx context.Context, identity oauthdomain.Identity, tool string, ref ChangeRef, failure error, took time.Duration) {
	if !slices.ContainsFunc(g.tools, func(t Tool) bool { return t.name == tool }) {
		tool = "unknown"
	}
	outcome := "ok"
	var appErr *apperr.AppError
	switch {
	case errors.As(failure, &appErr):
		outcome = strings.ToLower(appErr.Code)
	case failure != nil:
		outcome = "invalid_request"
	}
	if appErr != nil && appErr.Status >= 500 {
		g.log.Error("mcp tool failed", zap.String("tool", tool), zap.Error(appErr.Err))
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := g.access.RecordAudit(ctx, oauthdomain.AuditEntry{
		UserID: identity.UserID, GrantID: identity.GrantID, Action: tool, Outcome: outcome, Duration: took,
		EntityType: ref.EntityType, EntityID: ref.EntityID, ChangeID: ref.ChangeID,
	})
	if err != nil {
		g.log.Error("mcp audit failed", zap.String("tool", tool), zap.String("outcome", outcome), zap.Error(err))
	}
}
