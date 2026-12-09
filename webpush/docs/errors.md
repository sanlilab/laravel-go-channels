# Failures and Errors

- [Introduction](#introduction)
- [Finding a Web Push error](#finding-a-web-push-error)
- [Errors](#errors)
- [Deleting gone subscriptions](#deleting-gone-subscriptions)
- [Queued deliveries](#queued-deliveries)
- [What errors never contain](#what-errors-never-contain)

<a name="introduction"></a>
## Introduction

Some failures happen before anything is sent, such as a missing private key or a payload over 3,993 bytes. Others come from the push service, such as a subscription that ended. Every error the channel returns that sending again can't fix has a `Permanent() bool` method that reports true, so a queued delivery stops at the first attempt.

<a name="finding-a-web-push-error"></a>
## Finding a Web Push error

`notification.Send` wraps the channel's error, so find it with `errors.As` or `errors.Is`:

```go
var rejected *webpush.RejectedError
if errors.As(err, &rejected) && rejected.Gone() {
	// Delete the subscription...
}
```

<a name="errors"></a>
## Errors

| Error | When | Permanent | What to do |
| --- | --- | --- | --- |
| `webpush.ErrMissingPrivateKey` | A send without `WEBPUSH_VAPID_PRIVATE_KEY` | Yes | Set the variable |
| `webpush.ErrMissingSubject` | A send without `WEBPUSH_SUBJECT` | Yes | Set it to a `mailto:` or `https:` URL |
| `*webpush.InvalidMessageError` | The message breaks a [limit](sending.md#limits-checked-before-sending). Nothing was sent | Yes | Fix the message. `Problems` lists each problem |
| `*webpush.InvalidSubscriptionError` | The endpoint isn't an `http` or `https` URL, `p256dh` isn't a P-256 public key, or `auth` isn't 16 bytes. `Problem` says which, without quoting the keys | Yes | Delete the subscription; the browser sent something broken |
| `*webpush.RejectedError` | The push service answered with an error status. `Status` is the status and `Body` the start of its reply | For 4xx statuses other than 408, 409, and 429 | When `Gone` reports true, [delete the subscription](#deleting-gone-subscriptions). A `403` usually means the subscription belongs to another VAPID key. A `413` means the body was too large. A `429` or `5xx` may succeed later |
| Any other error | The push service couldn't be reached or didn't answer in time | No | Retry later. A [queued delivery](#queued-deliveries) retries on its own |

Bad keys, a subject that isn't a URL, and a negative `WEBPUSH_TTL` never reach a send: the application refuses to start, as [Checks at startup](installation.md#checks-at-startup) lists.

<a name="deleting-gone-subscriptions"></a>
## Deleting gone subscriptions

A subscription ends when the user unsubscribes, blocks notifications, or clears the site's data. The push service then answers `404` or `410`, which `Gone` reports, and every later message to it fails the same way, so delete it. Send with `notification.Send` rather than `notification.Queue` so your code sees the error, and run that code from a queued job of your own (see the framework's `queues.md` guide) when the request shouldn't wait for the push service:

```go
func notify(ctx context.Context, subscription *models.PushSubscription, deployID int64) error {
	err := notification.Send(ctx, notifications.DeployFinished{DeployID: deployID}, subscription)

	var rejected *webpush.RejectedError
	var invalid *webpush.InvalidSubscriptionError
	if errors.As(err, &rejected) && rejected.Gone() || errors.As(err, &invalid) {
		return model.Delete(ctx, subscription)
	}

	return err
}
```

`notification.Send` stops at the first message that fails, so when you handle errors, send to one subscription at a time, as `notify` does.

<a name="queued-deliveries"></a>
## Queued deliveries

`notification.Queue` sends each Web Push message from its own job. Laravel gives that job three attempts, 10 seconds and then 60 seconds apart. An error whose `Permanent` method reports true fails the job at once, without another attempt, so a gone subscription fails once and lands in your failed jobs. Rate limits, server errors, and connection failures are tried again.

A queued send can't tell your code which subscription failed, so a queued message to a gone subscription doesn't delete it. When you need to delete gone subscriptions, send as [Deleting gone subscriptions](#deleting-gone-subscriptions) shows.

Messages that break a limit never reach the queue: `Queue` runs `Validate` before it dispatches the job, and returns the `*webpush.InvalidMessageError` right away.

<a name="what-errors-never-contain"></a>
## What errors never contain

Errors, logs, and `%v` output never contain the VAPID private key, a subscription's keys, or its endpoint's path. Key errors name only what kind of problem a key has. The channel sends with Laravel's HTTP client set to leave the endpoint's path out of errors, traces, and debug logs, so a printed error names the push service's host but not the subscription. Keep it that way in your own code: don't log stored endpoints or keys, and treat them as personal data.
