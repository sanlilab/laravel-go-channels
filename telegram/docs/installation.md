# Installation and Configuration

- [Introduction](#introduction)
- [Installation](#installation)
- [Configuration](#configuration)
    - [Creating a bot](#creating-a-bot)
    - [A self-hosted Bot API server](#a-self-hosted-bot-api-server)
    - [Changing settings in code](#changing-settings-in-code)

<a name="introduction"></a>
## Introduction

The `telegram` package adds a Telegram notification channel to Laravel Go. It sends text messages, with optional formatting and inline keyboard buttons, to Telegram chats through a bot. It builds its requests with [`github.com/go-telegram/bot`](https://github.com/go-telegram/bot) and sends them through Laravel's HTTP client, and it keeps the library's types out of its own API.

The channel sends notifications; it doesn't receive updates or answer button presses. A bot that reacts to callback buttons needs a webhook or a polling loop of its own.

The channel plugs into Laravel's notifications. Read the framework's `notifications.md` guide first, especially its Package channels section.

<a name="installation"></a>
## Installation

Add the module to your application:

```shell
go get github.com/sanlilab/laravel-go-channels/telegram
```

Then list the package in `bootstrap/app.go`:

```go
import "github.com/sanlilab/laravel-go-channels/telegram"

Packages: []laravel.Package{telegram.New()},
```

The package reads its [configuration](#configuration) and registers the `telegram` notification channel. A notification uses the channel by adding a `telegram.Message` to its `Channels`, as [Writing Messages](sending.md) shows.

<a name="configuration"></a>
## Configuration

The package reads these environment variables into `telegram.Config`:

| Variable | Field | Means | Default |
| --- | --- | --- | --- |
| `TELEGRAM_BOT_TOKEN` | `BotToken` | The bot token that `@BotFather` gave you | None |
| `TELEGRAM_API_URL` | `APIURL` | The Bot API's base URL, such as a self-hosted Bot API server | `https://api.telegram.org` |
| None | `Timeout` | How long one request to the Bot API may take | 10 seconds |

```shell
TELEGRAM_BOT_TOKEN="123456789:AAE..."
```

A [route](routing.md#sending-as-another-bot) can carry a token of its own, which it uses instead of `TELEGRAM_BOT_TOKEN`. A send with neither fails with `telegram.ErrMissingToken`.

The bot token is a secret. `telegram.Config`, `telegram.Route`, and the package print `[redacted]` in place of a token with `%v`, `%+v`, `%s`, and `%#v`, and errors don't contain it.

The application refuses to start when `TELEGRAM_API_URL` isn't an `http` or `https` URL, so a typo fails at deploy time rather than on the first send.

<a name="creating-a-bot"></a>
### Creating a bot

Telegram creates bots through its own bot, `@BotFather`. Send it `/newbot`, choose a name and a username, and it replies with the token. Set that token as `TELEGRAM_BOT_TOKEN`.

A bot can't start a conversation. It can message a user only after the user has opened a chat with the bot and pressed Start, and it can post in a group or channel only after someone adds it there, as an administrator for channels. [Routing Notifications](routing.md#finding-a-chat-id) describes how to find the chat ID to store.

<a name="a-self-hosted-bot-api-server"></a>
### A self-hosted Bot API server

If you run Telegram's Bot API server yourself, point the channel at it with `TELEGRAM_API_URL`:

```shell
TELEGRAM_API_URL="http://telegram-bot-api:8081"
```

The channel then posts to `<TELEGRAM_API_URL>/bot<token>/sendMessage`. The same variable points the channel at a local test server in [tests](testing.md#a-local-bot-api).

<a name="changing-settings-in-code"></a>
### Changing settings in code

`telegram.New` takes functions that change the settings after the package reads them from the environment. Every setting you don't change keeps its value from the environment:

```go
Packages: []laravel.Package{
	telegram.New(func(cfg *telegram.Config) {
		cfg.Timeout = 30 * time.Second
	}),
},
```

Keep the token itself in the environment, not in code.
