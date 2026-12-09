---
name: telegram
description: Sends Telegram notifications from a Laravel Go application with the github.com/sanlilab/laravel-go-channels/telegram package (a bot posting to chats, groups, and channels). Use when adding or changing a notification that puts a `telegram.Message` in its Channels, building a message with HTML, MarkdownV2, or inline keyboard buttons, implementing `TelegramRoute`, storing Telegram chat IDs, setting `TELEGRAM_BOT_TOKEN`, or testing Telegram notifications.
---

# Telegram notifications with the telegram package

## Read the installed guides first

The module ships Markdown guides for the exact version in the application's `go.mod`. From the application's root, print their directory with this skill's script, then read the guide for your task before writing code. Never guess this package's API.

```sh
sh .agents/skills/telegram/scripts/docs-path.sh
```

Adjust the path if the skill is installed elsewhere, such as `.claude/skills/`. `<docs>/documentation.md` lists every guide.

| Task | Guide |
| --- | --- |
| Install, `TELEGRAM_*` variables, creating a bot | `installation.md` |
| Build a `telegram.Message`, parse modes, escaping, keyboards, limits, send or queue | `sending.md` |
| `TelegramRoute`, `telegram.Route`, per-route bot tokens, finding chat IDs | `routing.md` |
| `RejectedError`, `ChatMigratedError`, `InvalidMessageError`, retries | `errors.md` |
| Tests | `testing.md` |

Notifications themselves are the framework's: read its `notifications.md` (Package channels) and `testing.md` guides in the `go.laravel.com` module.

## Rules

- List `telegram.New()` in `Packages` in `bootstrap/app.go`. Configure the channel through `TELEGRAM_BOT_TOKEN` and `TELEGRAM_API_URL`, or a function passed to `telegram.New`.
- A notifiable implements `TelegramRoute() telegram.Route`, such as `telegram.Route{ChatID: *u.TelegramChatID}`. The zero `Route` skips the channel. Set `ChatID` or `Username`, never both.
- Add the message to `notification.Messages.Channels`. The channel sends text only. Don't look for photo, document, or poll support.
- With `telegram.HTML`, escape inserted values with `html.EscapeString`; with `telegram.MarkdownV2`, with `telegram.EscapeMarkdownV2`. Unescaped text fails with `can't parse entities`. Prefer HTML.
- Keep text within 4,096 characters, markup included, and callback data within 1 to 64 bytes. Each button sets exactly one of `URL` and `CallbackData`.
- Errors that can't succeed when sent again report `Permanent() == true`, so a queued delivery stops at once. To act on a refusal, such as clearing a blocked user's chat ID, send with `notification.Send`, one user at a time, from your own job, and inspect the error with `errors.As`.
- Never log, print, or hard-code a bot token, and store per-route tokens encrypted.
- Test with `notificationtest.New` and `s.Message[telegram.Message]()`. To test the request, use `httpclienttest` or point `TELEGRAM_API_URL` at an `httptest.Server`. Tests never call `api.telegram.org`.
