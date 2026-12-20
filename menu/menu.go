// Package menu builds the sidebar each user sees from their tenant's menu
// items and the permissions of their role.
package menu

import (
	"context"

	"go.laravel.com/model"

	"zemperlead/models"
	"zemperlead/rbac"
)

// Icons are the names an item may use; the frontend draws each one.
var Icons = []string{"home", "shield", "users", "folder", "list", "cog", "building", "document", "database"}

// DefaultColor is the accent of an item that has none chosen.
const DefaultColor = "#4f8cff"

// Brand is the color of an item that follows its company's accent instead of
// having one of its own.
const Brand = "brand"

// The colors of the items every tenant starts with.
const (
	ColorAdministration = "#f5a524"
	ColorUsers          = "#38bdf8"
	ColorRoles          = "#9b7bff"
	ColorMenu           = "#2ec4b6"
)

// Node is an item as a page receives it: a link, or a group with children.
type Node struct {
	ID       int64  `json:"id"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
	Color    string `json:"color"`
	URL      string `json:"url,omitempty"`
	Children []Node `json:"children,omitempty"`
}

// Central is the superadmin's menu: the central site has no tenant menu, so
// this one is fixed.
func Central() []Node {
	return []Node{
		{ID: 1, Label: "Dashboard", Icon: "home", Color: Brand, URL: "/dashboard"},
		{ID: 2, Label: "Empresas", Icon: "building", Color: "#58c26b", Children: []Node{
			{ID: 3, Label: "Todas las empresas", Icon: "list", Color: "#58c26b", URL: "/tenants"},
			{ID: 4, Label: "Nueva empresa", Icon: "building", Color: "#58c26b", URL: "/tenants/create"},
		}},
		{ID: 6, Label: "Base de datos", Icon: "database", Color: ColorMenu, URL: "/database"},
		{ID: 5, Label: "LEAD", Icon: "document", Color: ColorRoles, URL: "/breads"},
	}
}

// SeedDefaults gives a tenant its first menu. It does nothing once the tenant
// has items, so a menu someone edited isn't brought back.
func SeedDefaults(ctx context.Context) error {
	count, err := model.Query[models.MenuItem]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}

	dashboard := models.MenuItem{Label: "Dashboard", Icon: "home", Color: Brand, URL: ptr("/dashboard"), SortOrder: 1, Active: true}
	admin := models.MenuItem{Label: "Administración", Icon: "cog", Color: ColorAdministration, SortOrder: 2, Active: true}
	for _, item := range []*models.MenuItem{&dashboard, &admin} {
		if err := model.Create(ctx, item); err != nil {
			return err
		}
	}

	children := []models.MenuItem{
		{ParentID: &admin.ID, Label: "Usuarios", Icon: "users", Color: ColorUsers, URL: ptr("/users"), Resource: ptr("users"), SortOrder: 1, Active: true},
		{ParentID: &admin.ID, Label: "Roles", Icon: "shield", Color: ColorRoles, URL: ptr("/roles"), Resource: ptr("roles"), SortOrder: 2, Active: true},
		{ParentID: &admin.ID, Label: "Menú", Icon: "list", Color: ColorMenu, URL: ptr("/menu"), Resource: ptr("menu"), SortOrder: 3, Active: true},
	}
	for i := range children {
		if err := model.Create(ctx, &children[i]); err != nil {
			return err
		}
	}

	return nil
}

// Visible returns the active items the user's role may browse, as a tree.
// A group with nothing visible inside it is left out.
func Visible(ctx context.Context, user *models.User) ([]Node, error) {
	items, err := model.Query[models.MenuItem]().WhereEq("active", true).OrderBy("sort_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	allowed := map[string]bool{}
	canBrowse := func(item models.MenuItem) (bool, error) {
		if item.Resource == nil {
			return true, nil
		}
		if user == nil {
			return false, nil
		}
		if ok, known := allowed[*item.Resource]; known {
			return ok, nil
		}

		ok, err := rbac.AllowsUser(ctx, user, *item.Resource, rbac.Browse)
		allowed[*item.Resource] = ok

		return ok, err
	}

	childrenOf := map[int64][]Node{}
	var roots []models.MenuItem
	for _, item := range items {
		if item.ParentID == nil {
			roots = append(roots, item)

			continue
		}

		ok, err := canBrowse(item)
		if err != nil {
			return nil, err
		}
		if ok && item.URL != nil {
			childrenOf[*item.ParentID] = append(childrenOf[*item.ParentID], node(item, nil))
		}
	}

	nodes := []Node{}
	for _, item := range roots {
		ok, err := canBrowse(item)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}

		if item.URL == nil {
			if children := childrenOf[item.ID]; len(children) > 0 {
				nodes = append(nodes, node(item, children))
			}

			continue
		}

		nodes = append(nodes, node(item, nil))
	}

	return nodes, nil
}

// WithBrand gives the items that follow the company's accent that color. It
// returns a new tree and leaves the given one as it was.
func WithBrand(nodes []Node, accent string) []Node {
	out := make([]Node, len(nodes))
	for i, n := range nodes {
		if n.Color == Brand {
			n.Color = accent
		}
		if n.Children != nil {
			n.Children = WithBrand(n.Children, accent)
		}
		out[i] = n
	}

	return out
}

func node(item models.MenuItem, children []Node) Node {
	n := Node{ID: item.ID, Label: item.Label, Icon: item.Icon, Color: item.Color, Children: children}
	if item.URL != nil {
		n.URL = *item.URL
	}

	return n
}

func ptr(s string) *string { return &s }
