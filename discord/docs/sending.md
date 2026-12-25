# Writing Messages

- [Introduction](#introduction)
- [Adding a Discord message to a notification](#adding-a-discord-message)
- [Message options](#message-options)
- [Embeds](#embeds)
    - [Embed options](#embed-options)
    - [Fields](#fields)
- [Mentions and markdown in content](#mentions-and-markdown-in-content)
- [Limits checked before sending](#limits-checked-before-sending)
- [Sending and queueing](#sending-and-queueing)
- [Choosing channels per notifiable](#choosing-channels-per-notifiable)
- [What the channel sends](#what-the-channel-sends)

<a name="introduction"></a>
## Introduction

A notification builds one `discord.Message` for each notifiable that receives it. A message has content, rich embeds, or both, and the channel posts it to the notifiable's [route](routing.md).

<a name="adding-a-discord-message"></a>
## Adding a Discord message to a notification

Add a `discord.Message` to the `Channels` of the notification's `Messages`. Laravel finds the Discord channel by the message's type:

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			discord.Message{
				Content:  fmt.Sprintf("Invoice #%d is paid.", n.InvoiceID),
				Username: "Billing",
				Embeds: []discord.Embed{{
					Title:  "Invoice paid",
					URL:    n.InvoiceURL,
					Color:  0x2ECC71,
					Fields: []discord.Field{{Name: "Amount", Value: n.Amount, Inline: true}},
				}},
			},
		},
	}, nil
}
```

`Messages` receives no `ctx`, so build URLs, such as `InvoiceURL`, before you send the notification and give the notification a field for each.

<a name="message-options"></a>
## Message options

| Field | Sends | Effect |
| --- | --- | --- |
| `Content` | `content` | The message's text, at most 2,000 characters |
| `Embeds` | `embeds` | Up to 10 [embeds](#embeds) under the content |
| `Username` | `username` | Replaces the webhook's name, 1 to 80 characters. Webhook routes only |
| `AvatarURL` | `avatar_url` | Replaces the webhook's avatar. Webhook routes only |
| `TTS` | `tts: true` | Reads the message aloud to members who have the channel open |

A bot always posts with its own name and avatar, so channel and user routes ignore `Username` and `AvatarURL`.

<a name="embeds"></a>
## Embeds

An embed is a card under the content, with a colored stripe, a title, a description, fields, and images:

```go
embed := discord.Embed{
	Title:        "Deploy #42 failed",
	URL:          "https://example.com/deploys/42",
	Description:  "The `migrate` step exited with status 1.",
	Color:        0xE74C3C,
	Author:       "Forge",
	Fields:       []discord.Field{{Name: "Branch", Value: "main", Inline: true}, {Name: "Commit", Value: "a1b2c3d", Inline: true}},
	ThumbnailURL: "https://example.com/forge.png",
	Footer:       "Production",
}
```

<a name="embed-options"></a>
### Embed options

| Field | Sends | Limit |
| --- | --- | --- |
| `Title` | `title` | 256 characters |
| `Description` | `description` | 4,096 characters, with Discord's markdown |
| `URL` | `url` | Turns the title into a link |
| `Color` | `color` | `0xRRGGBB`. Zero leaves Discord's default |
| `Author` | `author.name` | 256 characters |
| `Fields` | `fields` | 25 [fields](#fields) |
| `ImageURL` | `image.url` | A large image under the fields |
| `ThumbnailURL` | `thumbnail.url` | A small image in the top right |
| `Footer` | `footer.text` | 2,048 characters |

Every embed is sent with `"type": "rich"`. Discord accepts `http` and `https` image URLs, and refuses others with `50035 Invalid Form Body`.

<a name="fields"></a>
### Fields

A `discord.Field` is a name over a value. An embed holds up to 25 fields, each with a name of at most 256 characters and a value of at most 1,024, and neither may be empty. Discord lays out consecutive fields with `Inline` set side by side, up to three on a line, and starts a new line for a field that isn't inline.

<a name="mentions-and-markdown-in-content"></a>
## Mentions and markdown in content

Discord reads its markdown, such as `**bold**` and `` `code` ``, in the content, in embed descriptions, and in field values. It also turns mentions in the content into pings: `@everyone`, `@here`, `<@user-id>`, and `<@&role-id>`. The channel sends `allowed_mentions` with Discord's own default, which pings every mention, so text you insert from users can ping a whole server. Strip or escape mentions and markdown from user-supplied text before you put it in the content, or put user text in an embed, where mentions don't ping.

<a name="limits-checked-before-sending"></a>
## Limits checked before sending

`discord.Message` has a `Validate` method, which Laravel calls on each message as the notification builds it, before anything is sent. This happens when you send, when you queue, and under the notification fake, so a message Discord would refuse fails in the code that sends it, and in your tests. `Validate` rejects a message that:

- has no content, or only whitespace, and no embeds;
- has content longer than 2,000 characters;
- has a `Username` longer than 80 characters;
- has more than 10 embeds;
- has more than 6,000 characters across all its embeds' titles, descriptions, authors, footers, and field names and values;
- has an embed with a title over 256 characters, a description over 4,096, an author over 256, a footer over 2,048, or more than 25 fields;
- has a field with an empty name or value, a name over 256 characters, or a value over 1,024.

A message that breaks any of these fails with a `*discord.InvalidMessageError`, whose `Problems` lists every problem found, such as `embed 1 field 2: value has 1100 characters; Discord allows 1024`. Characters are counted as Unicode code points.

<a name="sending-and-queueing"></a>
## Sending and queueing

Send or queue the notification as the framework's `notifications.md` guide describes. `notification.Send` waits for Discord to accept the message. `notification.Queue` sends it from a queue worker:

```go
err := notification.Send(r, notifications.InvoicePaid{InvoiceID: 42, InvoiceURL: url, Amount: "$1,200.00"}, user)

err := notification.Queue(r, notifications.InvoicePaid{InvoiceID: 42, InvoiceURL: url, Amount: "$1,200.00"}, user)
```

A queued Discord message is its own job, on the default queue connection and queue unless you call `notification.OnConnection` or `notification.OnQueue`. [Failures and Errors](errors.md#queued-deliveries) describes how the job retries.

<a name="choosing-channels-per-notifiable"></a>
## Choosing channels per notifiable

A notifiable receives the Discord message whenever `Messages` adds one and its `DiscordRoute` returns a route. To let users opt out, leave the message out of `Channels` for them:

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	var messages notification.Messages
	if user.DiscordAlerts {
		messages.Channels = append(messages.Channels, discord.Message{Content: fmt.Sprintf("Invoice #%d is paid.", n.InvoiceID)})
	}

	return messages, nil
}
```

<a name="what-the-channel-sends"></a>
## What the channel sends

| Route | Request | Authorization |
| --- | --- | --- |
| Webhook | `POST <DISCORD_API_URL>/webhooks/<id>/<token>` | None |
| Channel | `POST <DISCORD_API_URL>/channels/<id>/messages` | `Bot <DISCORD_BOT_TOKEN>` |
| User | `POST <DISCORD_API_URL>/users/@me/channels` with `{"recipient_id": "<user id>"}`, then the message to the direct message channel in Discord's reply, as a channel route does | `Bot <DISCORD_BOT_TOKEN>` |

The JSON body has `content` when the message has text, `embeds` when it has any, `tts` when it is set, `allowed_mentions`, and for webhooks `username` and `avatar_url` when set. For example, the message in [Adding a Discord message](#adding-a-discord-message) to a webhook sends:

```json
{
    "content": "Invoice #42 is paid.",
    "username": "Billing",
    "embeds": [{
        "type": "rich",
        "title": "Invoice paid",
        "url": "https://example.com/invoices/42",
        "color": 3066993,
        "fields": [{ "name": "Amount", "value": "$1,200.00", "inline": true }]
    }],
    "allowed_mentions": { "parse": ["users", "roles", "everyone"], "roles": [], "users": [], "replied_user": true }
}
```

Requests go through Laravel's HTTP client with each URL's path, which can hold a webhook's token, left out of traces, debug logs, and errors. Each request may take 10 seconds.
