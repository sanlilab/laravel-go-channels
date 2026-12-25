// Package fcm sends Laravel notifications to Android, iOS, and web apps
// through Firebase Cloud Messaging's HTTP v1 API.
//
// Install the package in bootstrap/app.go, point FCM_CREDENTIALS at a service
// account key, and add a [Message] to a notification's Channels:
//
//	Packages: []laravel.Package{fcm.New()},
//
//	func (n InvoicePaid) Messages(ctx context.Context, device *models.Device) (notification.Messages, error) {
//		return notification.Messages{
//			Channels: []any{fcm.Message{Notification: fcm.Notification{Title: "Invoice paid", Body: "Invoice #42 is paid."}}},
//		}, nil
//	}
//
// The recipient implements [Notifiable], whose FCMRoute method returns the
// registration token, topic, or condition that receives the message.
package fcm

import (
	"cmp"
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	laravel "go.laravel.com"
	"golang.org/x/oauth2/google"
)

// Config is the channel's settings.
type Config struct {
	// ProjectID is the Firebase project that sends. FCM_PROJECT_ID sets it.
	// Empty uses the project the credentials name.
	ProjectID string
	// Credentials is the path of a service account key file. FCM_CREDENTIALS
	// sets it. Empty uses Google's application default credentials.
	Credentials string
	// APIURL is FCM's base URL. FCM_API_URL sets it, and it is
	// https://fcm.googleapis.com unless set.
	APIURL string
	// Timeout limits each request to FCM and to Google's token endpoint.
	// Zero means 30 seconds.
	Timeout time.Duration
}

// Package is the FCM channel. Install it with laravel.Options.Packages.
type Package struct {
	configure []func(cfg *Config)
	cfg       Config
	auth      *auth
}

// New returns the package. Each configure function changes the settings that
// the package read from the environment.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: configure}
}

// Register reads the settings and the key file, and registers [Channel].
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		ProjectID:   env.String("FCM_PROJECT_ID", ""),
		Credentials: env.String("FCM_CREDENTIALS", ""),
		APIURL:      env.String("FCM_API_URL", "https://fcm.googleapis.com"),
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	cfg.APIURL = strings.TrimRight(cfg.APIURL, "/")
	cfg.Timeout = cmp.Or(cfg.Timeout, 30*time.Second)
	if u, err := url.Parse(cfg.APIURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("FCM_API_URL must be an http or https URL, such as https://fcm.googleapis.com")
	}
	key, err := readKey(cfg)
	if err != nil {
		return err
	}
	p.cfg = cfg
	p.auth = &auth{key: key, projectID: cfg.ProjectID, timeout: cfg.Timeout}

	app.Services(p)
	app.NotificationChannels(Channel)

	return nil
}

// readKey reads and checks the service account key in cfg.Credentials, so a
// missing or broken file stops the application from starting.
func readKey(cfg Config) ([]byte, error) {
	if cfg.Credentials == "" {
		return nil, nil
	}
	key, err := os.ReadFile(cfg.Credentials)
	if err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS names a file that can't be read: %w", err)
	}
	creds, err := google.CredentialsFromJSONWithType(context.Background(), key, google.ServiceAccount, scope)
	if err != nil {
		return nil, fmt.Errorf("FCM_CREDENTIALS must name a service account key file from the Firebase console: %w", err)
	}
	if cfg.ProjectID == "" && creds.ProjectID == "" {
		return nil, fmt.Errorf("FCM_PROJECT_ID isn't set, and the key file in FCM_CREDENTIALS names no project")
	}

	return key, nil
}
