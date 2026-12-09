# laravel-go-channels

<a href="https://sanlilab.dev">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-dark.svg">
    <img alt="Made by SanliLab" src="https://raw.githubusercontent.com/sanlilab/assets/main/logo/made-by-sanlilab-light.svg" height="32">
  </picture>
</a>

Community notification channels for [Laravel Go](https://laravel.com/go):

- `telegram`: Telegram chats, through a bot
- `discord`: Discord webhooks, channels, and direct messages
- `fcm`: Android, iOS, and web apps through Firebase Cloud Messaging (HTTP v1)
- `webpush`: browsers, with Web Push and VAPID

Work in progress.

Each channel is its own Go module, so an application downloads only the channels it uses:

```shell
go get github.com/sanlilab/laravel-go-channels/telegram
```

Each channel is a `laravel.Package` that registers its notification channel. Register it in `bootstrap/app.go`:

```go
Packages: []laravel.Package{telegram.New()},
```
