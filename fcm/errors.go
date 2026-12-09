package fcm

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/httpclient"
	"golang.org/x/oauth2"
)

// ErrMissingProject reports that FCM_PROJECT_ID isn't set and the
// application default credentials name no project. It is permanent.
var ErrMissingProject error = permanent("fcm: FCM_PROJECT_ID isn't set, and the credentials name no project")

// ErrInvalidRoute reports a route that sets more than one of Token, Topic,
// and Condition. It is permanent.
var ErrInvalidRoute error = permanent("fcm: the route sets more than one of Token, Topic, and Condition: give it one")

type permanent string

func (e permanent) Error() string { return string(e) }

func (permanent) Permanent() bool { return true }

// InvalidMessageError reports a message that breaks a limit FCM would
// refuse it for. Nothing was sent. It is permanent.
type InvalidMessageError struct {
	// Problems lists what is wrong with the message.
	Problems []string
}

func (e *InvalidMessageError) Error() string {
	return "fcm: the message can't be sent: " + strings.Join(e.Problems, "; ")
}

// Permanent reports true: the message fails the same way every time.
func (e *InvalidMessageError) Permanent() bool { return true }

// CredentialsError reports that Google's application default credentials
// couldn't be found or read. It isn't permanent, since a metadata server
// may answer later.
type CredentialsError struct {
	Err error
}

func (e *CredentialsError) Error() string {
	return "fcm: couldn't load the credentials: " + e.Err.Error()
}

func (e *CredentialsError) Unwrap() error { return e.Err }

// TokenError reports that Google didn't issue an access token, such as for a
// deleted or disabled key, or because its token endpoint couldn't be
// reached.
type TokenError struct {
	Err error
}

func (e *TokenError) Error() string {
	return "fcm: couldn't get an access token: " + e.Err.Error()
}

func (e *TokenError) Unwrap() error { return e.Err }

// Permanent reports whether Google refused the credentials, with a 4xx
// status other than 408, 409, and 429.
func (e *TokenError) Permanent() bool {
	var refused *oauth2.RetrieveError
	return errors.As(e.Err, &refused) && refused.Response != nil && httpclient.PermanentStatus(refused.Response.StatusCode)
}

// RejectedError reports that FCM answered with an error status, such as a
// stale registration token's 404. It wraps the HTTP client's
// *httpclient.StatusError, which holds FCM's response.
type RejectedError struct {
	// Status is the response's HTTP status, such as 404.
	Status int
	// Code is FCM's error code from the reply's details, such as
	// "UNREGISTERED", or Google's status, such as "NOT_FOUND", when it has
	// none.
	Code string
	// Message is FCM's reason.
	Message string

	err *httpclient.StatusError
}

func (e *RejectedError) Error() string {
	return fmt.Sprintf("fcm: FCM refused the message with HTTP %d: %s: %s", e.Status, e.Code, e.Message)
}

// Unwrap returns the HTTP client's error, which holds FCM's response.
func (e *RejectedError) Unwrap() error { return e.err }

// Permanent reports whether sending again fails the same way. It is true for
// 4xx statuses other than 408, 409, and 429.
func (e *RejectedError) Permanent() bool {
	return httpclient.PermanentStatus(e.Status)
}

// Unregistered reports whether the registration token is no longer valid,
// so it should be deleted.
func (e *RejectedError) Unregistered() bool {
	return e.Code == "UNREGISTERED"
}

func rejected(res *httpclient.Response) error {
	type reply struct {
		Error struct {
			Message string `json:"message"`
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	r := &RejectedError{Status: res.Status, err: &httpclient.StatusError{Response: res}}
	if body, err := res.JSON[reply](); err == nil {
		r.Code, r.Message = body.Error.Status, body.Error.Message
		for _, detail := range body.Error.Details {
			if detail.ErrorCode != "" {
				r.Code = detail.ErrorCode
			}
		}
	}
	if r.Message == "" {
		r.Message = strings.TrimSpace(res.Text())
		if len(r.Message) > 200 {
			r.Message = strings.ToValidUTF8(r.Message[:200], "") + "..."
		}
	}

	return r
}
