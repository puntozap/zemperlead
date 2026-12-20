package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
	"zemperlead/theme"
)

func themeForm(overrides map[string]string) url.Values {
	form := url.Values{"name": {"Sol"}, "active": {"1"}}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func TestThemeDefaultsAreReadable(t *testing.T) {
	if invalid := theme.Validate(theme.Default()); invalid != nil {
		t.Fatalf("the default theme must pass its own rules: %v", invalid)
	}
}

func TestParsingIgnoresWhatIsNotAColor(t *testing.T) {
	raw := `{"accent":"red; background:url(x)","dark":{"background":"#101820","card":"zzz"}}`
	got := theme.Parse(&raw)

	if got.Accent != theme.Default().Accent || got.Dark.Card != theme.Default().Dark.Card {
		t.Fatalf("a stored value that is not #rrggbb falls back to the default: %+v", got)
	}
	if got.Dark.Background != "#101820" {
		t.Fatalf("valid stored values are kept: %+v", got)
	}
	if theme.Parse(nil) != theme.Default() {
		t.Fatal("a company with no theme uses the default one")
	}
}

func TestSuperadminSetsATenantTheme(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client).WithoutRedirects()
	path := fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID)

	panel.Put(path, themeForm(map[string]string{"accent": "#e11d48", "dark_background": "#0b1220", "light_panel": "#fff7ed"})).AssertStatus(302)

	got, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context())
	saved := theme.Parse(got.Theme)
	if saved.Accent != "#e11d48" || saved.Dark.Background != "#0b1220" || saved.Light.Panel != "#fff7ed" {
		t.Fatalf("the colors must be saved: %+v", saved)
	}
	if saved.Dark.Card != theme.Default().Dark.Card {
		t.Fatalf("a color left empty keeps the default: %+v", saved)
	}

	// The tenant's own pages, even its login, carry the theme.
	client.NewBrowser().Get(solHost+"/auth/login").AssertOK().AssertProp("theme.accent", "#e11d48").AssertProp("theme.dark.background", "#0b1220")
	// The central site and other companies are not touched.
	client.NewBrowser().Get(centralHost+"/auth/login").AssertOK().AssertProp("theme.accent", theme.Default().Accent)
}

func TestInvalidThemesAreRejected(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client)
	path := fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID)

	cases := []struct {
		reports string
		form    map[string]string
	}{
		{"accent", map[string]string{"accent": "red"}},
		{"dark_card", map[string]string{"dark_card": "#12345"}},
		{"light_text", map[string]string{"light_text": "#ffffff"}},     // white text on a light page
		{"dark_text", map[string]string{"dark_text": "#1a1d23"}},       // dark text on the dark page
		{"dark_text", map[string]string{"dark_background": "#ffffff"}}, // a light "dark" page under light text
		{"light_text", map[string]string{"light_panel": "#1a1d23"}},    // a dark panel under dark text
	}
	for _, c := range cases {
		panel.From("/tenants").Put(path, themeForm(c.form)).AssertRedirectBackWithErrors(c.reports)
	}

	got, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context())
	if theme.Parse(got.Theme) != theme.Default() {
		t.Fatalf("nothing of a rejected form may be saved: %+v", theme.Parse(got.Theme))
	}
}

func TestOnlyTheSuperadminCanChangeATenantTheme(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	ctx := tests.InTenant(t, client, sol)
	tests.UserIn(t, ctx, "ana@sol.test", nil)

	inTenant := tests.LogIn(t, client, "sol.example.com", "ana@sol.test")
	inTenant.WithoutRedirects().Put(fmt.Sprintf("%s/tenants/%d", solHost, sol.ID), themeForm(map[string]string{"accent": "#e11d48"})).AssertStatus(404)
}

func TestBrandColoredItemsFollowTheTenantAccent(t *testing.T) {
	nodes := []menu.Node{
		{ID: 1, Color: menu.Brand},
		{ID: 2, Color: "#58c26b", Children: []menu.Node{{ID: 3, Color: menu.Brand}}},
	}
	got := menu.WithBrand(nodes, "#e11d48")

	if got[0].Color != "#e11d48" || got[1].Color != "#58c26b" || got[1].Children[0].Color != "#e11d48" {
		t.Fatalf("only brand items take the accent: %+v", got)
	}
	if nodes[0].Color != menu.Brand {
		t.Fatal("resolving must not change the menu it is given")
	}
}

func TestTheDashboardTakesTheTenantAccent(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	ctx := tests.InTenant(t, client, sol)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(ctx)
	tests.UserIn(t, ctx, "ana@sol.test", &admin)

	superadmin(t, client).WithoutRedirects().Put(fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID), themeForm(map[string]string{"accent": "#e11d48"})).AssertStatus(302)

	tests.LogIn(t, client, "sol.example.com", "ana@sol.test").Get(solHost+"/dashboard").AssertOK().
		AssertProp("menu.0.label", "Dashboard").AssertProp("menu.0.color", "#e11d48").AssertProp("menu.1.color", menu.ColorAdministration)
}

func TestSuperadminChoosesHowManyColumnsAFormHas(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client).WithoutRedirects()
	path := fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID)

	client.NewBrowser().Get(solHost+"/auth/login").AssertOK().AssertProp("tenant.form_columns", 1)

	panel.Put(path, themeForm(map[string]string{"form_columns": "2"})).AssertStatus(302)
	client.NewBrowser().Get(solHost+"/auth/login").AssertOK().AssertProp("tenant.form_columns", 2)

	// Saving the company without saying it keeps what was chosen.
	panel.Put(path, themeForm(map[string]string{"name": "Sol y Luna"})).AssertStatus(302)
	client.NewBrowser().Get(solHost+"/auth/login").AssertOK().AssertProp("tenant.form_columns", 2)

	panel.Put(path, themeForm(map[string]string{"form_columns": "1"})).AssertStatus(302)
	client.NewBrowser().Get(solHost+"/auth/login").AssertOK().AssertProp("tenant.form_columns", 1)
}

func TestOnlyOneOrTwoColumnsAreAccepted(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	panel := superadmin(t, client)
	path := fmt.Sprintf("%s/tenants/%d", centralHost, sol.ID)

	for _, columns := range []string{"3", "-1", "12", "dos"} {
		panel.From("/tenants").Put(path, themeForm(map[string]string{"form_columns": columns})).AssertRedirectBackWithErrors("form_columns")
	}

	got, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(client.Context())
	if got.Columns() != 1 {
		t.Fatalf("nothing of a rejected form may be saved, got %d columns", got.FormColumns)
	}
}
