package webpush

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"net/url"
	"strings"

	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/ece"
)

// Subscription is a browser's push subscription, shaped as the JSON that
// PushSubscription.toJSON() returns, so a handler can decode it directly:
//
//	webpush.Subscription{
//		Endpoint: "https://fcm.googleapis.com/fcm/send/c1KrmpTuRm...",
//		Keys:     webpush.Keys{P256dh: "BNcRdreALRFX...", Auth: "tBHItJI5svbpez7KI4CCXg"},
//	}
//
// The zero Subscription skips the Web Push channel for that recipient.
// [Subscription.String] and %#v print only the endpoint's host, since the
// endpoint is a capability URL.
type Subscription struct {
	// Endpoint is the push service URL that receives the subscription's
	// messages.
	Endpoint string `json:"endpoint"`
	// Keys encrypt each message for the browser.
	Keys Keys `json:"keys"`
}

// Keys are a subscription's encryption keys.
type Keys struct {
	// P256dh is the browser's P-256 public key, as URL-safe base64.
	P256dh string `json:"p256dh"`
	// Auth is the browser's 16-byte authentication secret, as URL-safe
	// base64.
	Auth string `json:"auth"`
}

// String returns a log-safe description of s: its endpoint's host.
func (s Subscription) String() string {
	if u, err := url.Parse(s.Endpoint); err == nil && u.Host != "" {
		return "subscription at " + u.Host
	}

	return "subscription"
}

// GoString returns the same log-safe description as [Subscription.String]
// for %#v.
func (s Subscription) GoString() string {
	return "webpush.Subscription{" + s.String() + "}"
}

// Notifiable receives Web Push notifications at a [Subscription]. Returning
// the zero [Subscription] skips the Web Push channel for that recipient.
type Notifiable interface {
	WebPushSubscription() Subscription
}

// Channel sends [Message] values to each recipient's
// [Notifiable.WebPushSubscription]. [Package.Register] registers it.
var Channel = notification.NewChannel("webpush", Notifiable.WebPushSubscription, func(ctx context.Context, subscription Subscription, message Message) error {
	return From(ctx).send(ctx, subscription, message)
})

// origin returns the endpoint's scheme and host, the audience of the VAPID
// token.
func (s Subscription) origin() (string, error) {
	u, err := url.Parse(s.Endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", &InvalidSubscriptionError{Problem: "the endpoint isn't an http or https URL"}
	}

	return u.Scheme + "://" + u.Host, nil
}

// receiver decodes the keys. Its errors name only which key is malformed,
// since the decoders' errors quote the key.
func (s Subscription) receiver() (ece.Receiver, error) {
	raw, err := decode(s.Keys.P256dh)
	if err != nil {
		return ece.Receiver{}, &InvalidSubscriptionError{Problem: "p256dh isn't a URL-safe base64 P-256 public key"}
	}
	key, err := ecdh.P256().NewPublicKey(raw)
	if err != nil {
		return ece.Receiver{}, &InvalidSubscriptionError{Problem: "p256dh isn't a URL-safe base64 P-256 public key"}
	}
	auth, err := decode(s.Keys.Auth)
	if err != nil || len(auth) != 16 {
		return ece.Receiver{}, &InvalidSubscriptionError{Problem: "auth isn't 16 bytes of URL-safe base64"}
	}

	return ece.Receiver{PublicKey: key, Auth: auth}, nil
}

func decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
