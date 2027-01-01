//go:build integration

package presentation_test

import (
	"strings"
	"testing"
)

func TestWithdrawOnlyClosesYourOwnOpenRequest(t *testing.T) {
	d := startDesk(t)
	writer, other := d.hire("user"), d.hire("super_admin")
	id, readAt := d.news("")
	update := map[string]any{"type": "news", "action": "update", "id": id, "expected_updated_at": readAt, "fields": map[string]any{"title": "Tin mới"}}
	first := d.propose(writer, update)
	second := d.propose(writer, with(update, editing(first, map[string]any{"fields": map[string]any{"excerpt": "Mới"}})))

	d.refuse(writer, "withdraw", "VERSION_MISMATCH", editing(first, nil))
	d.refuse(writer, "withdraw", "VALIDATION_ERROR", editing(second, map[string]any{"version": 0}))
	d.refuse(writer, "withdraw", "VALIDATION_ERROR", editing(second, map[string]any{"change_id": "abc"}))
	d.refuse(writer, "withdraw", "NOT_FOUND", editing(second, map[string]any{"change_id": id}))
	d.refuse(other, "withdraw", "FORBIDDEN", editing(second, nil))

	web, limits := d.web(), d.limits(writer)
	result, err := callWrite(writer.session, "withdraw", editing(second, nil))
	if err != nil || result.IsError || !strings.Contains(asJSON(result.StructuredContent), `"status":"withdrawn"`) {
		t.Fatalf("withdraw: %v %s", err, textOf(result))
	}
	if d.web() != web {
		t.Error("withdrawing changed the web")
	}
	if got := d.value(`SELECT concat_ws('|', c.status, e.event, e.via) FROM content_changes c JOIN content_change_events e ON e.change_id = c.id
		WHERE c.id = $1 ORDER BY e.id DESC LIMIT 1`, second["change_id"]); got != "withdrawn|withdrawn|mcp" {
		t.Errorf("stored = %s", got)
	}
	if limits != `{"open_left":19,"writes_left_today":48}` || d.limits(writer) != `{"open_left":20,"writes_left_today":48}` {
		t.Errorf("limits: %s then %s", limits, d.limits(writer))
	}
	d.refuse(writer, "withdraw", "NOT_PENDING", editing(second, nil))
	d.propose(writer, update)
}

func TestReadOnlyGrantCannotWithdraw(t *testing.T) {
	d := startDesk(t)
	writer := d.hire("super_admin")
	open := d.propose(writer, d.newNews(""))
	d.setScopes(t, writer.staff, "elc.read")
	queue := d.queue()
	if _, err := callWrite(writer.session, "withdraw", editing(open, nil)); err == nil || !strings.Contains(err.Error(), "unknown tool") || d.queue() != queue {
		t.Errorf("a read-only grant withdrew: %v", err)
	}
}
