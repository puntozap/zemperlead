package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"zemperlead/database/factories"
	"zemperlead/models"
	"zemperlead/tests"
)

func TestCentralHostServesTheCentralSite(t *testing.T) {
	client := tests.New(t)

	client.Get("http://example.com/auth/login").AssertOK().AssertInertia("Auth/Login")
}

func TestTenantHostServesTheTenantSite(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")

	client.Get("http://sol.example.com/auth/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUnknownSubdomainIs404(t *testing.T) {
	client := tests.New(t)

	client.Get("http://nadie.example.com/").AssertStatus(404)
}

func TestUnknownHostIs404(t *testing.T) {
	client := tests.New(t)

	client.Get("http://otro.com/").AssertStatus(404)
}

func TestNestedSubdomainIs404(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")

	client.Get("http://a.sol.example.com/").AssertStatus(404)
}

func TestInactiveTenantIs404(t *testing.T) {
	client := tests.New(t)
	tenant := tests.Tenant(t, client, "sol")

	if _, err := db.Exec(client.Context(), "update tenants set active = false where id = ?", tenant.ID); err != nil {
		t.Fatal(err)
	}

	client.Get("http://sol.example.com/auth/login").AssertStatus(404)
}

func TestUsersLogInOnlyInTheirOwnDatabase(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	tests.Tenant(t, client, "luna")

	setEmail := func(email string) func(*models.User) {
		return func(u *models.User) { u.Email = email }
	}
	factories.User.Create(client.Context(), setEmail("central@example.com"))
	factories.User.Create(tests.InTenant(t, client, sol), setEmail("sol@example.com"))

	login := func(browser string, email string) bool {
		b := client.NewBrowser()
		b.From(browser+"/auth/login").Post(browser+"/auth/login", credentials(email, "password"))

		return b.WithoutRedirects().Get(browser+"/dashboard").Status == 200
	}

	for _, c := range []struct {
		host, email string
		want        bool
	}{
		{"http://example.com", "central@example.com", true},
		{"http://sol.example.com", "sol@example.com", true},
		{"http://example.com", "sol@example.com", false},
		{"http://luna.example.com", "sol@example.com", false},
		{"http://sol.example.com", "central@example.com", false},
	} {
		if got := login(c.host, c.email); got != c.want {
			t.Errorf("login %s on %s: got %v, want %v", c.email, c.host, got, c.want)
		}
	}
}
