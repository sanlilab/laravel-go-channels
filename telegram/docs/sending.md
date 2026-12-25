# Writing Messages

- [Introduction](#introduction)
- [Adding a Telegram message to a notification](#adding-a-telegram-message)
- [Message options](#message-options)
- [Formatting](#formatting)
    - [HTML](#html)
    - [MarkdownV2](#markdownv2)
- [Inline keyboards](#inline-keyboards)
- [Limits checked before sending](#limits-checked-before-sending)
- [Sending and queueing](#sending-and-queueing)
- [Choosing channels per notifiable](#choosing-channels-per-notifiable)
- [What the channel sends](#what-the-channel-sends)

<a name="introduction"></a>
## Introduction

A notification builds one `telegram.Message` for each notifiable that receives it. A message is text, with an optional parse mode that formats it, optional rows of inline keyboard buttons, and a few delivery options. The channel sends it with the Bot API's `sendMessage` method to the notifiable's [route](routing.md).

The channel sends text messages only. Photos, documents, polls, and other message types aren't supported.

<a name="adding-a-telegram-message"></a>
## Adding a Telegram message to a notification

Add a `telegram.Message` to the `Channels` of the notification's `Messages`. Laravel finds the Telegram channel by the message's type:

```go
package notifications

import (
	"context"
	"fmt"

	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/telegram"

	"app/models"
)

type DeployFinished struct {
	DeployID  int64
	DeployURL string
}

func (n DeployFinished) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			telegram.Message{
				Text:      fmt.Sprintf("<b>Deploy #%d</b> finished.", n.DeployID),
				ParseMode: telegram.HTML,
				Keyboard:  [][]telegram.Button{{{Text: "Open", URL: n.DeployURL}}},
			},
		},
	}, nil
}
```

`Messages` receives no `ctx`, so build URLs, such as `DeployURL`, before you send the notification and give the notification a field for each.

<a name="message-options"></a>
## Message options

| Field | Sends | Effect |
| --- | --- | --- |
| `Text` | `text` | The message's text, at most 4,096 characters |
| `ParseMode: telegram.HTML` | `parse_mode: "HTML"` | Formats the text as [HTML](#html) |
| `ParseMode: telegram.MarkdownV2` | `parse_mode: "MarkdownV2"` | Formats the text as [MarkdownV2](#markdownv2) |
| `Keyboard` | `reply_markup.inline_keyboard` | Rows of [inline keyboard buttons](#inline-keyboards) |
| `Silent` | `disable_notification: true` | Delivers the message without a notification sound |
| `Protected` | `protect_content: true` | Keeps the message from being forwarded or saved |
| `HideLinkPreview` | `link_preview_options.is_disabled: true` | Hides the preview of the first link in the text |

The zero value of each field sends nothing, so a `telegram.Message{Text: "Done."}` is plain text with a link preview and a notification sound.

<a name="formatting"></a>
## Formatting

Without a parse mode, Telegram shows the text exactly as written. With one, Telegram reads markup in the text, and it refuses a message whose markup it can't parse: the send fails with a `*telegram.RejectedError` whose `Description` says `can't parse entities`. The channel doesn't escape anything for you, so escape every value you insert into formatted text.

<a name="html"></a>
### HTML

`telegram.HTML` formats the text with Telegram's HTML subset: `<b>`, `<i>`, `<u>`, `<s>`, `<a href="...">`, `<code>`, `<pre>`, `<blockquote>`, and a few more. Escape inserted values with `html.EscapeString` from the standard library:

```go
customer := "Smith & <Sons>"
message := telegram.Message{
	Text:      "<b>New order</b> from " + html.EscapeString(customer),
	ParseMode: telegram.HTML,
}
// message.Text is "<b>New order</b> from Smith &amp; &lt;Sons&gt;"
```

HTML is the easier parse mode to generate safely, because the standard library escapes it.

<a name="markdownv2"></a>
### MarkdownV2

`telegram.MarkdownV2` formats the text with Telegram's MarkdownV2: `*bold*`, `_italic_`, `__underline__`, `~strikethrough~`, `` `code` ``, and `[text](url)`. Every one of the characters ``_ * [ ] ( ) ~ ` > # + - = | { } . !`` that isn't markup, and the backslash itself, needs a backslash in front of it, including a `.` or `-` in a plain sentence. `telegram.EscapeMarkdownV2` adds them:

```go
message := telegram.Message{
	Text:      "*Deploy finished* on " + telegram.EscapeMarkdownV2("forge-1.example.com"),
	ParseMode: telegram.MarkdownV2,
}
// message.Text is `*Deploy finished* on forge\-1\.example\.com`
```

<a name="inline-keyboards"></a>
## Inline keyboards

`Keyboard` holds rows of buttons under the message, in order. A button either opens a URL or sends data back to your bot, so set exactly one of `URL` and `CallbackData`:

- `telegram.Button{Text: "Logs", URL: logsURL}` opens the URL. Telegram accepts `http`, `https`, and `tg://` URLs.
- `telegram.Button{Text: "Retry", CallbackData: "deploy:42:retry"}` sends the data, 1 to 64 bytes, to your bot as a callback query. Receiving callback queries is up to your bot's own update handling; this package doesn't receive updates.

```go
message := telegram.Message{
	Text: "Deploy #42 failed.",
	Keyboard: [][]telegram.Button{
		{{Text: "Logs", URL: "https://example.com/deploys/42/logs"}, {Text: "Diff", URL: "https://example.com/deploys/42/diff"}},
		{{Text: "Retry", CallbackData: "deploy:42:retry"}},
	},
}
```

A row with no buttons is left out of the request.

<a name="limits-checked-before-sending"></a>
## Limits checked before sending

`telegram.Message` has a `Validate` method, which Laravel calls on each message as the notification builds it, before anything is sent. This happens when you send, when you queue, and under the notification fake, so a message Telegram would refuse fails in the code that sends it, and in your tests. `Validate` rejects:

- text that is empty or only whitespace;
- text longer than 4,096 characters;
- a parse mode other than `telegram.HTML` and `telegram.MarkdownV2`;
- a button whose label is empty or only whitespace;
- a button with both a URL and callback data, or with neither;
- a URL button whose URL doesn't parse as a URL with a scheme;
- a callback button whose data is longer than 64 bytes.

A message that breaks any of these fails with a `*telegram.InvalidMessageError`, whose `Problems` lists every problem found, such as `button 1 in row 2: the callback data has 70 bytes; Telegram allows 1 to 64`. [Failures and Errors](errors.md) shows how to find it.

`Validate` counts the characters of `Text` as you wrote it, markup included, so a formatted message whose visible text fits might still fail it. It doesn't check that the markup parses; Telegram does that when it receives the message.

<a name="sending-and-queueing"></a>
## Sending and queueing

Send or queue the notification as the framework's `notifications.md` guide describes. `notification.Send` waits for Telegram to accept the message. `notification.Queue` sends it from a queue worker, so an HTTP response doesn't wait on Telegram:

```go
err := notification.Send(r, notifications.DeployFinished{DeployID: 42, DeployURL: url}, user)

err := notification.Queue(r, notifications.DeployFinished{DeployID: 42, DeployURL: url}, user)
```

A queued Telegram message is its own job, on the default queue connection and queue unless you call `notification.OnConnection` or `notification.OnQueue`. [Failures and Errors](errors.md#queued-deliveries) describes how the job retries.

<a name="choosing-channels-per-notifiable"></a>
## Choosing channels per notifiable

A notifiable receives the Telegram message whenever `Messages` adds one and its `TelegramRoute` returns a chat. To let users opt out, leave the message out of `Channels` for them:

```go
func (n DeployFinished) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	var messages notification.Messages
	if user.TelegramAlerts {
		messages.Channels = append(messages.Channels, telegram.Message{Text: fmt.Sprintf("Deploy #%d finished.", n.DeployID)})
	}

	return messages, nil
}
```

<a name="what-the-channel-sends"></a>
## What the channel sends

For each message, the channel posts one `multipart/form-data` request to `<TELEGRAM_API_URL>/bot<token>/sendMessage`, with the route's token or `TELEGRAM_BOT_TOKEN`. The form has `chat_id` and `text`, and only the options you set: `parse_mode`, `reply_markup`, `disable_notification`, `protect_content`, and `link_preview_options`. `reply_markup` and `link_preview_options` are JSON. For example, the message in [Adding a Telegram message](#adding-a-telegram-message) to chat `42` sends these fields:

| Field | Value |
| --- | --- |
| `chat_id` | `42` |
| `text` | `<b>Deploy #42</b> finished.` |
| `parse_mode` | `HTML` |
| `reply_markup` | `{"inline_keyboard":[[{"text":"Open","url":"https://example.com/deploys/42"}]]}` |

Telegram's `ok` reply means it accepted the message. The request goes through Laravel's HTTP client, so it appears in the application's traces and debug logs with the URL's path, which holds the token, left out.
