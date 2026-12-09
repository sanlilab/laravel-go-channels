# Failures and Errors

- [Introduction](#introduction)
- [Finding an FCM error](#finding-an-fcm-error)
- [Errors](#errors)
- [Refusals from FCM](#refusals-from-fcm)
    - [Stale tokens](#stale-tokens)
- [Queued deliveries](#queued-deliveries)
- [What errors never contain](#what-errors-never-contain)

<a name="introduction"></a>
## Introduction

Some failures happen before FCM answers, such as credentials that can't be found or a message over 4,096 bytes. Others come from FCM, such as a stale registration token. Every error the channel returns that sending again can't fix has a `Permanent() bool` method that reports true, so a queued delivery stops at the first attempt.

<a name="finding-an-fcm-error"></a>
## Finding an FCM error

`notification.Send` wraps the channel's error, so find it with `errors.As` or `errors.Is`:

```go
var rejected *fcm.RejectedError
if errors.As(err, &rejected) && rejected.Unregistered() {
	// Delete the device's token...
}
```

<a name="errors"></a>
## Errors

| Error | When | Permanent | What to do |
| --- | --- | --- | --- |
| `*fcm.CredentialsError` | `FCM_CREDENTIALS` isn't set, and Google's application default credentials couldn't be found or read | No | Set `FCM_CREDENTIALS`, or fix the default credentials, as [Credentials](installation.md#credentials) describes |
| `fcm.ErrMissingProject` | `FCM_PROJECT_ID` isn't set, and the default credentials name no project | Yes | Set `FCM_PROJECT_ID` |
| `*fcm.TokenError` | Google didn't issue an access token: it refused the key, such as a deleted or disabled one, or couldn't be reached | When Google refused the key with a 4xx status other than 408, 409, and 429 | Create a new key in the Firebase console, or retry later |
| `fcm.ErrInvalidRoute` | The route sets more than one of `Token`, `Topic`, and `Condition` | Yes | Set one field |
| `*fcm.InvalidMessageError` | The message breaks a [limit](sending.md#limits-checked-before-sending). Nothing was sent | Yes | Fix the message. `Problems` lists each problem |
| `*fcm.RejectedError` | FCM answered with a status outside `2xx` | For 4xx statuses other than 408, 409, and 429 | See [Refusals from FCM](#refusals-from-fcm) |
| Any other error | FCM couldn't be reached or didn't answer in time | No | Retry later. A [queued delivery](#queued-deliveries) retries on its own |

A key file that can't be read, isn't a service account key, or names no project without `FCM_PROJECT_ID` never reaches a send: the application refuses to start.

<a name="refusals-from-fcm"></a>
## Refusals from FCM

`*fcm.RejectedError` holds the response's `Status`, FCM's error `Code`, and its `Message`. `Code` is FCM's own code from the reply's details when it has one, and Google's status, such as `NOT_FOUND`, otherwise. The error wraps the HTTP client's `*httpclient.StatusError`, whose `Response` is FCM's full reply. The refusals you'll meet most:

| `Status` | `Code` | Means |
| --- | --- | --- |
| `400` | `INVALID_ARGUMENT` | The message or the token is malformed, such as a token that was never valid, or a field FCM rejects |
| `401` | `THIRD_PARTY_AUTH_ERROR` | Apple or the web push service refused your app's credentials that you uploaded to Firebase |
| `403` | `SENDER_ID_MISMATCH` | The token belongs to another Firebase project |
| `404` | `UNREGISTERED` | The token is no longer valid. [Delete it](#stale-tokens) |
| `429` | `QUOTA_EXCEEDED` | You're sending too fast to the project, a device, or a topic. Not permanent |
| `500`, `503` | `INTERNAL`, `UNAVAILABLE` | FCM had a problem. Not permanent |

<a name="stale-tokens"></a>
### Stale tokens

A registration token stops working when the user uninstalls the app, or the app hasn't connected for a long time. FCM then answers `404` with `UNREGISTERED`, which `Unregistered` reports, and every later message to the token fails the same way, so delete the token. Send with `notification.Send` rather than `notification.Queue` so your code sees the error, and run that code from a queued job of your own (see the framework's `queues.md` guide) when the request shouldn't wait for FCM:

```go
func notify(ctx context.Context, device *models.Device, invoiceID int64) error {
	err := notification.Send(ctx, notifications.InvoicePaid{InvoiceID: invoiceID}, device)

	var rejected *fcm.RejectedError
	if errors.As(err, &rejected) && rejected.Unregistered() {
		return model.Delete(ctx, device)
	}

	return err
}
```

`notification.Send` stops at the first message that fails, so when you handle errors, send to one device at a time, as `notify` does. A `400` for a token you stored can also mean the token was never valid; delete it too if your app sent garbage.

<a name="queued-deliveries"></a>
## Queued deliveries

`notification.Queue` sends each FCM message from its own job. Laravel gives that job three attempts, 10 seconds and then 60 seconds apart, and it decides from the error whether another attempt can help:

- An error whose `Permanent` method reports true fails the job at once, without another attempt. A stale token's `404` is one.
- A `429`, a `5xx`, no response, and a token request Google couldn't answer fail the attempt, so the job retries, and after the third failure it fails for good.

Jobs that fail for good land in your failed jobs. A queued send can't tell your code which device failed, so a queued message to a stale token doesn't delete it. When you need to delete stale tokens, send as [Stale tokens](#stale-tokens) shows.

Messages that break a limit never reach the queue: `Queue` runs `Validate` before it dispatches the job, and returns the `*fcm.InvalidMessageError` right away.

<a name="what-errors-never-contain"></a>
## What errors never contain

Errors, logs, and `%v` output never contain the service account's private key or an access token. A refusal's message names FCM's status and reason, and the wrapped `StatusError` names the request's URL, which holds only your project ID. Keep secrets out of your own code's logs too: don't log the key file's contents, and treat registration tokens as personal data.
