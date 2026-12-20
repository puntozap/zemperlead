// Package records serves every table that has a BREAD: the same handlers list,
// show, add to, edit and delete from any of them, as the BREAD says and the
// user's role allows.
package records

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
)

const perPage = 15

type ListQuery struct {
	Q    string `json:"q"`
	Page int    `json:"page"`
}

func (f *ListQuery) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Q, rule.Max(100)))
}

// open loads the BREAD in the URL and checks the user may do action with it.
// An unknown BREAD is a 404 before anything else is said.
func open(r *web.Request, action rbac.Action) (bread.Spec, error) {
	spec, err := bread.Load(r, r.PathValue("bread"))
	if err != nil {
		return bread.Spec{}, err
	}
	if err := auth.Authorize(r, policies.Can(spec.Bread.Slug, action)); err != nil {
		return bread.Spec{}, err
	}

	return spec.Allowing(r, func(slug string) (bool, error) {
		return rbac.AllowsUser(r, models.CurrentUser(r), slug, rbac.Browse)
	})
}

// props are what every screen of a BREAD needs to draw itself.
func props(spec bread.Spec) inertia.Props {
	return inertia.Props{"bread": spec.Bread, "fields": spec.Fields}
}

// serve opens the BREAD for action, checking the role, and then runs the action of the BREAD's
// controller with that name; with none, the generic one. A controller never runs before the check.
func serve(r *web.Request, action rbac.Action, name string, generic func(*web.Request, bread.Spec) *web.Response) *web.Response {
	spec, err := open(r, action)
	if err != nil {
		return web.Fail(err)
	}

	if controller, ok := spec.Controller(); ok {
		if custom := controller.Action(name); custom != nil {
			return custom(r, spec, func(r *web.Request) *web.Response { return generic(r, spec) })
		}
	}

	return generic(r, spec)
}

func Index(r *web.Request) *web.Response { return serve(r, rbac.Browse, "Index", index) }

func index(r *web.Request, spec bread.Spec) *web.Response {
	query, err := r.Query[ListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	listing, err := spec.List(r, query.Q, query.Page, perPage)
	if err != nil {
		return web.Fail(err)
	}

	page := props(spec)
	page["listing"], page["search"] = listing, strings.TrimSpace(query.Q)
	page["panel"] = inertia.Props{"url": "/b/" + spec.Bread.Slug + "/summary", "has_date": spec.DateColumn() != ""}

	return inertia.Render("Records/Index", page)
}

func Show(r *web.Request) *web.Response { return serve(r, rbac.Read, "Show", show) }

func show(r *web.Request, spec bread.Spec) *web.Response {
	record, found, err := find(r, spec)
	if err != nil || !found {
		return missing(err)
	}

	page := props(spec)
	page["record"], page["title"] = record, spec.Title(record)

	return inertia.Render("Records/Show", page)
}

func Create(r *web.Request) *web.Response { return serve(r, rbac.Add, "Create", create) }

func create(r *web.Request, spec bread.Spec) *web.Response {
	page, err := formProps(r, spec)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Records/Form", page)
}

func Edit(r *web.Request) *web.Response { return serve(r, rbac.Edit, "Edit", edit) }

func edit(r *web.Request, spec bread.Spec) *web.Response {
	record, found, err := find(r, spec)
	if err != nil || !found {
		return missing(err)
	}

	page, err := formProps(r, spec)
	if err != nil {
		return web.Fail(err)
	}
	page["record"], page["title"] = record, spec.Title(record)

	return inertia.Render("Records/Form", page)
}

func Store(r *web.Request) *web.Response { return serve(r, rbac.Add, "Store", store) }

func store(r *web.Request, spec bread.Spec) *web.Response {
	input, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid, err := spec.Parse(r, input, true)
	if err != nil {
		return web.Fail(err)
	}
	links, more, err := spec.ParseLinks(r, input, true)
	if err != nil {
		return web.Fail(err)
	}
	if invalid = append(invalid, more...); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	_, invalid, err = spec.Create(r, values, links)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	inertia.Flash(r, "toast", spec.Bread.Singular+" creado.")

	return leave(r, spec)
}

func Update(r *web.Request) *web.Response { return serve(r, rbac.Edit, "Update", update) }

func update(r *web.Request, spec bread.Spec) *web.Response {
	id, err := r.PathInt("record")
	if err != nil {
		return web.Abort(404)
	}
	if _, found, err := spec.Find(r, id); err != nil || !found {
		return missing(err)
	}

	input, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	values, invalid, err := spec.Parse(r, input, false)
	if err != nil {
		return web.Fail(err)
	}
	links, more, err := spec.ParseLinks(r, input, false)
	if err != nil {
		return web.Fail(err)
	}
	if invalid = append(invalid, more...); len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	invalid, err = spec.Update(r, id, values, links)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	inertia.Flash(r, "toast", spec.Bread.Singular+" guardado.")

	return leave(r, spec)
}

func Destroy(r *web.Request) *web.Response { return serve(r, rbac.Delete, "Destroy", destroy) }

func destroy(r *web.Request, spec bread.Spec) *web.Response {
	id, err := r.PathInt("record")
	if err != nil {
		return web.Abort(404)
	}
	if _, found, err := spec.Find(r, id); err != nil || !found {
		return missing(err)
	}

	invalid, err := spec.Remove(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	inertia.Flash(r, "toast", spec.Bread.Singular+" eliminado.")

	return web.Redirect("/b/" + spec.Bread.Slug)
}

func find(r *web.Request, spec bread.Spec) (bread.Record, bool, error) {
	id, err := r.PathInt("record")
	if err != nil {
		return nil, false, nil
	}

	return spec.Find(r, id)
}

func missing(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Abort(404)
}

// leave goes back to the list when the user may see it, and otherwise stays
// where there is something to see: after a save, nobody should land on a 403.
func leave(r *web.Request, spec bread.Spec) *web.Response {
	if allowed, err := rbac.AllowsUser(r, models.CurrentUser(r), spec.Bread.Slug, rbac.Browse); err == nil && !allowed {
		return web.Redirect("/")
	}

	return web.Redirect("/b/" + spec.Bread.Slug)
}

// formProps adds to a BREAD's props the rows each relation field can point at.
func formProps(ctx context.Context, spec bread.Spec) (inertia.Props, error) {
	page := props(spec)

	options := map[string][]bread.Option{}
	for _, field := range spec.Fields {
		if field.Type != bread.Relation && field.Type != bread.ManyToMany {
			continue
		}

		list, err := bread.Options(ctx, field)
		if err != nil {
			return nil, err
		}
		options[field.ColumnName] = list
	}
	page["options"] = options

	return page, nil
}
