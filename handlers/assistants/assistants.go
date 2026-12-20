// Package assistants is where the superadmin gives a company an AI assistant:
// which model, what it is told, and the key it uses.
package assistants

import (
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/ai"
	"zemperlead/models"
)

// Assistant is what the superadmin fills in. A key left empty keeps the saved one.
type Assistant struct {
	Enabled      bool   `json:"ai_enabled"`
	Model        string `json:"ai_model"`
	Instructions string `json:"ai_instructions"`
	Key          string `json:"ai_key"`
}

func (f *Assistant) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Model, rule.Max(80)),
		rule.Field(&f.Instructions, rule.Max(4000)),
		rule.Field(&f.Key, rule.Max(300)),
	)
}

// Edit shows a company's assistant settings: never the key, only whether there is one.
func Edit(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	settings, _, err := ai.Load(r, tenant)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tenants/Assistant", inertia.Props{
		"tenant": tenant,
		"assistant": inertia.Props{
			"enabled": tenant.AIEnabled, "model": settings.Model, "instructions": settings.Instructions, "has_key": settings.Key != "",
		},
	})
}

func Update(r *web.Request) *web.Response {
	tenant, err := model.FromRoute[models.Tenant](r, "tenant")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Assistant]()
	if err != nil {
		return web.Fail(err)
	}

	saved, _, err := ai.Load(r, tenant)
	if err != nil {
		return web.Fail(err)
	}
	settings := ai.Settings{
		Model: strings.TrimSpace(form.Model), Instructions: strings.TrimSpace(form.Instructions), Key: strings.TrimSpace(form.Key),
	}
	if settings.Key == "" {
		settings.Key = saved.Key
	}

	var invalid validation.Errors
	if settings.Model != "" && !ai.ModelPattern.MatchString(settings.Model) {
		invalid.Add("ai_model", "Usa solo letras, números y . _ : - en el nombre del modelo.")
	}
	if form.Enabled && settings.Model == "" {
		invalid.Add("ai_model", "Escribe el modelo que usará el asistente.")
	}
	if form.Enabled && settings.Key == "" {
		invalid.Add("ai_key", "Pega la clave del proveedor para activar el asistente.")
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	values := db.Values{"ai_enabled": form.Enabled, "ai": nil}
	if settings != (ai.Settings{}) {
		sealed, err := ai.Seal(r, settings)
		if err != nil {
			return web.Fail(err)
		}
		values["ai"] = sealed
	}
	if err := model.Update(r, &tenant, values); err != nil {
		return web.Fail(err)
	}

	message := "Asistente de «" + tenant.Name + "» guardado."
	if !form.Enabled {
		message = "Asistente de «" + tenant.Name + "» desactivado."
	}
	inertia.Flash(r, "toast", message)

	return web.Redirect("/tenants/" + strconv.FormatInt(tenant.ID, 10) + "/assistant")
}
