package telegram

import (
	"context"
	"strconv"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
)

// Route is the chat a recipient receives Telegram messages in, either by its
// numeric ID or, for a public channel or supergroup, by its username:
//
//	telegram.Route{ChatID: 123456789}
//	telegram.Route{Username: "@acme_status"}
//	telegram.Route{ChatID: -1001234567890, Token: team.TelegramBotToken}
//
// The zero Route skips the Telegram channel for that recipient.
// [Route.String] and %#v print the token as [redacted].
type Route struct {
	// ChatID is a user's private chat with the bot, a group, a supergroup, or
	// a channel. Group IDs are negative, and supergroup and channel IDs start
	// with -100.
	ChatID int64 `json:"chat_id,omitzero"`
	// Username is a public channel or supergroup, such as "@acme_status". Set
	// either ChatID or Username, not both.
	Username string `json:"username,omitzero"`
	// Token is the bot token that sends to the chat. An empty string uses
	// TELEGRAM_BOT_TOKEN.
	Token string `json:"token,omitzero"`
}

// String returns a log-safe description of r with Token redacted.
func (r Route) String() string {
	chat := r.Username
	if chat == "" {
		chat = strconv.FormatInt(r.ChatID, 10)
	}
	if r.Token != "" {
		return chat + " with token [redacted]"
	}

	return chat
}

// GoString returns the same log-safe description as [Route.String] for %#v.
func (r Route) GoString() string {
	return "telegram.Route{" + r.String() + "}"
}

// Notifiable receives Telegram notifications at a [Route]. Returning the zero
// [Route] skips the Telegram channel for that recipient.
type Notifiable interface {
	TelegramRoute() Route
}

// Channel sends [Message] values to each recipient's
// [Notifiable.TelegramRoute]. [Package.Register] registers it.
var Channel = notification.NewChannel("telegram", Notifiable.TelegramRoute, func(ctx context.Context, route Route, message Message) error {
	return send(ctx, laravel.ServicesOf[*Package](ctx).cfg, route, message)
})
