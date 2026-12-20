package tests

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"zemperlead/database/factories"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/services"
	"zemperlead/tenancy"
)

// Tenant provisions a tenant database for the test and drops it afterwards.
func Tenant(t testing.TB, client *laraveltest.Client, slug string) models.Tenant {
	t.Helper()

	manager := services.From(client.Context()).Tenancy

	tenant, err := manager.Provision(client.Context(), "Empresa "+slug, slug)
	if err != nil {
		t.Fatalf("provisioning tenant %q: %v", slug, err)
	}

	t.Cleanup(func() { _ = manager.DropDatabase(context.Background(), tenant.Database) })

	return tenant
}

// InTenant returns a context whose queries run on the tenant's database.
func InTenant(t testing.TB, client *laraveltest.Client, tenant models.Tenant) context.Context {
	t.Helper()

	conn, err := services.From(client.Context()).Tenancy.Open(tenant)
	if err != nil {
		t.Fatalf("opening tenant %q: %v", tenant.Slug, err)
	}

	return tenancy.With(conn.Context(client.Context()), tenant)
}

var (
	hashOnce     sync.Once
	sharedHash   string
	sharedHashOK error
)

// UserWithID inserts a user with a fixed ID, so a test can give users in
// different databases the same ID. Every such user has the same password,
// "password", and the same hash, as users do whose passwords hash alike.
func UserWithID(t testing.TB, ctx context.Context, id int64, email string) {
	t.Helper()

	hashOnce.Do(func() { sharedHash, sharedHashOK = hash.Make(ctx, "password") })
	if sharedHashOK != nil {
		t.Fatal(sharedHashOK)
	}

	_, err := db.Exec(ctx,
		"insert into users (id, name, email, password, created_at, updated_at) values (?, ?, ?, ?, now(), now())",
		id, "Usuario "+email, email, sharedHash)
	if err != nil {
		t.Fatalf("inserting user %s: %v", email, err)
	}
}

// RoleWith creates a role that may do actions on roles, and nothing else.
func RoleWith(t testing.TB, ctx context.Context, name string, actions ...rbac.Action) models.Role {
	t.Helper()

	return RoleFor(t, ctx, name, "roles", actions...)
}

// RoleFor creates a role that may do actions on resource, and nothing else.
func RoleFor(t testing.TB, ctx context.Context, name, resource string, actions ...rbac.Action) models.Role {
	t.Helper()

	role := models.Role{Name: name, Slug: strings.ToLower(strings.ReplaceAll(name, " ", "-"))}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}

	Grant(t, ctx, role, resource, actions...)

	return role
}

// Grant lets role do actions on resource.
func Grant(t testing.TB, ctx context.Context, role models.Role, resource string, actions ...rbac.Action) {
	t.Helper()

	permission := models.Permission{RoleID: role.ID, Resource: resource}
	for _, action := range actions {
		switch action {
		case rbac.Browse:
			permission.CanBrowse = true
		case rbac.Read:
			permission.CanRead = true
		case rbac.Edit:
			permission.CanEdit = true
		case rbac.Add:
			permission.CanAdd = true
		case rbac.Delete:
			permission.CanDelete = true
		}
	}
	if err := model.Create(ctx, &permission); err != nil {
		t.Fatal(err)
	}
}

// UserIn creates a user whose password is "password", with role when it isn't nil.
func UserIn(t testing.TB, ctx context.Context, email string, role *models.Role) models.User {
	t.Helper()

	user, err := factories.User.Create(ctx, func(u *models.User) {
		u.Email = email
		if role != nil {
			u.RoleID = &role.ID
		}
	})
	if err != nil {
		t.Fatal(err)
	}

	return user
}

// LogIn returns a new browser that has signed in on host (such as "sol.example.com").
func LogIn(t testing.TB, client *laraveltest.Client, host, email string) *laraveltest.Client {
	t.Helper()

	browser := client.NewBrowser()
	browser.Post("http://"+host+"/auth/login", url.Values{"email": {email}, "password": {"password"}}).AssertAuthenticated()

	return browser
}
