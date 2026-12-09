---
name: fcm
description: Sends push notifications to Android, iOS, and web apps from a Laravel Go application through Firebase Cloud Messaging (HTTP v1) with the github.com/sanlilab/laravel-go-channels/fcm package. Use when adding or changing a notification that puts an `fcm.Message` in its Channels, setting Android, APNs, or web push options, implementing `FCMRoute`, storing registration tokens or topics, setting `FCM_CREDENTIALS`, handling stale tokens, or testing FCM notifications.
---

# FCM notifications with the fcm package

## Read the installed guides first

The module ships Markdown guides for the exact version in the application's `go.mod`. From the application's root, print their directory with this skill's script, then read the guide for your task before writing code. Never guess this package's API.

```sh
sh .agents/skills/fcm/scripts/docs-path.sh
```

Adjust the path if the skill is installed elsewhere, such as `.claude/skills/`. `<docs>/documentation.md` lists every guide.

| Task | Guide |
| --- | --- |
| Install, `FCM_*` variables, service account key, default credentials | `installation.md` |
| Build an `fcm.Message`, notification or data messages, limits, send or queue | `sending.md` |
| `Android`, `APNS`, and `Webpush` options | `platforms.md` |
| `FCMRoute`, tokens, topics, conditions, many devices per user | `routing.md` |
| `RejectedError`, stale tokens, credential errors, retries | `errors.md` |
| Tests | `testing.md` |

Notifications themselves are the framework's: read its `notifications.md` (Package channels) and `testing.md` guides in the `go.laravel.com` module.

## Rules

- List `fcm.New()` in `Packages` in `bootstrap/app.go`. Set `FCM_CREDENTIALS` to a service account key file path, or rely on Google's application default credentials; set `FCM_PROJECT_ID` when the credentials name no project.
- A notifiable implements `FCMRoute() fcm.Route` and sets exactly one of `Token`, `Topic`, and `Condition`. The zero `Route` skips the channel. Make the device the notifiable, and notify a user's devices with `notification.QueueAll`.
- `Notification`, `Android`, `APNS`, and `Webpush` are pointers; `Data` values are strings. Don't use the reserved data keys `from`, `notification`, `message_type`, or keys starting with `google` or `gcm`.
- Keep the message within 4,096 bytes of JSON, Android colors in `#rrggbb` form, and web push links on `https://`.
- Errors that can't succeed when sent again report `Permanent() == true`, so a queued delivery stops at once. To delete stale tokens, send with `notification.Send`, one device at a time, from your own job, and delete when `errors.As(err, &rejected)` and `rejected.Unregistered()`.
- Never log or commit the key file, and treat registration tokens as personal data.
- Test with `notificationtest.New` and `s.Message[fcm.Message]()`. To test the requests, fake `oauth2.googleapis.com/token` and `fcm.googleapis.com/*` with `httpclienttest`, using a throwaway key file. Tests never call Google.
