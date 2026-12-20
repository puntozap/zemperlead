package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"zemperlead/database/factories"
	"zemperlead/tests"
)

func credentials(email, password string) url.Values {
	return url.Values{"email": {email}, "password": {password}}
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/auth/login", credentials(user.Email, "password")).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestLoginIgnoresEmailCase(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/auth/login", credentials(strings.ToUpper(user.Email), "password")).
		AssertAuthenticatedAs(&user)
}

func TestLoginFailsWithWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/auth/login").Post("/auth/login", credentials(user.Email, "wrong")).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginRequiresEmailAndPassword(t *testing.T) {
	client := tests.New(t)

	client.From("/auth/login").Post("/auth/login", url.Values{}).
		AssertRedirectBackWithErrors("email", "password")
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.From("/auth/login").Post("/auth/login", credentials(user.Email, "wrong")).
			AssertRedirectBackWithErrors("email")
	}

	client.From("/auth/login").Post("/auth/login", credentials(user.Email, "password")).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginPageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/auth/login").AssertOK().AssertInertia("Auth/Login")
}

func TestLoginAliasRedirects(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertRedirect("/auth/login")
}

func TestLoggedInUsersAreSentAwayFromLogin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/auth/login", credentials(user.Email, "password")).AssertAuthenticatedAs(&user)

	client.Get("/auth/login").AssertRedirect("/dashboard")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/auth/login", credentials(user.Email, "password")).AssertAuthenticatedAs(&user)

	client.Post("/auth/logout", nil).AssertGuest()

	client.Get("/dashboard").AssertRedirect("/auth/login")
}

func TestLogoutRequiresPost(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/auth/login", credentials(user.Email, "password")).AssertAuthenticatedAs(&user)

	client.Get("/auth/logout").AssertStatus(405)

	client.Get("/dashboard").AssertOK()
}
