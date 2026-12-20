package feature_test

import (
	"testing"

	"zemperlead/policies"
	"zemperlead/rbac"
	"zemperlead/tests"
)

func TestUsersWithoutARoleCanDoNothing(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))
	user := tests.UserIn(t, ctx, "ana@sol.test", nil)

	for _, action := range rbac.Actions {
		if err := policies.Can("roles", action)(ctx, &user); err == nil {
			t.Errorf("a user without a role must not be allowed to %s", action)
		}
	}
}

func TestAbilityFollowsTheRoleMatrix(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))
	role := tests.RoleWith(t, ctx, "Lector", rbac.Browse)
	user := tests.UserIn(t, ctx, "ana@sol.test", &role)

	if err := policies.Can("roles", rbac.Browse)(ctx, &user); err != nil {
		t.Errorf("browse should be allowed: %v", err)
	}
	for _, action := range []rbac.Action{rbac.Read, rbac.Edit, rbac.Add, rbac.Delete} {
		if err := policies.Can("roles", action)(ctx, &user); err == nil {
			t.Errorf("%s should be denied", action)
		}
	}
	if err := policies.Can("desconocido", rbac.Browse)(ctx, &user); err == nil {
		t.Error("an unknown resource should be denied")
	}
}

func TestSuperadminCanDoEverythingOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	user := tests.UserIn(t, client.Context(), "root@example.com", nil)

	for _, action := range rbac.Actions {
		if err := policies.Can("roles", action)(client.Context(), &user); err != nil {
			t.Errorf("the superadmin should be allowed to %s: %v", action, err)
		}
	}
}

func TestPermissionsAreSharedWithPages(t *testing.T) {
	client := tests.New(t)
	ctx := tests.InTenant(t, client, tests.Tenant(t, client, "sol"))
	role := tests.RoleWith(t, ctx, "Lector", rbac.Browse)
	tests.UserIn(t, ctx, "ana@sol.test", &role)
	tests.UserIn(t, ctx, "sinrol@sol.test", nil)

	tests.LogIn(t, client, "sol.example.com", "ana@sol.test").
		Get("http://sol.example.com/dashboard").
		AssertProp("auth.permissions.roles", []string{"browse"})

	tests.LogIn(t, client, "sol.example.com", "sinrol@sol.test").
		Get("http://sol.example.com/dashboard").
		AssertProp("auth.permissions", map[string][]string{})
}

func TestCentralSiteSharesNoPermissions(t *testing.T) {
	client := tests.New(t)
	tests.UserIn(t, client.Context(), "root@example.com", nil)

	tests.LogIn(t, client, "example.com", "root@example.com").
		Get("http://example.com/dashboard").
		AssertProp("auth.permissions", map[string][]string{})
}
