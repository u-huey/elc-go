//go:build integration

package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	"github.com/u-huey/elc-go/internal/mcp/application"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
	redirect "github.com/u-huey/elc-go/internal/redirect/presentation"
)

const lastSnapshotOfSubmit = 3

type everyoneApproves struct{}

func (everyoneApproves) CanApprove(context.Context, string) (bool, error) { return true, nil }

type hookedRelease struct {
	redirect.ReleaseChanges
	onSnapshot func()
}

func (h *hookedRelease) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	snapshot, err := h.ReleaseChanges.Snapshot(ctx, q, id)
	if h.onSnapshot != nil {
		h.onSnapshot()
	}
	return snapshot, err
}

type drafting struct {
	t        *testing.T
	pool     *pgxpool.Pool
	release  *hookedRelease
	proposer application.Proposer
	prefix   string
}

func startDrafting(t *testing.T) drafting {
	t.Helper()
	pool, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	release := &hookedRelease{ReleaseChanges: redirect.ReleaseChanges{Repo: redirect.NewReleaseStore}}
	service := changesapplication.NewService(changesinfra.NewStore(pool), everyoneApproves{})
	service.Register(redirect.ReleaseEntity, release)
	d := drafting{t: t, pool: pool, release: release, proposer: application.Proposer{Changes: service, DB: pool},
		prefix: fmt.Sprintf("/it-nhap-%d", time.Now().UnixNano())}
	if name := d.value("SELECT current_database()"); !strings.HasSuffix(name, "_test") {
		t.Fatalf("%q is not a *_test database", name)
	}
	d.exec("DELETE FROM redirect_drafts")
	t.Cleanup(func() {
		d.exec("DELETE FROM redirect_drafts")
		d.exec("DELETE FROM redirects WHERE from_path LIKE $1", d.prefix+"%")
		d.exec("DELETE FROM urls WHERE path LIKE $1", d.prefix+"%")
		d.exec("DELETE FROM redirect_history WHERE from_path LIKE $1", d.prefix+"%")
		pool.Close()
	})
	return d
}

func (d drafting) exec(query string, args ...any) {
	d.t.Helper()
	if _, err := d.pool.Exec(context.Background(), query, args...); err != nil {
		d.t.Fatalf("%s: %v", query, err)
	}
}

func (d drafting) value(query string, args ...any) (out string) {
	d.t.Helper()
	if err := d.pool.QueryRow(context.Background(), query, args...).Scan(&out); err != nil {
		d.t.Fatalf("%s: %v", query, err)
	}
	return out
}

func (d drafting) hire(name string) string {
	d.t.Helper()
	id := d.value("INSERT INTO users (email, password_hash, name, role) VALUES ($1, 'x', $2, 'admin') RETURNING id::text",
		fmt.Sprintf("nhap-%d@example.com", time.Now().UnixNano()), name)
	d.t.Cleanup(func() {
		d.exec("DELETE FROM content_changes WHERE $1::uuid = ANY (authors) OR decided_by = $1", id)
		d.exec("DELETE FROM mcp_draft_writes WHERE actor = $1", id)
		d.exec("DELETE FROM users WHERE id = $1", id)
	})
	return id
}

func (d drafting) create(ctx context.Context, actor, suffix string) (application.DraftedRedirect, error) {
	to := "/"
	return d.proposer.DraftRedirect(ctx, actor, application.RedirectEdit{Action: changes.ActionCreate, FromPath: d.prefix + suffix, ToPath: &to})
}

func (d drafting) digest(ctx context.Context) string {
	current, err := d.proposer.Changes.Current(ctx, redirect.ReleaseEntity, redirect.ReleaseID)
	if err != nil {
		d.t.Error(err)
		return ""
	}
	digest, err := changes.Digest(current.Data)
	if err != nil {
		d.t.Error(err)
	}
	return digest
}

func (d drafting) waitForBlockedLock() {
	deadline := time.Now().Add(5 * time.Second)
	for d.value("SELECT count(*)::text FROM pg_locks WHERE locktype = 'advisory' AND NOT granted") == "0" {
		if time.Now().After(deadline) {
			d.t.Error("the rival draft write never waited for the release lock")
			return
		}
	}
}

func (d drafting) submit(ctx context.Context, actor string) (*changes.Change, error) {
	return d.submitDigest(ctx, actor, d.digest(ctx))
}

func (d drafting) submitDigest(ctx context.Context, actor, digest string) (*changes.Change, error) {
	return d.proposer.Changes.Submit(ctx, changesapplication.SubmitInput{EntityType: redirect.ReleaseEntity, EntityID: redirect.ReleaseID,
		Action: changes.ActionUpdate, Payload: json.RawMessage(`{}`), Actor: actor, Via: changes.ViaMCP,
		Guard: &changesapplication.Guard{ExpectedDraft: digest}})
}

func codeOf(err error) string {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return fmt.Sprint(err)
}

func (d drafting) want(code string, err error) {
	d.t.Helper()
	if codeOf(err) != code {
		d.t.Errorf("want %s, got %v", code, err)
	}
}

func TestDraftWriteWaitsForARunningSubmit(t *testing.T) {
	ctx := context.Background()
	d := startDrafting(t)
	writer, other := d.hire("Người gửi"), d.hire("Người khác")
	if _, err := d.create(ctx, writer, "-mot"); err != nil {
		t.Fatal(err)
	}
	digest := d.digest(ctx)
	rival := make(chan error, 1)
	snapshots := 0
	d.release.onSnapshot = func() {
		if snapshots++; snapshots != lastSnapshotOfSubmit {
			return
		}
		go func() {
			_, err := d.create(ctx, other, "-hai")
			rival <- err
		}()
		d.waitForBlockedLock()
	}
	sent, err := d.submitDigest(ctx, writer, digest)
	d.release.onSnapshot = nil
	if err != nil {
		t.Fatal(err)
	}
	d.want("OPEN_BY_OTHER", <-rival)
	_, err = d.create(ctx, writer, "-hai")
	d.want("OPEN_EXISTS", err)
	if !strings.Contains(fmt.Sprint(err), sent.ID) {
		t.Errorf("no change_id in %v", err)
	}
	if got := d.value("SELECT count(*)::text FROM redirect_drafts"); got != "1" {
		t.Errorf("%s draft rows", got)
	}
}

func TestDraftWriteNeverWaitsForALockedRequest(t *testing.T) {
	ctx := context.Background()
	d := startDrafting(t)
	writer, other := d.hire("Người gửi"), d.hire("Người khác")
	if _, err := d.create(ctx, writer, "-mot"); err != nil {
		t.Fatal(err)
	}
	sent, err := d.submit(ctx, writer)
	if err != nil {
		t.Fatal(err)
	}
	approving, err := d.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer approving.Rollback(ctx)
	if _, err := approving.Exec(ctx, "SELECT 1 FROM content_changes WHERE id = $1 FOR UPDATE", sent.ID); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err = d.create(short, other, "-hai")
	d.want("OPEN_BY_OTHER", err)
}

func TestSubmitRefusesADraftChangedSinceItWasRead(t *testing.T) {
	ctx := context.Background()
	d := startDrafting(t)
	writer, other := d.hire("Người gửi"), d.hire("Người khác")
	if _, err := d.create(ctx, writer, "-mot"); err != nil {
		t.Fatal(err)
	}
	digest := d.digest(ctx)
	if _, err := d.create(ctx, other, "-hai"); err != nil {
		t.Fatal(err)
	}
	_, err := d.submitDigest(ctx, writer, digest)
	d.want("BASE_CHANGED", err)
	_, err = d.submitDigest(ctx, writer, "")
	d.want("VALIDATION_ERROR", err)
}

func TestOnlyTheRequesterTouchesAReleaseThroughMCP(t *testing.T) {
	ctx := context.Background()
	d := startDrafting(t)
	writer, drafter := d.hire("Người gửi"), d.hire("Người soạn")
	if _, err := d.create(ctx, drafter, "-mot"); err != nil {
		t.Fatal(err)
	}
	sent, err := d.submit(ctx, writer)
	if err != nil {
		t.Fatal(err)
	}
	if !sent.HasAuthor(drafter) {
		t.Fatal("a drafter must be an author, or they could approve their own row")
	}
	_, err = d.submit(ctx, drafter)
	d.want("OPEN_BY_OTHER", err)
	_, err = d.proposer.Changes.Withdraw(ctx, sent.ID, drafter, sent.Version, changes.ViaMCP)
	d.want("OPEN_BY_OTHER", err)
	if _, err = d.proposer.Changes.Withdraw(ctx, sent.ID, drafter, sent.Version, changes.ViaAdmin); err != nil {
		t.Errorf("the admin site keeps its rule: %v", err)
	}
}

func TestDraftsReleasesAndApprovalsNeverDeadlock(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d := startDrafting(t)
	approver := d.hire("Người duyệt")
	known := "OPEN_BY_OTHER OPEN_EXISTS BASE_CHANGED NOT_PENDING VERSION_MISMATCH VALIDATION_ERROR CONFLICT APPLY_FAILED"
	var wait sync.WaitGroup
	check := func(step string, err error) {
		if err != nil && !strings.Contains(known, codeOf(err)) {
			t.Errorf("%s: %v", step, err)
		}
	}
	var mu sync.Mutex
	done := map[string]int{}
	count := func(step string, err error) {
		check(step, err)
		if err == nil {
			mu.Lock()
			done[step]++
			mu.Unlock()
		}
	}
	for n := range 4 {
		writer := d.hire(fmt.Sprintf("Người %d", n))
		wait.Go(func() {
			for i := range 12 {
				_, err := d.create(ctx, writer, fmt.Sprintf("-%d-%d", n, i))
				count("draft", err)
				sent, err := d.submit(ctx, writer)
				count("submit", err)
				if err != nil {
					continue
				}
				if i%2 == 0 {
					_, err = d.proposer.Changes.Withdraw(ctx, sent.ID, writer, sent.Version, changes.ViaMCP)
					count("withdraw", err)
					continue
				}
				_, err = d.proposer.Changes.Approve(ctx, sent.ID, approver, sent.Version)
				count("approve", err)
			}
		})
	}
	wait.Wait()
	if done["draft"] == 0 || done["submit"] == 0 || done["approve"] == 0 {
		t.Errorf("nothing raced: %v", done)
	}
	t.Log(done)
}
