# laravel-go-channels

Community notification channels for Laravel Go (`go.laravel.com`, 0.x).

- `telegram`: Telegram chats, through a bot.
- `discord`: Discord webhooks, channels, and direct messages. Check first whether Laravel Go ships its own; the docs use Discord as their package-channel example.
- `fcm`: Firebase Cloud Messaging (HTTP v1).
- `webpush`: Web Push with VAPID (RFC 8291, RFC 8292).

## Layout

- One Go module per package, in its own top-level directory: `github.com/sanlilab/<repo>/<package>`. No `go.mod` at the root.
- Release a package with a prefixed tag: `<package>/vX.Y.Z`. Before 1.0, a minor bump may break.
- For local work across modules, use an uncommitted `go.work` (`go work init ./*/`). It is in `.gitignore`.
- The minimum Go version equals Laravel Go's, currently 1.27.

## Read before writing code

- Framework docs: https://laravel.com/go/docs (0.x). Source: https://github.com/laravel/go, read from the module cache of the version in `go.mod`.
- Never guess a framework API from PHP Laravel, Laravel for Rust, or another Go framework. Read the docs, then the framework source.

## Shape: it should feel like a first-party Laravel package

- Each package is a `laravel.Package`: a type with `Register(app *laravel.Registrar) error`, built by `New()`.
- Follow the package guide's naming: prefix routes, commands, seeders, feature flags, and service types with the package name; views use `<package>::`; migrations live in a `migrations` package with an `All` variable.
- Small public API with domain names. Keep internals in `internal/`. Do not leak the wrapped library's types unless that is the point.
- Tests live in `<package>_test`; shared helpers in `helpers_test.go` or `internal/testapp`.
- Start with the docs' `packages`, `notifications` (package channels), `queues`, and `testing` guides.
- Each channel is a `notification.NewChannel(name, Notifiable.<Route>, send)` registered with `app.NotificationChannels`. The message type's `Validate() error` rejects what the provider would refuse; errors the provider will always refuse report `Permanent() bool` true.

## Rules

- Each package builds on a popular, maintained Go library instead of reimplementing what it does. Pin exact versions at least two weeks old.
- Secrets (tokens, keys, webhook URLs) never reach logs, error messages, or `%v` output.
- Comments only for a non-obvious *why*.
- Each package ships its guides in `docs/` and an agent skill in `skills/<package>/`. A change to a public item, a limit, an error, or a variable changes the guide that documents it in the same commit.

## Done means

`gofmt`, `go vet`, and `go test ./...` pass in every module you touched.

## Git

Small logical commits. No attribution trailers. Never push or publish. The maintainer does.

## Tests

Assert the exact request each channel sends against a local `httptest.Server`, and that `Validate` rejects invalid messages. Use the framework's notification fakes for app-level tests. No network calls.
