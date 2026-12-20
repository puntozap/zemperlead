// Package chat is the conversation each user has with their company's assistant.
// A company without an assistant has no chat at all: its routes are not found.
package chat

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"context"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"zemperlead/ai"
	"zemperlead/models"
	"zemperlead/policies"
	"zemperlead/rbac"
	"zemperlead/tenancy"
)

const (
	// shown is how many past messages the panel loads.
	shown = 50
	// perMinute is how many messages a user may send in a minute: each one is paid for by the company.
	perMinute = 20
)

type Send struct {
	Content string `json:"content"`
}

func (f *Send) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Content, rule.Required, rule.Max(ai.MessageLimit)))
}

type conversation struct {
	Messages []models.ChatMessage `json:"messages"`
}

// access is who is chatting, with which company's assistant.
type access struct {
	tenant   models.Tenant
	settings ai.Settings
	user     *models.User
}

// open finds the company's assistant and checks the user may do action with the
// chat. The company's having none comes first: that is a 404, whoever asks. A
// non-nil response is the one to send back.
func open(r *web.Request, action rbac.Action) (access, *web.Response) {
	tenant, inTenant := tenancy.Current(r)
	if !inTenant || !tenant.AIEnabled {
		return access{}, web.Abort(404)
	}
	if err := auth.Authorize(r, policies.Can("chat", action)); err != nil {
		return access{}, web.Fail(err)
	}

	settings, ok, err := ai.Load(r, tenant)
	if err != nil {
		return access{}, web.Fail(err)
	}
	if !ok {
		return access{}, web.Abort(404)
	}

	return access{tenant, settings, models.CurrentUser(r)}, nil
}

// latest reads the last n messages of a user, oldest first.
func latest(ctx context.Context, userID int64, n int) ([]models.ChatMessage, error) {
	rows, err := model.Query[models.ChatMessage]().WhereEq("user_id", userID).OrderByDesc("id").Limit(n).Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.Reverse(rows)

	return rows, nil
}

func Index(r *web.Request) *web.Response {
	chat, blocked := open(r, rbac.Browse)
	if blocked != nil {
		return blocked
	}

	rows, err := latest(r, chat.user.ID, shown)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(conversation{Messages: rows})
}

func Store(r *web.Request) *web.Response {
	chat, blocked := open(r, rbac.Add)
	if blocked != nil {
		return blocked
	}

	form, err := r.Validate[Send]()
	if err != nil {
		return web.Fail(err)
	}
	content := strings.TrimSpace(form.Content)
	if content == "" {
		var invalid validation.Errors
		invalid.Add("content", "Escribe un mensaje.")

		return web.InvalidErrors(invalid)
	}

	limit := rate.PerMinute(perMinute)
	key := fmt.Sprintf("chat|%s|%d", chat.tenant.Slug, chat.user.ID)
	if _, err := rate.Check(r, key, limit); err != nil {
		if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); tooMany {
			return failure(429, "Estás enviando demasiados mensajes. Espera un momento.")
		}

		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	history, err := latest(r, chat.user.ID, ai.HistoryLimit)
	if err != nil {
		return web.Fail(err)
	}
	asked := models.ChatMessage{UserID: chat.user.ID, Role: "user", Content: content}

	text, err := ai.Reply(r, chat.settings, chat.tenant.Name, append(history, asked))
	if err != nil {
		if failed, ok := errors.AsType[*ai.Failure](err); ok {
			return failure(502, failed.Message)
		}

		return web.Fail(err)
	}
	answered := models.ChatMessage{UserID: chat.user.ID, Role: "assistant", Content: text}

	// Both sides are kept together: a conversation that failed leaves nothing half stored.
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &asked); err != nil {
			return err
		}

		return model.Create(ctx, &answered)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(conversation{Messages: []models.ChatMessage{asked, answered}})
}

// Destroy forgets the user's own conversation.
func Destroy(r *web.Request) *web.Response {
	chat, blocked := open(r, rbac.Browse)
	if blocked != nil {
		return blocked
	}

	if _, err := model.Query[models.ChatMessage]().WhereEq("user_id", chat.user.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(conversation{Messages: []models.ChatMessage{}})
}

func failure(status int, message string) *web.Response {
	return web.JSON(map[string]string{"error": message}).WithStatus(status)
}
