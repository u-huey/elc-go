//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	authinfra "github.com/u-huey/elc-go/internal/auth/infrastructure"
	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	"github.com/u-huey/elc-go/internal/mcp/presentation"
	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
)

type flaggedApprovers struct {
	users *authinfra.PostgresUserRepository
}

func (a flaggedApprovers) CanApprove(ctx context.Context, id string) (bool, error) {
	user, err := a.users.GetByID(ctx, id)
	if err != nil || user == nil {
		return false, err
	}
	return user.CanApprove(), nil
}

func startChangesGateway(t *testing.T) gateway {
	t.Helper()
	g := startGateway(t)
	service := changesapplication.NewService(changesinfra.NewStore(g.pool),
		flaggedApprovers{authinfra.NewPostgresUserRepository(g.pool)})
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/mcp", presentation.NewHandler(oauthapplication.NewService(g.repo), readOnlyConfig,
		[]presentation.Tool{presentation.ChangesTool(service, g.pool)}, zap.NewNop()))
	g.server = httptest.NewServer(router)
	t.Cleanup(g.server.Close)
	return g
}

func (g gateway) pendingChange(t *testing.T, author staff) (id, entityID string) {
	t.Helper()
	before := `{"name":"Cũ","slug":"giu-nguyen","client_name":"Khách Một","email":"cu@khach.vn",
		"variants":[{"mpn":"A","sale_price":10,"cost_price":7391845001}]}`
	payload := `{"name":"Mới","slug":"giu-nguyen","client_name":"Khách Hai","email":"moi@khach.vn",
		"facts":{"client_consent_note":"gọi Khách Ba"},"description":"` + strings.Repeat("ơ", 2000) + `",
		"variants":[{"mpn":"A","sale_price":20,"cost_price":7391845002}]}`
	err := g.pool.QueryRow(context.Background(), `INSERT INTO content_changes
		(entity_type, entity_id, action, title, payload, before, status, version, authors, requested_by)
		VALUES ('product', gen_random_uuid(), 'update', 'Sửa giá, hỏi sep@elc.vn 0912 345 678', $2, $3, 'pending', 1, ARRAY[$1::uuid], $1::uuid)
		RETURNING id, entity_id`, author.userID, payload, before).Scan(&id, &entityID)
	if err != nil {
		t.Fatalf("seed change: %v", err)
	}
	g.exec(t, "INSERT INTO content_change_events (change_id, event, actor) VALUES ($1, 'submitted', $2)", id, author.userID)
	t.Cleanup(func() { g.exec(t, "DELETE FROM content_changes WHERE id = $1", id) })
	return id, entityID
}

func callChanges(t *testing.T, session *sdk.ClientSession, args map[string]any) (string, bool) {
	t.Helper()
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "changes", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw) + textOf(result), result.IsError
}

func TestChangesShowsOthersOnlyToApprovers(t *testing.T) {
	g := startChangesGateway(t)
	author, stranger, approver := g.connect(t, "user"), g.connect(t, "admin"), g.connect(t, "admin")
	g.exec(t, "UPDATE users SET can_approve = true WHERE id = $1", approver.userID)
	id, entityID := g.pendingChange(t, author)

	for name, args := range map[string]map[string]any{
		"list": {}, "status": {"status": "pending"}, "mine false": {"mine": false}, "by id": {"id": id}, "by item": {"id": entityID},
	} {
		out, _ := callChanges(t, g.openClient(t, stranger), args)
		if name != "by id" && strings.Contains(out, id) || strings.Contains(out, "Mới") || strings.Contains(out, "Sửa giá") {
			t.Errorf("%s: a non-approver sees another author's change: %s", name, out)
		}
	}
	for name, who := range map[string]staff{"author": author, "approver": approver} {
		session := g.openClient(t, who)
		for _, args := range []map[string]any{{"status": "pending"}, {"id": id}} {
			if out, failed := callChanges(t, session, args); failed || !strings.Contains(out, id) {
				t.Errorf("%s %v: want the change, got %s", name, args, out)
			}
		}
	}
	if out, _ := callChanges(t, g.openClient(t, approver), map[string]any{"mine": true}); strings.Contains(out, id) {
		t.Errorf("mine: approver sees another author's change: %s", out)
	}
}

func TestChangesHidesCostPriceEmailAndCustomer(t *testing.T) {
	g := startChangesGateway(t)
	author := g.connect(t, "user")
	g.exec(t, "UPDATE users SET name = '' WHERE id = $1", author.userID)
	id, _ := g.pendingChange(t, author)
	session := g.openClient(t, author)

	list, _ := callChanges(t, session, nil)
	detail, failed := callChanges(t, session, map[string]any{"id": id})
	if failed {
		t.Fatal(detail)
	}
	for _, secret := range []string{`"cost_price"`, "0912 345 678", "7391845001", "7391845002", "@", "Khách", strings.Repeat("ơ", 501), "giu-nguyen"} {
		if strings.Contains(list+detail, secret) {
			t.Errorf("leaks %.20q: %.1500s", secret, detail)
		}
	}
	for _, want := range []string{`"field":"name"`, `"before":"Cũ"`, `"after":"Mới"`, `"sale_price":20`, "chưa đặt tên", `"requested_by":"chưa đặt tên"`} {
		if !strings.Contains(detail, want) {
			t.Errorf("want %s in %.1500s", want, detail)
		}
	}
}

func TestChangesQuoteHiddenFieldsLongValuesAndHistory(t *testing.T) {
	g := startChangesGateway(t)
	author := g.connect(t, "user")
	same := strings.Repeat("a", 900)
	before := `{"testimonial_quote":"Tốt","client_name":"Khách Một","email":"cu@khach.vn","hotline":"0281 111 222",
		"description":"` + same + `CŨ","variants":[{"mpn":"A"}],"facts":{"floors":2}}`
	payload := `{"testimonial_quote":"Gọi tôi 0987.654.321 hoặc a@b.vn ` + strings.Repeat("q", 600) + `",
		"client_name":"Khách Hai","email":"moi@khach.vn","hotline":"0283 999 888","description":"` + same + `MỚI",
		"variants":[{"mpn":"A","cost_price":7391845002}],"facts":{"floors":2,"client_consent_note":"bí mật"}}`
	var id string
	if err := g.pool.QueryRow(context.Background(), `INSERT INTO content_changes
		(entity_type, entity_id, action, title, payload, before, status, version, authors, requested_by)
		VALUES ('project', gen_random_uuid(), 'update', 'Dự án', $2, $3, 'pending', 1, ARRAY[$1::uuid], $1::uuid)
		RETURNING id`, author.userID, payload, before).Scan(&id); err != nil {
		t.Fatalf("seed change: %v", err)
	}
	t.Cleanup(func() { g.exec(t, "DELETE FROM content_changes WHERE id = $1", id) })
	g.exec(t, `INSERT INTO content_change_events (change_id, event, actor, reason)
		SELECT $1, 'edited', $2, 'lần-' || n || '; gọi +84 912 345 678 ' || repeat('r', 900)
		FROM generate_series(1, 25) n`, id, author.userID)

	out, failed := callChanges(t, g.openClient(t, author), map[string]any{"id": id})
	var result struct {
		Items []struct {
			Fields  []map[string]any          `json:"fields"`
			History []struct{ Reason string } `json:"history"`
		} `json:"items"`
	}
	if err := json.NewDecoder(strings.NewReader(out)).Decode(&result); failed || err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	fields := map[string]map[string]any{}
	for _, f := range result.Items[0].Fields {
		fields[f["field"].(string)] = f
	}

	quote := fields["testimonial_quote"]
	after, _ := quote["untrusted_after"].(string)
	if quote["untrusted_before"] != "Tốt" || quote["before"] != nil || quote["after"] != nil ||
		!strings.Contains(after, "[SĐT ẩn]") || !strings.Contains(after, "[email ẩn]") || utf8.RuneCountInString(after) > 302 {
		t.Errorf("quote = %v", quote)
	}
	long := fields["description"]
	if long["truncated"] != true || !strings.Contains(fmt.Sprint(long["before"]), "CŨ") || !strings.Contains(fmt.Sprint(long["after"]), "MỚI") {
		t.Errorf("long value = %.80v", long)
	}
	for _, name := range []string{"client_name", "email", "variants", "facts"} {
		if fields[name]["hidden_change"] != true {
			t.Errorf("%s: want hidden_change, got %v", name, fields[name])
		}
	}
	if fields["variants"]["note"] != "yêu cầu có gửi giá trị ẩn" {
		t.Errorf("variants = %v", fields["variants"])
	}
	if fields["hotline"]["after"] != "0283 999 888" {
		t.Errorf("company number must stay: %v", fields["hotline"])
	}
	history := result.Items[0].History
	if len(history) != 20 || !strings.HasPrefix(history[0].Reason, "lần-6;") || utf8.RuneCountInString(history[19].Reason) > 301 {
		t.Errorf("history: %d entries, first %.20q", len(history), history[0].Reason)
	}
	for _, secret := range []string{"654.321", "345 678", "a@b.vn", "Khách", "bí mật", "7391845002"} {
		if strings.Contains(out, secret) {
			t.Errorf("leaks %q", secret)
		}
	}
}

func TestChangesListIsShortByDefault(t *testing.T) {
	g := startChangesGateway(t)
	author := g.connect(t, "user")
	for range 12 {
		g.pendingChange(t, author)
	}
	session := g.openClient(t, author)

	count := func(args map[string]any) int {
		out, failed := callChanges(t, session, args)
		var result struct {
			Total int
			Items []map[string]any
		}
		if err := json.NewDecoder(strings.NewReader(out)).Decode(&result); failed || err != nil || result.Total != 12 {
			t.Fatalf("%v: %s", err, out)
		}
		for _, item := range result.Items {
			if item["authors"] != nil || item["updated_at"] != nil || len(fmt.Sprint(item["created_at"])) != len("2006-01-02 15:04") {
				t.Fatalf("list row is not compact: %v", item)
			}
		}
		return len(result.Items)
	}
	if got := count(nil); got != 10 {
		t.Errorf("default rows = %d, want 10", got)
	}
	if got := count(map[string]any{"limit": 20}); got != 12 {
		t.Errorf("limit 20 rows = %d, want 12", got)
	}
}

func TestChangesShowsVersionViaAndBody(t *testing.T) {
	g := startChangesGateway(t)
	author, stranger := g.connect(t, "user"), g.connect(t, "user")
	seed := func(entityType, action string, payload any) (id string) {
		t.Helper()
		if err := g.pool.QueryRow(context.Background(), `INSERT INTO content_changes
			(entity_type, entity_id, action, title, payload, status, version, via, authors, requested_by)
			VALUES ($2, gen_random_uuid(), $3, 'Yêu cầu', $4, 'pending', 3, 'mcp', ARRAY[$1::uuid], $1::uuid)
			RETURNING id`, author.userID, entityType, action, payload).Scan(&id); err != nil {
			t.Fatalf("seed change: %v", err)
		}
		t.Cleanup(func() { g.exec(t, "DELETE FROM content_changes WHERE id = $1", id) })
		return id
	}
	article := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Thân bài"}]},{"type":"paragraph"},
		{"type":"video"},{"type":"paragraph","content":[{"type":"text","text":"Gửi sep@elc.vn"}]}]}`
	blocks := `"body":[{"index":0,"markdown":"Thân bài"},{"index":2,"locked":true,"markdown":"[video]"},{"index":3,"locked":true,"markdown":"Gửi [email ẩn]"}]`
	news := seed("news", "update", `{"content":`+article+`}`)
	session := g.openClient(t, author)

	for name, args := range map[string]map[string]any{"list": {}, "by id": {"id": news}} {
		out, failed := callChanges(t, session, args)
		if failed || !strings.Contains(out, `"version":3`) || !strings.Contains(out, `"via":"mcp"`) || strings.Contains(out, `"body":`) {
			t.Errorf("%s: want version and via without body, got %s", name, out)
		}
	}
	for name, c := range map[string]struct{ id, want string }{
		"news":    {news, blocks},
		"project": {seed("project", "update", `{"description":`+article+`}`), blocks},
		"no body": {seed("service", "update", `{"description":"Tóm tắt"}`), ""},
		"delete":  {seed("news", "delete", nil), ""},
	} {
		out, failed := callChanges(t, session, map[string]any{"id": c.id, "include": []string{"body"}})
		if failed || !strings.Contains(out, c.want) || c.want == "" && strings.Contains(out, `"body":`) || strings.Contains(out, "sep@elc.vn") {
			t.Errorf("%s: got %s", name, out)
		}
	}
	if out, _ := callChanges(t, g.openClient(t, stranger), map[string]any{"id": news, "include": []string{"body"}}); strings.Contains(out, "Thân bài") {
		t.Errorf("a stranger reads the article: %s", out)
	}
	for name, args := range map[string]map[string]any{
		"body without id": {"include": []string{"body"}}, "unknown section": {"id": news, "include": []string{"seo"}},
	} {
		if out, failed := callChanges(t, session, args); !failed {
			t.Errorf("%s: accepted: %s", name, out)
		}
	}
}
