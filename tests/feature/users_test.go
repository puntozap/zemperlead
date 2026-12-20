package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/model"

	"zemperlead/menu"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tenants"
	"zemperlead/tests"
)

func userForm(name, email, password string, role models.Role) url.Values {
	return url.Values{"name": {name}, "email": {email}, "password": {password}, "role_id": {fmt.Sprint(role.ID)}}
}

func (a rolesApp) user(t *testing.T, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(a.ctx(t))
	if err != nil {
		t.Fatalf("user %q: %v", email, err)
	}

	return user
}

func TestAdminCreatesAUserWithARoleWhoCanSignIn(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")

	admin.WithoutRedirects().Post(solHost+"/users", userForm("  Luis Pérez ", "Luis@Sol.Test", "secreto123", resident)).AssertStatus(302)

	luis := app.user(t, "luis@sol.test")
	if luis.Name != "Luis Pérez" || luis.RoleID == nil || *luis.RoleID != resident.ID {
		t.Fatalf("the user keeps the trimmed name, a lowercase email and the chosen role: %+v", luis)
	}
	if luis.Password == "secreto123" || luis.Password == "" {
		t.Fatal("the password must be stored hashed")
	}

	app.client.NewBrowser().Post(solHost+"/auth/login", url.Values{"email": {"luis@sol.test"}, "password": {"secreto123"}}).AssertAuthenticated()
}

func TestUserFormsAreValidated(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")
	form := func() url.Values { return userForm("Ana", "ana@sol.test", "secreto123", resident) }

	set := func(key, value string) url.Values { f := form(); f.Set(key, value); return f }
	cases := map[string]url.Values{
		"name":     set("name", ""),
		"email":    set("email", "no-es-correo"),
		"password": set("password", "corta"),
		"role_id":  set("role_id", "9999"),
	}
	for field, values := range cases {
		admin.From("/users/create").Post(solHost+"/users", values).AssertRedirectBackWithErrors(field)
	}

	admin.WithoutRedirects().Post(solHost+"/users", form()).AssertStatus(302)
	admin.From("/users/create").Post(solHost+"/users", set("email", "ANA@sol.test")).AssertRedirectBackWithErrors("email")
}

func TestUsersNeedThePermissionOfEachAction(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	resident := app.role(t, "residente")
	role := tests.RoleFor(t, ctx, "Recepción", "users", rbac.Browse)
	tests.UserIn(t, ctx, "recep@sol.test", &role)
	browser := tests.LogIn(t, app.client, "sol.example.com", "recep@sol.test")

	browser.Get(solHost + "/users").AssertOK()
	browser.Get(solHost + "/users/create").AssertStatus(403)
	browser.WithoutRedirects().Post(solHost+"/users", userForm("X", "x@sol.test", "secreto123", resident)).AssertStatus(403)

	nobody := app.as(t, "sinpermiso@sol.test")
	nobody.Get(solHost + "/users").AssertStatus(403)
}

func TestUpdatingAUserKeepsThePasswordUnlessAnotherIsGiven(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")
	admin.WithoutRedirects().Post(solHost+"/users", userForm("Luis", "luis@sol.test", "secreto123", resident)).AssertStatus(302)
	luis := app.user(t, "luis@sol.test")
	path := fmt.Sprintf("%s/users/%d", solHost, luis.ID)

	admin.WithoutRedirects().Put(path, userForm("Luis Pérez", "luis@sol.test", "", resident)).AssertStatus(302)
	after := app.user(t, "luis@sol.test")
	if after.Name != "Luis Pérez" || after.Password != luis.Password {
		t.Fatalf("an empty password leaves the stored one alone: %+v", after)
	}

	admin.From("/users/1/edit").Put(path, userForm("Luis", "luis@sol.test", "corta", resident)).AssertRedirectBackWithErrors("password")

	admin.WithoutRedirects().Put(path, userForm("Luis", "luis@sol.test", "otraclave99", resident)).AssertStatus(302)
	app.client.NewBrowser().Post(solHost+"/auth/login", url.Values{"email": {"luis@sol.test"}, "password": {"otraclave99"}}).AssertAuthenticated()

	other := app.user(t, "admin@sol.test")
	admin.From("/users/1/edit").Put(path, userForm("Luis", other.Email, "", resident)).AssertRedirectBackWithErrors("email")
}

func TestOnlyAnAdministratorGivesOrTouchesTheAdministratorRole(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	adminRole := app.role(t, rbac.ProtectedSlug)
	resident := app.role(t, "residente")
	boss := tests.UserIn(t, ctx, "jefe@sol.test", &adminRole)
	manager := tests.RoleFor(t, ctx, "Gestor", "users", rbac.Browse, rbac.Add, rbac.Edit, rbac.Delete)
	tests.UserIn(t, ctx, "gestor@sol.test", &manager)
	gestor := tests.LogIn(t, app.client, "sol.example.com", "gestor@sol.test").WithoutRedirects()

	gestor.Post(solHost+"/users", userForm("Intruso", "intruso@sol.test", "secreto123", adminRole)).AssertStatus(403)
	if exists, _ := model.Query[models.User]().WhereEq("email", "intruso@sol.test").Exists(ctx); exists {
		t.Fatal("a manager must not create an administrator")
	}

	tests.UserIn(t, ctx, "luis@sol.test", &resident)
	luis := app.user(t, "luis@sol.test")
	gestor.Put(fmt.Sprintf("%s/users/%d", solHost, luis.ID), userForm("Luis", "luis@sol.test", "", adminRole)).AssertStatus(403)
	gestor.Put(fmt.Sprintf("%s/users/%d", solHost, boss.ID), userForm("Jefe", "jefe@sol.test", "nuevaclave1", resident)).AssertStatus(403)
	gestor.Delete(fmt.Sprintf("%s/users/%d", solHost, boss.ID)).AssertStatus(403)

	if got := app.user(t, "luis@sol.test"); got.RoleID == nil || *got.RoleID != resident.ID {
		t.Fatalf("Luis must keep his role: %+v", got)
	}
	if exists, _ := model.Query[models.User]().WhereEq("id", boss.ID).Exists(ctx); !exists {
		t.Fatal("a manager must not delete an administrator")
	}
}

func TestACompanyNeverLosesItsLastAdministrator(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t).WithoutRedirects()
	adminRole := app.role(t, rbac.ProtectedSlug)
	resident := app.role(t, "residente")
	me := app.user(t, "admin@sol.test")
	path := fmt.Sprintf("%s/users/%d", solHost, me.ID)

	admin.Delete(path).AssertStatus(302)
	app.user(t, "admin@sol.test") // still there

	admin.From("/users/1/edit").Put(path, userForm("Admin", "admin@sol.test", "", resident)).AssertRedirectBackWithErrors("role_id")
	if got := app.user(t, "admin@sol.test"); got.RoleID == nil || *got.RoleID != adminRole.ID {
		t.Fatalf("the last administrator keeps the role: %+v", got)
	}

	// With a second administrator, either may go.
	admin.Post(solHost+"/users", userForm("Otro", "otro@sol.test", "secreto123", adminRole)).AssertStatus(302)
	otro := app.user(t, "otro@sol.test")
	admin.Delete(fmt.Sprintf("%s/users/%d", solHost, otro.ID)).AssertStatus(302)
	if exists, _ := model.Query[models.User]().WhereEq("id", otro.ID).Exists(app.ctx(t)); exists {
		t.Fatal("an administrator may be deleted while another remains")
	}
}

func TestAUserCanBeDeleted(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t).WithoutRedirects()
	resident := app.role(t, "residente")
	admin.Post(solHost+"/users", userForm("Luis", "luis@sol.test", "secreto123", resident)).AssertStatus(302)
	luis := app.user(t, "luis@sol.test")

	admin.Delete(fmt.Sprintf("%s/users/%d", solHost, luis.ID)).AssertStatus(302)
	if exists, _ := model.Query[models.User]().WhereEq("id", luis.ID).Exists(app.ctx(t)); exists {
		t.Fatal("the user should be gone")
	}
}

func TestUsersPagesRender(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")
	admin.WithoutRedirects().Post(solHost+"/users", userForm("Luis", "luis@sol.test", "secreto123", resident))
	luis := app.user(t, "luis@sol.test")

	admin.Get(solHost+"/users").AssertOK().AssertInertia("Users/Index").AssertProp("users.1.email", "luis@sol.test").AssertProp("roles.0.slug", rbac.ProtectedSlug)
	admin.Get(solHost + "/users/create").AssertOK().AssertInertia("Users/Create")
	admin.Get(fmt.Sprintf("%s/users/%d/edit", solHost, luis.ID)).AssertOK().AssertInertia("Users/Edit").AssertProp("user.email", "luis@sol.test")
	if strings.Contains(fmt.Sprint(luis), "secreto123") {
		t.Fatal("unreachable")
	}
}

func TestUsersAreOnlyManagedInsideACompany(t *testing.T) {
	client := tests.New(t)
	superadmin(t, client).Get(centralHost + "/users").AssertStatus(404)
}

func TestTheDefaultMenuLeadsToUsers(t *testing.T) {
	app := newMenuApp(t)
	admin, _ := model.Query[models.Role]().WhereEq("slug", rbac.ProtectedSlug).First(app.ctx)
	user := tests.UserIn(t, app.ctx, "admin@sol.test", &admin)

	if got := app.visible(t, user); got != "Dashboard, Administración[Usuarios, Roles, Menú]" {
		t.Fatalf("a new tenant's menu: %s", got)
	}
	_ = tenants.MinPasswordLength
}

func extraForm(name, email, password string, primary models.Role, extra ...models.Role) url.Values {
	form := userForm(name, email, password, primary)
	for _, role := range extra {
		form.Add("role_ids[]", fmt.Sprint(role.ID))
	}

	return form
}

func (a rolesApp) extraRoles(t *testing.T, email string) []int64 {
	t.Helper()

	ids, err := rbac.ExtraRoleIDs(a.ctx(t), a.user(t, email).ID)
	if err != nil {
		t.Fatal(err)
	}

	return ids
}

func TestAUserCanHoldRolesBesidesTheMainOne(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	admin := app.asAdmin(t).WithoutRedirects()
	resident := app.role(t, "residente")
	porteria := tests.RoleFor(t, ctx, "Portería", "users", rbac.Browse)

	admin.Post(solHost+"/users", extraForm("Luis", "luis@sol.test", "secreto123", resident, porteria)).AssertStatus(302)
	if got := app.extraRoles(t, "luis@sol.test"); len(got) != 1 || got[0] != porteria.ID {
		t.Fatalf("the extra role must be saved: %v", got)
	}

	app.client.NewBrowser().Post(solHost+"/auth/login", url.Values{"email": {"luis@sol.test"}, "password": {"secreto123"}}).AssertAuthenticated()
}

func TestExtraRolesAddToWhatThePrimaryAllows(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	resident := app.role(t, "residente") // allows nothing
	porteria := tests.RoleFor(t, ctx, "Portería", "users", rbac.Browse)
	luis := tests.UserIn(t, ctx, "luis@sol.test", &resident)
	browser := tests.LogIn(t, app.client, "sol.example.com", "luis@sol.test")

	browser.Get(solHost + "/users").AssertStatus(403)

	if err := rbac.SetExtraRoles(ctx, luis.ID, []int64{porteria.ID}); err != nil {
		t.Fatal(err)
	}
	browser.Get(solHost+"/users").AssertOK().AssertProp("auth.permissions.users.0", "browse")
	browser.Get(solHost + "/users/create").AssertStatus(403) // nothing grants "add"

	tests.Grant(t, ctx, tests.RoleFor(t, ctx, "Altas", "menu", rbac.Browse), "users", rbac.Add)
	altas, _ := model.Query[models.Role]().WhereEq("slug", "altas").First(ctx)
	if err := rbac.SetExtraRoles(ctx, luis.ID, []int64{porteria.ID, altas.ID}); err != nil {
		t.Fatal(err)
	}
	browser.Get(solHost + "/users/create").AssertOK()

	// The menu follows the union too.
	current := app.user(t, "luis@sol.test")
	nodes, err := menu.Visible(ctx, &current)
	if err != nil || len(nodes) < 2 || len(nodes[1].Children) == 0 || nodes[1].Children[0].URL != "/users" {
		t.Fatalf("an extra role that may browse users shows the link: %+v (%v)", nodes, err)
	}
}

func TestExtraRolesAreChecked(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	admin := app.asAdmin(t)
	adminRole := app.role(t, rbac.ProtectedSlug)
	resident := app.role(t, "residente")
	porteria := tests.RoleFor(t, ctx, "Portería", "users", rbac.Browse)

	admin.From("/users/create").Post(solHost+"/users", extraForm("A", "a@sol.test", "secreto123", resident, adminRole)).AssertRedirectBackWithErrors("role_ids")

	bad := userForm("B", "b@sol.test", "secreto123", resident)
	bad.Add("role_ids[]", "9999")
	admin.From("/users/create").Post(solHost+"/users", bad).AssertRedirectBackWithErrors("role_ids")

	// Repeating the main role among the extras is harmless: it is dropped.
	admin.WithoutRedirects().Post(solHost+"/users", extraForm("C", "c@sol.test", "secreto123", resident, resident, porteria, porteria)).AssertStatus(302)
	if got := app.extraRoles(t, "c@sol.test"); len(got) != 1 || got[0] != porteria.ID {
		t.Fatalf("duplicates and the main role are dropped: %v", got)
	}
}

func TestEditingUserReplacesTheirExtraRoles(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	admin := app.asAdmin(t).WithoutRedirects()
	resident := app.role(t, "residente")
	one := tests.RoleFor(t, ctx, "Uno", "users", rbac.Browse)
	two := tests.RoleFor(t, ctx, "Dos", "users", rbac.Read)
	admin.Post(solHost+"/users", extraForm("Luis", "luis@sol.test", "secreto123", resident, one)).AssertStatus(302)
	luis := app.user(t, "luis@sol.test")
	path := fmt.Sprintf("%s/users/%d", solHost, luis.ID)

	admin.Put(path, extraForm("Luis", "luis@sol.test", "", resident, two)).AssertStatus(302)
	if got := app.extraRoles(t, "luis@sol.test"); len(got) != 1 || got[0] != two.ID {
		t.Fatalf("saving replaces the set: %v", got)
	}

	admin.Put(path, userForm("Luis", "luis@sol.test", "", resident)).AssertStatus(302)
	if got := app.extraRoles(t, "luis@sol.test"); len(got) != 0 {
		t.Fatalf("saving with none clears them: %v", got)
	}

	admin.Post(solHost+"/users", extraForm("Ana", "ana@sol.test", "secreto123", resident, one)).AssertStatus(302)
	ana := app.user(t, "ana@sol.test")
	admin.Delete(fmt.Sprintf("%s/users/%d", solHost, ana.ID)).AssertStatus(302)
	if ids, _ := rbac.ExtraRoleIDs(ctx, ana.ID); len(ids) != 0 {
		t.Fatalf("deleting a user removes their extra roles: %v", ids)
	}
}

func TestARoleInUseAsAnExtraCannotBeDeleted(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	admin := app.asAdmin(t).WithoutRedirects()
	resident := app.role(t, "residente")
	one := tests.RoleFor(t, ctx, "Uno", "users", rbac.Browse)
	admin.Post(solHost+"/users", extraForm("Luis", "luis@sol.test", "secreto123", resident, one)).AssertStatus(302)

	admin.From("/roles").Delete(fmt.Sprintf("%s/roles/%d", solHost, one.ID)).AssertRedirectBackWithErrors("role")
	if exists, _ := model.Query[models.Role]().WhereEq("id", one.ID).Exists(ctx); !exists {
		t.Fatal("a role someone still holds must stay")
	}
}

func TestSavingTellsThePersonItWorked(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)
	resident := app.role(t, "residente")

	// Creating a role goes to the list and says so.
	admin.Post(solHost+"/roles", url.Values{"name": {"Vendedor"}}).AssertOK().AssertInertia("Roles/Index").AssertFlash("toast", "Rol «Vendedor» creado.")
	vendedor := app.role(t, "vendedor")

	// A role with no permission ticked saves too: it is a role that sees only the Dashboard.
	admin.Put(fmt.Sprintf("%s/roles/%d", solHost, vendedor.ID), url.Values{"name": {"Vendedor de piso"}}).
		AssertOK().AssertInertia("Roles/Edit").AssertFlash("toast", "Rol «Vendedor de piso» guardado.")
	if got := app.role(t, "vendedor"); got.Name != "Vendedor de piso" {
		t.Fatalf("the new name must be saved: %+v", got)
	}

	admin.Post(solHost+"/users", userForm("Luis", "luis@sol.test", "secreto123", resident)).AssertOK().AssertFlash("toast", "Usuario «Luis» creado.")
	luis := app.user(t, "luis@sol.test")
	admin.Delete(fmt.Sprintf("%s/users/%d", solHost, luis.ID)).AssertOK().AssertFlash("toast", "Usuario «Luis» eliminado.")
}

func TestCreatingARoleWithoutListingRightsStaysOnTheForm(t *testing.T) {
	app := newRolesApp(t)
	creator := app.as(t, "creador@sol.test", rbac.Add)

	creator.Post(solHost+"/roles", url.Values{"name": {"Otro"}}).AssertOK().AssertInertia("Roles/Create").AssertFlash("toast", "Rol «Otro» creado.")
}
