---
name: discord
description: Sends Discord notifications from a Laravel Go application with the github.com/sanlilab/laravel-go-channels/discord package (incoming webhooks, or a bot posting to channels and direct messages). Use when adding or changing a notification that puts a `discord.Message` in its Channels, building content or embeds, implementing `DiscordRoute`, storing webhook URLs or channel IDs, setting `DISCORD_*` variables, or testing Discord notifications.
---

# Discord notifications with the discord package

## Read the installed guides first

The module ships Markdown guides for the exact version in the application's `go.mod`. From the application's root, print their directory with this skill's script, then read the guide for your task before writing code. Never guess this package's API.

```sh
sh .agents/skills/discord/scripts/docs-path.sh
```

Adjust the path if the skill is installed elsewhere, such as `.claude/skills/`. `<docs>/documentation.md` lists every guide.

| Task | Guide |
| --- | --- |
| Install, `DISCORD_*` variables, webhooks or a bot | `installation.md` |
| Build a `discord.Message`, embeds, mentions, limits, send or queue | `sending.md` |
| `DiscordRoute`, `discord.Route`, webhook URLs, channel and user IDs | `routing.md` |
| `RejectedError` codes, `Err*` values, retries | `errors.md` |
| Tests | `testing.md` |

Notifications themselves are the framework's: read its `notifications.md` (Package channels) and `testing.md` guides in the `go.laravel.com` module. Laravel Go has no Discord channel of its own; its docs only use Discord as an example.

## Rules

- List `discord.New()` in `Packages` in `bootstrap/app.go`. Configure it through `DISCORD_BOT_TOKEN`, `DISCORD_WEBHOOK_URL`, and `DISCORD_API_URL`, or a function passed to `discord.New`.
- A notifiable implements `DiscordRoute() discord.Route` and sets exactly one of `Webhook`, `ChannelID`, `UserID`, and `Configured`. The zero `Route` skips the channel.
- `Username` and `AvatarURL` apply to webhook routes only; a bot posts as itself.
- Check a user's webhook URL with `discord.IsWebhookURL` when they save it.
- Mentions in `Content` ping. Put user-supplied text in an embed, or strip `@everyone`, `@here`, and `<@...>` first.
- Keep content within 2,000 characters, 10 embeds, 6,000 embed characters in all, and 25 fields per embed, with a name and a value in each field.
- Errors that can't succeed when sent again report `Permanent() == true`, so a queued delivery stops at once. A `429` is retried by the queue. To act on a refusal, such as clearing a deleted webhook (`Code == 10015`), send with `notification.Send` from your own job and inspect the error with `errors.As`.
- Webhook URLs and the bot token are secrets: never log them, and store webhook URLs encrypted.
- Test with `notificationtest.New` and `s.Message[discord.Message]()`. To test the request, use `httpclienttest` or point `DISCORD_API_URL` at an `httptest.Server`. Tests never call `discord.com`.
