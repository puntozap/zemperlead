package tenantmigrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBreadTables(ctx context.Context) error {
	if err := schema.Create(ctx, "breads", func(table *schema.Blueprint) {
		table.ID()
		table.String("table_name").Unique()
		table.String("slug").Length(60).Unique()
		table.String("singular").Length(60)
		table.String("plural").Length(60)
		table.String("icon").Default("folder")
		table.String("color").Default("brand")
		table.String("title_column").Nullable()
		table.String("sort_column").Nullable()
		table.Boolean("sort_desc").Default(false)
		table.Boolean("has_timestamps").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "bread_fields", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("bread_id").Constrained().CascadeOnDelete()
		table.String("column_name")
		table.String("label").Length(80)
		table.String("type").Length(20)
		table.Boolean("in_browse").Default(false)
		table.Boolean("in_read").Default(true)
		table.Boolean("in_edit").Default(true)
		table.Boolean("in_add").Default(true)
		table.Boolean("required").Default(false)
		table.String("relation_table").Nullable()
		table.String("relation_label").Nullable()
		table.Integer("sort_order").Default(0)
		table.Timestamps()
		table.Unique("bread_id", "column_name")
	})
}

// addRelationsToBreadFields lets a field stand for a relation with another
// table instead of a column: the column of the other table (or of the pivot)
// that points back here, the pivot table, and the pivot column that points there.
func addRelationsToBreadFields(ctx context.Context) error {
	return schema.Alter(ctx, "bread_fields", func(table *schema.Blueprint) {
		table.String("relation_key").Nullable()
		table.String("relation_pivot").Nullable()
		table.String("relation_pivot_key").Nullable()
	})
}

// addPanelToBreads stores what the side panel of a screen is made of: the date
// column that sets the period, the panel's own settings (what is summed, grouped
// and filtered, as JSON) and the text that helps whoever uses the screen.
func addPanelToBreads(ctx context.Context) error {
	return schema.Alter(ctx, "breads", func(table *schema.Blueprint) {
		table.String("date_column").Nullable()
		table.Text("panel").Nullable()
		table.Text("help").Nullable()
	})
}

// addModelAndControllerToBreads ties a BREAD to the model and the controller that are
// registered in the code, by name. Empty is the generic ones.
func addModelAndControllerToBreads(ctx context.Context) error {
	return schema.Alter(ctx, "breads", func(table *schema.Blueprint) {
		table.String("model").Nullable()
		table.String("controller").Nullable()
	})
}
