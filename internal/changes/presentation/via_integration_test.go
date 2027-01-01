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

	"github.com/go-chi/chi/v5"

	"github.com/u-huey/elc-go/internal/changes/application"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	changeshttp "github.com/u-huey/elc-go/internal/changes/presentation"
	faqpresentation "github.com/u-huey/elc-go/internal/faq/presentation"
)

func TestViaIsSetByServerAndKept(t *testing.T) {
	p := newPool(t)
	p.svc.Register(faqpresentation.FAQEntity, faqpresentation.FAQChanges{Repo: faqpresentation.NewFAQStore})
	router := chi.NewRouter()
	faqpresentation.RegisterRoutes(router, faqpresentation.NewFAQHandler(faqpresentation.NewFAQStore(p.conn), p.svc), tokenIsUser{})
	changeshttp.RegisterRoutes(router, changeshttp.NewHandler(p.svc), tokenIsUser{})
	call := func(method, path, body string, out any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+p.writer)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
	want := func(id, via string, events ...string) {
		t.Helper()
		var detail struct {
			Via    string
			Events []struct{ Event, Via string }
		}
		call(http.MethodGet, "/changes/"+id, "", &detail)
		got := []string{}
		for _, e := range detail.Events {
			got = append(got, e.Event+":"+e.Via)
		}
		if detail.Via != via || strings.Join(got, " ") != strings.Join(events, " ") {
			t.Errorf("want %s %v, got %s %v", via, events, detail.Via, got)
		}
		var list struct{ Items []struct{ ID, Via string } }
		call(http.MethodGet, "/changes?mine=true", "", &list)
		for _, item := range list.Items {
			if item.ID == id && item.Via != via {
				t.Errorf("list: want %s, got %s", via, item.Via)
			}
		}
	}

	body := fmt.Sprintf(`{"owner_type":"product","owner_id":"%s","question":"%s?","answer":"Có","via":"mcp"}`, p.scalar("SELECT gen_random_uuid()"), p.slug)
	var created struct {
		ChangeID string `json:"change_id"`
	}
	call(http.MethodPost, "/admin/faqs", body, &created)
	want(created.ChangeID, "admin", "submitted:admin")

	edited, err := p.svc.Submit(context.Background(), application.SubmitInput{
		EntityType: faqpresentation.FAQEntity, Action: changes.ActionCreate, Payload: json.RawMessage(body), Actor: p.writer,
		Guard: &application.Guard{ChangeID: created.ChangeID, Version: 1}, Via: changes.ViaMCP,
	})
	if err != nil {
		t.Fatal(err)
	}
	want(edited.ID, "mcp", "submitted:admin", "edited:mcp")

	call(http.MethodPut, "/changes/"+edited.ID, `{"version":2,"via":"admin","payload":`+body+`}`, &struct{}{})
	want(edited.ID, "mcp", "submitted:admin", "edited:mcp", "edited:admin")

	if _, err := p.svc.Withdraw(context.Background(), edited.ID, p.writer, 3, changes.ViaMCP); err != nil {
		t.Fatal(err)
	}
	want(edited.ID, "mcp", "submitted:admin", "edited:mcp", "edited:admin", "withdrawn:mcp")
}
