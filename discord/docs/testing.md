# Testing

- [Introduction](#introduction)
- [Faking notifications](#faking-notifications)
    - [Invalid messages fail under the fake](#invalid-messages-fail-under-the-fake)
- [Faking Discord](#faking-discord)
    - [A local Discord API](#a-local-discord-api)

<a name="introduction"></a>
## Introduction

Most tests should check that your code sent a notification with the right message, not that Discord delivered it. The framework's `notificationtest.Fake` records notifications instead of sending them, and you inspect the `discord.Message` each one built. To test the request the channel makes, fake Discord with `httpclienttest`, or point `DISCORD_API_URL` at a local server. No test should call `discord.com`.

<a name="faking-notifications"></a>
## Faking notifications

Install the fake with `notificationtest.New` before the code that sends, then assert on what it recorded. `Message` returns the message built for the notifiable, and false when the notification skipped Discord for it:

```go
func TestPayingAnInvoiceNotifiesTheTeam(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	team := &models.Team{DiscordWebhookURL: new("https://discord.com/api/webhooks/1/test")}
	err := notification.Send(client.Context(), notifications.InvoicePaid{InvoiceID: 42}, team)
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(team, func(s notificationtest.Sent[notifications.InvoicePaid]) bool {
		message, ok := s.Message[discord.Message]()

		return ok && strings.Contains(message.Content, "#42") && message.Embeds[0].Fields[0].Name == "Amount"
	})
}
```

The fake records queued notifications too, and its `Queued` field tells you which it was. A notifiable whose `DiscordRoute` returns the zero `Route` gets no Discord message.

<a name="invalid-messages-fail-under-the-fake"></a>
### Invalid messages fail under the fake

The fake builds every message as a real send does, and runs `Validate`. A notification that builds content over 2,000 characters, or an embed field with an empty value, fails `notification.Send` with a `*discord.InvalidMessageError` in your test, the same as in production.

<a name="faking-discord"></a>
## Faking Discord

The channel sends through Laravel's HTTP client, so `httpclienttest` sees its requests. A webhook answers `204 No Content`:

```go
func TestTheInvoiceReachesTheTeamsWebhook(t *testing.T) {
	client := tests.New(t)
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("discord.com/*", httpclienttest.Status(204))

	team := &models.Team{DiscordWebhookURL: new("https://discord.com/api/webhooks/1/test")}
	if err := notification.Send(client.Context(), notifications.InvoicePaid{InvoiceID: 42}, team); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		body, err := req.JSON[map[string]any]()

		return err == nil && strings.HasSuffix(req.URL, "/webhooks/1/test") && strings.Contains(body["content"].(string), "#42")
	})
}
```

To test a refusal, answer with Discord's error, such as `httpclienttest.JSON(map[string]any{"message": "Unknown Webhook", "code": 10015}).WithStatus(404)`. [What the channel sends](sending.md#what-the-channel-sends) shows the body to match against.

<a name="a-local-discord-api"></a>
### A local Discord API

To test against a real HTTP server, start an `httptest.Server` and point `DISCORD_API_URL` at it with `laraveltest.Env`. The channel posts to `<server URL>/webhooks/<id>/<token>`, `/channels/<id>/messages`, and `/users/@me/channels`. A channel route needs Discord's message JSON in reply, such as `{"id":"1","channel_id":"555"}`, and a user route needs the direct message channel, such as `{"id":"777","type":1}`.
