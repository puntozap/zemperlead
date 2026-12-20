package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/services"
	"zemperlead/tests"
)

func dropTenantOnCleanup(t *testing.T, client *laraveltest.Client, database string) {
	t.Helper()

	manager := services.From(client.Context()).Tenancy
	t.Cleanup(func() { _ = manager.DropDatabase(context.Background(), database) })
}

func TestTenantCreateProvisionsAndSeedsTheAdmin(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_sol")

	client.Command("tenant:create sol --name=Sol --admin-email=ana@sol.test --admin-password=secreto123").AssertSuccessful()

	tenant, err := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context())
	if err != nil || tenant.Name != "Sol" || !tenant.Active {
		t.Fatalf("the tenant wasn't registered: %+v (%v)", tenant, err)
	}

	browser := client.NewBrowser()
	browser.Post("http://sol.example.com/auth/login", credentials("ana@sol.test", "secreto123"))
	browser.WithoutRedirects().Get("http://sol.example.com/dashboard").AssertStatus(200)

	central := client.NewBrowser()
	central.Post("http://example.com/auth/login", credentials("ana@sol.test", "secreto123"))
	central.WithoutRedirects().Get("http://example.com/dashboard").AssertStatus(302)
}

func TestTenantCreateRejectsBadSlug(t *testing.T) {
	client := tests.New(t)

	client.Command("tenant:create Sol").AssertFailed().AssertErrorOutputContains("slug")

	rows, err := model.Query[models.Tenant]().Get(client.Context())
	if err != nil || len(rows) != 0 {
		t.Fatalf("a rejected slug must not register a tenant, got %d (%v)", len(rows), err)
	}
}

func TestTenantCreateNeedsAPasswordWithTheAdminEmail(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_sol")

	client.Command("tenant:create sol --admin-email=ana@sol.test").AssertFailed().AssertErrorOutputContains("--admin-password")

	rows, err := model.Query[models.Tenant]().Get(client.Context())
	if err != nil || len(rows) != 0 {
		t.Fatalf("no tenant should exist, got %d (%v)", len(rows), err)
	}
}

func TestTenantMigrateIsIdempotent(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")

	client.Command("tenant:migrate").AssertSuccessful().AssertOutputContains("sol: 0 migraciones aplicadas")
	client.Command("tenant:migrate --slug=sol").AssertSuccessful().AssertOutputContains("sol: 0 migraciones aplicadas")
}

func TestTenantMigrateFailsForAnUnknownSlug(t *testing.T) {
	client := tests.New(t)

	client.Command("tenant:migrate --slug=nadie").AssertFailed().AssertErrorOutputContains("nadie")
}

func TestTenantCreateGivesTheAdminTheAdminRole(t *testing.T) {
	client := tests.New(t)
	dropTenantOnCleanup(t, client, "tenant_test_sol")

	client.Command("tenant:create sol --admin-email=ana@sol.test --admin-password=secreto123").AssertSuccessful()

	browser := client.NewBrowser()
	browser.Post("http://sol.example.com/auth/login", credentials("ana@sol.test", "secreto123"))
	browser.WithoutRedirects().Get("http://sol.example.com/roles").AssertStatus(200)
}
