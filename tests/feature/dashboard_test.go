package feature_test

import (
	"testing"

	"zemperlead/database/factories"
	"zemperlead/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/auth/login")
}

func TestAuthenticatedUsersSeeTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestAuthenticatedUserIsSharedWithPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").
		AssertProp("auth.user.email", user.Email).
		AssertProp("auth.user.name", user.Name).
		AssertPropMissing("auth.user.password")
}

func TestGuestsShareNoUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertProp("auth.user", nil)
}
