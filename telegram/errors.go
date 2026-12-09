package telegram

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"go.laravel.com/httpclient"
)

// ErrMissingToken reports that neither the route nor TELEGRAM_BOT_TOKEN has a
// bot token. It is permanent.
var ErrMissingToken error = permanent("telegram: the route has no bot token: set TELEGRAM_BOT_TOKEN or give the route a Token")

type permanent string

func (e permanent) Error() string { return string(e) }

func (permanent) Permanent() bool { return true }

// InvalidMessageError reports a message that breaks a limit Telegram would
// refuse it for. Nothing was sent. It is permanent.
type InvalidMessageError struct {
	// Problems lists what is wrong with the message.
	Problems []string
}

func (e *InvalidMessageError) Error() string {
	return "telegram: the message can't be sent: " + strings.Join(e.Problems, "; ")
}

// Permanent reports true: the message fails the same way every time.
func (e *InvalidMessageError) Permanent() bool { return true }

// RejectedError reports that Telegram answered with an error, such as a chat
// that doesn't exist, a user who blocked the bot, or a rate limit.
type RejectedError struct {
	// Status is Telegram's error code, an HTTP status such as 403.
	Status int
	// Description is Telegram's reason, such as "Forbidden: bot was blocked
	// by the user".
	Description string
	// RetryAfter is how long Telegram asked the bot to wait after a 429.
	RetryAfter time.Duration
}

func (e *RejectedError) Error() string {
	return "telegram: Telegram refused the message: " + e.Description
}

// Permanent reports whether sending again fails the same way. It is true for
// 4xx errors other than 408, 409, and 429.
func (e *RejectedError) Permanent() bool {
	return httpclient.PermanentStatus(e.Status)
}

// ChatMigratedError reports that the group became a supergroup with a new chat
// ID, and messages to the old ID fail. It is permanent.
type ChatMigratedError struct {
	// ChatID is the supergroup's chat ID. Store it in place of the old one.
	ChatID int64
}

func (e *ChatMigratedError) Error() string {
	return fmt.Sprintf("telegram: the group is now the supergroup %d: send to that chat ID", e.ChatID)
}

// Permanent reports true: the old chat ID fails the same way every time.
func (e *ChatMigratedError) Permanent() bool { return true }

// failed turns the Bot API client's error into the package's errors. A
// failure without Telegram's answer, such as an unreachable server, keeps its
// cause and may succeed when sent again.
func failed(err error) error {
	var migrated *bot.MigrateError
	if errors.As(err, &migrated) {
		return &ChatMigratedError{ChatID: int64(migrated.MigrateToChatID)}
	}
	var limited *bot.TooManyRequestsError
	if errors.As(err, &limited) {
		return &RejectedError{
			Status:      http.StatusTooManyRequests,
			Description: description(limited.Message, bot.ErrorTooManyRequests),
			RetryAfter:  time.Duration(limited.RetryAfter) * time.Second,
		}
	}
	for status, sentinel := range refusals {
		if errors.Is(err, sentinel) {
			return &RejectedError{Status: status, Description: description(err.Error(), sentinel)}
		}
	}

	return fmt.Errorf("telegram: couldn't send the message: %w", err)
}

var refusals = map[int]error{
	http.StatusBadRequest:   bot.ErrorBadRequest,
	http.StatusUnauthorized: bot.ErrorUnauthorized,
	http.StatusForbidden:    bot.ErrorForbidden,
	http.StatusNotFound:     bot.ErrorNotFound,
	http.StatusConflict:     bot.ErrorConflict,
}

// description returns Telegram's reason from the client's message, which
// starts with the sentinel's text, such as "forbidden, Forbidden: bot was
// blocked by the user".
func description(message string, sentinel error) string {
	return strings.TrimPrefix(message, sentinel.Error()+", ")
}
