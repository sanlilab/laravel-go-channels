# Changelog

Notable changes to `github.com/sanlilab/laravel-go-channels/webpush`. Releases are tagged `webpush/vX.Y.Z`. A `0.y.z` release bumps `y` for a breaking change and `z` otherwise.

## 0.1.0 (Unreleased)

- The `webpush` notification channel for Laravel Go 0.3: browser notifications encrypted with aes128gcm (RFC 8291) and signed with VAPID (RFC 8292), with actions, data, TTL, urgency, and topic, key checks at startup, and permanent errors for gone subscriptions.
