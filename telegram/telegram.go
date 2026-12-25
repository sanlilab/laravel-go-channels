// Package telegram sends Laravel notifications to Telegram chats through a
// bot.
//
// Install the package in bootstrap/app.go, set TELEGRAM_BOT_TOKEN, and add a
// [Message] to a notification's Channels:
//
//	Packages: []laravel.Package{telegram.New()},
//
//	func (n DeployFinished) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
//		return notification.Messages{
//			Channels: []any{telegram.Message{Text: fmt.Sprintf("Deploy #%d finished.", n.DeployID)}},
//		}, nil
//	}
//
// The recipient implements [Notifiable], whose TelegramRoute method returns the
// chat that receives the message.
package telegram

import (
	"cmp"
	"fmt"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
)

// Config is the channel's settings.
//
// [Config.String] and %#v print the bot token as [redacted].
type Config struct {
	// BotToken sends every message whose route has no token of its own.
	// TELEGRAM_BOT_TOKEN sets it.
	BotToken string
	// APIURL is the Bot API's base URL, such as a self-hosted Bot API
	// server. TELEGRAM_API_URL sets it, and it is https://api.telegram.org
	// unless set.
	APIURL string
	// Timeout limits each request to the Bot API. Zero means 10 seconds.
	Timeout time.Duration
}

// String returns a log-safe description of c with the bot token redacted.
func (c Config) String() string {
	return fmt.Sprintf("{BotToken:%s APIURL:%s Timeout:%s}", redacted(c.BotToken), c.APIURL, c.Timeout)
}

// GoString returns the same log-safe description as [Config.String] for %#v.
func (c Config) GoString() string {
	return "telegram.Config" + c.String()
}

// Package is the Telegram channel. Install it with laravel.Options.Packages.
type Package struct {
	configure []func(cfg *Config)
	cfg       Config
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
		BotToken: env.String("TELEGRAM_BOT_TOKEN", ""),
		APIURL:   env.String("TELEGRAM_API_URL", "https://api.telegram.org"),
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	cfg.Timeout = cmp.Or(cfg.Timeout, 10*time.Second)
	if u, err := url.Parse(cfg.APIURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("TELEGRAM_API_URL must be an http or https URL, such as https://api.telegram.org")
	}
	p.cfg = cfg

	app.Services(p)
	app.NotificationChannels(Channel)

	return nil
}

// String keeps the bot token out of %v output of the package.
func (p *Package) String() string {
	return "telegram.Package" + p.cfg.String()
}

func redacted(secret string) string {
	if secret == "" {
		return ""
	}

	return "[redacted]"
}
