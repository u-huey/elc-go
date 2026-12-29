//go:build integration

package topiclabel_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	attributedomain "github.com/u-huey/elc-go/internal/attribute/domain"
	attributeinfra "github.com/u-huey/elc-go/internal/attribute/infrastructure"
	changes "github.com/u-huey/elc-go/internal/changes/domain"
	news "github.com/u-huey/elc-go/internal/news/presentation"
	"github.com/u-huey/elc-go/internal/platform/db"
	productdomain "github.com/u-huey/elc-go/internal/product/domain"
	productinfra "github.com/u-huey/elc-go/internal/product/infrastructure"
	product "github.com/u-huey/elc-go/internal/product/presentation"
	project "github.com/u-huey/elc-go/internal/project/presentation"
	service "github.com/u-huey/elc-go/internal/service/presentation"
)

type applier interface {
	Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error
	Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error)
	Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error)
}

func TestTopicLabelsRoundTrip(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	suffix := fmt.Sprint(time.Now().UnixNano())
	insert := func(table string) (id string) {
		err := pool.QueryRow(ctx, "INSERT INTO "+table+" (name, slug) VALUES ($1, $1) RETURNING id", "nhan-"+table+"-"+suffix).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	categoryID, brandID := insert("categories"), insert("brands")
	t.Cleanup(func() {
		for _, table := range []string{"products", "news", "projects", "services", "categories", "brands"} {
			if _, err := pool.Exec(context.Background(), "DELETE FROM "+table+" WHERE slug LIKE 'nhan-%-"+suffix+"'"); err != nil {
				t.Error(err)
			}
		}
	})
	system, brand := "he:nhan-categories-"+suffix, "hang:nhan-brands-"+suffix
	all := []string{system, brand, "chu-de:ma-loi", "khong-gian:nha-o"}
	own := []string{"chu-de:chon-mua", "khong-gian:nha-o"}

	cases := map[string]struct {
		entity applier
		create string
		labels []string
	}{
		"news":    {news.NewsChanges{Repo: news.NewNewsStore}, `"title":"Nhãn","slug":"nhan-news-%s"`, all},
		"project": {project.ProjectChanges{Repo: project.NewProjectStore}, `"title":"Nhãn","slug":"nhan-project-%s"`, all},
		"service": {service.ServiceChanges{Repo: service.NewServiceStore}, `"title":"Nhãn","slug":"nhan-service-%s"`, all},
		"product": {product.ProductChanges{
			Repo: func(q db.Querier) productdomain.ProductRepository {
				return productinfra.NewPostgresProductRepository(q)
			},
			Attributes: func(q db.Querier) attributedomain.AttributeDefinitionRepository {
				return attributeinfra.NewPostgresAttributeDefinitionRepository(q)
			},
		}, `"name":"Nhãn","slug":"nhan-product-%s","category_id":"` + categoryID + `","brand_id":"` + brandID + `","variants":[{"mpn":"N-%[1]s","sku":"N-%[1]s","stock_status":"in_stock","is_active":true,"original_price":1}]`, own},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var id string
			if err := pool.QueryRow(ctx, "SELECT gen_random_uuid()").Scan(&id); err != nil {
				t.Fatal(err)
			}
			apply := func(action changes.Action, body string) error {
				payload, err := c.entity.Normalize(action, json.RawMessage(body))
				if err != nil {
					t.Fatal(err)
				}
				return c.entity.Apply(ctx, pool, action, id, payload)
			}
			want := func(labels []string) {
				snapshot, err := c.entity.Snapshot(ctx, pool, id)
				if err != nil || snapshot == nil {
					t.Fatal(snapshot, err)
				}
				var got struct {
					TopicLabels []string `json:"topic_labels"`
				}
				if err := json.Unmarshal(snapshot.Data, &got); err != nil || !slices.Equal(got.TopicLabels, labels) {
					t.Fatalf("topic_labels = %v, muốn %v (%v)", got.TopicLabels, labels, err)
				}
			}
			sent, _ := json.Marshal(c.labels)
			if err := apply(changes.ActionCreate, "{"+fmt.Sprintf(c.create, suffix)+`,"topic_labels":`+string(sent)+"}"); err != nil {
				t.Fatal(err)
			}
			want(c.labels)
			if err := apply(changes.ActionUpdate, `{"order_index":1}`); err != nil {
				t.Fatal(err)
			}
			want(c.labels)
			if apply(changes.ActionUpdate, `{"topic_labels":["he:khong-co"]}`) == nil {
				t.Fatal("nhãn lạ phải bị từ chối")
			}
			if err := apply(changes.ActionUpdate, `{"topic_labels":[]}`); err != nil {
				t.Fatal(err)
			}
			want([]string{})
		})
	}
}
