// Package order moves a menu item up or down among its siblings.
package order

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
)

type MoveForm struct {
	Direction string `json:"direction"`
}

func (f *MoveForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Direction, rule.Required, rule.In("up", "down")))
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MoveForm]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.MenuItem]()
	if item.ParentID == nil {
		query = query.WhereNull("parent_id")
	} else {
		query = query.WhereEq("parent_id", *item.ParentID)
	}
	siblings, err := query.OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	from := slices.IndexFunc(siblings, func(s models.MenuItem) bool { return s.ID == item.ID })
	to := from + 1
	if form.Direction == "up" {
		to = from - 1
	}
	if to < 0 || to >= len(siblings) {
		return web.RedirectRoute("menu.index")
	}

	siblings[from], siblings[to] = siblings[to], siblings[from]
	err = db.Transaction(r, func(ctx context.Context) error {
		for position, sibling := range siblings {
			if err := model.Update(ctx, &sibling, db.Values{"sort_order": position + 1}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("menu.index")
}
