// Package breads is where the superadmin builds a company's BREAD: it picks a
// company, sees the tables of its database and decides which ones become
// screens, and what those screens show.
package breads

import (
	"context"
	"net/url"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tenants"
)

// Scope says which company a request is about, and which of its tables.
type Scope struct {
	Tenant string `json:"tenant"`
	Table  string `json:"table"`
}

func (f *Scope) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Tenant, rule.Max(60)), rule.Field(&f.Table, rule.Max(80)))
}

// connect opens the database of the company the request names.
func connect(r *web.Request) (models.Tenant, context.Context, Scope, error) {
	scope, err := r.Query[Scope]()
	if err != nil {
		return models.Tenant{}, nil, scope, err
	}

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", scope.Tenant).First(r)
	if err != nil {
		return models.Tenant{}, nil, scope, err
	}
	conn, err := services.From(r).Tenancy.Open(tenant)
	if err != nil {
		return models.Tenant{}, nil, scope, err
	}

	return tenant, conn.Context(r.Context()), scope, nil
}

func back(tenant models.Tenant) *web.Response {
	return web.Redirect("/breads?tenant=" + url.QueryEscape(tenant.Slug))
}

// Index lists the companies and, for the one chosen, its tables.
func Index(r *web.Request) *web.Response {
	scope, err := r.Query[Scope]()
	if err != nil {
		return web.Fail(err)
	}

	companies, err := model.Query[models.Tenant]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	page := inertia.Props{"tenants": companies, "selected": nil, "tables": []bread.TableStatus{}}
	if scope.Tenant != "" {
		tenant, ctx, _, err := connect(r)
		if err != nil {
			return web.Fail(err)
		}
		tables, err := bread.Tables(ctx)
		if err != nil {
			return web.Fail(err)
		}
		page["selected"], page["tables"], page["company_url"] = tenant.Slug, tables, tenants.CompanyURL(r, tenant.Slug)
	}

	return inertia.Render("Breads/Index", page)
}

// Create proposes a definition for a table of the company.
func Create(r *web.Request) *web.Response {
	tenant, ctx, scope, err := connect(r)
	if err != nil {
		return web.Fail(err)
	}

	def, err := bread.Suggest(ctx, scope.Table)
	if err != nil {
		return web.Fail(err)
	}

	return editor(ctx, tenant, def, nil)
}

func Edit(r *web.Request) *web.Response {
	tenant, ctx, _, err := connect(r)
	if err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("bread")
	if err != nil {
		return web.Abort(404)
	}
	spec, err := bread.LoadByID(ctx, id)
	if err != nil {
		return web.Fail(err)
	}

	def, err := bread.Merge(ctx, spec.Definition())
	if err != nil {
		return web.Fail(err)
	}

	return editor(ctx, tenant, def, &spec.Bread)
}

func editor(ctx context.Context, tenant models.Tenant, def bread.Definition, existing *models.Bread) *web.Response {
	targets, err := bread.Targets(ctx)
	if err != nil {
		return web.Fail(err)
	}
	dateColumns, err := bread.DateColumns(ctx, def.Table)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Breads/Edit", inertia.Props{
		"dateColumns": dateColumns,
		"tenant":      inertia.Props{"name": tenant.Name, "slug": tenant.Slug},
		"definition":  def,
		"existing":    existing != nil,
		"breadId": func() any {
			if existing != nil {
				return existing.ID
			}
			return nil
		}(),
		"targets": targets,
		"icons":   menu.Icons,
		"types":   bread.Types,
		// What the code has registered to tie a BREAD to: the models of its table, and every controller.
		"models":      registeredModels(def.Table),
		"controllers": registeredControllers(),
	})
}

type registered struct {
	Name string `json:"name"`
}

func registeredModels(table string) []registered {
	list := []registered{}
	for _, m := range bread.ModelsOf(table) {
		list = append(list, registered{m.Name})
	}

	return list
}

func registeredControllers() []registered {
	list := []registered{}
	for _, c := range bread.Controllers() {
		list = append(list, registered{c.Name})
	}

	return list
}

func Store(r *web.Request) *web.Response {
	tenant, ctx, _, err := connect(r)
	if err != nil {
		return web.Fail(err)
	}

	def, err := r.JSON[bread.Definition]()
	if err != nil {
		return web.Fail(err)
	}
	def = def.Used()

	invalid, err := bread.Validate(ctx, def, nil)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	if _, err := bread.Save(ctx, def); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "LEAD «"+def.Plural+"» creado en "+tenant.Name+".")

	return back(tenant)
}

func Update(r *web.Request) *web.Response {
	tenant, ctx, _, err := connect(r)
	if err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("bread")
	if err != nil {
		return web.Abort(404)
	}
	spec, err := bread.LoadByID(ctx, id)
	if err != nil {
		return web.Fail(err)
	}

	def, err := r.JSON[bread.Definition]()
	if err != nil {
		return web.Fail(err)
	}
	def = def.Used()

	invalid, err := bread.Validate(ctx, def, &spec.Bread)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	if err := bread.Update(ctx, spec.Bread, def); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "LEAD «"+def.Plural+"» guardado.")

	return back(tenant)
}

func Destroy(r *web.Request) *web.Response {
	tenant, ctx, _, err := connect(r)
	if err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("bread")
	if err != nil {
		return web.Abort(404)
	}
	spec, err := bread.LoadByID(ctx, id)
	if err != nil {
		return web.Fail(err)
	}

	if err := bread.Delete(ctx, spec.Bread); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "LEAD «"+spec.Bread.Plural+"» eliminado. La tabla y sus datos siguen intactos.")

	return back(tenant)
}
