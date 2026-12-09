package discord_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/discord"
)

func TestTheFrameworksHTTPFakeAnswersDiscord(t *testing.T) {
	client := newApp(t, map[string]string{"DISCORD_BOT_TOKEN": botToken})
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("discord.com/*", httpclienttest.Status(204))

	if err := notification.Send(client.Context(), invoicePaid{discord.Message{Content: "Invoice #42 is paid."}}, user{discord.Route{Webhook: webhookURL}}); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		body, err := req.JSON[map[string]any]()
		return err == nil && strings.HasSuffix(req.URL, "/api/v10/webhooks/123/SECRET-webhook-token") && body["content"] == "Invoice #42 is paid."
	})
}

func TestAFakedRefusalIsRejected(t *testing.T) {
	client := newApp(t, nil)
	httpclienttest.New(client).Respond("discord.com/*",
		httpclienttest.JSON(map[string]any{"message": "Unknown Webhook", "code": 10015}).WithStatus(404))

	err := notification.Send(client.Context(), invoicePaid{discord.Message{Content: "Hi"}}, user{discord.Route{Webhook: webhookURL}})

	var rejected *discord.RejectedError
	if !errors.As(err, &rejected) || rejected.Code != 10015 || !rejected.Permanent() {
		t.Fatalf("err = %v, want a permanent Unknown Webhook", err)
	}
}
