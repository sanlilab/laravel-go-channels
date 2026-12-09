# Installation and Configuration

- [Introduction](#introduction)
- [Installation](#installation)
- [Configuration](#configuration)
- [Webhooks or a bot](#webhooks-or-a-bot)
    - [Creating a webhook](#creating-a-webhook)
    - [Creating a bot](#creating-a-bot)
- [A proxy in front of Discord](#a-proxy-in-front-of-discord)
- [Changing settings in code](#changing-settings-in-code)

<a name="introduction"></a>
## Introduction

The `discord` package adds a Discord notification channel to Laravel Go. It posts messages, with content and rich embeds, through incoming webhooks, or as a bot to channels and to users' direct messages. It builds its requests with the `rest` package of [`github.com/disgoorg/disgo`](https://github.com/disgoorg/disgo) and sends them through Laravel's HTTP client, and it keeps the library's types out of its own API.

The channel sends notifications; it doesn't connect to Discord's gateway or receive events.

Laravel Go doesn't ship a Discord channel; its notifications guide uses Discord only as an example of a package channel. Read that guide's Package channels section first.

<a name="installation"></a>
## Installation

Add the module to your application:

```shell
go get github.com/sanlilab/laravel-go-channels/discord
```

Then list the package in `bootstrap/app.go`:

```go
import "github.com/sanlilab/laravel-go-channels/discord"

Packages: []laravel.Package{discord.New()},
```

The package reads its [configuration](#configuration) and registers the `discord` notification channel. A notification uses the channel by adding a `discord.Message` to its `Channels`, as [Writing Messages](sending.md) shows.

<a name="configuration"></a>
## Configuration

The package reads these environment variables into `discord.Config`:

| Variable | Field | Means | Default |
| --- | --- | --- | --- |
| `DISCORD_BOT_TOKEN` | `BotToken` | The bot token that posts to channel and user routes | None |
| `DISCORD_WEBHOOK_URL` | `WebhookURL` | The webhook that a `discord.Route{Configured: true}` posts to, such as your operations channel | None |
| `DISCORD_API_URL` | `APIURL` | The base URL of Discord's API, or of a [proxy](#a-proxy-in-front-of-discord) in front of it | `https://discord.com/api/v10` |
| None | `Timeout` | How long one request to Discord may take | 10 seconds |

Webhook routes need neither variable. The application refuses to start when `DISCORD_API_URL` isn't an `http` or `https` URL, or when `DISCORD_WEBHOOK_URL` is set but isn't a [webhook URL](routing.md#webhooks).

The bot token and webhook URLs are secrets: a webhook URL's last segment is the webhook's token. `discord.Config`, `discord.Route`, and the package print `[redacted]` in their place with `%v`, `%+v`, `%s`, and `%#v`, and errors don't contain them.

<a name="webhooks-or-a-bot"></a>
## Webhooks or a bot

| | Incoming webhook | Bot |
| --- | --- | --- |
| Setup | A URL per channel, created in the channel's settings | One application with a bot user, invited to each server |
| Configuration | The URL, on the route or in `DISCORD_WEBHOOK_URL` | `DISCORD_BOT_TOKEN`, and a channel or user ID on the route |
| Posts as | Any name and avatar the message sets | The bot's own name and avatar |
| Fits | One or a few channels, such as each team pasting its own webhook URL | Many channels in servers where the bot is a member, and direct messages to users who share a server with it |

<a name="creating-a-webhook"></a>
### Creating a webhook

In Discord, open the channel's settings, choose Integrations, then Webhooks, and create a webhook. Copy its URL, which looks like `https://discord.com/api/webhooks/<id>/<token>`, into `DISCORD_WEBHOOK_URL` or onto a [route](routing.md#webhooks).

<a name="creating-a-bot"></a>
### Creating a bot

Create an application in the [Discord developer portal](https://discord.com/developers/applications), add a bot to it, and copy the bot's token into `DISCORD_BOT_TOKEN`. Invite the bot to each server with the `bot` scope and the Send Messages and Embed Links permissions. The bot needs no gateway intents, since the channel only sends.

<a name="a-proxy-in-front-of-discord"></a>
### A proxy in front of Discord

When several processes share one bot, a proxy such as `twilight-http-proxy` can keep them inside Discord's rate limits. Point the channel at it with `DISCORD_API_URL`, including the API version:

```shell
DISCORD_API_URL="http://discord-proxy:3000/api/v10"
```

Webhook routes go there too: the channel reads the webhook's ID and token from its URL and posts to `<DISCORD_API_URL>/webhooks/<id>/<token>`, never to the URL's own host. The same variable points the channel at a local test server in [tests](testing.md#a-local-discord-api).

<a name="changing-settings-in-code"></a>
### Changing settings in code

`discord.New` takes functions that change the settings after the package reads them from the environment:

```go
Packages: []laravel.Package{
	discord.New(func(cfg *discord.Config) {
		cfg.Timeout = 30 * time.Second
	}),
},
```

Keep the token and webhook URLs in the environment, not in code.
