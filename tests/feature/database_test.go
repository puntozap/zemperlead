package feature_test

import (
	"testing"

	"zemperlead/tests"
)

func TestSuperadminSeesTheTablesOfACompany(t *testing.T) {
	app := newBreadApp(t)
	root := superadmin(t, app.client)

	root.Get(centralHost+"/database").AssertOK().
		AssertProp("selected", "sol").
		AssertProp("tables.0.name", "residente_servicio").
		AssertProp("tables.1.name", "residentes").
		AssertProp("tables.1.columns.1.name", "nombre")

	root.Get(centralHost+"/database?tenant=luna").AssertOK().AssertProp("selected", "sol")
}

func TestTheDatabaseScreenSaysWhetherTablesCanBeChanged(t *testing.T) {
	app := newTableApp(t)
	superadmin(t, app.client).Get(centralHost+"/database").AssertOK().
		AssertProp("schema_editable", true).AssertProp("companies", 1)
}

func TestTheDatabaseScreenHidesTheEditingWhereMigrationsCanNotBeWritten(t *testing.T) {
	client := tests.New(t)
	tests.Tenant(t, client, "sol")
	superadmin(t, client).Get(centralHost+"/database").AssertOK().AssertProp("schema_editable", false)
}

func TestACompanyWithoutTablesShowsNone(t *testing.T) {
	client := tests.New(t)
	sol := tests.Tenant(t, client, "sol")
	tests.ClearAppTables(t, tests.InTenant(t, client, sol))

	superadmin(t, client).Get(centralHost+"/database").AssertOK().AssertProp("selected", "sol").AssertProp("tables", []any{})
}

func TestTheDatabaseScreenIsOnlyForTheSuperadmin(t *testing.T) {
	app := newBreadApp(t)

	app.client.NewBrowser().WithoutRedirects().Get(centralHost + "/database").AssertStatus(302)
	app.asAdmin(t).Get(solHost + "/database").AssertStatus(404)
}

func TestTheChatHistoryIsNeverATableToBuildABreadOn(t *testing.T) {
	app := newBreadApp(t)
	root := superadmin(t, app.client)

	root.Get(centralHost+"/breads?tenant=sol").AssertOK().AssertProp("tables.0.name", "residente_servicio")
	root.Get(centralHost + "/breads/create?tenant=sol&table=chat_messages").AssertStatus(404)
}

func TestTheBreadListLinksToTheCompanyScreen(t *testing.T) {
	app := newBreadApp(t)
	root, _ := residentsBread(t, app, nil)

	root.Get(centralHost+"/breads?tenant=sol").AssertOK().AssertProp("company_url", "http://sol.example.com")
	app.asAdmin(t).Get(residentsPath).AssertOK()
}
