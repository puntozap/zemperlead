package feature_test

import (
	"strings"
	"testing"

	"zemperlead/tests"
)

// Every database starts its user IDs at 1, so a session cookie that crosses
// from one tenant to another would otherwise log in a different person.
func TestSessionFromOneTenantIsRejectedOnAnother(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	luna := tests.Tenant(t, client, "luna")

	tests.UserWithID(t, tests.InTenant(t, client, sol), 900, "ana@example.com")
	tests.UserWithID(t, tests.InTenant(t, client, luna), 900, "beto@example.com")

	client.Post("http://sol.example.com/auth/login", credentials("ana@example.com", "password"))
	client.WithoutRedirects().Get("http://sol.example.com/dashboard").AssertStatus(200)

	response := client.WithoutRedirects().Get("http://luna.example.com/dashboard")
	response.AssertStatus(302)
	if location := response.Header.Get("Location"); !strings.HasSuffix(location, "/auth/login") {
		t.Fatalf("want a redirect to the login page, got %q", location)
	}

	client.WithoutRedirects().Get("http://sol.example.com/dashboard").AssertRedirect("/auth/login")
}

func TestSessionFromATenantIsRejectedOnTheCentralSite(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")

	tests.UserWithID(t, client.Context(), 900, "root@example.com")
	tests.UserWithID(t, tests.InTenant(t, client, sol), 900, "ana@example.com")

	client.Post("http://sol.example.com/auth/login", credentials("ana@example.com", "password"))

	client.WithoutRedirects().Get("http://example.com/dashboard").AssertStatus(302)
}

func TestSessionFromTheCentralSiteIsRejectedOnATenant(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")

	tests.UserWithID(t, client.Context(), 900, "root@example.com")
	tests.UserWithID(t, tests.InTenant(t, client, sol), 900, "ana@example.com")

	client.Post("http://example.com/auth/login", credentials("root@example.com", "password"))
	client.WithoutRedirects().Get("http://example.com/dashboard").AssertStatus(200)

	client.WithoutRedirects().Get("http://sol.example.com/dashboard").AssertStatus(302)
}

// A person who ticked "remember me" gets a new session from the remember cookie
// once the old one expires. That session has a user but no mark of where it
// logged in; it used to be flushed on every request, which looped to the login.
func TestASessionOpenedByTheRememberCookieStaysOnItsTenant(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	luna := tests.Tenant(t, client, "luna")

	ana := tests.UserIn(t, tests.InTenant(t, client, sol), "ana@sol.test", nil)
	tests.UserIn(t, tests.InTenant(t, client, luna), "beto@luna.test", nil)

	browser := client.ActingAs(&ana).WithoutRedirects()
	browser.Get("http://sol.example.com/dashboard").AssertStatus(200)
	browser.Get("http://sol.example.com/auth/login").AssertRedirect("/dashboard")
	browser.Get("http://sol.example.com/dashboard").AssertStatus(200)

	browser.Get("http://luna.example.com/dashboard").AssertStatus(302)
}
