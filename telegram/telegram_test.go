package telegram_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"github.com/sanlilab/laravel-go-channels/telegram"
)

func TestSendsTheTextWithItsKeyboardToTheChat(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	message := telegram.Message{
		Text:      "<b>Deploy #42</b> finished.",
		ParseMode: telegram.HTML,
		Keyboard: [][]telegram.Button{
			{{Text: "Open", URL: "https://example.com/deploys/42"}},
			{},
			{{Text: "Roll back", CallbackData: "rollback:42"}},
		},
		Silent:          true,
		Protected:       true,
		HideLinkPreview: true,
	}
	err := notification.Send(client.Context(), deployFinished{message}, user{telegram.Route{ChatID: 42}})
	if err != nil {
		t.Fatal(err)
	}

	sent := api.sent()
	if len(sent) != 1 {
		t.Fatalf("the Bot API received %d requests, want 1", len(sent))
	}
	if want := "/bot" + token + "/sendMessage"; sent[0].path != want {
		t.Errorf("path = %q, want %q", sent[0].path, want)
	}
	want := map[string]string{
		"chat_id":              "42",
		"text":                 "<b>Deploy #42</b> finished.",
		"parse_mode":           "HTML",
		"disable_notification": "true",
		"protect_content":      "true",
		"link_preview_options": `{"is_disabled":true}`,
		"reply_markup":         `{"inline_keyboard":[[{"text":"Open","url":"https://example.com/deploys/42"}],[{"text":"Roll back","callback_data":"rollback:42"}]]}`,
	}
	assertFields(t, sent[0].fields, want)
}

func TestAPlainMessageSendsOnlyTheChatAndText(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Done."}}, user{telegram.Route{ChatID: -1001234567890}})
	if err != nil {
		t.Fatal(err)
	}

	assertFields(t, api.sent()[0].fields, map[string]string{"chat_id": "-1001234567890", "text": "Done."})
}

func TestARouteTokenAndUsernameReplaceTheDefaults(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	route := telegram.Route{Username: "@acme_status", Token: "987:OTHER-bot"}
	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{route})
	if err != nil {
		t.Fatal(err)
	}

	sent := api.sent()[0]
	if sent.path != "/bot987:OTHER-bot/sendMessage" {
		t.Errorf("path = %q, want the route's token", sent.path)
	}
	if sent.fields["chat_id"] != "@acme_status" {
		t.Errorf("chat_id = %q, want @acme_status", sent.fields["chat_id"])
	}
}

func TestQueuedMessagesReachTelegramFromTheWorker(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	message := telegram.Message{Text: "Queued", Keyboard: [][]telegram.Button{{{Text: "Ack", CallbackData: "ack:7"}}}}
	err := notification.Queue(client.Context(), deployFinished{message}, user{telegram.Route{ChatID: 42, Token: "987:OTHER-bot"}})
	if err != nil {
		t.Fatal(err)
	}

	sent := api.sent()
	if len(sent) != 1 {
		t.Fatalf("the Bot API received %d requests, want 1", len(sent))
	}
	if sent[0].path != "/bot987:OTHER-bot/sendMessage" {
		t.Errorf("path = %q, want the route's token after the queue round trip", sent[0].path)
	}
	assertFields(t, sent[0].fields, map[string]string{
		"chat_id":      "42",
		"text":         "Queued",
		"reply_markup": `{"inline_keyboard":[[{"text":"Ack","callback_data":"ack:7"}]]}`,
	})
}

func TestANotifiableWithoutAChatIsSkipped(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	if err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{}); err != nil {
		t.Fatal(err)
	}
	if n := len(api.sent()); n != 0 {
		t.Errorf("the Bot API received %d requests, want none", n)
	}
}

func refusal(t *testing.T, status int, body string) error {
	t.Helper()
	api := newBotAPI(t, status, body)
	client := appFor(t, api)

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42}})
	if err == nil {
		t.Fatal("the send succeeded, want an error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Errorf("the error contains the bot token: %v", err)
	}

	return err
}

func TestARefusalIsRejectedWithTelegramsReason(t *testing.T) {
	err := refusal(t, http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`)

	var rejected *telegram.RejectedError
	if !errors.As(err, &rejected) {
		t.Fatalf("err = %v, want a *telegram.RejectedError", err)
	}
	if rejected.Status != 400 || rejected.Description != "Bad Request: chat not found" {
		t.Errorf("rejected = %+v", rejected)
	}
	if !rejected.Permanent() {
		t.Error("a chat that doesn't exist isn't permanent, want permanent")
	}
}

func TestABotTheUserBlockedIsRejected(t *testing.T) {
	err := refusal(t, http.StatusForbidden, `{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`)

	var rejected *telegram.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 403 || !strings.Contains(rejected.Description, "bot was blocked by the user") {
		t.Fatalf("err = %v, want a 403 RejectedError", err)
	}
	if !rejected.Permanent() {
		t.Error("a blocked bot isn't permanent, want permanent")
	}
}

func TestAGroupThatBecameASupergroupFailsWithTheNewChatID(t *testing.T) {
	err := refusal(t, http.StatusBadRequest, `{"ok":false,"error_code":400,"description":"Bad Request: group chat was upgraded to a supergroup chat","parameters":{"migrate_to_chat_id":-1001234567890}}`)

	var migrated *telegram.ChatMigratedError
	if !errors.As(err, &migrated) || migrated.ChatID != -1001234567890 {
		t.Fatalf("err = %v, want a ChatMigratedError with the supergroup's ID", err)
	}
	if !migrated.Permanent() {
		t.Error("a migrated chat isn't permanent, want permanent")
	}
}

func TestARateLimitMaySucceedWhenSentAgain(t *testing.T) {
	err := refusal(t, http.StatusTooManyRequests, `{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 5","parameters":{"retry_after":5}}`)

	var rejected *telegram.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 429 || rejected.RetryAfter != 5*time.Second {
		t.Fatalf("err = %v, want a 429 RejectedError that waits 5s", err)
	}
	if rejected.Permanent() {
		t.Error("a rate limit is permanent, want it retried")
	}
}

func TestAServerErrorMaySucceedWhenSentAgain(t *testing.T) {
	err := refusal(t, http.StatusBadGateway, `<html>Bad Gateway</html>`)

	if isPermanent(err) {
		t.Errorf("err = %v is permanent, want it retried", err)
	}
}

func TestAnUnreachableAPIMaySucceedWhenSentAgain(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	api.Close()
	client := appFor(t, api)

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42}})
	if err == nil {
		t.Fatal("the send succeeded, want an error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Errorf("the error contains the bot token: %v", err)
	}
	if isPermanent(err) {
		t.Errorf("err = %v is permanent, want it retried", err)
	}
}

func TestSendingWithoutAnyBotTokenFails(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := newApp(t, map[string]string{"TELEGRAM_API_URL": api.URL, "TELEGRAM_BOT_TOKEN": ""})

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42}})
	if !errors.Is(err, telegram.ErrMissingToken) || !isPermanent(err) {
		t.Fatalf("err = %v, want the permanent ErrMissingToken", err)
	}
	if n := len(api.sent()); n != 0 {
		t.Errorf("the Bot API received %d requests, want none", n)
	}
}

func TestARouteWithAChatIDAndAUsernameFails(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := appFor(t, api)

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42, Username: "@acme"}})
	if err == nil || !isPermanent(err) {
		t.Fatalf("err = %v, want a permanent error", err)
	}
}

func TestAnAPIURLThatIsNotAURLStopsTheApplication(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{telegram.New(func(cfg *telegram.Config) { cfg.APIURL = "not a url" })},
	})
	if err == nil || !strings.Contains(err.Error(), "TELEGRAM_API_URL") {
		t.Fatalf("err = %v, want TELEGRAM_API_URL named", err)
	}
}

func TestConfigureChangesTheSettingsFromTheEnvironment(t *testing.T) {
	api := newBotAPI(t, http.StatusOK, accepted)
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token, "TELEGRAM_API_URL": "https://unused.example"}, func(cfg *telegram.Config) {
		cfg.APIURL = api.URL + "/"
	})

	if err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Hi"}}, user{telegram.Route{ChatID: 42}}); err != nil {
		t.Fatal(err)
	}
	if n := len(api.sent()); n != 1 {
		t.Errorf("the Bot API received %d requests, want 1", n)
	}
}

func TestTheNotificationFakeRecordsTheMessage(t *testing.T) {
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token})
	sent := notificationtest.New(client)

	recipient := user{telegram.Route{ChatID: 42}}
	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: "Deploy #42 finished."}}, recipient)
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(recipient, func(s notificationtest.Sent[deployFinished]) bool {
		message, ok := s.Message[telegram.Message]()
		return ok && strings.Contains(message.Text, "#42")
	})
}

func TestTheFakeRejectsAnInvalidMessage(t *testing.T) {
	client := newApp(t, map[string]string{"TELEGRAM_BOT_TOKEN": token})
	notificationtest.New(client)

	err := notification.Send(client.Context(), deployFinished{telegram.Message{Text: strings.Repeat("a", 4097)}}, user{telegram.Route{ChatID: 42}})

	var invalid *telegram.InvalidMessageError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want an InvalidMessageError", err)
	}
}

func TestOutputHidesEveryToken(t *testing.T) {
	route := telegram.Route{ChatID: 42, Token: token}
	cfg := telegram.Config{BotToken: token, APIURL: "https://api.telegram.org"}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{route, &route, cfg, &cfg, telegram.New()} {
			if out := fmt.Sprintf(format, value); strings.Contains(out, "SECRET") {
				t.Errorf("%s of %T = %q, want the token redacted", format, value, out)
			}
		}
	}
}

type recorder struct{ sent []notification.Sent }

func (r *recorder) Record(sent notification.Sent) { r.sent = append(r.sent, sent) }

func TestTheSentSummaryHidesTheRouteToken(t *testing.T) {
	notifier, err := notification.New(notification.Options{Channels: []notification.Channel{telegram.Channel}})
	if err != nil {
		t.Fatal(err)
	}
	r := &recorder{}
	notifier.Fake(r)

	recipient := user{telegram.Route{ChatID: 42, Token: token}}
	if err := notifier.Send(t.Context(), deployFinished{telegram.Message{Text: "Hi"}}, recipient); err != nil {
		t.Fatal(err)
	}
	if len(r.sent) != 1 {
		t.Fatalf("recorded %d notifications, want 1", len(r.sent))
	}
	if out := r.sent[0].String(); strings.Contains(out, "SECRET") || !strings.Contains(out, "[redacted]") {
		t.Errorf("the summary %q, want the token redacted", out)
	}
}

func assertFields(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("fields = %v, want %v", got, want)
	}
	for name, value := range want {
		if got[name] != value {
			t.Errorf("%s = %q, want %q", name, got[name], value)
		}
	}
}

func isPermanent(err error) bool {
	var p interface{ Permanent() bool }
	return errors.As(err, &p) && p.Permanent()
}
