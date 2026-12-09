package webpush

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/httpclient"
)

var (
	// ErrMissingPrivateKey reports a send without WEBPUSH_VAPID_PRIVATE_KEY.
	// It is permanent.
	ErrMissingPrivateKey error = permanent("webpush: WEBPUSH_VAPID_PRIVATE_KEY isn't set")
	// ErrMissingSubject reports a send without WEBPUSH_SUBJECT. It is
	// permanent.
	ErrMissingSubject error = permanent("webpush: WEBPUSH_SUBJECT isn't set; set it to a mailto: or https: URL push services can contact")
)

type permanent string

func (e permanent) Error() string { return string(e) }

func (permanent) Permanent() bool { return true }

// InvalidMessageError reports a message that a push service or a browser
// would refuse. Nothing was sent. It is permanent.
type InvalidMessageError struct {
	// Problems lists what is wrong with the message.
	Problems []string
}

func (e *InvalidMessageError) Error() string {
	return "webpush: the message can't be sent: " + strings.Join(e.Problems, "; ")
}

// Permanent reports true: the message fails the same way every time.
func (e *InvalidMessageError) Permanent() bool { return true }

// InvalidSubscriptionError reports a subscription whose endpoint or keys are
// malformed, so no message can be encrypted or sent for it. It is permanent.
type InvalidSubscriptionError struct {
	// Problem says what is malformed, without quoting the keys.
	Problem string
}

func (e *InvalidSubscriptionError) Error() string {
	return "webpush: the subscription can't be used: " + e.Problem
}

// Permanent reports true: the subscription fails the same way every time.
func (e *InvalidSubscriptionError) Permanent() bool { return true }

// RejectedError reports that the push service answered with an error status,
// such as 410 for a subscription that ended.
type RejectedError struct {
	// Status is the response's HTTP status.
	Status int
	// Body is the start of the push service's reply.
	Body string
}

func (e *RejectedError) Error() string {
	if e.Gone() {
		return fmt.Sprintf("webpush: the push subscription is gone (HTTP %d); delete it", e.Status)
	}

	return fmt.Sprintf("webpush: the push service refused the message with HTTP %d: %s", e.Status, e.Body)
}

// Gone reports whether the subscription ended, with a 404 or 410, so it
// should be deleted.
func (e *RejectedError) Gone() bool {
	return e.Status == http.StatusNotFound || e.Status == http.StatusGone
}

// Permanent reports whether sending again fails the same way. It is true for
// 4xx statuses other than 408, 409, and 429.
func (e *RejectedError) Permanent() bool {
	return httpclient.PermanentStatus(e.Status)
}
