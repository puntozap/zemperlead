package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"zemperlead/bread"
)

// A column called <thing>_id that points at the table of <thing> is a relation even
// when nobody put a foreign key on it, as the columns made on the screen are.
func TestAnIdColumnWithoutAForeignKeyIsOfferedAsARelation(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)

	if err := schema.Alter(ctx, "clients", func(table *schema.Blueprint) {
		table.Integer("user_id").Nullable()
		table.Integer("ghost_id").Nullable()
	}); err != nil {
		t.Fatal(err)
	}

	def, err := bread.Suggest(ctx, "clients")
	if err != nil {
		t.Fatal(err)
	}

	profession := field(t, def, "profession_id")
	if profession.Type != bread.Relation || profession.RelationTable != "professions" || profession.RelationLabel != "name" {
		t.Fatalf("profession_id should offer professions by name, got %+v", profession)
	}
	if got := field(t, def, "user_id").Type; got != bread.Number {
		t.Fatalf("user_id points at a system table and stays a number, got %q", got)
	}
	if got := field(t, def, "ghost_id").Type; got != bread.Number {
		t.Fatalf("ghost_id has no table to point at and stays a number, got %q", got)
	}

	// A BREAD made before the column existed is offered the relation, switched off.
	existing := bread.Definition{Table: "clients", Fields: []bread.Field{{Column: "name", Label: "Name", Type: bread.Text, Browse: true, Read: true, Edit: true, Add: true}}}
	merged, err := bread.Merge(ctx, existing)
	if err != nil {
		t.Fatal(err)
	}
	offered := field(t, merged, "profession_id")
	if offered.Type != bread.Relation || offered.RelationTable != "professions" || offered.Browse || offered.Edit || offered.Add {
		t.Fatalf("the merged column should be an unused relation, got %+v", offered)
	}
}

// With nothing changed in the proposal, the client form offers the professions in a
// select and a chosen one is stored and read back by its name.
func TestAClientPicksItsProfessionFromTheProposedRelation(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)

	def, err := bread.Suggest(ctx, "clients")
	if err != nil {
		t.Fatal(err)
	}
	def.Slug, def.Plural, def.Singular = "clients", "Clientes", "Cliente"
	superadmin(t, app.client).WithoutRedirects().PostJSON(centralHost+"/breads?tenant=sol", def).AssertStatus(302)

	profession, err := db.Table("professions").InsertGetID(ctx, db.Values{"name": "Arquitecto"})
	if err != nil {
		t.Fatal(err)
	}

	admin := app.asAdmin(t)
	admin.Get(solHost+"/b/clients/create").AssertOK().AssertProp("options.profession_id.0.label", "Arquitecto")
	admin.WithoutRedirects().PostJSON(solHost+"/b/clients", map[string]any{"name": "Ana", "profession_id": profession}).AssertStatus(302)
	admin.Get(solHost+"/b/clients/1").AssertOK().AssertProp("record.profession_id__label", "Arquitecto")
}
