package discord_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"github.com/sanlilab/laravel-go-channels/discord"
)

var invoiceMessage = discord.Message{
	Content:   "Invoice #42 is paid.",
	Username:  "Billing",
	AvatarURL: "https://example.com/billing.png",
	Embeds: []discord.Embed{{
		Title:        "Invoice paid",
		Description:  "Thanks!",
		URL:          "https://example.com/invoices/42",
		Color:        0x2ECC71,
		Author:       "Acme",
		Fields:       []discord.Field{{Name: "Amount", Value: "$1,200.00", Inline: true}, {Name: "Due", Value: "Now"}},
		ImageURL:     "https://example.com/image.png",
		ThumbnailURL: "https://example.com/thumb.png",
		Footer:       "Billing",
	}},
}

const wantEmbeds = `[{"type":"rich","title":"Invoice paid","description":"Thanks!","url":"https://example.com/invoices/42","color":3066993,"author":{"name":"Acme"},"footer":{"text":"Billing"},"image":{"url":"https://example.com/image.png"},"thumbnail":{"url":"https://example.com/thumb.png"},"fields":[{"name":"Amount","value":"$1,200.00","inline":true},{"name":"Due","value":"Now","inline":false}]}]`

const allowedMentions = `{"parse":["users","roles","everyone"],"roles":[],"users":[],"replied_user":true}`

func TestAWebhookRoutePostsTheMessageWithoutTheBotToken(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	if err := notification.Send(client.Context(), invoicePaid{invoiceMessage}, user{discord.Route{Webhook: webhookURL}}); err != nil {
		t.Fatal(err)
	}

	sent := onlyRequest(t, api)
	if sent.method != http.MethodPost || sent.path != "/webhooks/123/SECRET-webhook-token" || sent.auth != "" {
		t.Errorf("request = %s %s with Authorization %q", sent.method, sent.path, sent.auth)
	}
	assertBody(t, sent.body, map[string]string{
		"content":          `"Invoice #42 is paid."`,
		"username":         `"Billing"`,
		"avatar_url":       `"https://example.com/billing.png"`,
		"embeds":           wantEmbeds,
		"allowed_mentions": allowedMentions,
	})
}

func TestAChannelRoutePostsAsTheBot(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	message := invoiceMessage
	message.TTS = true
	if err := notification.Send(client.Context(), invoicePaid{message}, user{discord.Route{ChannelID: 555}}); err != nil {
		t.Fatal(err)
	}

	sent := onlyRequest(t, api)
	if sent.path != "/channels/555/messages" || sent.auth != "Bot "+botToken {
		t.Errorf("request = %s with Authorization %q", sent.path, sent.auth)
	}
	assertBody(t, sent.body, map[string]string{
		"content":          `"Invoice #42 is paid."`,
		"tts":              `true`,
		"embeds":           wantEmbeds,
		"allowed_mentions": allowedMentions,
	})
}

func TestAUserRouteOpensTheDirectMessageChannelThenPostsToIt(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	if err := notification.Send(client.Context(), invoicePaid{discord.Message{Content: "Hi"}}, user{discord.Route{UserID: 80351110224678912}}); err != nil {
		t.Fatal(err)
	}

	sent := api.sent()
	if len(sent) != 2 {
		t.Fatalf("Discord received %d requests, want 2", len(sent))
	}
	if sent[0].path != "/users/@me/channels" || sent[0].auth != "Bot "+botToken {
		t.Errorf("first request = %s with Authorization %q", sent[0].path, sent[0].auth)
	}
	assertBody(t, sent[0].body, map[string]string{"recipient_id": `"80351110224678912"`})
	if sent[1].path != "/channels/777/messages" {
		t.Errorf("second request = %s, want the direct message channel", sent[1].path)
	}
}

func TestAConfiguredRoutePostsToDiscordWebhookURL(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	ops := notification.Routes{"discord": discord.Route{Configured: true}}
	if err := notification.Send(client.Context(), opsAlert{}, ops); err != nil {
		t.Fatal(err)
	}

	if sent := onlyRequest(t, api); sent.path != "/webhooks/123/SECRET-webhook-token" {
		t.Errorf("path = %s, want the configured webhook", sent.path)
	}
}

type opsAlert struct{}

func (opsAlert) Messages(context.Context, notification.Routes) (notification.Messages, error) {
	return notification.Messages{Channels: []any{discord.Message{Content: "Import finished."}}}, nil
}

func TestQueuedMessagesReachDiscordFromTheWorker(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	if err := notification.Queue(client.Context(), invoicePaid{invoiceMessage}, user{discord.Route{Webhook: webhookURL}}); err != nil {
		t.Fatal(err)
	}

	sent := onlyRequest(t, api)
	if sent.path != "/webhooks/123/SECRET-webhook-token" {
		t.Errorf("path = %s", sent.path)
	}
	assertBody(t, sent.body, map[string]string{
		"content":          `"Invoice #42 is paid."`,
		"username":         `"Billing"`,
		"avatar_url":       `"https://example.com/billing.png"`,
		"embeds":           wantEmbeds,
		"allowed_mentions": allowedMentions,
	})
}

func TestANotifiableWithoutARouteIsSkipped(t *testing.T) {
	api := newDiscordAPI(t)
	client := appFor(t, api)

	if err := notification.Send(client.Context(), invoicePaid{discord.Message{Content: "Hi"}}, user{}); err != nil {
		t.Fatal(err)
	}
	if n := len(api.sent()); n != 0 {
		t.Errorf("Discord received %d requests, want none", n)
	}
}

func sendTo(t *testing.T, client interface{ Context() context.Context }, route discord.Route) error {
	t.Helper()

	return notification.Send(client.Context(), invoicePaid{discord.Message{Content: "Hi"}}, user{route})
}

func TestADeletedWebhookIsAPermanentRefusal(t *testing.T) {
	api := newDiscordAPI(t)
	api.answer("/webhooks/123/SECRET-webhook-token", http.StatusNotFound, `{"message":"Unknown Webhook","code":10015}`, nil)
	client := appFor(t, api)

	err := sendTo(t, client, discord.Route{Webhook: webhookURL})

	var rejected *discord.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 404 || rejected.Code != 10015 || rejected.Message != "Unknown Webhook" {
		t.Fatalf("err = %v, want a 404 Unknown Webhook", err)
	}
	if !rejected.Permanent() {
		t.Error("a deleted webhook isn't permanent")
	}
	assertNoSecret(t, err)
}

func TestARefusedDirectMessagePostsNothing(t *testing.T) {
	api := newDiscordAPI(t)
	api.answer("/users/@me/channels", http.StatusForbidden, `{"message":"Cannot send messages to this user","code":50007}`, nil)
	client := appFor(t, api)

	err := sendTo(t, client, discord.Route{UserID: 9})

	var rejected *discord.RejectedError
	if !errors.As(err, &rejected) || rejected.Code != 50007 || !rejected.Permanent() {
		t.Fatalf("err = %v, want a permanent 50007", err)
	}
	if n := len(api.sent()); n != 1 {
		t.Errorf("Discord received %d requests, want only the one that opens the channel", n)
	}
}

func TestARateLimitMaySucceedWhenSentAgain(t *testing.T) {
	api := newDiscordAPI(t)
	api.answer("/channels/555/messages", http.StatusTooManyRequests, `{"message":"You are being rate limited.","retry_after":1.5,"global":false}`, map[string]string{"Retry-After": "1.5"})
	client := appFor(t, api)

	err := sendTo(t, client, discord.Route{ChannelID: 555})

	var rejected *discord.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 429 || rejected.RetryAfter != 1500*time.Millisecond {
		t.Fatalf("err = %v, want a 429 that waits 1.5s", err)
	}
	if rejected.Permanent() {
		t.Error("a rate limit is permanent, want it retried")
	}
}

func TestAServerErrorMaySucceedWhenSentAgain(t *testing.T) {
	api := newDiscordAPI(t)
	api.answer("/webhooks/123/SECRET-webhook-token", http.StatusBadGateway, `<html>Bad Gateway</html>`, nil)
	client := appFor(t, api)

	err := sendTo(t, client, discord.Route{Webhook: webhookURL})

	var rejected *discord.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 502 || rejected.Message != "<html>Bad Gateway</html>" || rejected.Permanent() {
		t.Fatalf("err = %v, want a retried 502", err)
	}
}

func TestAnUnreachableAPIMaySucceedWhenSentAgain(t *testing.T) {
	api := newDiscordAPI(t)
	api.Close()
	client := appFor(t, api)

	for _, route := range []discord.Route{{Webhook: webhookURL}, {ChannelID: 555}} {
		err := sendTo(t, client, route)
		if err == nil || isPermanent(err) {
			t.Errorf("%v: err = %v, want a retried error", route, err)
		}
		assertNoSecret(t, err)
	}
}

func TestMissingSettingsFailPermanently(t *testing.T) {
	api := newDiscordAPI(t)
	client := newApp(t, map[string]string{"DISCORD_API_URL": api.URL, "DISCORD_BOT_TOKEN": "", "DISCORD_WEBHOOK_URL": ""})

	cases := map[discord.Route]error{
		{ChannelID: 555}:   discord.ErrMissingBotToken,
		{UserID: 9}:        discord.ErrMissingBotToken,
		{Configured: true}: discord.ErrMissingWebhookURL,
		{Webhook: "https://discord.com/api/channels/1/x"}: discord.ErrInvalidWebhookURL,
		{Webhook: webhookURL, ChannelID: 555}:             discord.ErrInvalidRoute,
	}
	for route, want := range cases {
		if err := sendTo(t, client, route); !errors.Is(err, want) || !isPermanent(err) {
			t.Errorf("%v: err = %v, want %v", route, err, want)
		}
	}
	if n := len(api.sent()); n != 0 {
		t.Errorf("Discord received %d requests, want none", n)
	}
}

func TestBadSettingsStopTheApplication(t *testing.T) {
	for name, change := range map[string]func(cfg *discord.Config){
		"DISCORD_API_URL":     func(cfg *discord.Config) { cfg.APIURL = "discord.com" },
		"DISCORD_WEBHOOK_URL": func(cfg *discord.Config) { cfg.WebhookURL = "https://discord.com/api/channels/1" },
	} {
		_, err := laravel.New(laravel.Options{Packages: []laravel.Package{discord.New(change)}})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("err = %v, want %s named", err, name)
		}
	}
}

func TestIsWebhookURL(t *testing.T) {
	for url, want := range map[string]bool{
		"https://discord.com/api/webhooks/123/abc-DEF":         true,
		"https://discord.com/api/v10/webhooks/123/abc/?wait=1": true,
		"https://discord.com/api/channels/123/abc":             false,
		"https://discord.com/api/webhooks/abc/def":             false,
		"https://discord.com/api/webhooks/0/def":               false,
		"https://discord.com/api/webhooks/123/":                false,
	} {
		if got := discord.IsWebhookURL(url); got != want {
			t.Errorf("IsWebhookURL(%q) = %t, want %t", url, got, want)
		}
	}
}

func TestTheNotificationFakeRecordsTheMessage(t *testing.T) {
	client := newApp(t, nil)
	sent := notificationtest.New(client)

	recipient := user{discord.Route{ChannelID: 555}}
	if err := notification.Send(client.Context(), invoicePaid{invoiceMessage}, recipient); err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(recipient, func(s notificationtest.Sent[invoicePaid]) bool {
		message, ok := s.Message[discord.Message]()
		return ok && reflect.DeepEqual(message, invoiceMessage)
	})
}

func TestOutputHidesEverySecret(t *testing.T) {
	route := discord.Route{Webhook: webhookURL}
	cfg := discord.Config{BotToken: botToken, WebhookURL: webhookURL}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{route, &route, cfg, &cfg, discord.New()} {
			if out := fmt.Sprintf(format, value); strings.Contains(out, "SECRET") {
				t.Errorf("%s of %T = %q, want secrets redacted", format, value, out)
			}
		}
	}
}

func onlyRequest(t *testing.T, api *discordAPI) request {
	t.Helper()
	sent := api.sent()
	if len(sent) != 1 {
		t.Fatalf("Discord received %d requests, want 1", len(sent))
	}

	return sent[0]
}

// assertBody checks that body has exactly want's keys, each encoding to
// want's JSON.
func assertBody(t *testing.T, body map[string]any, want map[string]string) {
	t.Helper()
	for key, value := range body {
		got, _ := json.Marshal(value)
		var normalized any
		_ = json.Unmarshal([]byte(want[key]), &normalized)
		expected, _ := json.Marshal(normalized)
		if _, ok := want[key]; !ok {
			if key == "tts" && string(got) == "false" {
				continue
			}
			t.Errorf("the body has %s = %s, want none", key, got)
			continue
		}
		if string(got) != string(expected) {
			t.Errorf("%s =\n%s\nwant\n%s", key, got, expected)
		}
	}
	for key := range want {
		if _, ok := body[key]; !ok {
			t.Errorf("the body has no %s", key)
		}
	}
}

func assertNoSecret(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "SECRET") {
		t.Errorf("the error holds a secret: %v", err)
	}
}

func isPermanent(err error) bool {
	var p interface{ Permanent() bool }
	return errors.As(err, &p) && p.Permanent()
}
