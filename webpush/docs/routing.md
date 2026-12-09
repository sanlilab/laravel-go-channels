# Routing Notifications

- [Introduction](#introduction)
- [Subscriptions](#subscriptions)
- [Implementing `webpush.Notifiable`](#implementing-notifiable)
- [One user, many browsers](#one-user-many-browsers)
- [Queued messages](#queued-messages)

<a name="introduction"></a>
## Introduction

A Web Push message goes to one browser subscription. A notifiable says which by implementing `webpush.Notifiable`, whose `WebPushSubscription` method returns a `webpush.Subscription`, or the zero `Subscription` to skip Web Push for that notifiable.

<a name="subscriptions"></a>
## Subscriptions

A `webpush.Subscription` has the browser's `Endpoint` and its `Keys`, `P256dh` and `Auth`, as [Browser Subscriptions](subscriptions.md#storing-the-subscription) stores them. Its JSON is the browser's `PushSubscription.toJSON()`, so a handler can decode the posted subscription straight into one.

A `Subscription`'s `String` method, which `%v` and `%#v` use too, prints only the endpoint's host, since anyone with the full endpoint can address the browser.

<a name="implementing-notifiable"></a>
## Implementing `webpush.Notifiable`

Suppose a `push_subscriptions` table has `endpoint`, `p256dh`, and `auth` columns:

```go
// models/push_subscription.go
func (s *PushSubscription) WebPushSubscription() webpush.Subscription {
	return webpush.Subscription{
		Endpoint: s.Endpoint,
		Keys:     webpush.Keys{P256dh: s.P256dh, Auth: s.Auth},
	}
}
```

A notifiable whose subscription is the zero value gets no Web Push message, and the notification's other channels still go out.

<a name="one-user-many-browsers"></a>
## One user, many browsers

A user who subscribes on a laptop and a phone has two subscriptions, and a route names one. Make the subscription the notifiable, and notify all of the user's subscriptions with `notification.QueueAll`:

```go
subscriptions, err := model.Query[models.PushSubscription]().Where("user_id", "=", user.ID).Get(r)
if err != nil {
	return err
}

err = notification.QueueAll(r, notifications.DeployFinished{DeployID: 42}, subscriptions)
```

Queue them, so each browser succeeds or fails on its own, or send to one subscription at a time when you need to [delete gone subscriptions](errors.md#deleting-gone-subscriptions).

<a name="queued-messages"></a>
## Queued messages

When you queue a notification, each job stores its subscription and message as JSON, encrypted with the application key, so the worker can send them later. The message keeps its `TTL`, `Urgency`, and `Topic`.

The channel is named `webpush`, and queued jobs find it by that name. The name doesn't change between versions, so jobs already in the queue keep running after you upgrade. An application can't install a second channel named `webpush` alongside this one.
