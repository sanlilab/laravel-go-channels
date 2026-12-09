# Routing Notifications

- [Introduction](#introduction)
- [Routes](#routes)
- [Implementing `telegram.Notifiable`](#implementing-notifiable)
- [Sending as another bot](#sending-as-another-bot)
- [On-demand notifications](#on-demand-notifications)
- [Finding a chat ID](#finding-a-chat-id)
- [Queued messages](#queued-messages)

<a name="introduction"></a>
## Introduction

A Telegram message goes to one chat. A notifiable, such as a `*models.User` or a `*models.Team`, says which chat receives its messages by implementing `telegram.Notifiable`, whose `TelegramRoute` method returns a `telegram.Route`, or the zero `Route` to skip Telegram for that notifiable.

<a name="routes"></a>
## Routes

A `telegram.Route` names the chat, and optionally the bot that sends to it:

| Field | Means |
| --- | --- |
| `ChatID` | A chat by its numeric ID: a user's private chat with the bot, a group, a supergroup, or a channel. Group IDs are negative, and supergroup and channel IDs start with `-100` |
| `Username` | A public channel or supergroup by its username, such as `@acme_status` |
| `Token` | The bot token that sends to the chat, instead of `TELEGRAM_BOT_TOKEN`. See [Sending as another bot](#sending-as-another-bot) |

Set either `ChatID` or `Username`, not both; a route with both fails with a permanent error.

```go
user := telegram.Route{ChatID: 123456789}
group := telegram.Route{ChatID: -1001234567890}
channel := telegram.Route{Username: "@acme_status"}
otherBot := telegram.Route{ChatID: 123456789, Token: "987654321:AAH..."}
```

A `Route`'s `String` method, which `%v` and `%#v` use too, prints the chat and `[redacted]` in place of a token.

<a name="implementing-notifiable"></a>
## Implementing `telegram.Notifiable`

Suppose your users table has a nullable `telegram_chat_id` column. `TelegramRoute` returns the zero `Route` for users who haven't connected Telegram:

```go
// models/user.go
func (u *User) TelegramRoute() telegram.Route {
	if u.TelegramChatID == nil {
		return telegram.Route{}
	}

	return telegram.Route{ChatID: *u.TelegramChatID}
}
```

When `TelegramRoute` returns the zero `Route`, the send skips Telegram for that notifiable without an error, and the notification's other channels still go out. A notification that adds a `telegram.Message` for a notifiable whose type doesn't implement `telegram.Notifiable` panics, since it built a message it can never deliver.

`TelegramRoute` can't fail or wait, so load what it needs onto the notifiable before you send.

<a name="sending-as-another-bot"></a>
## Sending as another bot

`TELEGRAM_BOT_TOKEN` is the default bot. When notifiables bring their own bots, such as teams that connect a bot to their channel, store each token and put it on the route:

```go
func (t *Team) TelegramRoute() telegram.Route {
	if t.TelegramChannel == nil {
		return telegram.Route{}
	}

	return telegram.Route{Username: *t.TelegramChannel, Token: t.TelegramBotToken}
}
```

An empty `Token` falls back to `TELEGRAM_BOT_TOKEN`. A token is a secret: store it encrypted, as the framework's `encryption.md` guide describes, and never log it.

<a name="on-demand-notifications"></a>
## On-demand notifications

To notify a chat that isn't one of your models, such as an operations channel, pass `notification.Routes` with a `telegram.Route` under `"telegram"`:

```go
ops := notification.Routes{"telegram": telegram.Route{Username: "@acme_ops"}}

err := notification.Send(ctx, notifications.ImportFinished{Rows: count}, ops)
```

<a name="finding-a-chat-id"></a>
## Finding a chat ID

Telegram gives your bot a chat's ID only when something happens in that chat, so the user has to act first. A common way to link a user's account:

1. Show the user a link to your bot with a one-time code, such as `https://t.me/acme_bot?start=3f9a1c`.
2. The user opens it and presses Start. Telegram sends your bot the message `/start 3f9a1c` from the user's chat.
3. Your bot's update handling (a webhook route or a `getUpdates` loop, which this package doesn't provide) looks up the code, and stores the message's `chat.id` on that user.

For a group or channel, add the bot to it; your bot then receives the chat's ID with the first update from there. A public channel can also be addressed by its username, as long as the bot is an administrator of the channel.

<a name="queued-messages"></a>
## Queued messages

When you queue a notification, each job stores its route and message as JSON, encrypted with the application key, so the worker can send them later. A route with a `Token` stores that token in the encrypted payload. Routes without a token store only the chat.

The channel is named `telegram`, and queued jobs find it by that name. The name doesn't change between versions, so jobs already in the queue keep running after you upgrade. An application can't install a second channel named `telegram` alongside this one.
