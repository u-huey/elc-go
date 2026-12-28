package richtext_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	branchapp "github.com/u-huey/elc-go/internal/branch/application"
	branch "github.com/u-huey/elc-go/internal/branch/domain"
	brandapp "github.com/u-huey/elc-go/internal/brand/application"
	brand "github.com/u-huey/elc-go/internal/brand/domain"
	categoryapp "github.com/u-huey/elc-go/internal/category/application"
	category "github.com/u-huey/elc-go/internal/category/domain"
	groupapp "github.com/u-huey/elc-go/internal/group/application"
	group "github.com/u-huey/elc-go/internal/group/domain"
	hppageapp "github.com/u-huey/elc-go/internal/hp-page/application"
	hppage "github.com/u-huey/elc-go/internal/hp-page/domain"
	newsapp "github.com/u-huey/elc-go/internal/news/application"
	news "github.com/u-huey/elc-go/internal/news/domain"
	pageapp "github.com/u-huey/elc-go/internal/page/application"
	page "github.com/u-huey/elc-go/internal/page/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/richtext"
	productapp "github.com/u-huey/elc-go/internal/product/application"
	product "github.com/u-huey/elc-go/internal/product/domain"
	projecttypeapp "github.com/u-huey/elc-go/internal/project-type/application"
	projecttype "github.com/u-huey/elc-go/internal/project-type/domain"
	projectapp "github.com/u-huey/elc-go/internal/project/application"
	project "github.com/u-huey/elc-go/internal/project/domain"
	serviceapp "github.com/u-huey/elc-go/internal/service/application"
	service "github.com/u-huey/elc-go/internal/service/domain"
)

func TestValidate(t *testing.T) {
	for raw, rejected := range map[string]bool{
		``: false, `null`: false, `""`: false, `{}`: false, `{"type":"doc"}`: false,
		`"x"`: true, `" "`: true, `"<img src=x>"`: true, ` "<p>a</p>"`: true,
	} {
		if err := richtext.Validate("content", json.RawMessage(raw)); (err != nil) != rejected {
			t.Errorf("%q: %v", raw, err)
		}
	}
}

func TestValidateImages(t *testing.T) {
	for raw, rejected := range map[string]bool{
		`{"type":"doc","content":[{"type":"image","attrs":{"src":"https://cdn/a.webp"}}]}`:            false,
		`{"type":"doc","content":[{"type":"image","attrs":{"alt":"a"}}]}`:                             true,
		`{"type":"doc","content":[{"type":"image","attrs":{"src":null}}]}`:                            true,
		`{"type":"doc","content":[{"type":"image","attrs":{"src":"  "}}]}`:                            true,
		`{"type":"doc","content":[{"type":"image"}]}`:                                                 true,
		`{"type":"doc","content":[{"type":"table","content":[{"type":"image","attrs":{"src":""}}]}]}`: true,
		`{"type":"doc","content":[{"type":"paragraph","attrs":{"level":1}}]}`:                         false,
	} {
		if err := richtext.Validate("content", json.RawMessage(raw)); (err != nil) != rejected {
			t.Errorf("%s: %v", raw, err)
		}
	}
}

func TestEveryWriteRejectsBadBody(t *testing.T) {
	for _, raw := range []string{`"<p>x</p>"`, `{"type":"doc","content":[{"type":"image","attrs":{"alt":"a"}}]}`} {
		assertEveryWriteRejects(t, json.RawMessage(raw))
	}
}

func assertEveryWriteRejects(t *testing.T, body json.RawMessage) {
	ctx := context.Background()
	writes := map[string]func() error{
		"create branch": func() error {
			_, err := branchapp.CreateBranch(ctx, nil, branch.CreateBranchInput{Description: body})
			return err
		},
		"update branch": func() error {
			_, err := branchapp.UpdateBranch(ctx, nil, branch.UpdateBranchInput{Description: body})
			return err
		},
		"create news": func() error { _, err := newsapp.CreateNews(ctx, nil, news.CreateNewsInput{Content: body}); return err },
		"update news": func() error { _, err := newsapp.UpdateNews(ctx, nil, news.UpdateNewsInput{Content: body}); return err },
		"create page": func() error { _, err := pageapp.CreatePage(ctx, nil, page.CreatePageInput{Content: body}); return err },
		"update page": func() error { _, err := pageapp.UpdatePage(ctx, nil, page.UpdatePageInput{Content: body}); return err },
		"catalog page": func() error {
			_, err := productapp.UpdateCatalogPage(ctx, nil, product.UpdateCatalogPageInput{Content: body})
			return err
		},
		"create service": func() error {
			_, err := serviceapp.CreateService(ctx, nil, service.CreateServiceInput{Content: body})
			return err
		},
		"update service": func() error {
			_, err := serviceapp.UpdateService(ctx, nil, service.UpdateServiceInput{Content: body})
			return err
		},
		"create project": func() error {
			_, err := projectapp.CreateProject(ctx, nil, project.CreateProjectInput{Description: body})
			return err
		},
		"update project": func() error {
			_, err := projectapp.UpdateProject(ctx, nil, project.UpdateProjectInput{Description: body})
			return err
		},
		"create project type": func() error {
			_, err := projecttypeapp.CreateProjectType(ctx, nil, projecttype.CreateProjectTypeInput{Content: body})
			return err
		},
		"update project type": func() error {
			_, err := projecttypeapp.UpdateProjectType(ctx, nil, projecttype.UpdateProjectTypeInput{Content: body})
			return err
		},
		"create hp page": func() error {
			_, err := hppageapp.CreateHpPage(ctx, nil, hppage.CreateHpPageInput{Content: body})
			return err
		},
		"update hp page": func() error {
			_, err := hppageapp.UpdateHpPage(ctx, nil, hppage.UpdateHpPageInput{Content: body})
			return err
		},
		"create product": func() error {
			_, err := productapp.CreateProduct(ctx, nil, nil, product.CreateProductInput{Description: body})
			return err
		},
		"update product": func() error {
			_, err := productapp.UpdateProduct(ctx, nil, nil, product.UpdateProductInput{Description: body})
			return err
		},
		"create brand": func() error {
			_, err := brandapp.CreateBrand(ctx, nil, brand.CreateBrandInput{Content: body})
			return err
		},
		"update brand": func() error {
			_, err := brandapp.UpdateBrand(ctx, nil, brand.UpdateBrandInput{Content: body})
			return err
		},
		"create category": func() error {
			_, err := categoryapp.CreateCategory(ctx, nil, category.CreateCategoryInput{Content: body})
			return err
		},
		"update category": func() error {
			_, err := categoryapp.UpdateCategory(ctx, nil, category.UpdateCategoryInput{Content: body})
			return err
		},
		"create group": func() error {
			_, err := groupapp.CreateGroup(ctx, nil, group.CreateGroupInput{Content: body})
			return err
		},
		"update group": func() error {
			_, err := groupapp.UpdateGroup(ctx, nil, group.UpdateGroupInput{Content: body})
			return err
		},
	}
	for name, write := range writes {
		err := func() (err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("reached repository")
				}
			}()
			return write()
		}()
		var appErr *apperr.AppError
		if !errors.As(err, &appErr) || appErr.Code != "VALIDATION_ERROR" || (len(appErr.Fields["content"]) == 0 && len(appErr.Fields["description"]) == 0) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
