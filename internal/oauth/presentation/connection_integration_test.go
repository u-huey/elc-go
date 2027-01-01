//go:build integration

package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (f *flow) addUser(name, role string) (id string) {
	f.t.Helper()
	if err := f.tx.QueryRow(context.Background(), `INSERT INTO users (email, password_hash, name, role)
		VALUES ($1 || '@example.com', 'hash', $1, $2::auth_role) RETURNING id`, name, role).Scan(&id); err != nil {
		f.t.Fatalf("add user: %v", err)
	}
	return id
}

func (f *flow) connections(method, path, token string) (status int, items []map[string]any) {
	f.t.Helper()
	r := httptest.NewRequest(method, "/admin/mcp/connections"+path, nil)
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	f.server.ServeHTTP(w, r)
	var body struct{ Items []map[string]any }
	if w.Code == http.StatusOK {
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Items == nil {
			f.t.Fatalf("list: body %q", w.Body)
		}
	}
	return w.Code, body.Items
}

func (f *flow) ownConnection() (id, access string) {
	f.t.Helper()
	access = f.exchange(f.approvedCode(), nil).Access
	_, items := f.connections("GET", "", f.userID)
	if len(items) != 1 {
		f.t.Fatalf("own connections = %v", items)
	}
	return items[0]["id"].(string), access
}

func itemWithID(items []map[string]any, id string) map[string]any {
	for _, item := range items {
		if item["id"] == id {
			return item
		}
	}
	return nil
}

func TestConnectionsShowOwnOrAllForSuperAdmin(t *testing.T) {
	f := newFlow(t)
	id, access := f.ownConnection()
	_, items := f.connections("GET", "", f.userID)
	for field, want := range map[string]any{
		"client_name": "Claude Code", "redirect_host": "localhost:3118", "user_name": "Nhân viên",
		"role": "user", "mine": true, "last_used_at": nil,
	} {
		if got, present := items[0][field]; !present || got != want {
			t.Errorf("%s = %v, want %v", field, got, want)
		}
	}
	if !f.works(access) {
		t.Fatal("token must work")
	}
	if _, items := f.connections("GET", "", f.userID); items[0]["last_used_at"] == nil || items[0]["created_at"] == nil {
		t.Errorf("times = %v", items[0])
	}
	if _, items := f.connections("GET", "", f.addUser("admin", "admin")); len(items) != 0 {
		t.Errorf("admin sees %v", items)
	}
	_, all := f.connections("GET", "", f.addUser("boss", "super_admin"))
	if item := itemWithID(all, id); item == nil || item["mine"] != false {
		t.Errorf("super_admin sees %v", all)
	}
	f.exec("UPDATE mcp_tokens SET expires_at = now()")
	if _, items := f.connections("GET", "", f.userID); len(items) != 0 {
		t.Errorf("connection without a live token is listed: %v", items)
	}
}

func TestOnlyOwnerOrSuperAdminDisconnects(t *testing.T) {
	for name, c := range map[string]struct {
		role   string
		status int
	}{
		"owner":        {"", 204},
		"super_admin":  {"super_admin", 204},
		"admin":        {"admin", 404},
		"another user": {"user", 404},
		"member":       {"member", 403},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFlow(t)
			id, access := f.ownConnection()
			actor := f.userID
			if c.role != "" {
				actor = f.addUser("actor", c.role)
			}
			if status, _ := f.connections("DELETE", "/"+id, actor); status != c.status {
				t.Fatalf("status %d, want %d", status, c.status)
			}
			if f.works(access) != (c.status != 204) {
				t.Fatalf("token works = %v after status %d", f.works(access), c.status)
			}
			if status, _ := f.connections("DELETE", "/"+id, f.userID); (status == 204) != (c.status != 204) {
				t.Fatalf("owner afterwards: %d", status)
			}
		})
	}
	f := newFlow(t)
	for _, id := range []string{"c1", strings.Repeat("a", 36)} {
		if status, _ := f.connections("DELETE", "/"+id, f.userID); status != 404 {
			t.Errorf("malformed id %s: %d", id, status)
		}
	}
	if status, _ := f.connections("GET", "", "invalid"); status != 401 {
		t.Errorf("no login: %d", status)
	}
	if status, _ := f.connections("GET", "", f.addUser("guest", "member")); status != 403 {
		t.Errorf("member list: %d", status)
	}
}

func TestDisconnectedConnectionCannotRefresh(t *testing.T) {
	f := newFlow(t)
	issued := f.exchange(f.approvedCode(), nil)
	_, items := f.connections("GET", "", f.userID)
	if status, _ := f.connections("DELETE", "/"+items[0]["id"].(string), f.userID); status != 204 {
		t.Fatalf("disconnect: %d", status)
	}
	if got := f.refresh(issued.Refresh, nil); got.status != 400 || got.Error != "invalid_grant" {
		t.Fatalf("refresh after disconnect: %+v", got)
	}
}
