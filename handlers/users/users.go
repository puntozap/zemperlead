// Package users is where a company's administrators manage its people: who
// they are, and which role they hold.
package users

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
	"zemperlead/tenants"
)

type StoreUser struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	RoleID   *int64 `json:"role_id"`
	// RoleIDs are the roles besides the main one.
	RoleIDs []int64 `json:"role_ids"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(120)),
		rule.Field(&f.Password, rule.Required, rule.Min(tenants.MinPasswordLength)),
	)
}

// UpdateUser leaves the password alone when it is empty.
type UpdateUser struct {
	Name     string  `json:"name"`
	Email    string  `json:"email" transform:"lowercase"`
	Password string  `json:"password"`
	RoleID   *int64  `json:"role_id"`
	RoleIDs  []int64 `json:"role_ids"`
}

func (f *UpdateUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(120)),
		rule.Field(&f.Password, rule.When(f.Password != "", rule.Min(tenants.MinPasswordLength))),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Browse)); err != nil {
		return web.Fail(err)
	}

	people, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleList(r)
	if err != nil {
		return web.Fail(err)
	}

	extra, err := extraRolesByUser(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": people, "roles": roles, "extraRoles": extra})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	roles, err := roleList(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{"roles": roles})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Add)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreUser]()
	if err != nil {
		return web.Fail(err)
	}
	if invalid := check(r, form.Email, form.RoleID, 0); invalid != nil {
		return web.InvalidErrors(invalid)
	}
	if err := mayGrant(r, form.RoleID); err != nil {
		return web.Fail(err)
	}
	extra, invalid := extraRoles(r, form.RoleID, form.RoleIDs)
	if invalid != nil {
		return web.InvalidErrors(invalid)
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{
		Name: strings.TrimSpace(form.Name), Email: form.Email, Password: password, RoleID: form.RoleID,
		// An administrator vouches for the address, so there is no mail to confirm.
		EmailVerifiedAt: new(date.Now(r)),
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		return rbac.SetExtraRoles(ctx, user.ID, extra)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Usuario «"+user.Name+"» creado.")

	return web.RedirectRoute("users.index")
}

func Edit(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleList(r)
	if err != nil {
		return web.Fail(err)
	}

	extra, err := rbac.ExtraRoleIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Edit", inertia.Props{"user": user, "roles": roles, "extraRoleIds": extra})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Edit)); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateUser]()
	if err != nil {
		return web.Fail(err)
	}

	if invalid := check(r, form.Email, form.RoleID, user.ID); invalid != nil {
		return web.InvalidErrors(invalid)
	}
	// Whoever is not an administrator may neither touch one nor make one.
	if err := mayTouch(r, user); err != nil {
		return web.Fail(err)
	}
	if err := mayGrant(r, form.RoleID); err != nil {
		return web.Fail(err)
	}
	if invalid := keepsAnAdministrator(r, user, form.RoleID); invalid != nil {
		return web.InvalidErrors(invalid)
	}
	extra, invalid := extraRoles(r, form.RoleID, form.RoleIDs)
	if invalid != nil {
		return web.InvalidErrors(invalid)
	}

	values := db.Values{"name": strings.TrimSpace(form.Name), "email": form.Email, "role_id": form.RoleID}
	if form.Password != "" {
		password, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		values["password"] = password
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &user, values); err != nil {
			return err
		}

		return rbac.SetExtraRoles(ctx, user.ID, extra)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Usuario «"+strings.TrimSpace(form.Name)+"» guardado.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.Can("users", rbac.Delete)); err != nil {
		return web.Fail(err)
	}

	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if err := mayTouch(r, user); err != nil {
		return web.Fail(err)
	}

	var invalid validation.Errors
	if me := models.CurrentUser(r); me != nil && me.ID == user.ID {
		invalid.Add("user", "No puedes eliminar tu propio usuario.")

		return web.InvalidErrors(invalid)
	}
	if invalid := keepsAnAdministrator(r, user, nil); invalid != nil {
		return web.InvalidErrors(invalid)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Usuario «"+user.Name+"» eliminado.")

	return web.RedirectRoute("users.index")
}

// extraRolesByUser maps each user to the roles they hold besides their main one.
func extraRolesByUser(ctx context.Context) (map[int64][]int64, error) {
	rows, err := model.Query[models.UserRole]().OrderBy("role_id").Get(ctx)
	if err != nil {
		return nil, err
	}

	byUser := map[int64][]int64{}
	for _, row := range rows {
		byUser[row.UserID] = append(byUser[row.UserID], row.RoleID)
	}

	return byUser, nil
}

// extraRoles checks the roles chosen besides the main one and returns them
// without repeats or the main role. The Administrador role is only ever a
// main role, so "who is an administrator" stays one question.
func extraRoles(ctx context.Context, main *int64, ids []int64) ([]int64, validation.Errors) {
	var invalid validation.Errors
	var kept []int64
	for _, id := range ids {
		if (main == nil || id != *main) && !slices.Contains(kept, id) {
			kept = append(kept, id)
		}
	}
	if len(kept) == 0 {
		return nil, nil
	}

	roles, err := model.Query[models.Role]().WhereIn("id", kept).Get(ctx)
	switch {
	case err != nil:
		invalid.Add("role_ids", "No se pudieron comprobar los roles.")
	case len(roles) != len(kept):
		invalid.Add("role_ids", "Alguno de los roles no existe.")
	case slices.ContainsFunc(roles, func(role models.Role) bool { return role.Slug == rbac.ProtectedSlug }):
		invalid.Add("role_ids", "El rol Administrador solo puede ser el rol principal.")
	}
	if len(invalid) > 0 {
		return nil, invalid
	}

	return kept, nil
}

func roleList(ctx context.Context) ([]models.Role, error) {
	return model.Query[models.Role]().OrderBy("id").Get(ctx)
}

// check validates what the validator can't: that the email is free (userID is
// the user being edited, who may keep theirs) and that the role exists.
func check(ctx context.Context, email string, roleID *int64, userID int64) validation.Errors {
	var invalid validation.Errors

	taken, err := model.Query[models.User]().WhereEq("email", email).WhereNe("id", userID).Exists(ctx)
	switch {
	case err != nil:
		invalid.Add("email", "No se pudo comprobar el correo.")
	case taken:
		invalid.Add("email", "Ya hay un usuario con ese correo.")
	}

	if roleID == nil {
		invalid.Add("role_id", "Elige un rol.")
	} else if exists, err := model.Query[models.Role]().WhereEq("id", *roleID).Exists(ctx); err != nil || !exists {
		invalid.Add("role_id", "Ese rol no existe.")
	}

	if len(invalid) == 0 {
		return nil
	}

	return invalid
}

func adminRole(ctx context.Context) (models.Role, error) {
	return model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(ctx)
}

// isAdministrator reports whether user holds the protected role.
func isAdministrator(ctx context.Context, user *models.User) (bool, error) {
	if user == nil || user.RoleID == nil {
		return false, nil
	}
	admin, err := adminRole(ctx)
	if err != nil {
		return false, err
	}

	return *user.RoleID == admin.ID, nil
}

// mayGrant stops anyone but an administrator from handing out the
// administrator role, so a user manager can't promote themselves.
func mayGrant(r *web.Request, roleID *int64) error {
	if roleID == nil {
		return nil
	}
	admin, err := adminRole(r)
	if err != nil || *roleID != admin.ID {
		return err
	}

	return requireAdministrator(r)
}

// mayTouch stops anyone but an administrator from changing or removing one.
func mayTouch(r *web.Request, target models.User) error {
	holds, err := isAdministrator(r, &target)
	if err != nil || !holds {
		return err
	}

	return requireAdministrator(r)
}

func requireAdministrator(r *web.Request) error {
	holds, err := isAdministrator(r, models.CurrentUser(r))
	if err != nil {
		return err
	}
	if !holds {
		return auth.Deny("Solo un administrador puede gestionar a otros administradores.")
	}

	return nil
}

// keepsAnAdministrator refuses a change that would leave the company without
// one: deleting the last administrator, or giving them another role. newRole
// is nil when the user is being deleted.
func keepsAnAdministrator(ctx context.Context, user models.User, newRole *int64) validation.Errors {
	admin, err := adminRole(ctx)
	if err != nil || user.RoleID == nil || *user.RoleID != admin.ID {
		return nil
	}
	if newRole != nil && *newRole == admin.ID {
		return nil
	}

	others, err := model.Query[models.User]().WhereEq("role_id", admin.ID).WhereNe("id", user.ID).Exists(ctx)
	if err == nil && others {
		return nil
	}

	var invalid validation.Errors
	if newRole == nil {
		invalid.Add("user", "La empresa necesita al menos un administrador: no se puede eliminar al último.")
	} else {
		invalid.Add("role_id", "La empresa necesita al menos un administrador: no se puede quitar el rol al último.")
	}

	return invalid
}
