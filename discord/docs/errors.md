# Failures and Errors

- [Introduction](#introduction)
- [Finding a Discord error](#finding-a-discord-error)
- [Errors](#errors)
- [Refusals from Discord](#refusals-from-discord)
- [Queued deliveries](#queued-deliveries)
    - [Acting on a refusal](#acting-on-a-refusal)
- [What errors never contain](#what-errors-never-contain)

<a name="introduction"></a>
## Introduction

Some failures happen before anything is sent, such as content over 2,000 characters or a missing bot token. Others come from Discord, such as a deleted webhook. Every error the channel returns that sending again can't fix has a `Permanent() bool` method that reports true, so a queued delivery stops at the first attempt, and your code can tell a deleted webhook from an outage.

<a name="finding-a-discord-error"></a>
## Finding a Discord error

`notification.Send` wraps the channel's error, so find it with `errors.As` or `errors.Is`:

```go
const unknownWebhook = 10015

var rejected *discord.RejectedError
if errors.As(err, &rejected) && rejected.Code == unknownWebhook {
	// Clear the team's webhook URL...
}

if errors.Is(err, discord.ErrMissingBotToken) {
	// Set DISCORD_BOT_TOKEN...
}
```

<a name="errors"></a>
## Errors

| Error | When | Permanent | What to do |
| --- | --- | --- | --- |
| `discord.ErrMissingBotToken` | A channel or user route was sent without `DISCORD_BOT_TOKEN` | Yes | Set the variable, or use a webhook route |
| `discord.ErrMissingWebhookURL` | A `Configured` route was sent without `DISCORD_WEBHOOK_URL` | Yes | Set the variable |
| `discord.ErrInvalidWebhookURL` | A webhook URL doesn't end in `/webhooks/<id>/<token>` with a numeric ID other than 0 | Yes | Fix the stored URL. [Check it when it's saved](routing.md#webhooks) |
| `discord.ErrInvalidRoute` | The route sets more than one destination | Yes | Set one field |
| `*discord.InvalidMessageError` | The message breaks a [limit](sending.md#limits-checked-before-sending). Nothing was sent | Yes | Fix the message. `Problems` lists each problem |
| `*discord.RejectedError` | Discord answered with an error status. `Status` is the HTTP status, `Code` Discord's JSON error code, and `Message` its reason | For 4xx statuses other than 408, 409, and 429 | See [Refusals from Discord](#refusals-from-discord) |
| Any other error | Discord couldn't be reached or didn't answer in 10 seconds | No | Retry later. A [queued delivery](#queued-deliveries) retries on its own |

<a name="refusals-from-discord"></a>
## Refusals from Discord

The refusals you'll meet most:

| `Status` | `Code` | `Message` | Means |
| --- | --- | --- | --- |
| `404` | `10015` | `Unknown Webhook` | The webhook was deleted, or its URL is wrong. Every later message to it fails too |
| `404` | `10003` | `Unknown Channel` | The channel was deleted, or the ID is wrong |
| `403` | `50001` | `Missing Access` | The bot can't see the channel, or isn't in its server |
| `403` | `50013` | `Missing Permissions` | The bot can see the channel but can't send messages or embed links there |
| `403` | `50007` | `Cannot send messages to this user` | A [user route](routing.md#direct-messages)'s user shares no server with the bot, doesn't accept direct messages from that server's members, or blocked the bot |
| `400` | `50035` | `Invalid Form Body` | Discord rejected a field, such as an image URL that isn't `http` or `https` |
| `401` | `0` | `401: Unauthorized` | `DISCORD_BOT_TOKEN` is wrong or was revoked. Webhook routes don't use it and keep working |
| `429` | `0` | `You are being rate limited.` | The route's rate limit is exhausted. `RetryAfter` is how long Discord asked to wait. Not permanent |
| `5xx` | `0` | The reply's body | Discord had an outage. Not permanent |

A user route makes two requests, and Discord can refuse either: opening the direct message channel, or posting to it. Both fail with a `*discord.RejectedError`, and when opening fails, nothing is posted.

The channel doesn't wait out rate limits itself: a `429` fails the send, and a queued delivery tries again 10 and then 60 seconds later. If you send many messages to one channel at once, queue them.

A deleted webhook or channel stays deleted. When a send fails with `Unknown Webhook` or `Unknown Channel` for a route a user configured, clear the stored URL or ID and tell the user, so later notifications skip Discord for them instead of failing. Code `50007` lasts until the user changes their privacy settings or shares a server with the bot again, so turn off Discord notifications for that user and let them turn the setting back on.

<a name="queued-deliveries"></a>
## Queued deliveries

`notification.Queue` sends each Discord message from its own job. Laravel gives that job three attempts, 10 seconds and then 60 seconds apart. An error whose `Permanent` method reports true fails the job at once, without another attempt, so a deleted webhook fails once and lands in your failed jobs. Rate limits, server errors, and connection failures are tried again.

Messages that break a limit never reach the queue: `Queue` runs `Validate` before it dispatches the job, and returns the `*discord.InvalidMessageError` right away.

`notification.Send` stops at the first message that fails, so when you send to many notifiables and want each one to succeed or fail on its own, queue the notification, or send to one notifiable at a time.

<a name="acting-on-a-refusal"></a>
### Acting on a refusal

A queued send can't tell your code which route Discord refused. When you need to act on a refusal, such as clearing a deleted webhook's URL, send with `notification.Send` so your code sees the error. Run that code from a queued job of your own (see the framework's `queues.md` guide) when the request shouldn't wait for Discord:

```go
func notify(ctx context.Context, team *models.Team, invoiceID int64) error {
	err := notification.Send(ctx, notifications.InvoicePaid{InvoiceID: invoiceID}, team)

	var rejected *discord.RejectedError
	if errors.As(err, &rejected) && (rejected.Code == 10015 || rejected.Code == 10003) {
		// Clear the team's webhook URL or channel ID, and tell the team...
		return nil
	}

	return err
}
```

<a name="what-errors-never-contain"></a>
## What errors never contain

Errors, logs, and `%v` output never contain the bot token or a webhook URL. The channel sends with Laravel's HTTP client set to leave the URL's path, which holds a webhook's token, out of errors, traces, and debug logs, drops the request URL from network errors, and turns off the Discord library's own logging. Keep it that way in your own code: don't log `DISCORD_BOT_TOKEN` or a stored webhook URL.
