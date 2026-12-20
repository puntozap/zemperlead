package order

import (
	"context"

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

// Slot is where one item ends up after a drop: under which parent (nil for the
// first level). Its position is its place in the list.
type Slot struct {
	ID       int64  `json:"id"`
	ParentID *int64 `json:"parent_id"`
}

// ReorderForm is the whole menu as the editor leaves it, item by item, in
// order. Sending all of it, rather than one move, means the result is exactly
// what the person saw, and a stale editor is refused instead of half applied.
type ReorderForm struct {
	Items []Slot `json:"items"`
}

func (f *ReorderForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Items, rule.Required))
}

// Reorder applies a drag and drop. It keeps the rules of the editor's form:
// two levels, only groups (items with no route) hold items, and only items
// with a route go inside a group.
func Reorder(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("menu", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReorderForm]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := model.Query[models.MenuItem]().Get(r)
	if err != nil {
		return web.Fail(err)
	}
	items := make(map[int64]models.MenuItem, len(existing))
	for _, item := range existing {
		items[item.ID] = item
	}

	if reason := problem(form.Items, items); reason != "" {
		var invalid validation.Errors
		invalid.Add("items", reason)

		return web.InvalidErrors(invalid)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		next := map[int64]int{}
		for _, slot := range form.Items {
			var parent int64
			if slot.ParentID != nil {
				parent = *slot.ParentID
			}
			next[parent]++

			item := items[slot.ID]
			if err := model.Update(ctx, &item, db.Values{"parent_id": slot.ParentID, "sort_order": next[parent]}); err != nil {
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

// problem explains why the list can't be applied, or returns "".
func problem(slots []Slot, items map[int64]models.MenuItem) string {
	if len(slots) != len(items) {
		return "El menú cambió mientras lo ordenabas. Recarga la página e inténtalo de nuevo."
	}

	parentOf := make(map[int64]*int64, len(slots))
	for _, slot := range slots {
		if _, known := items[slot.ID]; !known {
			return "El menú cambió mientras lo ordenabas. Recarga la página e inténtalo de nuevo."
		}
		if _, repeated := parentOf[slot.ID]; repeated {
			return "Un ítem aparece dos veces en la lista."
		}
		parentOf[slot.ID] = slot.ParentID
	}

	for _, slot := range slots {
		if slot.ParentID == nil {
			continue
		}

		parent, known := items[*slot.ParentID]
		switch {
		case !known || *slot.ParentID == slot.ID:
			return "El grupo no existe."
		case parentOf[*slot.ParentID] != nil:
			return "El menú tiene solo dos niveles: un grupo no puede ir dentro de otro."
		case parent.URL != nil:
			return "Solo un grupo puede contener ítems."
		case items[slot.ID].URL == nil:
			return "Un grupo no puede ir dentro de otro: suelta solo ítems con ruta dentro de un grupo."
		}
	}

	return ""
}
