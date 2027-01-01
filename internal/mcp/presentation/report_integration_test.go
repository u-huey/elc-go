//go:build integration

package presentation_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	"github.com/u-huey/elc-go/internal/mcp/presentation"
	oauthapplication "github.com/u-huey/elc-go/internal/oauth/application"
)

func startReportGateway(t *testing.T) (gateway, *sdk.ClientSession) {
	t.Helper()
	g := startGateway(t)
	router := chi.NewRouter()
	router.Method(http.MethodPost, "/mcp",
		presentation.NewHandler(oauthapplication.NewService(g.repo), readOnlyConfig, presentation.Tools(g.pool, nil), zap.NewNop()))
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	g.server = server
	return g, g.openClient(t, g.connect(t, "user"))
}

func callReport(t *testing.T, session *sdk.ClientSession, args map[string]any, into any) string {
	t.Helper()
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "report", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError {
		t.Fatalf("report %v: %s", args, textOf(result))
	}
	raw, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if into != nil {
		if err := json.Unmarshal([]byte(textOf(result)), into); err != nil {
			t.Fatal(err)
		}
	}
	return string(raw)
}

func assertNoSecrets(t *testing.T, output string) {
	t.Helper()
	for _, secret := range []string{"secretpii", "0912345678", "0912 345 678", "912345678"} {
		if strings.Contains(strings.ToLower(output), secret) {
			t.Errorf("output leaks %q: %s", secret, output)
		}
	}
}

const seedLead = `INSERT INTO inquiries
	(name, phone, email, message, internal_note, source_ip, user_agent, sub_type, qualify_data, attachments,
	 gclid, utm_source, utm_medium, utm_campaign, utm_term, utm_content, ga_client_id, session_id,
	 channel, lead_type, status, created_at)
	VALUES ('secretpii name', '0912345678', 'secretpii@example.com', $1, 'secretpii note', 'secretpii-ip', 'secretpii agent',
	 $2, jsonb_build_object('pagePath', $3::text, 'entityName', 'secretpii entity', 'secretpii key', '0912 345 678'),
	 '[{"name":"secretpii.pdf","url":"https://x/secretpii"}]',
	 'secretpii-gclid', $4, 'secretpii medium', 'secretpii campaign', 'secretpii term', 'secretpii content',
	 'secretpii-ga', 'secretpii-session', $5, $6, $7, $8::timestamptz)`

func (g gateway) seedLead(t *testing.T, message, subType, page, source, channel, leadType, status, at string) {
	t.Helper()
	g.exec(t, seedLead, message, subType, page, source, channel, leadType, status, at)
}

func (g gateway) cleanLeads(t *testing.T) {
	t.Helper()
	clean := func() {
		g.exec(t, "DELETE FROM inquiries WHERE name = 'secretpii name'")
		g.exec(t, "DELETE FROM seo_reports WHERE measured_on < '2000-01-01'")
	}
	clean()
	t.Cleanup(clean)
}

func TestReportKhiTuoi(t *testing.T) {
	g, session := startReportGateway(t)
	g.cleanLeads(t)
	for _, lead := range []struct{ message, page, channel, at string }{
		{"secretpii hỏi Khí Tươi", "/secretpii", "form", "1999-03-01 00:00:00+07"},
		{"secretpii", "/dich-vu/he-thong-cap-gio-tuoi", "zalo", "1999-03-31 23:59:59+07"},
		{"secretpii", "/san-pham/menred", "zalo", "1999-03-15 12:00:00+07"},
		{"secretpii", "/san-pham/may-lanh", "hotline", "1999-03-15 12:00:00+07"},
		{"menred", "/", "form", "1999-02-28 23:59:59+07"},
		{"menred", "/", "form", "1999-04-01 00:00:00+07"},
	} {
		g.seedLead(t, lead.message, "secretpii", lead.page, "secretpii", lead.channel, "general", "new", lead.at)
	}
	g.exec(t, `INSERT INTO seo_reports (measured_on, data) VALUES
		('1999-02-01', '{"measured_on":"1999-02-01","geo":null,"gsc":null}'),
		('1999-03-20', '{"measured_on":"1999-03-20",
		  "geo":[{"engine":"gemini","kind":"info","hit":0,"measured":0,"asked":9}],
		  "gsc":{"from":"1999-01-01","to":"1999-03-19","cluster":{"clicks":null,"impressions":7,"position":null},"service":null}}')`)

	var got struct {
		SEO   map[string]any `json:"seo"`
		Leads struct {
			CountedOn string         `json:"counted_on"`
			Total     int            `json:"total"`
			ByChannel map[string]int `json:"by_channel"`
			ByDay     map[string]int `json:"by_day"`
		} `json:"leads"`
		Earlier []any `json:"seo_earlier"`
	}
	args := map[string]any{"name": "khi_tuoi", "from": "1999-03-01", "to": "1999-03-31", "detail": true}
	output := callReport(t, session, args, &got)
	assertNoSecrets(t, output)
	if got.Leads.Total != 3 || got.Leads.ByChannel["form"] != 1 || got.Leads.ByChannel["zalo"] != 2 ||
		got.Leads.ByChannel["hotline"] != 0 || got.Leads.ByDay["1999-03-31"] != 1 || got.Leads.CountedOn == "" {
		t.Errorf("leads: %+v", got.Leads)
	}
	if got.SEO["measured_on"] != "1999-03-20" || len(got.Earlier) != 1 {
		t.Errorf("seo: %+v earlier %d", got.SEO, len(got.Earlier))
	}
	for _, want := range []string{`"hit":"không đo được"`, `"clicks":"không đo được"`, `"impressions":7`, `"service":"không đo được"`} {
		if text, _ := json.Marshal(got.SEO); !strings.Contains(string(text), want) {
			t.Errorf("missing %s in %s", want, text)
		}
	}

	var empty struct {
		SEO any `json:"seo"`
	}
	callReport(t, session, map[string]any{"name": "khi_tuoi", "to": "1998-01-01"}, &empty)
	if empty.SEO != "không đo được" {
		t.Errorf("no report: %v", empty.SEO)
	}
}

func TestReportRejectsBadInput(t *testing.T) {
	_, session := startReportGateway(t)
	for _, args := range []map[string]any{
		{"name": "nope"},
		{"name": "khi_tuoi", "from": "01/01/1999"},
		{"name": "khi_tuoi", "from": "1999-02-01", "to": "1999-01-01"},
	} {
		result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: "report", Arguments: args})
		if err != nil || !result.IsError {
			t.Errorf("%v: want tool error, got %v %+v", args, err, result)
		}
	}
}
