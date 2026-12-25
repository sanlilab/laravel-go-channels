# Writing Messages

- [Introduction](#introduction)
- [Adding a Web Push message to a notification](#adding-a-web-push-message)
- [Message options](#message-options)
    - [Actions](#actions)
    - [Data for the service worker](#data-for-the-service-worker)
    - [Delivery options](#delivery-options)
- [The payload](#the-payload)
- [Limits checked before sending](#limits-checked-before-sending)
- [Sending and queueing](#sending-and-queueing)
- [What the channel sends](#what-the-channel-sends)

<a name="introduction"></a>
## Introduction

A notification builds one `webpush.Message` for each notifiable that receives it. A message is what the browser shows, a title with optional text, images, and buttons, plus data for your service worker and a few options for the push service.

<a name="adding-a-web-push-message"></a>
## Adding a Web Push message to a notification

Add a `webpush.Message` to the `Channels` of the notification's `Messages`. Laravel finds the Web Push channel by the message's type:

```go
func (n DeployFinished) Messages(ctx context.Context, s *models.PushSubscription) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			webpush.Message{
				Title:   "Deploy finished",
				Body:    fmt.Sprintf("%s is live.", n.Server),
				Icon:    "/icons/deploy.png",
				Tag:     fmt.Sprintf("deploy-%d", n.DeployID),
				Actions: []webpush.Action{{Action: "logs", Title: "View logs"}},
				Data:    map[string]any{"url": fmt.Sprintf("/deploys/%d", n.DeployID)},
			},
		},
	}, nil
}
```

<a name="message-options"></a>
## Message options

These fields go to the browser, which passes them to `showNotification`:

| Field | Payload key | Effect |
| --- | --- | --- |
| `Title` | `title` | The notification's title. Required |
| `Body` | `body` | The notification's text |
| `Icon` | `icon` | The URL of the image beside the text |
| `Badge` | `badge` | The URL of a small monochrome image for the status bar on Android |
| `Image` | `image` | The URL of a large image in the notification |
| `Tag` | `tag` | Replaces a displayed notification with the same tag |
| `RequireInteraction` | `requireInteraction` | Keeps the notification until the user acts on it |
| `Silent` | `silent` | Shows the notification without a sound or vibration |
| `Renotify` | `renotify` | Alerts the user again when the notification replaces one with the same `Tag`. Needs a `Tag` |
| `Actions` | `actions` | [Buttons](#actions) on the notification |
| `Data` | `data` | [Data](#data-for-the-service-worker) for the service worker |

Browsers support these options unevenly; Safari, for example, ignores `Actions` and `Image`. Each browser shows what it supports and ignores the rest.

<a name="actions"></a>
### Actions

A `webpush.Action` is a button with an `Action` that names it to your service worker, a `Title`, and an optional `Icon` URL. Your service worker's `notificationclick` handler receives the clicked button's `Action` as `event.action`, as [the service worker](subscriptions.md#the-service-worker) shows. Most browsers show two buttons at most.

<a name="data-for-the-service-worker"></a>
### Data for the service worker

`Data` reaches the service worker as `event.notification.data`. The service worker in [Browser Subscriptions](subscriptions.md#the-service-worker) opens `data.url` on click, so set `"url"` to the page the notification is about. Keep `Data` small: send an ID and load the rest when the user clicks.

<a name="delivery-options"></a>
### Delivery options

These fields go to the push service as headers and never reach the browser:

- `TTL` sets how long the push service keeps the message while the browser is offline, in whole seconds. Zero sends `WEBPUSH_TTL`, 28 days by default.
- `Urgency` lets a browser on battery decide when to wake for the message: `webpush.VeryLow` for messages such as advertisements, `webpush.Low`, `webpush.Normal`, and `webpush.High` for messages such as incoming calls. Empty sends no `Urgency` header, which push services treat as `normal`.
- `Topic` makes the message replace an undelivered message with the same topic, so an offline browser receives only the latest one. A topic is at most 32 URL-safe base64 characters: `A` to `Z`, `a` to `z`, `0` to `9`, `-`, and `_`.

```go
message := webpush.Message{
	Title:   "Build 42 is running",
	Tag:     "build-status",
	Topic:   "build-status",
	Urgency: webpush.Low,
	TTL:     15 * time.Minute,
}
```

`Topic` replaces messages still waiting at the push service. `Tag` replaces a notification the browser already displays. Use both for a status that changes.

<a name="the-payload"></a>
## The payload

The browser receives the display fields as one JSON object, keyed as the Notification API's options. Fields you didn't set are left out. `Payload` returns that JSON, so you can check it in a test:

```go
payload, err := webpush.Message{Title: "Deploy finished", Tag: "deploy-42", Renotify: true}.Payload()
// payload is {"title":"Deploy finished","tag":"deploy-42","renotify":true}
```

`TTL`, `Urgency`, and `Topic` aren't part of the payload.

<a name="limits-checked-before-sending"></a>
## Limits checked before sending

`webpush.Message` has a `Validate` method, which Laravel calls on each message as the notification builds it, before anything is sent. This happens when you send, when you queue, and under the notification fake, so a message that a push service or a browser would refuse fails in the code that sends it, and in your tests. `Validate` rejects:

- a title that is empty or only whitespace;
- `Renotify` without a `Tag`, which browsers refuse;
- an action whose `Action` or `Title` is empty;
- an `Urgency` other than the four constants, or a negative `TTL`;
- a topic longer than 32 characters, or with a character outside URL-safe base64;
- a payload over 3,993 bytes of JSON.

A message that breaks any of these fails with a `*webpush.InvalidMessageError`, whose `Problems` lists every problem found.

The payload limit comes from the request body. Every push service accepts a body of 4,096 bytes (RFC 8030), and encryption adds 103 bytes to the payload: an 86-byte header, a 1-byte delimiter, and a 16-byte authentication tag. So 3,993 bytes is the largest payload that every push service delivers.

<a name="sending-and-queueing"></a>
## Sending and queueing

Send or queue the notification as the framework's `notifications.md` guide describes. `notification.Send` waits for the push service to accept the message. `notification.Queue` sends it from a queue worker:

```go
err := notification.Send(r, notifications.DeployFinished{DeployID: 42, Server: "forge-1"}, subscription)

err := notification.Queue(r, notifications.DeployFinished{DeployID: 42, Server: "forge-1"}, subscription)
```

A queued Web Push message is its own job, on the default queue connection and queue unless you call `notification.OnConnection` or `notification.OnQueue`. A push service accepting a message means it will try to deliver it, not that the browser showed it.

<a name="what-the-channel-sends"></a>
## What the channel sends

For each message, the channel posts the encrypted payload to the subscription's endpoint with these headers:

| Header | Value |
| --- | --- |
| `Authorization` | `vapid t=<JWT>, k=<public key>`. The JWT is signed with ES256 by the private key, for the endpoint's origin, with `sub` set to `WEBPUSH_SUBJECT`, and expires 12 hours after the send |
| `Content-Encoding` | `aes128gcm` |
| `Content-Type` | `application/octet-stream` |
| `TTL` | The message's `TTL`, or `WEBPUSH_TTL`, in seconds |
| `Urgency` | The message's `Urgency`, when set |
| `Topic` | The message's `Topic`, when set |

The body is one aes128gcm record (RFC 8188) of 4,096 bytes at most, encrypted with a new key and salt for every send. A `2xx` answer, usually `201 Created`, means the push service accepted the message. The request goes through Laravel's HTTP client, with the endpoint's path, which identifies the subscription, left out of traces, debug logs, and errors.
