//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	changesapplication "github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changesinfra "github.com/u-huey/elc-go/internal/changes/infrastructure"
	newspresentation "github.com/u-huey/elc-go/internal/news/presentation"
)

func (d desk) seedRequests(who author, count int, via, status, at string) {
	d.t.Helper()
	d.exec(d.t, `WITH sent AS (
			INSERT INTO content_changes (entity_type, entity_id, action, payload, status, version, authors, requested_by, via)
			SELECT 'news', gen_random_uuid(), 'create', '{"slug":"da-gui"}', $3, 1, ARRAY[$1::uuid], $1::uuid, $4 FROM generate_series(1, $2::int)
			RETURNING id)
		INSERT INTO content_change_events (change_id, event, actor, via, at) SELECT id, 'submitted', $1, $4, `+at+` FROM sent`, who.userID, count, status, via)
}

func (d desk) together(who author, calls []map[string]any) (sent int, refusals []string) {
	d.t.Helper()
	results := make([]*sdk.CallToolResult, len(calls))
	var wait sync.WaitGroup
	for i, args := range calls {
		wait.Go(func() {
			result, err := callWrite(who.session, "propose", args)
			if err != nil {
				d.t.Error(err)
				return
			}
			results[i] = result
		})
	}
	wait.Wait()
	for _, result := range results {
		if result != nil && result.IsError {
			refusals = append(refusals, textOf(result))
		} else if result != nil {
			sent++
		}
	}
	return sent, refusals
}

func (d desk) newNews(suffix string) map[string]any {
	return map[string]any{"type": "news", "action": "create", "fields": map[string]any{"title": "Tin", "slug": d.slug + suffix}}
}

func (d desk) limits(who author) string {
	d.t.Helper()
	result, err := callWrite(who.session, "describe", nil)
	if err != nil {
		d.t.Fatal(err)
	}
	out, _ := result.StructuredContent.(map[string]any)
	return asJSON(out["limits"])
}

const startOfToday = "date_trunc('day', now(), 'Asia/Ho_Chi_Minh')"

func TestFiftyProposalsPerDay(t *testing.T) {
	d := startDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	d.seedRequests(writer, 48, "mcp", "withdrawn", startOfToday)
	d.seedRequests(writer, 30, "mcp", "withdrawn", startOfToday+" - interval '1 second'")
	d.seedRequests(writer, 30, "admin", "withdrawn", "now()")
	if got := d.limits(writer); got != `{"open_left":20,"writes_left_today":2}` {
		t.Errorf("limits = %s", got)
	}
	first := d.propose(writer, d.newNews("-dau"))

	var calls []map[string]any
	for i := range 6 {
		calls = append(calls, d.newNews(fmt.Sprintf("-%d", i)))
	}
	sent, refusals := d.together(writer, calls)
	if sent != 1 || len(refusals) != 5 || !strings.HasPrefix(refusals[0], "LIMIT_REACHED: ") {
		t.Errorf("sent = %d, refusals = %v", sent, refusals)
	}
	edit := map[string]any{"type": "news", "action": "create", "fields": map[string]any{"title": "Tin sửa"}}
	d.refuse(writer, "propose", "LIMIT_REACHED", with(edit, editing(first, nil)))
	d.propose(other, d.newNews("-nguoi-khac"))

	admin := changesapplication.NewService(changesinfra.NewStore(d.pool), flaggedApprovers{})
	admin.Register(newspresentation.NewsEntity, newspresentation.NewsChanges{Repo: newspresentation.NewNewsStore})
	if _, err := admin.Submit(context.Background(), changesapplication.SubmitInput{EntityType: "news", Action: changes.ActionCreate,
		Payload: json.RawMessage(`{"title":"Tin","slug":"` + d.slug + `-admin"}`), Actor: writer.userID}); err != nil {
		t.Errorf("the admin site must not be limited: %v", err)
	}
}

func TestTwentyOpenRequestsStopNewOnesOnly(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("admin")
	open := d.propose(writer, d.newNews("-dau"))
	d.seedRequests(writer, 10, "mcp", "pending", "now()")
	d.seedRequests(writer, 9, "admin", "pending", "now()")
	d.propose(writer, d.newNews("-hai"))
	d.exec(t, "UPDATE content_changes SET via = 'mcp' WHERE requested_by = $1", writer.userID)
	if got := d.limits(writer); got != `{"open_left":0,"writes_left_today":38}` {
		t.Errorf("limits = %s", got)
	}
	d.refuse(writer, "propose", "LIMIT_REACHED", d.newNews("-ba"))
	d.propose(writer, map[string]any{"type": "news", "action": "create", "fields": map[string]any{"title": "Tin sửa"},
		"change_id": open["change_id"], "version": open["version"]})
}

func TestTheSameCreateIsNeverSentTwice(t *testing.T) {
	d := startDesk(t)
	writer, other := d.hire("admin"), d.hire("admin")
	same := d.newNews("-trung")
	sent, refusals := d.together(writer, []map[string]any{same, same, same, same, same})
	if sent != 1 || len(refusals) != 4 || !strings.HasPrefix(refusals[0], "OPEN_EXISTS: ") {
		t.Errorf("sent = %d, refusals = %v", sent, refusals)
	}
	stored := d.value("SELECT string_agg(id::text, ',') FROM content_changes WHERE requested_by = $1", writer.userID)
	if text := d.refuse(writer, "propose", "OPEN_EXISTS", same); !strings.Contains(text, stored) {
		t.Errorf("want change_id %s in %s", stored, text)
	}
	d.propose(other, same)
	second := d.propose(writer, d.newNews("-rieng"))
	d.refuse(writer, "propose", "OPEN_EXISTS", with(same, editing(second, nil)))

	owner, _ := d.news("")
	ask := func(question string) map[string]any {
		return map[string]any{"type": "faq", "action": "create", "fields": map[string]any{"owner_type": "news", "owner_id": owner, "question": question, "answer": "Đáp"}}
	}
	d.propose(writer, ask("Một?"))
	d.refuse(writer, "propose", "OPEN_EXISTS", ask(" Một? "))
	d.refuse(writer, "propose", "OPEN_EXISTS", ask("\t\u00a0Một?\r\n"))
	d.propose(writer, ask("\u00a0Ba?\r\n\t"))
	d.refuse(writer, "propose", "OPEN_EXISTS", ask("Ba?"))
	d.propose(writer, ask("Hai?"))
}
