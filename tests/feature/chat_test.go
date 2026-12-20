package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"zemperlead/ai"
	"zemperlead/models"
	"zemperlead/rbac"
	"zemperlead/tests"
)

const (
	chatPath  = solHost + "/chat/messages"
	chatKey   = "sk-ant-test-0123456789"
	assistant = "Hola, soy el asistente de Sol."
)

// assistantForm is what the superadmin fills in to give a company an AI.
func assistantForm(overrides map[string]string) url.Values {
	form := url.Values{
		"ai_enabled": {"1"}, "ai_model": {"deepseek-test-1"}, "ai_instructions": {"Responde siempre en una frase."}, "ai_key": {chatKey},
	}
	for key, value := range overrides {
		form.Set(key, value)
	}

	return form
}

func assistantPath(tenant models.Tenant) string {
	return fmt.Sprintf("%s/tenants/%d/assistant", centralHost, tenant.ID)
}

// withAssistant gives sol an AI and fakes the provider, which answers with answer.
func withAssistant(t *testing.T, app rolesApp, answer string) *httpclienttest.Fake {
	t.Helper()

	fake := httpclienttest.New(app.client).Respond("api.deepseek.com/*", httpclienttest.JSON(map[string]any{
		"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": answer}}},
	}))
	superadmin(t, app.client).WithoutRedirects().Put(assistantPath(app.sol), assistantForm(nil)).AssertStatus(302)

	return fake
}

func messagesOf(t *testing.T, ctx context.Context, userID int64) []models.ChatMessage {
	t.Helper()

	rows, err := model.Query[models.ChatMessage]().WhereEq("user_id", userID).OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return rows
}

func adminID(t *testing.T, ctx context.Context) int64 {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", "admin@sol.test").First(ctx)
	if err != nil {
		t.Fatalf("the admin of sol: %v", err)
	}

	return user.ID
}

func TestSuperadminAssignsAnAssistantToACompany(t *testing.T) {
	app := newRolesApp(t)
	withAssistant(t, app, assistant)

	tenant, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(app.client.Context())
	if !tenant.AIEnabled || tenant.AI == nil {
		t.Fatalf("the assistant must be saved: %+v", tenant)
	}
	if strings.Contains(*tenant.AI, chatKey) || strings.Contains(*tenant.AI, "deepseek-test-1") {
		t.Fatalf("what is stored must be encrypted, not readable: %q", *tenant.AI)
	}

	settings, ok, err := ai.Load(app.client.Context(), tenant)
	if err != nil || !ok || settings.Key != chatKey || settings.Model != "deepseek-test-1" || settings.Instructions != "Responde siempre en una frase." {
		t.Fatalf("the settings must read back as saved: %+v %v %v", settings, ok, err)
	}

	// The company's pages learn there is an assistant, never its key.
	admin := app.asAdmin(t)
	admin.Get(solHost+"/dashboard").AssertOK().AssertProp("tenant.ai", true).AssertDontSee(chatKey).AssertDontSee("deepseek-test-1")
	superadmin(t, app.client).Get(assistantPath(app.sol)).AssertOK().AssertInertia("Tenants/Assistant").
		AssertProp("assistant.enabled", true).AssertProp("assistant.model", "deepseek-test-1").AssertProp("assistant.has_key", true).AssertDontSee(chatKey)
}

func TestTheAssistantKeyIsKeptWhenTheFormLeavesItEmpty(t *testing.T) {
	app := newRolesApp(t)
	withAssistant(t, app, assistant)
	root := superadmin(t, app.client).WithoutRedirects()

	root.Put(assistantPath(app.sol), assistantForm(map[string]string{"ai_key": "", "ai_model": "deepseek-test-2"})).AssertStatus(302)

	tenant, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(app.client.Context())
	settings, _, _ := ai.Load(app.client.Context(), tenant)
	if settings.Key != chatKey || settings.Model != "deepseek-test-2" {
		t.Fatalf("an empty key keeps the one saved: %+v", settings)
	}

	root.Put(assistantPath(app.sol), url.Values{"ai_model": {"deepseek-test-2"}}).AssertStatus(302)
	tenant, _ = model.Query[models.Tenant]().WhereEq("slug", "sol").First(app.client.Context())
	if tenant.AIEnabled {
		t.Fatal("a form without the switch turns the assistant off")
	}
	if settings, _, _ := ai.Load(app.client.Context(), tenant); settings.Key != chatKey {
		t.Fatal("turning it off keeps the key, so it can be turned on again")
	}
}

func TestAnAssistantNeedsAModelAndAKey(t *testing.T) {
	app := newRolesApp(t)
	root := superadmin(t, app.client)
	path := assistantPath(app.sol)

	for field, overrides := range map[string]map[string]string{
		"ai_model":        {"ai_model": ""},
		"ai_key":          {"ai_key": ""},
		"ai_model_chars":  {"ai_model": "claude 3; drop"},
		"ai_instructions": {"ai_instructions": strings.Repeat("x", 4001)},
	} {
		reports := strings.TrimSuffix(field, "_chars")
		root.From("/tenants").Put(path, assistantForm(overrides)).AssertRedirectBackWithErrors(reports)
	}

	tenant, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(app.client.Context())
	if tenant.AIEnabled || tenant.AI != nil {
		t.Fatalf("nothing of a refused form is saved: %+v", tenant)
	}
}

func TestOnlyTheSuperadminAssignsAnAssistant(t *testing.T) {
	app := newRolesApp(t)

	app.asAdmin(t).Put(solHost+fmt.Sprintf("/tenants/%d/assistant", app.sol.ID), assistantForm(nil)).AssertNotFound()
	app.client.NewBrowser().WithoutRedirects().Put(assistantPath(app.sol), assistantForm(nil)).AssertStatus(302)

	tenant, _ := model.Query[models.Tenant]().WhereEq("slug", "sol").First(app.client.Context())
	if tenant.AIEnabled {
		t.Fatal("neither a company user nor a guest may give a company an assistant")
	}
}

func TestACompanyWithoutAnAssistantHasNoChat(t *testing.T) {
	app := newRolesApp(t)
	admin := app.asAdmin(t)

	admin.Get(solHost+"/dashboard").AssertOK().AssertProp("tenant.ai", false)
	admin.Get(chatPath).AssertNotFound()
	admin.PostJSON(chatPath, map[string]any{"content": "Hola"}).AssertNotFound()
	admin.Delete(chatPath).AssertNotFound()
}

func TestTheAssistantAnswersAndRemembersTheConversation(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	provider := withAssistant(t, app, assistant)
	admin := app.asAdmin(t)

	admin.PostJSON(chatPath, map[string]any{"content": "  ¿Cómo creo un usuario?  "}).AssertOK().
		AssertJSONPath("messages.0.role", "user").AssertJSONPath("messages.0.content", "¿Cómo creo un usuario?").
		AssertJSONPath("messages.1.role", "assistant").AssertJSONPath("messages.1.content", assistant)

	provider.AssertSent(func(req *httpclienttest.Request) bool {
		messages, _ := req.Data()["messages"].([]any)
		first, _ := messages[0].(map[string]any)
		system, _ := first["content"].(string)

		return req.Method == "POST" && req.URL == "https://api.deepseek.com/chat/completions" &&
			req.HasHeader("Authorization", "Bearer "+chatKey) &&
			req.Data()["model"] == "deepseek-test-1" && len(messages) == 2 && first["role"] == "system" &&
			strings.Contains(system, "Responde siempre en una frase.") && strings.Contains(system, "Empresa sol")
	})

	admin.PostJSON(chatPath, map[string]any{"content": "Gracias"}).AssertOK()
	provider.AssertSent(func(req *httpclienttest.Request) bool {
		messages, _ := req.Data()["messages"].([]any)

		return len(messages) == 4
	})

	stored := messagesOf(t, ctx, adminID(t, ctx))
	if len(stored) != 4 || stored[0].Role != "user" || stored[1].Role != "assistant" || stored[3].Content != assistant {
		t.Fatalf("both sides of the conversation are stored, in order: %+v", stored)
	}

	admin.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 4).AssertJSONPath("messages.0.content", "¿Cómo creo un usuario?")
}

func TestEveryoneHasTheirOwnConversation(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	withAssistant(t, app, assistant)
	admin := app.asAdmin(t)

	role := tests.RoleFor(t, ctx, "Portería", "chat", rbac.Browse, rbac.Add)
	tests.UserIn(t, ctx, "porteria@sol.test", &role)
	porter := tests.LogIn(t, app.client, "sol.example.com", "porteria@sol.test")

	admin.PostJSON(chatPath, map[string]any{"content": "Secreto del administrador"}).AssertOK()
	porter.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 0)
	porter.PostJSON(chatPath, map[string]any{"content": "Mensaje del portero"}).AssertOK()

	admin.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 2).AssertDontSee("portero")
	porter.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 2).AssertDontSee("Secreto")

	porter.Delete(chatPath).AssertOK()
	porter.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 0)
	admin.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 2)
}

func TestChatFollowsThePermissionsOfTheRole(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	withAssistant(t, app, assistant)

	nothing := tests.RoleWith(t, ctx, "Sin chat")
	tests.UserIn(t, ctx, "nadie@sol.test", &nothing)
	reader := tests.RoleFor(t, ctx, "Lector", "chat", rbac.Browse)
	tests.UserIn(t, ctx, "lector@sol.test", &reader)

	none := tests.LogIn(t, app.client, "sol.example.com", "nadie@sol.test")
	none.GetJSON(chatPath).AssertForbidden()
	none.PostJSON(chatPath, map[string]any{"content": "Hola"}).AssertForbidden()
	none.Delete(chatPath).AssertForbidden()

	read := tests.LogIn(t, app.client, "sol.example.com", "lector@sol.test")
	read.GetJSON(chatPath).AssertOK()
	read.PostJSON(chatPath, map[string]any{"content": "Hola"}).AssertForbidden()
}

func TestAMessageMustBeShortAndNotEmpty(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	provider := withAssistant(t, app, assistant)
	admin := app.asAdmin(t)

	for _, content := range []string{"", "   ", strings.Repeat("a", 2001)} {
		admin.PostJSON(chatPath, map[string]any{"content": content}).AssertStatus(422)
	}
	admin.PostJSON(chatPath, map[string]any{}).AssertStatus(422)

	provider.AssertNothingSent()
	if n := len(messagesOf(t, ctx, adminID(t, ctx))); n != 0 {
		t.Fatalf("a refused message is not stored: %d", n)
	}
}

func TestWhenTheProviderFailsNothingIsStoredAndTheKeyIsNotShown(t *testing.T) {
	cases := map[string]httpclienttest.Answer{
		"bad key":       httpclienttest.JSON(map[string]any{"error": map[string]string{"message": "Authentication Fails " + chatKey}}).WithStatus(401),
		"no balance":    httpclienttest.Status(402),
		"busy":          httpclienttest.Status(429),
		"down":          httpclienttest.Status(503),
		"unreachable":   httpclienttest.FailedConnection(),
		"no text":       httpclienttest.JSON(map[string]any{"choices": []any{}}),
		"not an answer": httpclienttest.Text("<html>oops</html>"),
	}

	for name, answer := range cases {
		t.Run(name, func(t *testing.T) { providerFails(t, name, answer) })
	}
}

func providerFails(t *testing.T, name string, answer httpclienttest.Answer) {
	{
		app := newRolesApp(t)
		ctx := app.ctx(t)
		httpclienttest.New(app.client).Respond("api.deepseek.com/*", answer)
		superadmin(t, app.client).WithoutRedirects().Put(assistantPath(app.sol), assistantForm(nil)).AssertStatus(302)
		admin := app.asAdmin(t)

		res := admin.PostJSON(chatPath, map[string]any{"content": "Hola"})
		res.AssertStatus(502).AssertDontSee(chatKey).AssertDontSee("<html>")
		if n := len(messagesOf(t, ctx, adminID(t, ctx))); n != 0 {
			t.Fatalf("%s: a conversation that failed leaves no half stored: %d", name, n)
		}
	}
}

func TestTooManyMessagesAreHeldBack(t *testing.T) {
	app := newRolesApp(t)
	withAssistant(t, app, assistant)
	admin := app.asAdmin(t)

	for i := 0; i < 20; i++ {
		admin.PostJSON(chatPath, map[string]any{"content": fmt.Sprintf("Mensaje %d", i)}).AssertOK()
	}
	admin.PostJSON(chatPath, map[string]any{"content": "Uno más"}).AssertStatus(429)
}

func TestOnlyTheLatestMessagesGoToTheProvider(t *testing.T) {
	app := newRolesApp(t)
	ctx := app.ctx(t)
	provider := withAssistant(t, app, assistant)
	admin := app.asAdmin(t)
	id := adminID(t, ctx)

	for i := 0; i < 30; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		db.Table("chat_messages").Insert(ctx, db.Values{"user_id": id, "role": role, "content": fmt.Sprintf("viejo %d", i), "created_at": "2024-01-01 00:00:00", "updated_at": "2024-01-01 00:00:00"})
	}

	admin.PostJSON(chatPath, map[string]any{"content": "Nuevo"}).AssertOK()
	provider.AssertSent(func(req *httpclienttest.Request) bool {
		messages, _ := req.Data()["messages"].([]any)
		system, _ := messages[0].(map[string]any)
		first, _ := messages[1].(map[string]any)

		return len(messages) <= ai.HistoryLimit+2 && system["role"] == "system" && first["role"] == "user"
	})
	admin.GetJSON(chatPath).AssertOK().AssertJSONCount("messages", 32)
}

func TestAnotherCompanysAssistantIsNotThisOne(t *testing.T) {
	app := newRolesApp(t)
	withAssistant(t, app, assistant)

	luna := tests.Tenant(t, app.client, "luna")
	ctx := tests.InTenant(t, app.client, luna)
	tests.UserIn(t, ctx, "ana@luna.test", nil)

	moon := tests.LogIn(t, app.client, "luna.example.com", "ana@luna.test")
	moon.Get("http://luna.example.com/dashboard").AssertProp("tenant.ai", false)
	moon.GetJSON("http://luna.example.com/chat/messages").AssertNotFound()
}
