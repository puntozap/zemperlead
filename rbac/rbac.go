// Package rbac holds each tenant's roles and the matrix of what a role may do
// with each resource: browse, read, edit, add, and delete.
package rbac

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"zemperlead/models"
)

type Action string

const (
	Browse Action = "browse"
	Read   Action = "read"
	Edit   Action = "edit"
	Add    Action = "add"
	Delete Action = "delete"
)

var Actions = []Action{Browse, Read, Edit, Add, Delete}

type Resource struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// Resources are what permissions are granted on.
var Resources = []Resource{
	{Key: "users", Label: "Usuarios"},
	{Key: "roles", Label: "Roles"},
	{Key: "menu", Label: "Menú"},
	{Key: "chat", Label: "Chat con IA"},
}

// ResourcesFor lists what permissions are granted on in the tenant of ctx: the
// fixed resources, then one for each BREAD the superadmin has made.
func ResourcesFor(ctx context.Context) ([]Resource, error) {
	all := slices.Clone(Resources)

	breads, err := model.Query[models.Bread]().OrderBy("plural").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, bread := range breads {
		all = append(all, Resource{Key: bread.Slug, Label: bread.Plural})
	}

	return all, nil
}

// ProtectedSlug names the role that always keeps every permission, so a tenant
// can't lock itself out.
const ProtectedSlug = "admin"

var defaultRoles = []struct {
	name, slug string
	everything bool
}{
	{"Administrador", ProtectedSlug, true},
	{"Residente", "residente", false},
}

// SeedDefaultRoles creates the roles every tenant starts with. It can run
// again: roles and permission rows that exist are left alone.
func SeedDefaultRoles(ctx context.Context) error {
	for _, def := range defaultRoles {
		role, err := model.Query[models.Role]().WhereEq("slug", def.slug).First(ctx)
		if db.IsNotFound(err) {
			role = models.Role{Name: def.name, Slug: def.slug}
			err = model.Create(ctx, &role)
		}
		if err != nil {
			return err
		}

		for _, resource := range Resources {
			exists, err := model.Query[models.Permission]().WhereEq("role_id", role.ID).WhereEq("resource", resource.Key).Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}

			permission := models.Permission{
				RoleID: role.ID, Resource: resource.Key,
				CanBrowse: def.everything, CanRead: def.everything, CanEdit: def.everything,
				CanAdd: def.everything, CanDelete: def.everything,
			}
			if err := model.Create(ctx, &permission); err != nil {
				return err
			}
		}
	}

	return nil
}

// Allows reports whether the role may do action with resource.
func Allows(ctx context.Context, roleID int64, resource string, action Action) (bool, error) {
	permission, err := model.Query[models.Permission]().WhereEq("role_id", roleID).WhereEq("resource", resource).First(ctx)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return allowed(permission, action), nil
}

// Matrix lists, for every resource, the actions the role may do. A resource
// with no permissions maps to an empty list.
func Matrix(ctx context.Context, roleID int64) (map[string][]Action, error) {
	return MatrixFor(ctx, []int64{roleID})
}

// MatrixFor is Matrix for several roles at once: an action is allowed when any
// of the roles allows it.
func MatrixFor(ctx context.Context, roleIDs []int64) (map[string][]Action, error) {
	resources, err := ResourcesFor(ctx)
	if err != nil {
		return nil, err
	}

	matrix := make(map[string][]Action, len(resources))
	for _, resource := range resources {
		matrix[resource.Key] = []Action{}
	}
	if len(roleIDs) == 0 {
		return matrix, nil
	}

	rows, err := model.Query[models.Permission]().WhereIn("role_id", roleIDs).Get(ctx)
	if err != nil {
		return nil, err
	}

	for _, resource := range resources {
		for _, action := range Actions {
			for _, row := range rows {
				if row.Resource == resource.Key && allowed(row, action) {
					matrix[resource.Key] = append(matrix[resource.Key], action)

					break
				}
			}
		}
	}

	return matrix, nil
}

// RoleIDs lists the roles a user holds: the main one first, then the others.
func RoleIDs(ctx context.Context, user *models.User) ([]int64, error) {
	if user == nil {
		return nil, nil
	}

	var ids []int64
	if user.RoleID != nil {
		ids = append(ids, *user.RoleID)
	}
	extra, err := ExtraRoleIDs(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	for _, id := range extra {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	return ids, nil
}

// AllowsUser reports whether any role of the user may do action with resource.
func AllowsUser(ctx context.Context, user *models.User, resource string, action Action) (bool, error) {
	ids, err := RoleIDs(ctx, user)
	if err != nil || len(ids) == 0 {
		return false, err
	}

	rows, err := model.Query[models.Permission]().WhereIn("role_id", ids).WhereEq("resource", resource).Get(ctx)
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		if allowed(row, action) {
			return true, nil
		}
	}

	return false, nil
}

// ExtraRoleIDs lists the roles a user holds besides their main one.
func ExtraRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	return model.Query[models.UserRole]().WhereEq("user_id", userID).OrderBy("role_id").Pluck[int64](ctx, "role_id")
}

// SetExtraRoles replaces the roles a user holds besides their main one.
func SetExtraRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.UserRole]().WhereEq("user_id", userID).Delete(ctx); err != nil {
			return err
		}

		seen := map[int64]bool{}
		for _, id := range roleIDs {
			if seen[id] {
				continue
			}
			seen[id] = true

			if err := model.Create(ctx, &models.UserRole{UserID: userID, RoleID: id}); err != nil {
				return err
			}
		}

		return nil
	})
}

func allowed(permission models.Permission, action Action) bool {
	switch action {
	case Browse:
		return permission.CanBrowse
	case Read:
		return permission.CanRead
	case Edit:
		return permission.CanEdit
	case Add:
		return permission.CanAdd
	case Delete:
		return permission.CanDelete
	}

	return false
}
