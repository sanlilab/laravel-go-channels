# Routing Notifications

- [Introduction](#introduction)
- [Routes](#routes)
- [Devices](#devices)
    - [One user, many devices](#one-user-many-devices)
- [Topics and conditions](#topics-and-conditions)
- [Queued messages](#queued-messages)

<a name="introduction"></a>
## Introduction

A notifiable says where it receives FCM messages by implementing `fcm.Notifiable`, whose `FCMRoute` method returns an `fcm.Route`, or the zero `Route` to skip FCM for that notifiable.

<a name="routes"></a>
## Routes

Set exactly one field of an `fcm.Route`:

| Field | Sends to |
| --- | --- |
| `Token` | One app instance, by the registration token the Firebase SDK gave it |
| `Topic` | Every app instance subscribed to the topic, such as `deploys` |
| `Condition` | The app instances whose topics match the condition, such as `'deploys' in topics && 'production' in topics` |

A route that sets more than one fails with `fcm.ErrInvalidRoute`. A `Route`'s `String` method, which `%v` and `%#v` use too, prints `[redacted]` in place of a registration token, since it identifies a person's device.

<a name="devices"></a>
## Devices

The Firebase SDK in your app gives each installation a registration token. Send it to your server when the app starts and whenever the SDK refreshes it, and store it, such as in a `devices` table:

```go
// models/device.go
func (d *Device) FCMRoute() fcm.Route {
	return fcm.Route{Token: d.FCMToken}
}
```

A device whose token is empty gets no FCM message, and the notification's other channels still go out.

<a name="one-user-many-devices"></a>
### One user, many devices

A route names one device, and a user often has several: a phone, a tablet, a browser. Make the device the notifiable, and notify every device of the user with `notification.SendAll` or `notification.QueueAll`:

```go
devices, err := model.Query[models.Device]().Where("user_id", "=", user.ID).Get(r)
if err != nil {
	return err
}

err = notification.QueueAll(r, notifications.InvoicePaid{InvoiceID: invoice.ID}, devices)
```

Queue them, so each device succeeds or fails on its own, or send to one device at a time when you need to [delete stale tokens](errors.md#stale-tokens).

<a name="topics-and-conditions"></a>
## Topics and conditions

A topic reaches every app instance subscribed to it, with one message. Your app subscribes with the Firebase SDK. To send to a topic without a model, pass `notification.Routes` with an `fcm.Route` under `"fcm"`:

```go
everyone := notification.Routes{"fcm": fcm.Route{Topic: "deploys"}}

err := notification.Send(ctx, notifications.DeployFinished{DeployID: 42}, everyone)
```

A condition combines topics with `&&`, `||`, and `!`, and FCM allows up to five topics in one condition.

<a name="queued-messages"></a>
## Queued messages

When you queue a notification, each job stores its route and message as JSON, encrypted with the application key, so the worker can send them later. A token route stores the registration token in the encrypted payload.

The channel is named `fcm`, and queued jobs find it by that name. The name doesn't change between versions, so jobs already in the queue keep running after you upgrade. An application can't install a second channel named `fcm` alongside this one.
