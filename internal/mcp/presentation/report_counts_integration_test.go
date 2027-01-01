//go:build integration

package presentation_test

import (
	"testing"
	"time"
	"unicode/utf8"
)

func TestReportLeads(t *testing.T) {
	g, session := startReportGateway(t)
	g.cleanLeads(t)
	const path = "/dich-vu/zz-report-test"
	cleanURL := func() { g.exec(t, "DELETE FROM urls WHERE path = $1", path) }
	cleanURL()
	t.Cleanup(cleanURL)
	g.exec(t, "INSERT INTO urls (path, status) VALUES ($1, 'gone')", path)

	g.seedLead(t, "secretpii", "zz-report-test", path, "Google", "zalo", "service", "new", "1999-01-31 23:00:00+07")
	g.seedLead(t, "secretpii", "secretpii", "/secretpii", "secretpii", "form", "general", "closed", "1999-02-01 01:00:00+07")
	g.seedLead(t, "secretpii", "%", "/0912345678", "0912345678", "form", "general", "closed", "1999-02-01 02:00:00+07")
	g.seedLead(t, "secretpii", "", "", "", "hotline", "product", "converted", "1999-03-02 02:00:00+07")

	static := []string{"/", "/san-pham", "/dich-vu", "/du-an", "/tin-tuc", "/thong-tin", "/thu-vien", "/form"}
	for _, page := range static {
		g.seedLead(t, "secretpii", "", page, "", "zalo", "general", "new", "1998-05-01 12:00:00+07")
	}
	var pages struct {
		Pages map[string]int `json:"untrusted_by_page"`
	}
	callReport(t, session, map[string]any{"name": "leads", "from": "1998-05-01", "to": "1998-05-01", "detail": true}, &pages)
	for _, page := range static {
		if pages.Pages[page] != 1 {
			t.Errorf("static page %s: %v", page, pages.Pages)
		}
	}

	type leads struct {
		Total     int            `json:"total"`
		CountedOn string         `json:"counted_on"`
		ByDay     map[string]int `json:"by_day"`
		ByMonth   map[string]int `json:"by_month"`
		ByType    map[string]int `json:"by_lead_type"`
		ByChannel map[string]int `json:"by_channel"`
		ByStatus  map[string]int `json:"by_status"`
		Pages     map[string]int `json:"untrusted_by_page"`
		Sources   map[string]int `json:"untrusted_by_source"`
		SubTypes  map[string]int `json:"untrusted_by_sub_type"`
	}
	var got leads
	args := map[string]any{"name": "leads", "from": "1999-01-01", "to": "1999-03-02"}
	output := callReport(t, session, args, &got)
	assertNoSecrets(t, output)
	if got.Total != 4 || got.CountedOn == "" || got.ByMonth["1999-02"] != 2 || got.ByDay != nil ||
		got.ByType["general"] != 2 || got.ByType["project"] != 0 || got.ByChannel["form"] != 2 || got.ByStatus["closed"] != 2 {
		t.Errorf("counts: %+v", got)
	}
	if got.Pages[path] != 1 || got.Pages["khác"] != 2 || got.Pages["không rõ"] != 1 ||
		got.Sources["google"] != 1 || got.Sources["khác"] != 2 ||
		got.SubTypes["zz-report-test"] != 1 || got.SubTypes["khác"] != 2 {
		t.Errorf("browser values: %+v", got)
	}

	var detailed leads
	args["detail"] = true
	assertNoSecrets(t, callReport(t, session, args, &detailed))
	if detailed.ByDay["1999-02-01"] != 2 || detailed.ByMonth != nil {
		t.Errorf("detail: %+v", detailed)
	}
}

func TestReportOverview(t *testing.T) {
	g, session := startReportGateway(t)
	type overview struct {
		CountedOn string                    `json:"counted_on"`
		Content   map[string]map[string]int `json:"content"`
	}
	clean := func() { g.exec(t, "DELETE FROM news WHERE slug = 'zz-report-overview'") }
	clean()
	t.Cleanup(clean)
	var before, after overview
	callReport(t, session, map[string]any{"name": "overview"}, &before)
	g.exec(t, `WITH parent AS (
			INSERT INTO news (title, slug, content, is_published)
			VALUES ('secretpii 0912345678', 'zz-report-overview', '{}', false) RETURNING id)
		INSERT INTO reviews (news_id, rating, comment, reviewer_name, reviewer_phone, source_ip, user_agent, is_published)
		SELECT id, 5, 'secretpii 0912345678', 'secretpii name', '0912345678', 'secretpii-ip', 'secretpii', false FROM parent`)
	assertNoSecrets(t, callReport(t, session, map[string]any{"name": "overview"}, &after))
	if after.CountedOn == "" || len(after.Content) != 16 || after.Content["review"]["draft"] != before.Content["review"]["draft"]+1 ||
		after.Content["news"]["draft"] != before.Content["news"]["draft"]+1 {
		t.Errorf("overview: %+v", after)
	}
}

func TestReportSearchTerms(t *testing.T) {
	g, session := startReportGateway(t)
	clean := func() { g.exec(t, "DELETE FROM tracking_events WHERE session_id = 'secretpii-session'") }
	clean()
	t.Cleanup(clean)
	seed := func(term string, times int, age time.Duration) {
		for range times {
			g.exec(t, `INSERT INTO tracking_events (event_name, event_label, page_path, session_id, metadata, created_at)
				VALUES ('search', $1, '/secretpii', 'secretpii-session', '{"results": 0, "note": "secretpii"}', $2)`,
				term, time.Now().Add(-age))
		}
	}
	seed("zz gọi 0912 345 678", 40, time.Hour)
	seed("zz secretpii@example.com", 39, time.Hour)
	seed("zz hiếm secretpii", 2, time.Hour)
	seed("zz cũ secretpii", 50, 91*24*time.Hour)

	var got struct {
		CountedOn string `json:"counted_on"`
		Terms     []struct {
			Term        string `json:"untrusted_term"`
			Searches    int    `json:"searches"`
			ZeroResults int    `json:"zero_results"`
		} `json:"terms"`
	}
	output := callReport(t, session, map[string]any{"name": "search_terms", "detail": true}, &got)
	assertNoSecrets(t, output)
	found := map[string]int{}
	for _, term := range got.Terms {
		found[term.Term] = term.ZeroResults
		if utf8.RuneCountInString(term.Term) > 300 || term.Searches < 3 {
			t.Errorf("term: %+v", term)
		}
	}
	if got.CountedOn == "" || found["zz gọi [số]"] != 40 || found["zz [email]"] != 39 {
		t.Errorf("terms: %+v", got.Terms)
	}
}
