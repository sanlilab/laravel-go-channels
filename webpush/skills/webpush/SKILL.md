---
name: webpush
description: Sends browser push notifications from a Laravel Go application with Web Push and VAPID using the github.com/sanlilab/laravel-go-channels/webpush package. Use when adding or changing a notification that puts a `webpush.Message` in its Channels, subscribing browsers, writing the service worker, storing push subscriptions, implementing `WebPushSubscription`, setting `WEBPUSH_*` variables or VAPID keys, deleting gone subscriptions, or testing Web Push notifications.
---

# Web Push notifications with the webpush package

## Read the installed guides first

The module ships Markdown guides for the exact version in the application's `go.mod`. From the application's root, print their directory with this skill's script, then read the guide for your task before writing code. Never guess this package's API.

```sh
sh .agents/skills/webpush/scripts/docs-path.sh
```

Adjust the path if the skill is installed elsewhere, such as `.claude/skills/`. `<docs>/documentation.md` lists every guide.

| Task | Guide |
| --- | --- |
| Install, `WEBPUSH_*` variables, generating VAPID keys | `installation.md` |
| Frontend subscription, storing it, the service worker, unsubscribing | `subscriptions.md` |
| Build a `webpush.Message`, actions, data, TTL, urgency, topic, limits | `sending.md` |
| `WebPushSubscription`, `webpush.Subscription`, many browsers per user | `routing.md` |
| `RejectedError.Gone`, invalid subscriptions, retries | `errors.md` |
| Tests | `testing.md` |

Notifications themselves are the framework's: read its `notifications.md` (Package channels) and `testing.md` guides in the `go.laravel.com` module.

## Rules

- List `webpush.New()` in `Packages` in `bootstrap/app.go`. Set `WEBPUSH_VAPID_PRIVATE_KEY` and `WEBPUSH_SUBJECT`; generate keys with `npx web-push generate-vapid-keys`. Never change the key pair casually: every subscription is bound to it.
- Give the browser `webpush.From(r).PublicKey()`, never the private key.
- Decode the browser's posted subscription into `webpush.Subscription`, accept only `https://` endpoints, and store one row per endpoint.
- Make the subscription the notifiable (`WebPushSubscription() webpush.Subscription`) and notify a user's subscriptions with `notification.QueueAll`.
- The service worker must show a notification for every push; pass the payload to `showNotification(payload.title, payload)`. Put the click URL in `Data["url"]`.
- Keep the payload within 3,993 bytes of JSON, set a `Tag` with `Renotify`, and keep `Topic` within 32 URL-safe base64 characters.
- Errors that can't succeed when sent again report `Permanent() == true`. Delete a subscription when `errors.As(err, &rejected)` and `rejected.Gone()`, sending with `notification.Send` one subscription at a time from your own job.
- Never log the private key, endpoints, or subscription keys.
- Test with `notificationtest.New` and `s.Message[webpush.Message]()`, and check the browser's JSON with `Payload()`. Tests never call a real push service.
