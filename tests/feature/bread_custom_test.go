package feature_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/tests"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// registered puts a model and a controller in the registry for one test.
func registered(t *testing.T, m *bread.Model, c *bread.Controller) {
	t.Helper()

	if m != nil {
		bread.RegisterModel(*m)
		t.Cleanup(func() { bread.UnregisterModel(m.Name) })
	}
	if c != nil {
		bread.RegisterController(*c)
		t.Cleanup(func() { bread.UnregisterController(c.Name) })
	}
}

// clientsBread has the superadmin make the clients BREAD with the model and controller named.
func clientsBread(t *testing.T, app rolesApp, model, controller string) *models.Bread {
	t.Helper()

	def, err := bread.Suggest(app.ctx(t), "clients")
	if err != nil {
		t.Fatal(err)
	}
	def.Slug, def.Plural, def.Singular, def.Model, def.Controller = "clients", "Clientes", "Cliente", model, controller
	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	stored, err := bread.Load(app.ctx(t), "clients")
	if err != nil {
		t.Fatal(err)
	}

	return &stored.Bread
}

func TestABreadOnlyTakesTheModelAndControllerThatAreRegistered(t *testing.T) {
	app := newRolesApp(t)
	registered(t, &bread.Model{Name: "Client", Table: "clients"}, &bread.Controller{Name: "ClientsController"})
	registered(t, &bread.Model{Name: "Profession", Table: "professions"}, nil)
	root := superadmin(t, app.client)

	def, _ := bread.Suggest(app.ctx(t), "clients")
	def.Slug, def.Plural, def.Singular = "clients", "Clientes", "Cliente"

	for name, shape := range map[string]func(*bread.Definition){
		"unknown model":          func(d *bread.Definition) { d.Model = "Nobody" },
		"unknown controller":     func(d *bread.Definition) { d.Controller = "NobodyController" },
		"model of another table": func(d *bread.Definition) { d.Model = "Profession" },
	} {
		bad := def
		shape(&bad)
		root.PostJSON(centralHost+"/breads?tenant=sol", bad).AssertStatus(422)
		if n, _ := model.Query[models.Bread]().Count(app.ctx(t)); n != 0 {
			t.Fatalf("%s: an invalid association must save nothing", name)
		}
	}

	stored := clientsBread(t, app, "Client", "ClientsController")
	if stored.Model == nil || *stored.Model != "Client" || stored.Controller == nil || *stored.Controller != "ClientsController" {
		t.Fatalf("the model and the controller must be stored, got %+v", stored)
	}

	// The editor offers what is registered: the models of the table, and every controller.
	edit := root.Get(centralHost + "/breads/" + itoa(stored.ID) + "/edit?tenant=sol")
	edit.AssertOK().AssertProp("definition.model", "Client").AssertProp("definition.controller", "ClientsController")
	edit.AssertProp("models.0.name", "Client").AssertProp("controllers.0.name", "ClientsController")
}

func TestAControllerTakesOverOnlyTheActionsItDeclares(t *testing.T) {
	app := newRolesApp(t)
	var shown int
	registered(t, nil, &bread.Controller{
		Name: "ClientsController",
		Index: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
			return web.Redirect("/dashboard")
		},
		Show: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
			shown++

			return generic(r)
		},
	})
	clientsBread(t, app, "", "ClientsController")
	if _, err := db.Table("clients").InsertGetID(app.ctx(t), db.Values{"name": "Ana"}); err != nil {
		t.Fatal(err)
	}
	admin := app.asAdmin(t)

	admin.WithoutRedirects().Get(solHost + "/b/clients").AssertRedirect("/dashboard")
	admin.Get(solHost+"/b/clients/1").AssertOK().AssertInertia("Records/Show").AssertProp("record.name", "Ana")
	if shown != 1 {
		t.Fatalf("the controller's Show should have run once, ran %d times", shown)
	}
	admin.Get(solHost + "/b/clients/create").AssertOK().AssertInertia("Records/Form")
}

func TestAControllerNeverRunsWithoutThePermission(t *testing.T) {
	app := newRolesApp(t)
	var ran int
	registered(t, nil, &bread.Controller{
		Name: "ClientsController",
		Index: func(r *web.Request, spec bread.Spec, generic bread.Handler) *web.Response {
			ran++

			return generic(r)
		},
	})
	clientsBread(t, app, "", "ClientsController")

	app.as(t, "nobody@sol.test").Get(solHost + "/b/clients").AssertStatus(403)
	if ran != 0 {
		t.Fatalf("the controller ran %d times for a user who may not browse", ran)
	}
	app.asAdmin(t).Get(solHost + "/b/clients").AssertOK()
	if ran != 1 {
		t.Fatalf("the controller should run for who may, ran %d times", ran)
	}
}

func TestAModelScopesChecksAndChangesWhatIsSaved(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)

	var mu sync.Mutex
	var saved []string
	registered(t, &bread.Model{
		Name: "Client", Table: "clients",
		Scope: func(q *db.Query) *db.Query { return q.WhereEq("dni", "keep") },
		Rules: func(ctx context.Context, id int64, values db.Values) validation.Errors {
			var invalid validation.Errors
			if strings.EqualFold(values["name"].(string), "prohibido") {
				invalid.Add("name", "Ese nombre no se puede usar.")
			}

			return invalid
		},
		Saving: func(ctx context.Context, id int64, values db.Values) error {
			values["name"] = strings.ToUpper(values["name"].(string))

			return nil
		},
		Saved: func(ctx context.Context, id int64, adding bool) error {
			mu.Lock()
			defer mu.Unlock()
			saved = append(saved, map[bool]string{true: "added", false: "changed"}[adding])

			return nil
		},
	}, nil)
	clientsBread(t, app, "Client", "")
	visible, _ := db.Table("clients").InsertGetID(ctx, db.Values{"name": "Visible", "dni": "keep"})
	hidden, _ := db.Table("clients").InsertGetID(ctx, db.Values{"name": "Oculto", "dni": "hide"})
	admin := app.asAdmin(t)

	// The scope limits the list, a single row, a change and a delete.
	admin.Get(solHost+"/b/clients").AssertOK().AssertProp("listing.total", 1)
	admin.Get(solHost + "/b/clients/" + itoa(visible)).AssertOK()
	admin.Get(solHost + "/b/clients/" + itoa(hidden)).AssertStatus(404)
	admin.WithoutRedirects().PutJSON(solHost+"/b/clients/"+itoa(hidden), map[string]any{"name": "X"}).AssertStatus(404)
	admin.WithoutRedirects().Delete(solHost + "/b/clients/" + itoa(hidden)).AssertStatus(404)
	if exists, _ := db.Table("clients").WhereEq("id", hidden).Exists(ctx); !exists {
		t.Fatal("a row out of the scope must not be deleted")
	}

	// The rules refuse before anything is stored.
	admin.WithoutRedirects().PostJSON(solHost+"/b/clients", map[string]any{"name": "Prohibido", "dni": "keep"}).AssertStatus(422)
	if n, _ := db.Table("clients").Count(ctx); n != 2 {
		t.Fatalf("a refused row must not be stored, the table has %d rows", n)
	}

	// Saving changes the values, and Saved runs after each save.
	admin.WithoutRedirects().PostJSON(solHost+"/b/clients", map[string]any{"name": "ana", "dni": "keep"}).AssertStatus(302)
	if name, _ := db.Table("clients").WhereEq("dni", "keep").OrderByDesc("id").Value[string](ctx, "name"); name != "ANA" {
		t.Fatalf("Saving should have upper-cased the name, got %q", name)
	}
	admin.WithoutRedirects().PutJSON(solHost+"/b/clients/"+itoa(visible), map[string]any{"name": "beto", "dni": "keep"}).AssertStatus(302)

	if len(saved) != 2 || saved[0] != "added" || saved[1] != "changed" {
		t.Fatalf("Saved should have run once for the add and once for the change, got %v", saved)
	}
}

func TestTheModelAndControllerTravelWithACopiedBread(t *testing.T) {
	app := newRolesApp(t)
	luna := tests.Tenant(t, app.client, "luna")
	registered(t, &bread.Model{Name: "Client", Table: "clients"}, &bread.Controller{Name: "ClientsController"})

	source := clientsBread(t, app, "Client", "ClientsController")
	superadmin(t, app.client).Post(fmt.Sprintf("%s/breads/%d/copy?tenant=sol", centralHost, source.ID), nil).AssertOK()

	copied, err := bread.Load(tests.InTenant(t, app.client, luna), "clients")
	if err != nil {
		t.Fatalf("luna should have the BREAD: %v", err)
	}
	if copied.Bread.Model == nil || *copied.Bread.Model != "Client" || copied.Bread.Controller == nil || *copied.Bread.Controller != "ClientsController" {
		t.Fatalf("the copy should keep the model and the controller, got %+v", copied.Bread)
	}
}
