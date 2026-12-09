# Browser Subscriptions

- [Introduction](#introduction)
- [Sharing the public key](#sharing-the-public-key)
- [Subscribing the browser](#subscribing-the-browser)
- [Storing the subscription](#storing-the-subscription)
- [The service worker](#the-service-worker)
- [Unsubscribing](#unsubscribing)
- [When a subscription ends](#when-a-subscription-ends)

<a name="introduction"></a>
## Introduction

Web Push needs code in three places. Your frontend asks the browser for a push subscription and sends it to your application. Your application stores the subscription and sends notifications to it through the `webpush` channel. A service worker, a script the browser runs even when your site isn't open, receives each message and displays it.

A subscription lives as long as the browser keeps it. It ends when the user unsubscribes, blocks notifications, or clears the site's data, and the push service then answers `404` or `410` to messages for it. Your application deletes the subscription when that happens.

<a name="sharing-the-public-key"></a>
## Sharing the public key

The browser needs your VAPID public key to subscribe. It's not a secret, so render it into the page, share it as an Inertia prop, or serve it from a route. `webpush.From(r).PublicKey()` returns it, derived from the private key when `WEBPUSH_VAPID_PUBLIC_KEY` isn't set:

```go
func ShowPushKey(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"key": webpush.From(r).PublicKey()})
}
```

Never send `WEBPUSH_VAPID_PRIVATE_KEY` to the browser.

<a name="subscribing-the-browser"></a>
## Subscribing the browser

In your frontend, register the service worker, ask for permission, subscribe with the public key, and post the subscription to your application. Browsers only show the permission prompt after a user action, so run this from a click handler, such as on an "Enable notifications" button:

```js
async function enablePushNotifications(publicKey) {
    const registration = await navigator.serviceWorker.register('/sw.js');

    if ((await Notification.requestPermission()) !== 'granted') {
        return;
    }

    const subscription = await registration.pushManager.subscribe({
        userVisibleOnly: true,
        applicationServerKey: urlBase64ToUint8Array(publicKey),
    });

    await fetch('/push-subscriptions', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
            'X-CSRF-TOKEN': document.querySelector('meta[name="csrf-token"]').content,
        },
        body: JSON.stringify(subscription.toJSON()),
    });
}

function urlBase64ToUint8Array(base64) {
    const padded = (base64 + '='.repeat((4 - (base64.length % 4)) % 4))
        .replace(/-/g, '+')
        .replace(/_/g, '/');

    return Uint8Array.from(atob(padded), (character) => character.charCodeAt(0));
}
```

`userVisibleOnly: true` promises that every message shows a notification, which Chrome requires. The `X-CSRF-TOKEN` header passes the framework's CSRF protection for `fetch` requests; see the framework's `csrf.md` guide.

The service worker's URL decides which pages it controls. Serve `sw.js` from your site's root, such as `public/sw.js`, so it controls every page.

<a name="storing-the-subscription"></a>
## Storing the subscription

The posted JSON has an `endpoint` and a `keys` object with `p256dh` and `auth`, which is exactly the shape of `webpush.Subscription`, so decode the body into one and store the three values for the logged-in user:

```go
func StorePushSubscription(r *web.Request) *web.Response {
	subscription, err := r.JSON[webpush.Subscription]()
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if !strings.HasPrefix(subscription.Endpoint, "https://") {
		return web.Abort(http.StatusUnprocessableEntity)
	}

	// Save the endpoint and keys for the logged-in user, replacing any row with the same endpoint...

	return web.NoContent()
}
```

Store one row per endpoint, with a unique index on the endpoint, and replace the row when the same endpoint arrives again. A user who subscribes in two browsers has two rows; [One user, many browsers](routing.md#one-user-many-browsers) shows how to notify all of them.

The endpoint comes from the browser, and your server posts to it for every message, so a user can make your server send requests to any URL they submit. Accept only `https://` endpoints, as the handler above does; push services always use HTTPS. When your servers can reach internal services, also check the endpoint's host against the push services you support, such as `fcm.googleapis.com` (Chrome), `updates.push.services.mozilla.com` (Firefox), `web.push.apple.com` (Safari), and hosts ending in `.notify.windows.com` (Edge). The channel itself checks only that the endpoint is an `http` or `https` URL, and fails with a `*webpush.InvalidSubscriptionError` when it isn't; it doesn't check the host.

<a name="the-service-worker"></a>
## The service worker

The service worker receives each message as a `push` event and must show a notification for it. Because the [payload](sending.md#the-payload) uses the Notification API's option names, the whole payload can be the notification's options:

```js
// public/sw.js
self.addEventListener('push', (event) => {
    const payload = event.data.json();

    event.waitUntil(self.registration.showNotification(payload.title, payload));
});

self.addEventListener('notificationclick', (event) => {
    event.notification.close();

    const url = event.notification.data?.url ?? '/';

    if (event.action === 'archive') {
        return;
    }

    event.waitUntil(self.clients.openWindow(url));
});
```

`event.notification.data` is the message's `Data`, so `data.url` is the `"url"` you set there. `event.action` is the `Action` of the button the user clicked, or an empty string when they clicked the notification itself.

<a name="unsubscribing"></a>
## Unsubscribing

To let a user turn notifications off, unsubscribe in the browser and delete the stored row:

```js
async function disablePushNotifications() {
    const registration = await navigator.serviceWorker.ready;
    const subscription = await registration.pushManager.getSubscription();

    if (!subscription) {
        return;
    }

    await fetch('/push-subscriptions', {
        method: 'DELETE',
        headers: {
            'Content-Type': 'application/json',
            'X-CSRF-TOKEN': document.querySelector('meta[name="csrf-token"]').content,
        },
        body: JSON.stringify({ endpoint: subscription.endpoint }),
    });

    await subscription.unsubscribe();
}
```

<a name="when-a-subscription-ends"></a>
## When a subscription ends

Browsers don't tell your application when a subscription ends. The push service does, the next time you send to it: it answers `404` or `410`, and the send fails with a `*webpush.RejectedError` whose `Gone` method reports true. Delete the subscription then, because every later message to it fails the same way. [Deleting gone subscriptions](errors.md#deleting-gone-subscriptions) shows how.

A subscription created with a different VAPID public key is refused as well, with a `*webpush.RejectedError`, usually `403`. After you [replace the key pair](installation.md#generating-vapid-keys), have each browser subscribe again.
