//go:build integration

package infrastructure

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/u-huey/elc-go/internal/changes/application"
	"github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

type brandModule struct{}

func (brandModule) Snapshot(ctx context.Context, q db.Querier, id string) (*domain.Snapshot, error) {
	var name string
	err := q.QueryRow(ctx, "SELECT name FROM brands WHERE id = $1 FOR UPDATE", id).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	data, _ := json.Marshal(map[string]string{"name": name})
	return &domain.Snapshot{Title: name, Data: data}, err
}

func (brandModule) Apply(ctx context.Context, q db.Querier, action domain.Action, id string, payload json.RawMessage) error {
	var p struct{ Name, Slug string }
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if action == domain.ActionCreate {
		_, err := q.Exec(ctx, "INSERT INTO brands (id, name, slug) VALUES ($1, $2, $3)", id, p.Name, p.Slug)
		return err
	}
	_, err := q.Exec(ctx, "UPDATE brands SET name = $2 WHERE id = $1", id, p.Name)
	return err
}

type everyone struct{}

func (everyone) CanApprove(context.Context, string) (bool, error) { return true, nil }

type env struct {
	pool                    *pgxpool.Pool
	svc                     *application.Service
	author, editor, another string
}

func setup(t *testing.T) env {
	t.Helper()
	ctx := context.Background()
	pool, err := db.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	user := func(name string) (id string) {
		email := fmt.Sprintf("%s-%d@example.com", name, time.Now().UnixNano())
		if err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash, role, status) VALUES ($1, '', 'admin', 'active') RETURNING id", email).Scan(&id); err != nil {
			t.Fatalf("user: %v", err)
		}
		return id
	}
	svc := application.NewService(NewStore(pool), everyone{})
	svc.Register("test_brand", brandModule{})
	e := env{pool: pool, svc: svc, author: user("author"), editor: user("editor"), another: user("another")}
	t.Cleanup(func() {
		ids := []string{e.author, e.editor, e.another}
		_, _ = pool.Exec(ctx, "DELETE FROM content_changes WHERE requested_by = ANY($1::text[]::uuid[])", ids)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id = ANY($1::text[]::uuid[])", ids)
		_, _ = pool.Exec(ctx, "DELETE FROM brands WHERE slug LIKE 'it-changes-%'")
	})
	return e
}

func (e env) create(t *testing.T, slug string) *domain.Change {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"name": slug, "slug": slug})
	c, err := e.svc.Submit(context.Background(), application.SubmitInput{EntityType: "test_brand", Action: domain.ActionCreate, Payload: payload, Actor: e.author})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	return c
}

func (e env) count(t *testing.T, slug string) (n int) {
	t.Helper()
	if err := e.pool.QueryRow(context.Background(), "SELECT count(*) FROM brands WHERE slug = $1", slug).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func code(err error) string {
	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return fmt.Sprint(err)
}

func constraint(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return fmt.Sprint(err)
}

func TestChanges_NoSelfApproval(t *testing.T) {
	ctx := context.Background()
	e := setup(t)
	slug := fmt.Sprintf("it-changes-self-%d", time.Now().UnixNano())
	c := e.create(t, slug)
	payload, _ := json.Marshal(map[string]string{"name": slug, "slug": slug})
	if _, err := e.pool.Exec(ctx, "UPDATE content_changes SET authors = array_append(authors, $2::uuid) WHERE id = $1", c.ID, e.editor); err != nil {
		t.Fatal(err)
	}
	c, err := e.svc.Edit(ctx, c.ID, e.editor, c.Version, payload)
	if err != nil {
		t.Fatalf("edit: %v", err)
	}
	if e.count(t, slug) != 0 {
		t.Fatal("submitting and editing must not write content")
	}
	for _, author := range []string{e.author, e.editor} {
		if _, err := e.svc.Approve(ctx, c.ID, author, c.Version); code(err) != "SELF_APPROVAL" {
			t.Errorf("use case: %v", err)
		}
		_, err := e.pool.Exec(ctx, "UPDATE content_changes SET status = 'applied', decided_by = $2 WHERE id = $1", c.ID, author)
		if constraint(err) != "content_changes_no_self_approval" {
			t.Errorf("database: %v", err)
		}
	}
	_, err = e.pool.Exec(ctx, "UPDATE content_changes SET status = 'applied' WHERE id = $1", c.ID)
	if constraint(err) != "content_changes_decided" {
		t.Errorf("applied without a decider: %v", err)
	}
	if _, err := e.svc.Approve(ctx, c.ID, e.another, 1); code(err) != "VERSION_MISMATCH" {
		t.Errorf("stale version: %v", err)
	}
	got, err := e.svc.Approve(ctx, c.ID, e.another, c.Version)
	if err != nil || got.Status != domain.StatusApplied || e.count(t, slug) != 1 {
		t.Fatalf("approve: %v", err)
	}
	detail, err := e.svc.Get(ctx, c.ID, e.author)
	if err != nil || len(detail.Events) != 3 || detail.Change.Title != slug {
		t.Fatalf("detail: %v %+v", err, detail)
	}
	list, total, err := e.svc.List(ctx, e.editor, domain.Filter{Author: e.editor, Status: domain.StatusApplied, Limit: 10})
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("list: %v %d", err, total)
	}
}

func TestChanges_BaseChangedAndOneOpenPerEntity(t *testing.T) {
	ctx := context.Background()
	e := setup(t)
	slug := fmt.Sprintf("it-changes-base-%d", time.Now().UnixNano())
	var id string
	if err := e.pool.QueryRow(ctx, "INSERT INTO brands (name, slug) VALUES ('gốc', $1) RETURNING id", slug).Scan(&id); err != nil {
		t.Fatal(err)
	}
	in := application.SubmitInput{EntityType: "test_brand", EntityID: id, Action: domain.ActionUpdate, Payload: json.RawMessage(`{"name":"mới"}`), Actor: e.author}
	first, err := e.svc.Submit(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	in.Actor = e.editor
	if _, err := e.svc.Submit(ctx, in); code(err) != "OPEN_BY_OTHER" {
		t.Errorf("other author: %v", err)
	}
	in.Actor = e.author
	second, err := e.svc.Submit(ctx, in)
	if err != nil || second.ID != first.ID || second.Version != 2 {
		t.Fatalf("overwrite: %v %+v", err, second)
	}
	_, err = e.pool.Exec(ctx, `INSERT INTO content_changes (entity_type, entity_id, action, status, version, authors, requested_by)
		VALUES ('test_brand', $1, 'update', 'pending', 1, ARRAY[$2::uuid], $2)`, id, e.author)
	if constraint(err) != "content_changes_one_open" {
		t.Errorf("second open change: %v", err)
	}
	if _, err := e.pool.Exec(ctx, "UPDATE brands SET name = 'sửa thẳng' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Approve(ctx, first.ID, e.another, second.Version); code(err) != "BASE_CHANGED" {
		t.Errorf("got %v", err)
	}
}

func TestChanges_DuplicatePathRollsBack(t *testing.T) {
	ctx := context.Background()
	e := setup(t)
	slug := fmt.Sprintf("it-changes-dup-%d", time.Now().UnixNano())
	first, second := e.create(t, slug), e.create(t, slug)
	if _, err := e.svc.Approve(ctx, first.ID, e.another, 1); err != nil {
		t.Fatalf("first: %v", err)
	}
	if _, err := e.svc.Approve(ctx, second.ID, e.another, 1); code(err) != "APPLY_FAILED" {
		t.Fatalf("second: %v", err)
	}
	detail, err := e.svc.Get(ctx, second.ID, e.author)
	if err != nil || detail.Change.Status != domain.StatusPending || detail.Change.DecidedBy != nil || len(detail.Events) != 1 {
		t.Fatalf("must stay pending: %v %+v", err, detail.Change)
	}
	if e.count(t, slug) != 1 {
		t.Error("expected one brand")
	}
}
