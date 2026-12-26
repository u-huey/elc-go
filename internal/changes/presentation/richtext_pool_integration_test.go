//go:build integration

package presentation_test

import (
	"context"
	"fmt"
	"testing"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
)

func TestStringBodyRejectedAtSubmitEditAndApprove(t *testing.T) {
	p := newPool(t)
	create := `{"name":"%[1]s","slug":"%[1]s","content":%[2]s}`
	if _, err := p.submit("brand", changes.ActionCreate, "", fmt.Sprintf(create, p.slug, `"<p>x</p>"`)); code(err) != "VALIDATION_ERROR" {
		t.Errorf("submit: %v", err)
	}
	c := p.send("brand", changes.ActionCreate, "", fmt.Sprintf(create, p.slug, `""`))
	_, err := p.svc.Edit(context.Background(), c.ID, p.writer, c.Version, []byte(fmt.Sprintf(create, p.slug, `"x"`)))
	if code(err) != "VALIDATION_ERROR" {
		t.Errorf("edit: %v", err)
	}
	if _, err := p.conn.Exec(context.Background(), `UPDATE content_changes SET payload = jsonb_set(payload, '{content}', '"<p>x</p>"') WHERE id = $1`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := p.approve(c); code(err) != "APPLY_FAILED" {
		t.Errorf("approve: %v", err)
	}
	if n := p.scalar("SELECT count(*) FROM brands WHERE id = $1", c.EntityID); n != "0" {
		t.Errorf("written: %s", n)
	}
}
