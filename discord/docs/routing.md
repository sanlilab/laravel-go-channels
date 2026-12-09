# Routing Notifications

- [Introduction](#introduction)
- [Routes](#routes)
    - [Webhooks](#webhooks)
    - [Channels](#channels)
    - [Direct messages](#direct-messages)
    - [The configured webhook](#the-configured-webhook)
- [Implementing `discord.Notifiable`](#implementing-notifiable)
- [On-demand notifications](#on-demand-notifications)
- [Queued messages](#queued-messages)

<a name="introduction"></a>
## Introduction

A notifiable, such as a `*models.User` or a `*models.Team`, says where it receives Discord messages by implementing `discord.Notifiable`, whose `DiscordRoute` method returns a `discord.Route`, or the zero `Route` to skip Discord for that notifiable.

<a name="routes"></a>
## Routes

Set exactly one field of a `discord.Route`:

| Field | Posts | Needs |
| --- | --- | --- |
| `Webhook` | To the channel of this incoming webhook | The webhook URL |
| `ChannelID` | To this channel, as the bot | `DISCORD_BOT_TOKEN`, and the bot in the channel's server |
| `UserID` | To this user's direct messages, as the bot | `DISCORD_BOT_TOKEN`, and a user who accepts the bot's direct messages |
| `Configured` | To the webhook in `DISCORD_WEBHOOK_URL` | `DISCORD_WEBHOOK_URL` |

A route that sets more than one fails with `discord.ErrInvalidRoute`. A `Route`'s `String` method, which `%v` and `%#v` use too, prints `[redacted]` in place of a webhook URL.

<a name="webhooks"></a>
### Webhooks

```go
discord.Route{Webhook: "https://discord.com/api/webhooks/1234567890/AbCdEf"}
```

The channel reads the webhook's ID and token from the URL's last two path segments, after `/webhooks/`, so `https://discord.com/api/webhooks/<id>/<token>`, the same URL with an API version such as `/api/v10/`, and URLs with a query string all work. It posts to `DISCORD_API_URL`, never to the URL's own host. A URL in another shape fails the send with `discord.ErrInvalidWebhookURL`. Check the shape with `discord.IsWebhookURL` when a user saves the URL, rather than on the first notification:

```go
if !discord.IsWebhookURL(input.DiscordWebhookURL) {
	// Ask for a URL from the channel's Integrations settings...
}
```

<a name="channels"></a>
### Channels

```go
discord.Route{ChannelID: 1234567890123456789}
```

The bot posts to the channel with `DISCORD_BOT_TOKEN`. It must be a member of the channel's server, with permission to see the channel, send messages, and embed links. To copy a channel's ID, turn on Developer Mode in Discord's settings, then right-click the channel.

<a name="direct-messages"></a>
### Direct messages

```go
discord.Route{UserID: 80351110224678912}
```

Each send opens the bot's direct message channel with the user, which Discord creates the first time and returns after that, then posts to it. Discord refuses users who share no server with the bot, or who don't accept direct messages from that server's members, with code `50007`.

<a name="the-configured-webhook"></a>
### The configured webhook

```go
discord.Route{Configured: true}
```

Posts to `DISCORD_WEBHOOK_URL`, such as an operations channel. A send without the variable fails with `discord.ErrMissingWebhookURL`.

<a name="implementing-notifiable"></a>
## Implementing `discord.Notifiable`

Suppose your teams table has a nullable `discord_webhook_url` column:

```go
// models/team.go
func (t *Team) DiscordRoute() discord.Route {
	if t.DiscordWebhookURL == nil {
		return discord.Route{}
	}

	return discord.Route{Webhook: *t.DiscordWebhookURL}
}
```

When `DiscordRoute` returns the zero `Route`, the send skips Discord for that notifiable without an error, and the notification's other channels still go out. A notification that adds a `discord.Message` for a notifiable whose type doesn't implement `discord.Notifiable` panics, since it built a message it can never deliver.

`DiscordRoute` can't fail or wait, so load what it needs onto the notifiable before you send.

<a name="on-demand-notifications"></a>
## On-demand notifications

To notify a destination that isn't one of your models, pass `notification.Routes` with a `discord.Route` under `"discord"`:

```go
ops := notification.Routes{"discord": discord.Route{Configured: true}}

err := notification.Send(ctx, notifications.ImportFinished{Rows: count}, ops)
```

<a name="queued-messages"></a>
## Queued messages

When you queue a notification, each job stores its route and message as JSON, encrypted with the application key, so the worker can send them later. A webhook route stores its URL, token included, in the encrypted payload. Channel, user, and configured routes store only an ID or a flag.

The channel is named `discord`, and queued jobs find it by that name. The name doesn't change between versions, so jobs already in the queue keep running after you upgrade. An application can't install a second channel named `discord` alongside this one.
