// Package webpush sends Laravel notifications to browsers with Web Push
// (RFC 8030), encrypting each message for its subscription (RFC 8291) and
// identifying the application with VAPID (RFC 8292).
//
// Install the package in bootstrap/app.go, set the VAPID keys, and add a
// [Message] to a notification's Channels:
//
//	Packages: []laravel.Package{webpush.New()},
//
//	func (n DeployFinished) Messages(ctx context.Context, s *models.PushSubscription) (notification.Messages, error) {
//		return notification.Messages{
//			Channels: []any{webpush.Message{Title: "Deploy finished", Body: "forge-1 is live."}},
//		}, nil
//	}
//
// The recipient implements [Notifiable], whose WebPushSubscription method
// returns the browser's push subscription.
package webpush

import (
	"cmp"
	"context"
	"crypto/ecdsa"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/vapid"
)

// Config is the channel's settings.
//
// [Config.String] and %#v print the private key as [redacted].
type Config struct {
	// PublicKey is the VAPID public key browsers subscribe with.
	// WEBPUSH_VAPID_PUBLIC_KEY sets it.
	PublicKey string
	// PrivateKey is the VAPID private key that signs every request.
	// WEBPUSH_VAPID_PRIVATE_KEY sets it.
	PrivateKey string
	// Subject is a mailto: or https: URL push services can contact about
	// your messages. WEBPUSH_SUBJECT sets it.
	Subject string
	// TTL is how long a push service keeps a message for an offline browser
	// when the message sets none. WEBPUSH_TTL sets it in seconds, and it is
	// 28 days unless set.
	TTL time.Duration
	// Timeout limits each request to a push service. Zero means 10 seconds.
	Timeout time.Duration
}

// String returns a log-safe description of c with the private key redacted.
func (c Config) String() string {
	private := ""
	if c.PrivateKey != "" {
		private = "[redacted]"
	}

	return fmt.Sprintf("{PublicKey:%s PrivateKey:%s Subject:%s TTL:%s Timeout:%s}", c.PublicKey, private, c.Subject, c.TTL, c.Timeout)
}

// GoString returns the same log-safe description as [Config.String] for %#v.
func (c Config) GoString() string {
	return "webpush.Config" + c.String()
}

// Package is the Web Push channel. Install it with laravel.Options.Packages.
type Package struct {
	configure []func(cfg *Config)
	cfg       Config
	key       *ecdsa.PrivateKey
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: configure}
}

// Register reads the settings, checks the VAPID keys, and registers
// [Channel].
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		PublicKey:  env.String("WEBPUSH_VAPID_PUBLIC_KEY", ""),
		PrivateKey: env.String("WEBPUSH_VAPID_PRIVATE_KEY", ""),
		Subject:    env.String("WEBPUSH_SUBJECT", ""),
		TTL:        time.Duration(env.Int("WEBPUSH_TTL", 28*24*60*60)) * time.Second,
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	cfg.Timeout = cmp.Or(cfg.Timeout, 10*time.Second)
	if cfg.TTL < 0 {
		return fmt.Errorf("WEBPUSH_TTL can't be negative")
	}
	if cfg.Subject != "" && !strings.HasPrefix(cfg.Subject, "mailto:") && !strings.HasPrefix(cfg.Subject, "https:") {
		return fmt.Errorf("WEBPUSH_SUBJECT must be a mailto: or https: URL push services can contact")
	}
	p.key = nil
	if cfg.PrivateKey != "" {
		key, err := vapid.ParsePrivateKey(cfg.PrivateKey)
		if err != nil {
			return fmt.Errorf("WEBPUSH_VAPID_PRIVATE_KEY isn't a URL-safe base64 P-256 private key: %w", err)
		}
		public, err := vapid.PublicKey(key)
		if err != nil {
			return err
		}
		if cfg.PublicKey != "" && strings.TrimRight(cfg.PublicKey, "=") != public {
			return fmt.Errorf("WEBPUSH_VAPID_PUBLIC_KEY doesn't match WEBPUSH_VAPID_PRIVATE_KEY; browsers subscribed with it would refuse every message")
		}
		cfg.PublicKey = public
		p.key = key
	}
	p.cfg = cfg

	app.Services(p)
	app.NotificationChannels(Channel)

	return nil
}

// PublicKey returns the VAPID public key that browsers subscribe with, as
// URL-safe base64. It is derived from the private key when only that is set.
func (p *Package) PublicKey() string {
	return p.cfg.PublicKey
}

// String keeps the private key out of the package's %v output.
func (p *Package) String() string {
	return "webpush.Package" + p.cfg.String()
}

// From returns the Package that ctx's application installed, such as to
// share its public key with the browser:
//
//	key := webpush.From(r).PublicKey()
func From(ctx context.Context) *Package {
	return laravel.ServicesOf[*Package](ctx)
}
