# laravel-go-channels

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channels for [Laravel Go](https://laravel.com/go):

| Package | Sends to | Built on |
| --- | --- | --- |
| [`telegram`](telegram) | Telegram chats, through a bot | [`github.com/go-telegram/bot`](https://github.com/go-telegram/bot) |
| [`discord`](discord) | Discord webhooks, channels, and direct messages | [`github.com/disgoorg/disgo`](https://github.com/disgoorg/disgo) (`rest`) |
| [`fcm`](fcm) | Android, iOS, and web apps through Firebase Cloud Messaging (HTTP v1) | [`golang.org/x/oauth2/google`](https://pkg.go.dev/golang.org/x/oauth2/google) |
| [`webpush`](webpush) | Browsers, with Web Push and VAPID | Go's `crypto/ecdh`, `crypto/hkdf`, AES-GCM, and `crypto/ecdsa` |

Each package's README says why it builds on its library, and its `docs/` directory holds its guides.

Each channel is its own Go module, so an application downloads only the channels it uses:

```shell
go get github.com/sanlilab/laravel-go-channels/telegram
```

Each channel is a `laravel.Package` that registers its notification channel. Register it in `bootstrap/app.go`:

```go
Packages: []laravel.Package{telegram.New()},
```

Every channel sends through Laravel's HTTP client, so its requests appear in your traces and `httpclienttest` fakes them. Each message type has a `Validate` method that rejects what the provider would refuse, and errors that can't succeed when sent again report `Permanent()`, so queued deliveries stop retrying them.

## Agent skills

Each package ships an [Agent Skill](https://agentskills.io) that points coding agents at the guides for your installed version:

```shell
npx skills add sanlilab/laravel-go-channels --skill telegram
```

## Development

Each package is its own Go module. To work across them, create an uncommitted workspace with `go work init ./*/`. `sh scripts/check.sh` runs `gofmt`, `go vet`, and `go test` in every module, as CI does.

Release a package with a prefixed tag, such as `telegram/v0.1.0`.
