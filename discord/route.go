package discord

import (
	"context"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
)

// Route is where a recipient receives Discord messages: an incoming webhook,
// a channel the bot posts to, a user the bot sends a direct message, or the
// webhook in DISCORD_WEBHOOK_URL. Set exactly one field:
//
//	discord.Route{Webhook: team.DiscordWebhookURL}
//	discord.Route{ChannelID: 1234567890123456789}
//	discord.Route{UserID: 80351110224678912}
//	discord.Route{Configured: true}
//
// The zero Route skips the Discord channel for that recipient.
// [Route.String] and %#v print the webhook URL as [redacted].
type Route struct {
	// Webhook is an incoming webhook URL, as in
	// https://discord.com/api/webhooks/<id>/<token>.
	Webhook string `json:"webhook,omitzero"`
	// ChannelID is a channel the bot posts to with DISCORD_BOT_TOKEN.
	ChannelID uint64 `json:"channel_id,omitzero"`
	// UserID is a user the bot sends a direct message with
	// DISCORD_BOT_TOKEN.
	UserID uint64 `json:"user_id,omitzero"`
	// Configured posts to the webhook in DISCORD_WEBHOOK_URL.
	Configured bool `json:"configured,omitzero"`
}

// String returns a log-safe description of r with the webhook URL redacted.
func (r Route) String() string {
	var parts []string
	if r.Webhook != "" {
		parts = append(parts, "webhook [redacted]")
	}
	if r.ChannelID != 0 {
		parts = append(parts, "channel "+strconv.FormatUint(r.ChannelID, 10))
	}
	if r.UserID != 0 {
		parts = append(parts, "user "+strconv.FormatUint(r.UserID, 10))
	}
	if r.Configured {
		parts = append(parts, "the configured webhook")
	}

	return strings.Join(parts, " and ")
}

// GoString returns the same log-safe description as [Route.String] for %#v.
func (r Route) GoString() string {
	return "discord.Route{" + r.String() + "}"
}

// Notifiable receives Discord notifications at a [Route]. Returning the zero
// [Route] skips the Discord channel for that recipient.
type Notifiable interface {
	DiscordRoute() Route
}

// Channel sends [Message] values to each recipient's
// [Notifiable.DiscordRoute]. [Package.Register] registers it.
var Channel = notification.NewChannel("discord", Notifiable.DiscordRoute, func(ctx context.Context, route Route, message Message) error {
	return laravel.ServicesOf[*Package](ctx).send(ctx, route, message)
})

// IsWebhookURL reports whether url is a Discord incoming webhook URL the
// channel can post to: its path ends in /webhooks/<id>/<token>, with a
// numeric ID other than 0. Check a URL with it when a user saves one.
func IsWebhookURL(url string) bool {
	_, _, ok := webhookParts(url)

	return ok
}

// webhookParts returns the webhook's ID and token from the URL's last two
// path segments.
func webhookParts(url string) (uint64, string, bool) {
	path, _, _ := strings.Cut(url, "?")
	path, _, _ = strings.Cut(path, "#")
	segments := strings.Split(strings.TrimRight(path, "/"), "/")
	if len(segments) < 3 || segments[len(segments)-3] != "webhooks" {
		return 0, "", false
	}
	id, err := strconv.ParseUint(segments[len(segments)-2], 10, 64)
	token := segments[len(segments)-1]
	if err != nil || id == 0 || token == "" {
		return 0, "", false
	}

	return id, token, true
}
