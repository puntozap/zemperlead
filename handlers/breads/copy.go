package breads

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/schema"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"zemperlead/bread"
	"zemperlead/models"
	"zemperlead/services"
)

// Copy applies the saved BREAD of this company to all the others that have its
// table: it makes the BREAD where there is none and replaces its settings
// where there is one. A company that can't take it is left as it was, and the
// toast says which and why; the rest are done anyway.
func Copy(r *web.Request) *web.Response {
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
	def := spec.Definition().Used()

	others, err := model.Query[models.Tenant]().Where("slug", "!=", tenant.Slug).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var made, updated int
	var failed []string
	for _, company := range others {
		conn, err := services.From(r).Tenancy.Open(company)
		if err != nil {
			failed = append(failed, company.Name+" (no se pudo abrir su base)")

			continue
		}

		created, reason, err := applyTo(conn.Context(r.Context()), def)
		switch {
		case err != nil:
			return web.Fail(err)
		case reason != "":
			failed = append(failed, company.Name+" ("+reason+")")
		case created:
			made++
		default:
			updated++
		}
	}

	inertia.Flash(r, "toast", summary(def.Plural, len(others), made, updated, failed))

	return back(tenant)
}

// applyTo puts def in the company ctx belongs to. reason is why it can't, when
// the company just doesn't fit it; err is a real failure.
func applyTo(ctx context.Context, def bread.Definition) (created bool, reason string, err error) {
	tables, err := schema.Tables(ctx)
	if err != nil {
		return false, "", err
	}
	if !slices.ContainsFunc(tables, func(table db.TableInfo) bool { return table.Name == def.Table }) {
		return false, "no tiene la tabla «" + def.Table + "»", nil
	}

	existing, err := model.Query[models.Bread]().WhereEq("table_name", def.Table).First(ctx)
	found := err == nil
	if err != nil && !db.IsNotFound(err) {
		return false, "", err
	}

	var editing *models.Bread
	if found {
		editing = &existing
	}
	invalid, err := bread.Validate(ctx, def, editing)
	if err != nil {
		return false, "", err
	}
	if len(invalid) > 0 {
		return false, firstReason(invalid), nil
	}

	if found {
		return false, "", bread.Update(ctx, existing, def)
	}
	_, err = bread.Save(ctx, def)

	return true, "", err
}

func firstReason(invalid validation.Errors) string {
	for _, messages := range invalid.All() {
		if len(messages) > 0 {
			return strings.TrimSuffix(messages[0], ".")
		}
	}

	return "no encaja"
}

func summary(plural string, total, made, updated int, failed []string) string {
	if total == 0 {
		return "No hay otras empresas a las que copiar «" + plural + "»."
	}

	text := "LEAD «" + plural + "» copiado: " + strconv.Itoa(made) + " creado(s) y " + strconv.Itoa(updated) + " actualizado(s)."
	if len(failed) > 0 {
		text += " No se pudo en " + strings.Join(failed, ", ") + "."
	}

	return text
}
