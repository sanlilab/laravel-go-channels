// Package discord sends Laravel notifications to Discord, through incoming
// webhooks or a bot that posts to channels and direct messages.
//
// Install the package in bootstrap/app.go and add a [Message] to a
// notification's Channels:
//
//	Packages: []laravel.Package{discord.New()},
//
//	func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
//		return notification.Messages{
//			Channels: []any{discord.Message{Content: fmt.Sprintf("Invoice #%d is paid.", n.InvoiceID)}},
//		}, nil
//	}
//
// The recipient implements [Notifiable], whose DiscordRoute method returns the
// webhook, channel, or user that receives the message.
package discord

import (
	"cmp"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/disgoorg/disgo/rest"
	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the channel's settings.
//
// [Config.String] and %#v print the bot token and the webhook URL as
// [redacted].
type Config struct {
	// BotToken posts to channel and user routes. DISCORD_BOT_TOKEN sets it.
	BotToken string
	// WebhookURL is the webhook that a route with Configured set posts to,
	// such as an operations channel. DISCORD_WEBHOOK_URL sets it.
	WebhookURL string
	// APIURL is the base URL of Discord's API, or of a proxy in front of it.
	// DISCORD_API_URL sets it, and it is https://discord.com/api/v10 unless
	// set.
	APIURL string
	// Timeout limits each request to Discord. Zero means 10 seconds.
	Timeout time.Duration
}

// String returns a log-safe description of c with its secrets redacted.
func (c Config) String() string {
	return fmt.Sprintf("{BotToken:%s WebhookURL:%s APIURL:%s Timeout:%s}", redacted(c.BotToken), redacted(c.WebhookURL), c.APIURL, c.Timeout)
}

// GoString returns the same log-safe description as [Config.String] for %#v.
func (c Config) GoString() string {
	return "discord.Config" + c.String()
}

// Package is the Discord channel. Install it with laravel.Options.Packages.
type Package struct {
	configure []func(cfg *Config)
	cfg       Config
	rest      rest.Rest
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: configure}
}

// Register reads the settings and registers [Channel].
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		BotToken:   env.String("DISCORD_BOT_TOKEN", ""),
		WebhookURL: env.String("DISCORD_WEBHOOK_URL", ""),
		APIURL:     env.String("DISCORD_API_URL", "https://discord.com/api/v10"),
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	cfg.Timeout = cmp.Or(cfg.Timeout, 10*time.Second)
	if u, err := url.Parse(cfg.APIURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("DISCORD_API_URL must be an http or https URL, such as https://discord.com/api/v10")
	}
	if cfg.WebhookURL != "" && !IsWebhookURL(cfg.WebhookURL) {
		return fmt.Errorf("DISCORD_WEBHOOK_URL must be a webhook URL, such as https://discord.com/api/webhooks/<id>/<token>")
	}
	p.cfg = cfg
	// Discord's rate limits are left to the queue's retries, since a rate
	// limiter's goroutine would outlive the application. The library logs
	// request URLs, which hold webhook tokens, so it logs nowhere.
	p.rest = rest.New(rest.NewClient(cfg.BotToken,
		rest.WithURL(cfg.APIURL),
		rest.WithHTTPClient(&http.Client{Transport: laravelHTTP{httpclient.Timeout(cfg.Timeout).RedactURL()}}),
		rest.WithRateLimiter(rest.NewNoopRateLimiter()),
		rest.WithLogger(slog.New(slog.DiscardHandler)),
	))

	app.Services(p)
	app.NotificationChannels(Channel)

	return nil
}

// String keeps the package's secrets out of its %v output.
func (p *Package) String() string {
	return "discord.Package" + p.cfg.String()
}

func redacted(secret string) string {
	if secret == "" {
		return ""
	}

	return "[redacted]"
}
