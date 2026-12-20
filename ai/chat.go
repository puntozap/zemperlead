package ai

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/httpclient"

	"zemperlead/models"
)

const (
	// endpoint is DeepSeek's chat API, which speaks the same protocol as OpenAI's.
	endpoint = "https://api.deepseek.com/chat/completions"

	// HistoryLimit is how many past messages go to the provider with a new one.
	HistoryLimit = 20
	// MessageLimit is how many characters a message may have.
	MessageLimit = 2000

	maxTokens = 1024
)

// Failure is an answer that could not be had, said so a person can read it. It
// never carries what the provider returned: that may hold the key.
type Failure struct{ Message string }

func (f *Failure) Error() string { return f.Message }

type request struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Stream    bool      `json:"stream"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type answer struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// Reply asks the provider to answer the last message of conversation, which is
// the user's. company names the tenant, so the assistant knows whose it is.
func Reply(ctx context.Context, settings Settings, company string, conversation []models.ChatMessage) (string, error) {
	system := "Eres el asistente de «" + company + "», dentro de su sistema de administración de condominios. " +
		"Responde en español, con claridad y brevedad."
	if text := strings.TrimSpace(settings.Instructions); text != "" {
		system += "\n\n" + text
	}

	var history []message
	for _, line := range conversation[max(0, len(conversation)-HistoryLimit-1):] {
		history = append(history, message{Role: line.Role, Content: line.Content})
	}
	// After the system prompt the conversation opens with the user's turn.
	for len(history) > 0 && history[0].Role != "user" {
		history = history[1:]
	}

	body := request{Model: settings.Model, MaxTokens: maxTokens, Messages: append([]message{{Role: "system", Content: system}}, history...)}

	res, err := httpclient.
		Headers(map[string]string{"Authorization": "Bearer " + settings.Key}).
		Timeout(60*time.Second).
		JSON(body).
		Post(ctx, endpoint)
	if err != nil {
		if _, down := errors.AsType[*httpclient.ConnectionError](err); down {
			return "", &Failure{"No se pudo conectar con el asistente. Inténtalo de nuevo en un momento."}
		}

		return "", err
	}

	switch {
	case res.Status == 401 || res.Status == 403:
		return "", &Failure{"El asistente no está bien configurado. Avisa a quien administra el sistema."}
	case res.Status == 402:
		return "", &Failure{"El asistente no tiene saldo. Avisa a quien administra el sistema."}
	case res.Status == 429:
		return "", &Failure{"El asistente está muy ocupado. Inténtalo de nuevo en un momento."}
	case !res.Successful():
		return "", &Failure{"El asistente no pudo responder. Inténtalo de nuevo."}
	}

	parsed, err := res.JSON[answer]()
	if err != nil {
		return "", &Failure{"El asistente no pudo responder. Inténtalo de nuevo."}
	}

	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", &Failure{"El asistente no dio una respuesta. Inténtalo de nuevo."}
	}

	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
