package menuitems

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
)

// ItemForm is what the editor sends. An empty URL makes the item a group.
type ItemForm struct {
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	URL      string `json:"url"`
	Resource string `json:"resource"`
	ParentID *int64 `json:"parent_id"`
	Active   bool   `json:"active"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Label, rule.Required, rule.Max(60)),
		rule.Field(&f.Icon, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Browse)); err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.MenuItem]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Menu/Index", inertia.Props{"items": items})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	props, err := formProps(r, 0)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Menu/Create", props)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := check(r, form, nil); invalid != nil {
		return web.InvalidErrors(invalid)
	}

	order, err := nextOrder(r, form.ParentID)
	if err != nil {
		return web.Fail(err)
	}

	item := models.MenuItem{
		ParentID: form.ParentID, Label: strings.TrimSpace(form.Label), Icon: form.Icon, Color: colorOrDefault(form.Color),
		URL: optional(form.URL), Resource: optional(form.Resource), SortOrder: order, Active: form.Active,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ítem «"+item.Label+"» creado.")

	return web.RedirectRoute("menu.index")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	props, err := formProps(r, item.ID)
	if err != nil {
		return web.Fail(err)
	}
	props["item"] = item

	return inertia.Render("Menu/Edit", props)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ItemForm]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := check(r, form, &item); invalid != nil {
		return web.InvalidErrors(invalid)
	}

	values := db.Values{
		"label": strings.TrimSpace(form.Label), "icon": form.Icon, "color": colorOrDefault(form.Color),
		"url": optional(form.URL), "resource": optional(form.Resource),
		"parent_id": form.ParentID, "active": form.Active,
	}
	if !sameParent(item.ParentID, form.ParentID) {
		order, err := nextOrder(r, form.ParentID)
		if err != nil {
			return web.Fail(err)
		}
		values["sort_order"] = order
	}
	if err := model.Update(r, &item, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ítem «"+strings.TrimSpace(form.Label)+"» guardado.")

	return web.RedirectRoute("menu.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Delete)); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Ítem «"+item.Label+"» eliminado.")

	return web.RedirectRoute("menu.index")
}

// formProps lists what the form offers: icons, resources, and the groups an
// item may be placed in. itemID is the item being edited, or 0.
func formProps(ctx context.Context, itemID int64) (inertia.Props, error) {
	groups, err := model.Query[models.MenuItem]().WhereNull("parent_id").WhereNull("url").WhereNe("id", itemID).OrderBy("sort_order").Get(ctx)
	if err != nil {
		return nil, err
	}

	resources, err := rbac.ResourcesFor(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"icons": menu.Icons, "resources": resources, "groups": groups}, nil
}

// check applies the rules the menu depends on: internal links, known icons
// and resources, and at most two levels. item is the one being edited, or nil.
func check(ctx context.Context, form ItemForm, item *models.MenuItem) validation.Errors {
	var invalid validation.Errors

	if !slices.Contains(menu.Icons, form.Icon) {
		invalid.Add("icon", "Elige un ícono de la lista.")
	}

	if form.Color != "" && form.Color != menu.Brand && !colorPattern.MatchString(form.Color) {
		invalid.Add("color", "Elige un color con el formato #rrggbb, o el de la empresa.")
	}

	if form.URL != "" && !internalPath(form.URL) {
		invalid.Add("url", "Usa una ruta de esta aplicación, como /residentes.")
	}

	if form.Resource != "" {
		resources, err := rbac.ResourcesFor(ctx)
		if err != nil || !slices.ContainsFunc(resources, func(r rbac.Resource) bool { return r.Key == form.Resource }) {
			invalid.Add("resource", "Recurso desconocido.")
		}
	}

	if form.ParentID != nil {
		if form.URL == "" {
			invalid.Add("url", "Un ítem dentro de un grupo necesita una ruta.")
		}
		if reason := parentProblem(ctx, *form.ParentID, item); reason != "" {
			invalid.Add("parent_id", reason)
		}
	}

	if item != nil {
		hasChildren, err := model.Query[models.MenuItem]().WhereEq("parent_id", item.ID).Exists(ctx)
		if err != nil {
			invalid.Add("label", "No se pudo comprobar el ítem.")
		}
		if hasChildren && form.URL != "" {
			invalid.Add("url", "Un grupo con ítems no puede tener ruta.")
		}
		if hasChildren && form.ParentID != nil {
			invalid.Add("parent_id", "Un grupo con ítems no puede ir dentro de otro.")
		}
	}

	if len(invalid) == 0 {
		return nil
	}

	return invalid
}

func parentProblem(ctx context.Context, parentID int64, item *models.MenuItem) string {
	if item != nil && item.ID == parentID {
		return "Un ítem no puede estar dentro de sí mismo."
	}

	parent, err := model.Query[models.MenuItem]().WhereEq("id", parentID).First(ctx)
	switch {
	case db.IsNotFound(err):
		return "El grupo no existe."
	case err != nil:
		return "No se pudo comprobar el grupo."
	case parent.ParentID != nil || parent.URL != nil:
		return "Solo un grupo de primer nivel puede contener ítems."
	}

	return ""
}

// colorPattern is all a color may be: it ends up inside a style attribute.
var colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func colorOrDefault(color string) string {
	if color == "" {
		return menu.DefaultColor
	}

	return color
}

// internalPath accepts only paths inside this application, never another site.
func internalPath(path string) bool {
	return len(path) <= 200 &&
		strings.HasPrefix(path, "/") &&
		!strings.HasPrefix(path, "//") &&
		!strings.ContainsAny(path, " \\\t\r\n")
}

// nextOrder is the position after the last item in the same level.
func nextOrder(ctx context.Context, parentID *int64) (int, error) {
	query := model.Query[models.MenuItem]()
	if parentID == nil {
		query = query.WhereNull("parent_id")
	} else {
		query = query.WhereEq("parent_id", *parentID)
	}

	siblings, err := query.Get(ctx)
	if err != nil {
		return 0, err
	}

	last := 0
	for _, sibling := range siblings {
		last = max(last, sibling.SortOrder)
	}

	return last + 1, nil
}

func sameParent(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	return *a == *b
}

func optional(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
