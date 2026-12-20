package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/tests"
)

func TestTenantsTableExists(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	tenant := models.Tenant{Name: "Condominio Sol", Slug: "sol", Database: "condominio_sol", Active: true}
	if err := model.Create(ctx, &tenant); err != nil {
		t.Fatal(err)
	}

	found, err := model.Query[models.Tenant]().WhereEq("slug", "sol").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if found.Name != "Condominio Sol" || !found.Active {
		t.Fatalf("unexpected tenant: %+v", found)
	}
}

func TestTenantSlugAndDatabaseAreUnique(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	first := models.Tenant{Name: "Sol", Slug: "sol", Database: "condominio_sol", Active: true}
	if err := model.Create(ctx, &first); err != nil {
		t.Fatal(err)
	}

	sameSlug := models.Tenant{Name: "Otro", Slug: "sol", Database: "condominio_otro", Active: true}
	if err := model.Create(ctx, &sameSlug); !db.IsUniqueViolation(err) {
		t.Fatalf("want unique violation for a repeated slug, got %v", err)
	}
}

func TestTenantDatabaseIsUnique(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	first := models.Tenant{Name: "Sol", Slug: "sol", Database: "condominio_sol", Active: true}
	if err := model.Create(ctx, &first); err != nil {
		t.Fatal(err)
	}

	sameDatabase := models.Tenant{Name: "Luna", Slug: "luna", Database: "condominio_sol", Active: true}
	if err := model.Create(ctx, &sameDatabase); !db.IsUniqueViolation(err) {
		t.Fatalf("want unique violation for a repeated database, got %v", err)
	}
}
