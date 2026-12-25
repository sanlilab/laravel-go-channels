# fcm

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channel for [Laravel Go](https://laravel.com/go) that sends push notifications to Android, iOS, and web apps through Firebase Cloud Messaging's HTTP v1 API.

## Installation

```shell
go get github.com/sanlilab/laravel-go-channels/fcm
```

List the package in `bootstrap/app.go`:

```go
Packages: []laravel.Package{fcm.New()},
```

Then set `FCM_CREDENTIALS` to the path of the service account key file from the Firebase console, or rely on Google's application default credentials.

## Example

A device returns its registration token, and a notification adds an `fcm.Message` to its `Channels`:

```go
func (d *Device) FCMRoute() fcm.Route {
	return fcm.Route{Token: d.FCMToken}
}

func (n InvoicePaid) Messages(ctx context.Context, device *models.Device) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			fcm.Message{
				Notification: &fcm.Notification{Title: "Invoice paid", Body: fmt.Sprintf("Invoice #%d is paid.", n.InvoiceID)},
				Data:         map[string]string{"invoice_id": strconv.FormatInt(n.InvoiceID, 10)},
				Android:      &fcm.AndroidConfig{Priority: fcm.High},
			},
		},
	}, nil
}
```

Before anything is sent or queued, `Validate` rejects messages FCM would refuse, such as a reserved data key or a payload over 4,096 bytes, with a `*fcm.InvalidMessageError`. Errors that can't succeed when sent again, such as a stale token's `404 UNREGISTERED`, report `Permanent()`, so queued deliveries stop retrying them. The private key and access tokens never appear in `%v` output, logs, or errors.

## Library

The channel gets OAuth 2.0 access tokens with [`golang.org/x/oauth2/google`](https://pkg.go.dev/golang.org/x/oauth2/google) v0.38.0, maintained by the Go team. It reads service account keys and Google's application default credentials (`GOOGLE_APPLICATION_CREDENTIALS`, `gcloud`, and the metadata server on Google Cloud), and caches each token until it expires. The channel hands it Laravel's HTTP client, so token requests share the application's tracing, logging, and `httpclienttest` fakes.

The FCM request itself is one JSON `POST`, which the channel sends with Laravel's HTTP client rather than through the Firebase Admin SDK (`firebase.google.com/go/v4`). The SDK would bring Firestore, Realtime Database, and Auth clients with it, and its own HTTP client, which Laravel's fakes can't see. v0.38.0 is the newest `x/oauth2` release at least two weeks old.

## Documentation

The guides cover every option, error, and limit. They ship inside the module, in its `docs/` directory, so the copy in your module cache matches the version in your `go.mod`.

- [Installation and Configuration](docs/installation.md): variables, credentials, and the project.
- [Writing Messages](docs/sending.md): notification and data messages, the limits, and the request.
- [Platform Options](docs/platforms.md): Android, Apple, and web app options.
- [Routing Notifications](docs/routing.md): registration tokens, many devices per user, topics, and conditions.
- [Failures and Errors](docs/errors.md): each error, FCM's refusals, stale tokens, and queued retries.
- [Testing](docs/testing.md): the notification fake and faking Google and FCM.

## Agent skill

The module also ships an [Agent Skill](https://agentskills.io) that points coding agents at the guides for your installed version and lists the rules they most often get wrong. Install it into your application with:

```shell
npx skills add sanlilab/laravel-go-channels --skill fcm
```

## License

MIT
