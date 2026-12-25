# webpush

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channel for [Laravel Go](https://laravel.com/go) that sends notifications to browsers with Web Push and VAPID (RFC 8030, RFC 8291, RFC 8292), without Firebase or any other account.

## Installation

```shell
go get github.com/sanlilab/laravel-go-channels/webpush
```

List the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{webpush.New()},
```

Then generate a VAPID key pair with `npx web-push generate-vapid-keys`, and set `WEBPUSH_VAPID_PUBLIC_KEY`, `WEBPUSH_VAPID_PRIVATE_KEY`, and `WEBPUSH_SUBJECT` (a `mailto:` or `https:` URL).

## Example

A stored subscription returns itself, and a notification adds a `webpush.Message` to its `Channels`:

```go
func (s *PushSubscription) WebPushSubscription() webpush.Subscription {
	return webpush.Subscription{Endpoint: s.Endpoint, Keys: webpush.Keys{P256dh: s.P256dh, Auth: s.Auth}}
}

func (n DeployFinished) Messages(ctx context.Context, s *models.PushSubscription) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			webpush.Message{
				Title:   "Deploy finished",
				Body:    "forge-1 is live.",
				Actions: []webpush.Action{{Action: "logs", Title: "View logs"}},
				Data:    map[string]any{"url": fmt.Sprintf("/deploys/%d", n.DeployID)},
				Urgency: webpush.High,
			},
		},
	}, nil
}
```

Before anything is sent or queued, `Validate` rejects messages a push service or browser would refuse, such as a payload over 3,993 bytes, with a `*webpush.InvalidMessageError`. A subscription that ended fails with a `*webpush.RejectedError` whose `Gone` reports true, and errors that can't succeed when sent again report `Permanent()`, so queued deliveries stop retrying them. The application refuses to start with a malformed private key or a public key that doesn't match it. The private key, endpoints, and subscription keys never appear in `%v` output, logs, or errors.

## Library

The channel encrypts and signs with Go's standard library: `crypto/ecdh` and `crypto/hkdf` derive the keys, `crypto/aes` with `crypto/cipher` GCM encrypts the aes128gcm record, and `crypto/ecdsa` signs the ES256 VAPID token. The encryption is checked byte for byte against RFC 8291's example. Requests go through Laravel's HTTP client.

[`github.com/SherClockHolmes/webpush-go`](https://github.com/SherClockHolmes/webpush-go) was the candidate library, but its newest release, v1.4.0 from January 2025, lacks fixes that have sat unreleased on its main branch since November 2025: a data race when one message goes to several subscriptions at once, the VAPID expiration it ignores, and a `golang-jwt` bump past CVE-2025-30204. It also sends with its own HTTP client, which Laravel's fakes and tracing can't see. The standard library has every primitive Web Push needs, so the channel uses it, as the Laravel for Rust channel uses its RustCrypto primitives.

## Documentation

The guides cover every option, error, and limit. They ship inside the module, in its `docs/` directory, so the copy in your module cache matches the version in your `go.mod`.

- [Installation and Configuration](docs/installation.md): variables, VAPID keys, and checks at startup.
- [Browser Subscriptions](docs/subscriptions.md): subscribing the browser, storing the subscription, and the service worker.
- [Writing Messages](docs/sending.md): every option, the payload, the limits, and the request.
- [Routing Notifications](docs/routing.md): subscriptions and many browsers per user.
- [Failures and Errors](docs/errors.md): each error, gone subscriptions, and queued retries.
- [Testing](docs/testing.md): the notification fake and faking the push service.

## Agent skill

The module also ships an [Agent Skill](https://agentskills.io) that points coding agents at the guides for your installed version and lists the rules they most often get wrong. Install it into your application with:

```shell
npx skills add sanlilab/laravel-go-channels --skill webpush
```

## License

MIT
