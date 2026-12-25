# telegram

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channel for [Laravel Go](https://laravel.com/go) that sends notifications to Telegram chats through a bot.

## Installation

```shell
go get github.com/sanlilab/laravel-go-channels/telegram
```

List the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{telegram.New()},
```

Then set `TELEGRAM_BOT_TOKEN` to the token `@BotFather` gave your bot.

## Example

A notifiable returns the chat it receives messages in, and a notification adds a `telegram.Message` to its `Channels`:

```go
func (u *User) TelegramRoute() telegram.Route {
	if u.TelegramChatID == nil {
		return telegram.Route{}
	}

	return telegram.Route{ChatID: *u.TelegramChatID}
}

func (n DeployFinished) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			telegram.Message{
				Text:      fmt.Sprintf("<b>Deploy #%d</b> finished.", n.DeployID),
				ParseMode: telegram.HTML,
				Keyboard:  [][]telegram.Button{{{Text: "Open", URL: n.DeployURL}}},
				Silent:    true,
			},
		},
	}, nil
}
```

Before anything is sent or queued, `Validate` rejects messages Telegram would refuse, such as text over 4,096 characters or callback data over 64 bytes, with a `*telegram.InvalidMessageError`. Errors that can't succeed when sent again report `Permanent()`, so queued deliveries stop retrying them. The bot token never appears in `%v` output, logs, or errors.

## Library

The channel builds its `sendMessage` requests and reads Telegram's errors with [`github.com/go-telegram/bot`](https://github.com/go-telegram/bot) v1.31.0. It is the most used actively maintained Bot API client for Go (about 1,900 stars, releases every few weeks), has no dependencies of its own, keeps the full Bot API's types current, and reports Telegram's `migrate_to_chat_id` and `retry_after` as typed errors. It takes any HTTP client, so the channel hands it Laravel's: requests share the application's tracing, logging, and `httpclienttest` fakes, with the token-bearing URL path redacted. v1.31.0 is the newest release at least two weeks old.

## Documentation

The guides cover every option, error, and limit. They ship inside the module, in its `docs/` directory, so the copy in your module cache matches the version in your `go.mod`.

- [Installation and Configuration](docs/installation.md): variables, creating a bot, and a self-hosted Bot API server.
- [Writing Messages](docs/sending.md): every message option, HTML and MarkdownV2 with escaping, inline keyboards, and the limits.
- [Routing Notifications](docs/routing.md): chat IDs, usernames, per-route bot tokens, and finding a chat ID.
- [Failures and Errors](docs/errors.md): each error, Telegram's refusals, and queued retries.
- [Testing](docs/testing.md): the notification fake and faking the Bot API.

## Agent skill

The module also ships an [Agent Skill](https://agentskills.io) that points coding agents at the guides for your installed version and lists the rules they most often get wrong. Install it into your application with:

```shell
npx skills add sanlilab/laravel-go-channels --skill telegram
```

## License

MIT
