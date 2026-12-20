package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

func TestTenantsStartWithTheDefaultRoles(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))

	admin, err := model.Query[models.Role]().WhereEq("slug", "admin").First(ctx)
	if err != nil || admin.Name != "Administrador" {
		t.Fatalf("missing the admin role: %+v (%v)", admin, err)
	}
	resident, err := model.Query[models.Role]().WhereEq("slug", "residente").First(ctx)
	if err != nil || resident.Name != "Residente" {
		t.Fatalf("missing the resident role: %+v (%v)", resident, err)
	}

	matrix, err := rbac.Matrix(ctx, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(matrix["roles"], rbac.Actions) {
		t.Fatalf("the admin role must be able to do everything on roles, got %v", matrix["roles"])
	}

	matrix, err = rbac.Matrix(ctx, resident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(matrix["roles"]) != 0 {
		t.Fatalf("the resident role starts with no permissions, got %v", matrix["roles"])
	}
}

func TestSeedDefaultRolesIsIdempotent(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))

	if err := rbac.SeedDefaultRoles(ctx); err != nil {
		t.Fatal(err)
	}

	roles, err := model.Query[models.Role]().Get(ctx)
	if err != nil || len(roles) != 2 {
		t.Fatalf("want 2 roles after seeding twice, got %d (%v)", len(roles), err)
	}
	permissions, err := model.Query[models.Permission]().Get(ctx)
	if err != nil || len(permissions) != 2*len(rbac.Resources) {
		t.Fatalf("want one permission row per role and resource, got %d (%v)", len(permissions), err)
	}
}

func TestAllowsReadsTheMatrix(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))

	role := models.Role{Name: "Lector", Slug: "lector"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Permission{RoleID: role.ID, Resource: "roles", CanBrowse: true}); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		resource string
		action   rbac.Action
		want     bool
	}{
		{"roles", rbac.Browse, true},
		{"roles", rbac.Edit, false},
		{"roles", rbac.Delete, false},
		{"desconocido", rbac.Browse, false},
	} {
		got, err := rbac.Allows(ctx, role.ID, c.resource, c.action)
		if err != nil || got != c.want {
			t.Errorf("Allows(%s, %s) = %v (%v), want %v", c.resource, c.action, got, err, c.want)
		}
	}
}

func TestMatrixListsEveryResource(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))

	role := models.Role{Name: "Vacío", Slug: "vacio"}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}

	matrix, err := rbac.Matrix(ctx, role.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, resource := range rbac.Resources {
		if _, ok := matrix[resource.Key]; !ok {
			t.Errorf("the matrix has no entry for %q", resource.Key)
		}
	}
}
