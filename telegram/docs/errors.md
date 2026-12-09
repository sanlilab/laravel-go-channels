# Failures and Errors

- [Introduction](#introduction)
- [Finding a Telegram error](#finding-a-telegram-error)
- [Errors](#errors)
- [Refusals from Telegram](#refusals-from-telegram)
- [Queued deliveries](#queued-deliveries)
    - [Acting on a refusal](#acting-on-a-refusal)
- [What errors never contain](#what-errors-never-contain)

<a name="introduction"></a>
## Introduction

Some failures happen before anything is sent, such as text over 4,096 characters or a missing bot token. Others come from Telegram, such as a chat the bot can't post in. Every error the channel returns that sending again can't fix has a `Permanent() bool` method that reports true, so a queued delivery stops at the first attempt, and your code can tell a user who blocked the bot from an outage.

<a name="finding-a-telegram-error"></a>
## Finding a Telegram error

`notification.Send` wraps the channel's error, so find it with `errors.As` or `errors.Is`:

```go
var rejected *telegram.RejectedError
if errors.As(err, &rejected) && strings.Contains(rejected.Description, "bot was blocked by the user") {
	// Clear the user's chat ID...
}

var invalid *telegram.InvalidMessageError
if errors.As(err, &invalid) {
	// invalid.Problems lists what's wrong with the message...
}
```

<a name="errors"></a>
## Errors

| Error | When | Permanent | What to do |
| --- | --- | --- | --- |
| `telegram.ErrMissingToken` | Neither the route nor `TELEGRAM_BOT_TOKEN` has a bot token | Yes | Set `TELEGRAM_BOT_TOKEN`, or give the route a [token](routing.md#sending-as-another-bot) |
| `*telegram.InvalidMessageError` | The message breaks a [limit](sending.md#limits-checked-before-sending). Nothing was sent | Yes | Fix the message. `Problems` lists each problem |
| `*telegram.RejectedError` | Telegram answered with an error. `Status` is its error code and `Description` its reason | For 4xx codes other than 408, 409, and 429 | See [Refusals from Telegram](#refusals-from-telegram) |
| `*telegram.ChatMigratedError` | The group became a supergroup, and `ChatID` is the supergroup's ID | Yes | Store `ChatID` in place of the old ID, and send to it |
| A route with both `ChatID` and `Username` | The route names two chats | Yes | Set one of them |
| Any other error | Telegram couldn't be reached, didn't answer in time, or answered with something other than the Bot API's JSON, such as a `502` page | No | Retry later. A [queued delivery](#queued-deliveries) retries on its own |

A `TELEGRAM_API_URL` that isn't a URL never reaches a send: the application refuses to start.

<a name="refusals-from-telegram"></a>
## Refusals from Telegram

`*telegram.RejectedError` carries Telegram's error code in `Status` and its description in `Description`. The ones you'll meet most:

| `Status` | `Description` contains | Means |
| --- | --- | --- |
| 400 | `Bad Request: chat not found` | The chat ID or username is wrong, or the bot was never in that chat |
| 403 | `Forbidden: bot was blocked by the user` | The user blocked the bot. Messages fail until they unblock it |
| 403 | `bot can't initiate conversation with a user` | The user never pressed Start in a chat with the bot |
| 403 | `Forbidden: bot was kicked from the channel chat`, or `from the supergroup chat` | Someone removed the bot from the chat |
| 400 | `need administrator rights in the channel chat` | The bot is in the channel, but not as an administrator |
| 400 | `can't parse entities` | The [formatted](sending.md#formatting) text has markup Telegram can't parse, usually a character that needed escaping |
| 401, 404 | `Unauthorized`, `Not Found` | The token is wrong or was revoked |
| 429 | `Too Many Requests: retry after 5` | The bot sent too fast. `RetryAfter` is how long Telegram asked it to wait. Not permanent |

A group that became a supergroup fails with `*telegram.ChatMigratedError` instead.

A refusal for one chat says nothing about the others. When a user blocks the bot, consider clearing their chat ID, so later notifications skip Telegram for them instead of failing.

Telegram limits how fast a bot sends, roughly one message per second to the same chat and 30 per second overall. Queue notifications, so the worker's [retries](#queued-deliveries) absorb short bursts.

<a name="queued-deliveries"></a>
## Queued deliveries

`notification.Queue` sends each Telegram message from its own job. Laravel gives that job three attempts, 10 seconds and then 60 seconds apart. An error whose `Permanent` method reports true fails the job at once, without another attempt, so a blocked bot or a migrated group fails once and lands in your failed jobs. Rate limits, server errors, and connection failures are tried again.

Messages that break a limit never reach the queue: `Queue` runs `Validate` before it dispatches the job, and returns the `*telegram.InvalidMessageError` right away.

`notification.Send` stops at the first message that fails, so when you send to many notifiables and want each one to succeed or fail on its own, queue the notification, or send to one notifiable at a time.

<a name="acting-on-a-refusal"></a>
### Acting on a refusal

A queued send can't tell your code which chat refused the message. When you need to act on a refusal, such as clearing the chat ID of a user who blocked the bot, send with `notification.Send` so your code sees the error. Run that code from a queued job of your own (see the framework's `queues.md` guide) when the request shouldn't wait for Telegram:

```go
func notify(ctx context.Context, user *models.User, deployID int64) error {
	err := notification.Send(ctx, notifications.DeployFinished{DeployID: deployID}, user)

	var rejected *telegram.RejectedError
	if errors.As(err, &rejected) && (strings.Contains(rejected.Description, "bot was blocked by the user") || strings.Contains(rejected.Description, "chat not found")) {
		// Clear the user's chat ID...
		return nil
	}

	var migrated *telegram.ChatMigratedError
	if errors.As(err, &migrated) {
		// Store migrated.ChatID for the user, then send again...
		return nil
	}

	return err
}
```

<a name="what-errors-never-contain"></a>
## What errors never contain

Errors, logs, and `%v` output never contain a bot token. The Bot API puts the token in the request's URL path, and the channel sends with Laravel's HTTP client set to leave the path out of errors, traces, and debug logs, so a printed error names Telegram's host but not the token. Keep it that way in your own code: don't log `TELEGRAM_BOT_TOKEN` or a stored per-route token.
