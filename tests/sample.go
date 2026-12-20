package tests

import (
	"context"
	"testing"

	"go.laravel.com/schema"

	"zemperlead/bread"
)

// ClearAppTables drops every table a company has besides those of the system,
// so a test does not depend on tables someone made with the table maker.
func ClearAppTables(t testing.TB, ctx context.Context) {
	t.Helper()

	// A table that others point at can only go once they have; each pass drops
	// at least the ones nothing points at.
	for pass := 0; pass < 5; pass++ {
		left, err := bread.Tables(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if len(left) == 0 {
			return
		}
		for _, table := range left {
			_ = schema.DropIfExists(ctx, table.Name)
		}
	}

	t.Fatal("the app tables could not be cleared")
}

// SampleTables gives a company the tables the BREAD tests build on: units,
// residents, services and the pivot between residents and services. Companies
// are born without any of them. It starts from no tables but the system's.
func SampleTables(t testing.TB, ctx context.Context) {
	t.Helper()

	ClearAppTables(t, ctx)

	steps := []struct {
		name  string
		build func(*schema.Blueprint)
	}{
		{"unidades", func(table *schema.Blueprint) {
			table.ID()
			table.String("nombre").Length(80)
			table.String("torre").Length(40).Nullable()
			table.Integer("piso").Nullable()
			table.Timestamps()
		}},
		{"residentes", func(table *schema.Blueprint) {
			table.ID()
			table.String("nombre").Length(120)
			table.String("documento").Length(30).Nullable().Unique()
			table.String("email").Length(120).Nullable()
			table.String("telefono").Length(30).Nullable()
			table.ForeignID("unidad_id").Nullable().References("unidades")
			table.Boolean("activo").Default(true)
			table.Date("fecha_ingreso").Nullable()
			table.Text("notas").Nullable()
			table.Timestamps()
		}},
		{"servicios", func(table *schema.Blueprint) {
			table.ID()
			table.String("nombre").Length(80)
			table.String("descripcion").Length(255).Nullable()
			table.Timestamps()
		}},
		{"residente_servicio", func(table *schema.Blueprint) {
			table.ForeignID("residente_id").References("residentes").CascadeOnDelete()
			table.ForeignID("servicio_id").References("servicios").CascadeOnDelete()
			table.Unique("residente_id", "servicio_id")
		}},
	}

	for _, step := range steps {
		if err := schema.Create(ctx, step.name, step.build); err != nil {
			t.Fatalf("sample table %s: %v", step.name, err)
		}
	}
}
