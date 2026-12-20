package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/model"

	"zemperlead/database/factories"
	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tests"
)

func databaseExists(t *testing.T, ctx context.Context, name string) bool {
	t.Helper()

	manager := services.From(ctx).Tenancy
	exists, err := manager.DatabaseExists(ctx, name)
	if err != nil {
		t.Fatal(err)
	}

	return exists
}

func TestProvisionCreatesAndMigratesTheDatabase(t *testing.T) {
	client := tests.New(t)
	tenant := tests.Tenant(t, client, "sol")

	if tenant.Database != "tenant_test_sol" || !tenant.Active {
		t.Fatalf("unexpected tenant: %+v", tenant)
	}

	if _, err := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context()); err != nil {
		t.Fatalf("the tenant isn't registered: %v", err)
	}

	ctx := tests.InTenant(t, client, tenant)
	factories.User.Create(ctx)

	users, err := model.Query[models.User]().Get(ctx)
	if err != nil || len(users) != 1 {
		t.Fatalf("want 1 user in the tenant database, got %d (%v)", len(users), err)
	}

	central, err := model.Query[models.User]().Get(client.Context())
	if err != nil || len(central) != 0 {
		t.Fatalf("the user leaked into the central database: %d (%v)", len(central), err)
	}
}

func TestProvisionRejectsBadSlugs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	manager := services.From(ctx).Tenancy

	for _, slug := range []string{"", "Sol", "a;drop", "x y", "../x", "-sol", "1sol", "s", strings.Repeat("a", 32), "sol_luna", "sol`x"} {
		if _, err := manager.Provision(ctx, "Mala", slug); err == nil {
			t.Errorf("slug %q should be rejected", slug)
		}
	}

	rows, err := model.Query[models.Tenant]().Get(ctx)
	if err != nil || len(rows) != 0 {
		t.Fatalf("rejected slugs must not register tenants, got %d (%v)", len(rows), err)
	}

	for _, name := range []string{"tenant_test_sol", "tenant_test_a;drop", "tenant_test_x"} {
		if databaseExists(t, ctx, name) {
			t.Errorf("database %q must not exist", name)
		}
	}
}

func TestProvisionRejectsDuplicateSlug(t *testing.T) {
	client := tests.New(t)
	tenant := tests.Tenant(t, client, "sol")

	if _, err := services.From(client.Context()).Tenancy.Provision(client.Context(), "Otra", "sol"); err == nil {
		t.Fatal("a repeated slug should fail")
	}

	rows, err := model.Query[models.Tenant]().Get(client.Context())
	if err != nil || len(rows) != 1 || rows[0].Name != tenant.Name {
		t.Fatalf("the first tenant must stay untouched: %+v (%v)", rows, err)
	}

	factories.User.Create(tests.InTenant(t, client, tenant))
}

func TestDropDatabaseRefusesForeignNames(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	manager := services.From(ctx).Tenancy

	for _, name := range []string{"condominio", "mysql", "information_schema", "tenant_test_", "tenant_test_x`; drop database condominio; --"} {
		if err := manager.DropDatabase(ctx, name); err == nil {
			t.Errorf("dropping %q should be refused", name)
		}
	}

	if !databaseExists(t, ctx, "condominio") {
		t.Fatal("the central database was dropped")
	}
}
