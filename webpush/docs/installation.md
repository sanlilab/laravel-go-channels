# Installation and Configuration

- [Introduction](#introduction)
- [Installation](#installation)
- [Configuration](#configuration)
    - [Generating VAPID keys](#generating-vapid-keys)
    - [Checks at startup](#checks-at-startup)
    - [Changing settings in code](#changing-settings-in-code)

<a name="introduction"></a>
## Introduction

The `webpush` package adds a Web Push notification channel to Laravel Go. It sends notifications to browsers through their push services (RFC 8030), encrypting each message for the browser's subscription (RFC 8291) and identifying your application with VAPID (RFC 8292). It needs no Firebase project or other third-party account.

It builds on Go's standard library: `crypto/ecdh`, `crypto/hkdf`, and AES-GCM encrypt each message, and `crypto/ecdsa` signs the VAPID token. Requests go through Laravel's HTTP client.

Web Push also needs code in your frontend and a service worker; [Browser Subscriptions](subscriptions.md) walks through both.

<a name="installation"></a>
## Installation

Add the module to your application:

```shell
go get github.com/sanlilab/laravel-go-channels/webpush
```

Then list the package in `bootstrap/app.go`:

```go
import "github.com/sanlilab/laravel-go-channels/webpush"

Packages: []laravel.Package{webpush.New()},
```

The package reads its [configuration](#configuration), checks the keys, and registers the `webpush` notification channel.

<a name="configuration"></a>
## Configuration

The package reads these environment variables into `webpush.Config`:

| Variable | Field | Means | Default |
| --- | --- | --- | --- |
| `WEBPUSH_VAPID_PUBLIC_KEY` | `PublicKey` | The VAPID public key that browsers subscribe with | Derived from the private key |
| `WEBPUSH_VAPID_PRIVATE_KEY` | `PrivateKey` | The VAPID private key that signs every request | None |
| `WEBPUSH_SUBJECT` | `Subject` | A `mailto:` or `https:` URL push services can contact about your messages | None |
| `WEBPUSH_TTL` | `TTL` | Seconds a push service keeps a message for an offline browser, when the message sets no TTL | `2419200` (28 days) |
| None | `Timeout` | How long one request to a push service may take | 10 seconds |

The private key is a secret. `webpush.Config` and the package print `[redacted]` in its place with `%v`, `%+v`, `%s`, and `%#v`, and errors never quote it. The public key isn't a secret: browsers need it to subscribe.

<a name="generating-vapid-keys"></a>
### Generating VAPID keys

Generate one key pair per application and keep it. The `web-push` npm package prints a pair in the format the channel reads, URL-safe base64:

```shell
npx web-push generate-vapid-keys
```

Put the printed keys in `.env`, with a subject that reaches you:

```shell
WEBPUSH_VAPID_PUBLIC_KEY="<the public key>"
WEBPUSH_VAPID_PRIVATE_KEY="<the private key>"
WEBPUSH_SUBJECT="mailto:ops@example.com"
```

Every browser subscription is bound to the public key it was created with. If you replace the key pair, push services refuse messages to the existing subscriptions, and each browser has to subscribe again.

<a name="checks-at-startup"></a>
### Checks at startup

The application refuses to start when:

- `WEBPUSH_VAPID_PRIVATE_KEY` is set but isn't URL-safe base64, doesn't decode to 32 bytes, or isn't a valid P-256 private key;
- `WEBPUSH_VAPID_PUBLIC_KEY` is set but doesn't belong to the private key, so browsers subscribed with it would refuse every message;
- `WEBPUSH_SUBJECT` is set but isn't a `mailto:` or `https:` URL;
- `WEBPUSH_TTL` is negative.

It starts without `WEBPUSH_VAPID_PRIVATE_KEY` or `WEBPUSH_SUBJECT`, so environments that never send push notifications need neither. A send without them fails with `webpush.ErrMissingPrivateKey` or `webpush.ErrMissingSubject`.

<a name="changing-settings-in-code"></a>
### Changing settings in code

`webpush.New` takes functions that change the settings after the package reads them from the environment:

```go
Packages: []laravel.Package{
	webpush.New(func(cfg *webpush.Config) {
		cfg.TTL = 24 * time.Hour
	}),
},
```

Keep the private key in the environment, not in code.
