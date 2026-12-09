# Testing

- [Introduction](#introduction)
- [Faking notifications](#faking-notifications)
    - [Inspecting the message](#inspecting-the-message)
    - [Invalid messages fail under the fake](#invalid-messages-fail-under-the-fake)
- [Faking the Bot API](#faking-the-bot-api)
    - [A local Bot API](#a-local-bot-api)

<a name="introduction"></a>
## Introduction

Most tests should check that your code sent a notification with the right message, not that Telegram delivered it. The framework's `notificationtest.Fake` records notifications instead of sending them, and you inspect the `telegram.Message` each one built. To test the request the channel makes, fake the Bot API with `httpclienttest`, or point `TELEGRAM_API_URL` at a local server.

The examples use the `DeployFinished` notification from [Writing Messages](sending.md). The framework's `testing.md` and `notifications.md` guides cover the rest of the test setup. No test should call `api.telegram.org`.

<a name="faking-notifications"></a>
## Faking notifications

Install the fake with `notificationtest.New` before the code that sends, then assert on what it recorded. `Message` returns the message built for the notifiable, and false when the notification skipped Telegram for it:

```go
func TestFinishingADeployNotifiesTheUser(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	user := &models.User{TelegramChatID: new(int64(123456789))}
	err := notification.Send(client.Context(), notifications.DeployFinished{DeployID: 42}, user)
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(user, func(s notificationtest.Sent[notifications.DeployFinished]) bool {
		message, ok := s.Message[telegram.Message]()

		return ok && strings.Contains(message.Text, "#42")
	})
}
```

The fake records queued notifications too, so the same assertions work when your code calls `notification.Queue`. The `Queued` field tells you which it was. A notifiable whose `TelegramRoute` returns the zero `Route` gets no Telegram message, and if no channel reached it, `sent.AssertNotSentTo[notifications.DeployFinished](user)` passes.

<a name="inspecting-the-message"></a>
### Inspecting the message

`telegram.Message`'s fields are exported, so a match function can read any option:

```go
sent.AssertSentTo(user, func(s notificationtest.Sent[notifications.DeployFinished]) bool {
	message, ok := s.Message[telegram.Message]()

	return ok && message.ParseMode == telegram.HTML && message.Keyboard[0][0].URL == "https://example.com/deploys/42"
})
```

<a name="invalid-messages-fail-under-the-fake"></a>
### Invalid messages fail under the fake

The fake builds every message as a real send does, and runs `Validate`. A notification that builds text over 4,096 characters, or a callback button with more than 64 bytes of data, fails `notification.Send` with a `*telegram.InvalidMessageError` in your test, the same as in production. Telegram's own parsing of HTML or MarkdownV2 doesn't run under the fake, so test your escaping directly.

<a name="faking-the-bot-api"></a>
## Faking the Bot API

The channel sends through Laravel's HTTP client, so `httpclienttest` sees its requests. The request is a multipart form, whose fields `Data` returns. Telegram's reply to `sendMessage` must be `ok` for the channel to accept it:

```go
func TestTheDeployMessageReachesTheBotAPI(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TELEGRAM_BOT_TOKEN": "123:test-token"}))
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("api.telegram.org/*", httpclienttest.Text(`{"ok":true,"result":{"message_id":1,"date":0,"chat":{"id":123456789,"type":"private"}}}`))

	user := &models.User{TelegramChatID: new(int64(123456789))}
	if err := notification.Send(client.Context(), notifications.DeployFinished{DeployID: 42}, user); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.HasSuffix(req.URL, "/bot123:test-token/sendMessage") && req.Data()["chat_id"] == "123456789"
	})
}
```

To test a refusal, answer with Telegram's error, such as `httpclienttest.Text(`{"ok":false,"error_code":403,"description":"Forbidden: bot was blocked by the user"}`).WithStatus(403)`. [What the channel sends](sending.md#what-the-channel-sends) lists the fields to match against.

<a name="a-local-bot-api"></a>
### A local Bot API

To test against a real HTTP server, start an `httptest.Server` and point `TELEGRAM_API_URL` at it with `laraveltest.Env`. The channel posts to `<server URL>/bot<token>/sendMessage`, which `r.ParseMultipartForm` reads.
