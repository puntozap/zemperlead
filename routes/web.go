package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"zemperlead/handlers/assistants"
	"zemperlead/handlers/breads"
	"zemperlead/handlers/chat"
	"zemperlead/handlers/dashboard"
	"zemperlead/handlers/database"
	"zemperlead/handlers/menuitems"
	"zemperlead/handlers/menuitems/order"
	"zemperlead/handlers/records"
	"zemperlead/handlers/registrations"
	"zemperlead/handlers/roles"
	"zemperlead/handlers/sessions"
	tablemaker "zemperlead/handlers/tables"
	tenantpanel "zemperlead/handlers/tenants"
	"zemperlead/handlers/users"
	"zemperlead/handlers/welcome"
	"zemperlead/tenants"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Redirect("/login", "/auth/login")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/auth/login", sessions.Create).Name("login")
		route.Post("/auth/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/auth/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
	})

	route.Middleware(auth.Authenticate{}, tenants.RequireTenant{}).Group(func(route *routing.Router) {
		route.Get("/users", users.Index).Name("users.index")
		route.Get("/users/create", users.Create).Name("users.create")
		route.Post("/users", users.Store).Name("users.store")
		route.Get("/users/{user}/edit", users.Edit).Name("users.edit")
		route.Put("/users/{user}", users.Update).Name("users.update")
		route.Delete("/users/{user}", users.Destroy).Name("users.destroy")

		route.Get("/roles", roles.Index).Name("roles.index")
		route.Get("/roles/create", roles.Create).Name("roles.create")
		route.Post("/roles", roles.Store).Name("roles.store")
		route.Get("/roles/{role}/edit", roles.Edit).Name("roles.edit")
		route.Put("/roles/{role}", roles.Update).Name("roles.update")
		route.Delete("/roles/{role}", roles.Destroy).Name("roles.destroy")

		route.Get("/menu", menuitems.Index).Name("menu.index")
		route.Get("/menu/create", menuitems.Create).Name("menu.create")
		route.Post("/menu", menuitems.Store).Name("menu.store")
		route.Get("/menu/{item}/edit", menuitems.Edit).Name("menu.edit")
		route.Put("/menu/{item}", menuitems.Update).Name("menu.update")
		route.Delete("/menu/{item}", menuitems.Destroy).Name("menu.destroy")
		route.Put("/menu/{item}/order", order.Update).Name("menu.order")
		route.Post("/menu/reorder", order.Reorder).Name("menu.reorder")

		route.Get("/b/{bread}", records.Index).Name("records.index")
		route.Get("/b/{bread}/create", records.Create).Name("records.create")
		route.Get("/b/{bread}/summary", records.Summary).Name("records.summary")
		route.Post("/b/{bread}", records.Store).Name("records.store")
		route.Get("/b/{bread}/{record}", records.Show).Name("records.show")
		route.Get("/b/{bread}/{record}/edit", records.Edit).Name("records.edit")
		route.Put("/b/{bread}/{record}", records.Update).Name("records.update")
		route.Delete("/b/{bread}/{record}", records.Destroy).Name("records.destroy")

		route.Get("/chat/messages", chat.Index).Name("chat.index")
		route.Post("/chat/messages", chat.Store).Name("chat.store")
		route.Delete("/chat/messages", chat.Destroy).Name("chat.destroy")
	})

	route.Middleware(tenants.RequireCentral{}).Group(func(route *routing.Router) {
		route.Get("/auth/register", registrations.Create).Name("register")
		route.Post("/auth/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}, tenants.RequireCentral{}).Group(func(route *routing.Router) {
		route.Get("/tenants", tenantpanel.Index).Name("tenants.index")
		route.Get("/tenants/create", tenantpanel.Create).Name("tenants.create")
		route.Post("/tenants", tenantpanel.Store).Name("tenants.store")
		route.Get("/tenants/{tenant}/edit", tenantpanel.Edit).Name("tenants.edit")
		route.Put("/tenants/{tenant}", tenantpanel.Update).Name("tenants.update")
		route.Get("/tenants/{tenant}/assistant", assistants.Edit).Name("tenants.assistant.edit")
		route.Put("/tenants/{tenant}/assistant", assistants.Update).Name("tenants.assistant")

		route.Get("/database", database.Index).Name("database.index")
		route.Get("/breads", breads.Index).Name("breads.index")
		route.Get("/breads/create", breads.Create).Name("breads.create")
		route.Post("/breads", breads.Store).Name("breads.store")
		route.Get("/breads/{bread}/edit", breads.Edit).Name("breads.edit")
		route.Put("/breads/{bread}", breads.Update).Name("breads.update")
		route.Post("/breads/{bread}/copy", breads.Copy).Name("breads.copy")
		route.Delete("/breads/{bread}", breads.Destroy).Name("breads.destroy")

		route.Get("/tables/create", tablemaker.Create).Name("tables.create")
		route.Post("/tables", tablemaker.Store).Name("tables.store")
		route.Get("/tables/columns", tablemaker.Columns).Name("tables.columns")
		route.Post("/tables/columns", tablemaker.AddColumns).Name("tables.columns.store")
		route.Post("/tables/columns/drop", tablemaker.DropColumn).Name("tables.columns.drop")
		route.Post("/tables/drop", tablemaker.Destroy).Name("tables.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
