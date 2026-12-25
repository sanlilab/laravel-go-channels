package telegram_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/telegram"
)

const token = "123456:SECRET-bot-token"

type user struct {
	route telegram.Route
}

func (u user) TelegramRoute() telegram.Route { return u.route }

// deployFinished sends the message it holds.
type deployFinished struct {
	message telegram.Message
}

func (n deployFinished) Messages(context.Context, user) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.message}}, nil
}

// request is one request the fake Bot API received.
type request struct {
	path   string
	fields map[string]string
}

// botAPI is a local Bot API that answers every request with status and
// body, and records what it received.
type botAPI struct {
	*httptest.Server
	mu       sync.Mutex
	requests []request
}

func newBotAPI(t *testing.T, status int, body string) *botAPI {
	t.Helper()
	api := &botAPI{}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("the request isn't a multipart form: %v", err)
		}
		fields := map[string]string{}
		for name, values := range r.MultipartForm.Value {
			fields[name] = values[0]
		}
		api.mu.Lock()
		api.requests = append(api.requests, request{path: r.URL.Path, fields: fields})
		api.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(api.Close)

	return api
}

const accepted = `{"ok":true,"result":{"message_id":1,"date":0,"chat":{"id":42,"type":"private"}}}`

func (a *botAPI) sent() []request {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.requests
}

func newApp(t *testing.T, env map[string]string, configure ...func(cfg *telegram.Config)) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{telegram.New(configure...)},
	}, laraveltest.Env(env))
}

func appFor(t *testing.T, api *botAPI) *laraveltest.Client {
	t.Helper()

	return newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token, "TELEGRAM_API_URL": api.URL})
}
