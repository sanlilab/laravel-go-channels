package discord_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/discord"
)

const (
	botToken   = "MTk4.SECRET-bot-token"
	webhookURL = "https://discord.com/api/webhooks/123/SECRET-webhook-token"
)

type user struct {
	route discord.Route
}

func (u user) DiscordRoute() discord.Route { return u.route }

// invoicePaid sends the message it holds.
type invoicePaid struct {
	message discord.Message
}

func (n invoicePaid) Messages(context.Context, user) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.message}}, nil
}

// request is one request the fake Discord API received.
type request struct {
	method, path, query, auth string
	body                      map[string]any
}

type answer struct {
	status int
	header map[string]string
	body   string
}

// discordAPI is a local Discord API. It answers each path with the answer
// set for it, or a 404, and records what it received.
type discordAPI struct {
	*httptest.Server
	mu       sync.Mutex
	answers  map[string]answer
	requests []request
}

func newDiscordAPI(t *testing.T) *discordAPI {
	t.Helper()
	api := &discordAPI{answers: map[string]answer{
		"/webhooks/123/SECRET-webhook-token": {status: http.StatusNoContent},
		"/channels/555/messages":             {status: http.StatusOK, body: `{"id":"1","channel_id":"555"}`},
		"/users/@me/channels":                {status: http.StatusOK, body: `{"id":"777","type":1}`},
		"/channels/777/messages":             {status: http.StatusOK, body: `{"id":"2","channel_id":"777"}`},
	}}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		if len(data) > 0 {
			if err := json.Unmarshal(data, &body); err != nil {
				t.Errorf("the body isn't JSON: %s", data)
			}
		}
		api.mu.Lock()
		api.requests = append(api.requests, request{method: r.Method, path: r.URL.Path, query: r.URL.RawQuery, auth: r.Header.Get("Authorization"), body: body})
		a, ok := api.answers[r.URL.Path]
		api.mu.Unlock()
		if !ok {
			a = answer{status: http.StatusNotFound, body: `{"message":"Unknown Channel","code":10003}`}
		}
		for name, value := range a.header {
			w.Header().Set(name, value)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(a.status)
		_, _ = io.WriteString(w, a.body)
	}))
	t.Cleanup(api.Close)

	return api
}

func (a *discordAPI) answer(path string, status int, body string, header map[string]string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.answers[path] = answer{status: status, body: body, header: header}
}

func (a *discordAPI) sent() []request {
	a.mu.Lock()
	defer a.mu.Unlock()

	return a.requests
}

func newApp(t *testing.T, env map[string]string, configure ...func(cfg *discord.Config)) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{discord.New(configure...)},
	}, laraveltest.Env(env))
}

func appFor(t *testing.T, api *discordAPI) *laraveltest.Client {
	t.Helper()

	return newApp(t, map[string]string{"DISCORD_BOT_TOKEN": botToken, "DISCORD_WEBHOOK_URL": webhookURL, "DISCORD_API_URL": api.URL})
}
