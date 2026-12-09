package discord

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/disgoorg/disgo/rest"
	"go.laravel.com/httpclient"
)

var (
	// ErrMissingBotToken reports that a channel or user route was sent
	// without DISCORD_BOT_TOKEN. It is permanent.
	ErrMissingBotToken error = permanent("discord: the route posts as the bot, but DISCORD_BOT_TOKEN isn't set")
	// ErrMissingWebhookURL reports that a Configured route was sent without
	// DISCORD_WEBHOOK_URL. It is permanent.
	ErrMissingWebhookURL error = permanent("discord: the route uses the configured webhook, but DISCORD_WEBHOOK_URL isn't set")
	// ErrInvalidWebhookURL reports a webhook URL whose path doesn't end in
	// /webhooks/<id>/<token>. It is permanent.
	ErrInvalidWebhookURL error = permanent("discord: the webhook URL isn't a .../webhooks/<id>/<token> URL")
	// ErrInvalidRoute reports a route that sets more than one destination.
	// It is permanent.
	ErrInvalidRoute error = permanent("discord: the route sets more than one of Webhook, ChannelID, UserID, and Configured: give it one")
)

type permanent string

func (e permanent) Error() string { return string(e) }

func (permanent) Permanent() bool { return true }

// InvalidMessageError reports a message that breaks a limit Discord would
// refuse it for. Nothing was sent. It is permanent.
type InvalidMessageError struct {
	// Problems lists what is wrong with the message.
	Problems []string
}

func (e *InvalidMessageError) Error() string {
	return "discord: the message can't be sent: " + strings.Join(e.Problems, "; ")
}

// Permanent reports true: the message fails the same way every time.
func (e *InvalidMessageError) Permanent() bool { return true }

// RejectedError reports that Discord answered with an error status, such as
// for a deleted webhook, a channel the bot can't see, or a rate limit.
type RejectedError struct {
	// Status is the response's HTTP status, such as 404.
	Status int
	// Code is Discord's JSON error code, such as 10015 for an unknown
	// webhook, or 0 when the reply has none.
	Code int
	// Message is Discord's reason, such as "Unknown Webhook", or the reply's
	// body when it isn't Discord's JSON.
	Message string
	// RetryAfter is how long Discord asked the client to wait after a 429.
	RetryAfter time.Duration
}

func (e *RejectedError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("discord: Discord refused the message with HTTP %d: %d %s", e.Status, e.Code, e.Message)
	}

	return fmt.Sprintf("discord: Discord refused the message with HTTP %d: %s", e.Status, e.Message)
}

// Permanent reports whether sending again fails the same way. It is true for
// 4xx statuses other than 408, 409, and 429.
func (e *RejectedError) Permanent() bool {
	return httpclient.PermanentStatus(e.Status)
}

// failed turns the Discord client's error into the package's errors. A
// failure without Discord's answer, such as an unreachable server, keeps its
// cause and may succeed when sent again.
func failed(err error) error {
	var refused *rest.Error
	if !errors.As(err, &refused) || refused.Response == nil {
		// net/http names the request's URL, which holds a webhook's token,
		// so only the transport's own error, which doesn't, is kept.
		var request *url.Error
		if errors.As(err, &request) {
			err = request.Err
		}

		return fmt.Errorf("discord: couldn't send the message: %w", err)
	}
	rejected := &RejectedError{Status: refused.Response.StatusCode, Code: int(refused.Code), Message: refused.Message}
	if rejected.Message == "" {
		rejected.Message = summarize(refused.RsBody)
	}
	if rejected.Status == http.StatusTooManyRequests {
		if seconds, err := strconv.ParseFloat(refused.Response.Header.Get("Retry-After"), 64); err == nil {
			rejected.RetryAfter = time.Duration(seconds * float64(time.Second))
		}
	}

	return rejected
}

func summarize(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 200 {
		text = strings.ToValidUTF8(text[:200], "") + "..."
	}

	return text
}
