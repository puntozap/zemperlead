package tenantmigrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
)

func createMenuItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "menu_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("parent_id").Nullable().References("menu_items").CascadeOnDelete()
		table.String("label")
		table.String("icon")
		table.String("color").Default(menu.DefaultColor)
		table.String("url").Length(200).Nullable()
		table.String("resource").Nullable()
		table.Integer("sort_order").Default(0)
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}

// addColorToMenuItems gives the items of tenants created before colors existed
// the colors a new tenant starts with, leaving alone any item someone colored.
// Tenants created since already have the column.
func addColorToMenuItems(ctx context.Context) error {
	has, err := schema.HasColumn(ctx, "menu_items", "color")
	if err != nil {
		return err
	}
	if !has {
		err := schema.Alter(ctx, "menu_items", func(table *schema.Blueprint) {
			table.String("color").Default(menu.DefaultColor)
		})
		if err != nil {
			return err
		}
	}

	for _, item := range []struct{ url, color string }{{"/roles", menu.ColorRoles}, {"/menu", menu.ColorMenu}} {
		if _, err := db.Exec(ctx, "update menu_items set color = ? where url = ? and color = ?", item.color, item.url, menu.DefaultColor); err != nil {
			return err
		}
	}

	_, err = db.Exec(ctx, "update menu_items set color = ? where url is null and parent_id is null and label = ? and color = ?", menu.ColorAdministration, "Administración", menu.DefaultColor)

	return err
}

// seedDefaultMenu also seeds the roles again: the menu adds a resource, and
// tenants that already existed need its permissions.
func seedDefaultMenu(ctx context.Context) error {
	if err := rbac.SeedDefaultRoles(ctx); err != nil {
		return err
	}

	return menu.SeedDefaults(ctx)
}

// dashboardFollowsBrand makes the Dashboard of tenants created before the
// theme existed follow their accent, as new tenants' does.
func dashboardFollowsBrand(ctx context.Context) error {
	_, err := db.Exec(ctx, "update menu_items set color = ? where url = ? and color = ?", menu.Brand, "/dashboard", menu.DefaultColor)

	return err
}

// addUsersToTenants gives tenants created before the users module its
// permissions (the administrator may do everything) and its menu link, first
// in Administración. It leaves a menu alone that already has the link or has
// no Administración group.
func addUsersToTenants(ctx context.Context) error {
	if err := rbac.SeedDefaultRoles(ctx); err != nil {
		return err
	}

	exists, err := model.Query[models.MenuItem]().WhereEq("url", "/users").Exists(ctx)
	if err != nil || exists {
		return err
	}
	group, err := model.Query[models.MenuItem]().WhereNull("parent_id").WhereNull("url").WhereEq("label", "Administración").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}

	users := "/users"
	resource := "users"
	item := models.MenuItem{ParentID: &group.ID, Label: "Usuarios", Icon: "users", Color: menu.ColorUsers, URL: &users, Resource: &resource, SortOrder: 0, Active: true}

	return model.Create(ctx, &item)
}
