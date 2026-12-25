# Writing Messages

- [Introduction](#introduction)
- [Adding an FCM message to a notification](#adding-an-fcm-message)
- [Notification and data messages](#notification-and-data-messages)
- [Message options](#message-options)
- [Limits checked before sending](#limits-checked-before-sending)
- [Sending and queueing](#sending-and-queueing)
- [Choosing channels per notifiable](#choosing-channels-per-notifiable)
- [What the channel sends](#what-the-channel-sends)

<a name="introduction"></a>
## Introduction

A notification builds one `fcm.Message` for each notifiable that receives it. The message is FCM's HTTP v1 `Message` resource without its target: a notification that every platform shows, data for your app, and [options for each platform](platforms.md). The channel adds the notifiable's [route](routing.md) as the target and sends it.

<a name="adding-an-fcm-message"></a>
## Adding an FCM message to a notification

Add an `fcm.Message` to the `Channels` of the notification's `Messages`. Laravel finds the FCM channel by the message's type:

```go
func (n InvoicePaid) Messages(ctx context.Context, device *models.Device) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			fcm.Message{
				Notification: &fcm.Notification{Title: "Invoice paid", Body: fmt.Sprintf("Invoice #%d is paid.", n.InvoiceID)},
				Data:         map[string]string{"invoice_id": strconv.FormatInt(n.InvoiceID, 10)},
				Android:      &fcm.AndroidConfig{Notification: &fcm.AndroidNotification{ChannelID: "billing"}},
			},
		},
	}, nil
}
```

<a name="notification-and-data-messages"></a>
## Notification and data messages

- A message with a `Notification` is a notification message. The device's system shows it, even when your app isn't running, and hands any `Data` to your app when the user taps it.
- A message with only `Data` is a data message. Nothing is shown; your app receives the data and decides what to do, such as refreshing a screen or showing a notification it builds itself. Data messages to a backgrounded app can be delayed or dropped by the operating system, so use them for work that can wait.

FCM takes data values as strings only, so convert numbers and booleans yourself.

<a name="message-options"></a>
## Message options

| Field | Sends | Effect |
| --- | --- | --- |
| `Notification.Title` | `notification.title` | The notification's title |
| `Notification.Body` | `notification.body` | The notification's text |
| `Notification.Image` | `notification.image` | An image to show with the notification, as an `https` URL |
| `Data` | `data` | Key and value strings your app receives |
| `Android` | `android` | [Android options](platforms.md#android) |
| `APNS` | `apns` | [Apple options](platforms.md#apple-devices) |
| `Webpush` | `webpush` | [Web app options](platforms.md#web-apps) |

<a name="limits-checked-before-sending"></a>
## Limits checked before sending

`fcm.Message` has a `Validate` method, which Laravel calls on each message as the notification builds it, before anything is sent. This happens when you send, when you queue, and under the notification fake, so a message FCM would refuse fails in the code that sends it, and in your tests. `Validate` rejects a message that:

- has no notification, no data, and no platform options;
- uses a reserved data key: `from`, `notification`, `message_type`, or any key starting with `google` or `gcm`;
- sets an Android priority other than `fcm.Normal` and `fcm.High`, or a negative TTL;
- sets an Android color that isn't in `#rrggbb` form;
- sets a web push link that isn't an `https://` URL;
- is over 4,096 bytes as JSON, without the route.

A message that breaks any of these fails with a `*fcm.InvalidMessageError`, whose `Problems` lists every problem found.

<a name="sending-and-queueing"></a>
## Sending and queueing

Send or queue the notification as the framework's `notifications.md` guide describes. `notification.Send` waits for FCM to accept the message. `notification.Queue` sends it from a queue worker:

```go
err := notification.Send(r, notifications.InvoicePaid{InvoiceID: 42}, device)

err := notification.Queue(r, notifications.InvoicePaid{InvoiceID: 42}, device)
```

A queued FCM message is its own job, on the default queue connection and queue unless you call `notification.OnConnection` or `notification.OnQueue`. FCM accepting a message means it will try to deliver it, not that the device received it.

<a name="choosing-channels-per-notifiable"></a>
## Choosing channels per notifiable

A notifiable receives the FCM message whenever `Messages` adds one and its `FCMRoute` returns a route. To let users opt out of push notifications, leave the message out of `Channels` for them:

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	var messages notification.Messages
	if user.PushAlerts {
		messages.Channels = append(messages.Channels, fcm.Message{Notification: &fcm.Notification{Title: "Invoice paid"}})
	}

	return messages, nil
}
```

<a name="what-the-channel-sends"></a>
## What the channel sends

For each message, the channel posts one JSON request to `<FCM_API_URL>/v1/projects/<project>/messages:send` with `Authorization: Bearer <access token>`. The body is `{"message": ...}`, holding the route's `token`, `topic`, or `condition`, and the message's fields that you set. For example, the message in [Adding an FCM message](#adding-an-fcm-message) to a device sends:

```json
{
    "message": {
        "token": "<registration token>",
        "notification": { "title": "Invoice paid", "body": "Invoice #42 is paid." },
        "data": { "invoice_id": "42" },
        "android": { "notification": { "channel_id": "billing" } }
    }
}
```

An answer in the `2xx` range means FCM accepted the message.
