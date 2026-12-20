package roles

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
)

type StoreRole struct {
	Name string `json:"name"`
}

func (f *StoreRole) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

type UpdateRole struct {
	Name        string              `json:"name"`
	Permissions map[string][]string `json:"permissions"`
}

func (f *UpdateRole) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Browse)); err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Index", inertia.Props{"roles": roles, "protectedSlug": rbac.ProtectedSlug})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreRole]()
	if err != nil {
		return web.Fail(err)
	}

	slug, invalid := uniqueSlug(r, form.Name, 0)
	if invalid != nil {
		return web.InvalidErrors(invalid)
	}

	resources, err := rbac.ResourcesFor(r)
	if err != nil {
		return web.Fail(err)
	}

	role := models.Role{Name: form.Name, Slug: slug}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}

		for _, resource := range resources {
			if err := model.Create(ctx, &models.Permission{RoleID: role.ID, Resource: resource.Key}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rol «"+role.Name+"» creado.")

	// Back to the list, where the new role shows up. Without the right to list
	// roles there is no list: go to its permissions if they may edit, else stay.
	if auth.Authorize(r, policies.Can("roles", rbac.Browse)) != nil {
		if auth.Authorize(r, policies.Can("roles", rbac.Edit)) == nil {
			return web.RedirectRoute("roles.edit", "role", role.ID)
		}

		return web.RedirectRoute("roles.create")
	}

	return web.RedirectRoute("roles.index")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	matrix, err := rbac.Matrix(r, role.ID)
	if err != nil {
		return web.Fail(err)
	}

	resources, err := rbac.ResourcesFor(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Edit", inertia.Props{
		"role":      role,
		"protected": role.Slug == rbac.ProtectedSlug,
		"resources": resources,
		"actions":   rbac.Actions,
		"matrix":    matrix,
	})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.Slug == rbac.ProtectedSlug {
		return protected()
	}

	form, err := r.Validate[UpdateRole]()
	if err != nil {
		return web.Fail(err)
	}

	if _, invalid := uniqueSlug(r, form.Name, role.ID); invalid != nil {
		return web.InvalidErrors(invalid)
	}
	resources, err := rbac.ResourcesFor(r)
	if err != nil {
		return web.Fail(err)
	}
	if invalid := checkPermissions(resources, form.Permissions); invalid != nil {
		return web.InvalidErrors(invalid)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &role, db.Values{"name": form.Name}); err != nil {
			return err
		}

		for _, resource := range resources {
			if err := savePermission(ctx, role.ID, resource.Key, form.Permissions[resource.Key]); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rol «"+form.Name+"» guardado.")

	// Stays on the page: someone who may edit roles may not be allowed to list them.
	return web.RedirectRoute("roles.edit", "role", role.ID)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("roles", rbac.Delete)); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}
	if role.Slug == rbac.ProtectedSlug {
		return protected()
	}

	assigned, err := model.Query[models.User]().WhereEq("role_id", role.ID).Exists(r)
	if err == nil && !assigned {
		assigned, err = model.Query[models.UserRole]().WhereEq("role_id", role.ID).Exists(r)
	}
	if err != nil {
		return web.Fail(err)
	}
	if assigned {
		var invalid validation.Errors
		invalid.Add("role", "No se puede eliminar un rol que tiene usuarios asignados.")

		return web.InvalidErrors(invalid)
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Rol «"+role.Name+"» eliminado.")

	return web.RedirectRoute("roles.index")
}

func protected() *web.Response {
	return web.Abortf(http.StatusForbidden, "El rol Administrador está protegido.")
}

// uniqueSlug turns name into a slug no other role uses. ignoreID is the role
// being renamed, which may keep its own.
func uniqueSlug(ctx context.Context, name string, ignoreID int64) (string, validation.Errors) {
	var invalid validation.Errors

	slug := str.Slug(name)
	if slug == "" {
		invalid.Add("name", "El nombre debe tener letras o números.")

		return "", invalid
	}

	taken, err := model.Query[models.Role]().WhereEq("slug", slug).WhereNe("id", ignoreID).Exists(ctx)
	if err != nil {
		invalid.Add("name", "No se pudo comprobar el nombre.")

		return "", invalid
	}
	if taken {
		invalid.Add("name", "Ya existe un rol con ese nombre.")

		return "", invalid
	}

	return slug, nil
}

func checkPermissions(resources []rbac.Resource, permissions map[string][]string) validation.Errors {
	var invalid validation.Errors

	for key, actions := range permissions {
		known := slices.ContainsFunc(resources, func(resource rbac.Resource) bool { return resource.Key == key })
		if !known {
			invalid.Add("permissions", "Recurso desconocido: "+key)

			continue
		}

		for _, action := range actions {
			if !slices.Contains(rbac.Actions, rbac.Action(action)) {
				invalid.Add("permissions."+key, "Acción desconocida: "+action)
			}
		}
	}

	return invalid
}

func savePermission(ctx context.Context, roleID int64, resource string, actions []string) error {
	granted := func(action rbac.Action) bool { return slices.Contains(actions, string(action)) }

	permission, err := model.Query[models.Permission]().WhereEq("role_id", roleID).WhereEq("resource", resource).First(ctx)
	if db.IsNotFound(err) {
		permission = models.Permission{RoleID: roleID, Resource: resource}
		err = model.Create(ctx, &permission)
	}
	if err != nil {
		return err
	}

	return model.Update(ctx, &permission, db.Values{
		"can_browse": granted(rbac.Browse),
		"can_read":   granted(rbac.Read),
		"can_edit":   granted(rbac.Edit),
		"can_add":    granted(rbac.Add),
		"can_delete": granted(rbac.Delete),
	})
}
