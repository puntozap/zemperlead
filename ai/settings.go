// Package ai is the assistant a company can chat with: what the superadmin
// assigns to a company (model, instructions and the provider's key), and the
// call that asks the provider for an answer.
package ai

import (
	"context"
	"regexp"

	"go.laravel.com/crypt"

	"zemperlead/models"
)

// Settings are what makes a company's assistant. They are kept encrypted in the
// central database and never leave the server.
type Settings struct {
	Model        string `json:"model"`
	Instructions string `json:"instructions"`
	Key          string `json:"key"`
}

// ModelPattern is what a model name looks like: letters, digits and . _ : -
var ModelPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,80}$`)

// Load reads a company's settings. ok is false when it has none, or when what is
// stored can't be read any more (the application key changed): the company then
// has no assistant until the superadmin enters its key again.
func Load(ctx context.Context, tenant models.Tenant) (settings Settings, ok bool, err error) {
	if tenant.AI == nil || *tenant.AI == "" {
		return Settings{}, false, nil
	}

	settings, err = crypt.Decrypt[Settings](ctx, *tenant.AI)
	if err != nil {
		return Settings{}, false, nil
	}

	return settings, true, nil
}

// Seal turns settings into what is stored.
func Seal(ctx context.Context, settings Settings) (string, error) {
	return crypt.Encrypt(ctx, settings)
}
