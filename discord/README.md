# discord

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channel for [Laravel Go](https://laravel.com/go) that sends notifications to Discord through incoming webhooks, or as a bot to channels and direct messages. Laravel Go has no Discord channel of its own; its notifications guide uses Discord only as an example of a package channel.

## Installation

```shell
go get github.com/sanlilab/laravel-go-channels/discord
```

List the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{discord.New()},
```

Webhook routes need no configuration. For bot routes, set `DISCORD_BOT_TOKEN`; for a shared operations webhook, set `DISCORD_WEBHOOK_URL`.

## Example

A notifiable returns where it receives messages, and a notification adds a `discord.Message` to its `Channels`:

```go
func (t *Team) DiscordRoute() discord.Route {
	if t.DiscordWebhookURL == nil {
		return discord.Route{}
	}

	return discord.Route{Webhook: *t.DiscordWebhookURL}
}

func (n InvoicePaid) Messages(ctx context.Context, team *models.Team) (notification.Messages, error) {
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

Before anything is sent or queued, `Validate` rejects messages Discord would refuse, such as content over 2,000 characters or more than 10 embeds, with a `*discord.InvalidMessageError`. Errors that can't succeed when sent again, such as a deleted webhook, report `Permanent()`, so queued deliveries stop retrying them. The bot token and webhook URLs never appear in `%v` output, logs, or errors.

## Library

The channel builds its requests and reads Discord's errors with the `rest` package of [`github.com/disgoorg/disgo`](https://github.com/disgoorg/disgo) v0.20.0. disgo is actively maintained (commits this week, releases every few months, about 650 stars), keeps up with Discord's API v10, and splits its REST client from its gateway, so the channel uses only the REST part. Its `rest.Error` carries Discord's JSON error code, which `RejectedError.Code` exposes. It takes any `*http.Client`, so the channel hands it one that sends through Laravel's HTTP client, sharing the application's tracing, logging, and `httpclienttest` fakes, with webhook tokens redacted from URLs. The channel turns off disgo's rate limiter, whose goroutine would outlive the application, and its logging, which names webhook URLs; a `429` is left to the queue's retries.

[`github.com/bwmarrin/discordgo`](https://github.com/bwmarrin/discordgo) is more popular, but it has had no commit since February 2026 and no release since May 2025, and it is built around the gateway. Plain webhook HTTP wouldn't cover bot channels and direct messages, which the Laravel for Rust channel supports. v0.20.0 is the newest disgo release at least two weeks old.

## Documentation

The guides cover every option, error, and limit. They ship inside the module, in its `docs/` directory, so the copy in your module cache matches the version in your `go.mod`.

- [Installation and Configuration](docs/installation.md): variables, webhooks or a bot, and a proxy in front of Discord.
- [Writing Messages](docs/sending.md): content, embeds, fields, mentions, and the limits.
- [Routing Notifications](docs/routing.md): webhooks, channels, direct messages, and the configured webhook.
- [Failures and Errors](docs/errors.md): each error, Discord's refusals, and queued retries.
- [Testing](docs/testing.md): the notification fake and faking Discord.

## Agent skill

The module also ships an [Agent Skill](https://agentskills.io) that points coding agents at the guides for your installed version and lists the rules they most often get wrong. Install it into your application with:

```shell
npx skills add sanlilab/laravel-go-channels --skill discord
```

## License

MIT
