package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"zemperlead/database/seeders"
	"zemperlead/tests"
)

func TestSeedingCreatesASuperadminWhoCanLogIn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SUPERADMIN_EMAIL": "root@zemper.test", "SUPERADMIN_PASSWORD": "a-long-password",
	}))

	if err := seeders.All[0].Run(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.NewBrowser().Post("http://example.com/auth/login", url.Values{
		"email": {"root@zemper.test"}, "password": {"a-long-password"},
	}).AssertAuthenticated()
}

func TestSeedingNeedsASuperadminPassword(t *testing.T) {
	client := tests.New(t)

	if err := seeders.All[0].Run(client.Context()); err == nil {
		t.Error("seeding without SUPERADMIN_PASSWORD would leave a superadmin nobody can log in as")
	}
}
