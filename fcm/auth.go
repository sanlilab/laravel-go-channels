package fcm

import (
	"context"
	"net/http"
	"sync"
	"time"

	"go.laravel.com/httpclient"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const scope = "https://www.googleapis.com/auth/firebase.messaging"

// auth loads the credentials on the first send and keeps them, with their
// cached access token, for the life of the application.
type auth struct {
	key       []byte
	projectID string
	timeout   time.Duration

	mu     sync.Mutex
	tokens oauth2.TokenSource
}

// credentials returns the token source and the project that sends. A
// failure isn't kept, so the next send tries again.
func (a *auth) credentials(ctx context.Context) (oauth2.TokenSource, string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.tokens != nil {
		return a.tokens, a.projectID, nil
	}

	// The token source refreshes with the context it was made with, long
	// after this send's context is done, and through the application's
	// HTTP client, which the context's values name.
	ctx = context.WithoutCancel(ctx)
	ctx = context.WithValue(ctx, oauth2.HTTPClient, &http.Client{
		Transport: laravelHTTP{client: httpclient.Timeout(a.timeout), ctx: ctx},
	})
	var creds *google.Credentials
	var err error
	if a.key != nil {
		creds, err = google.CredentialsFromJSONWithType(ctx, a.key, google.ServiceAccount, scope)
	} else {
		creds, err = google.FindDefaultCredentials(ctx, scope)
	}
	if err != nil {
		return nil, "", &CredentialsError{Err: err}
	}
	if a.projectID == "" {
		a.projectID = creds.ProjectID
	}
	if a.projectID == "" {
		return nil, "", ErrMissingProject
	}
	a.tokens = creds.TokenSource

	return a.tokens, a.projectID, nil
}

func (a *auth) accessToken(ctx context.Context) (string, string, error) {
	tokens, project, err := a.credentials(ctx)
	if err != nil {
		return "", "", err
	}
	token, err := tokens.Token()
	if err != nil {
		return "", "", &TokenError{Err: err}
	}

	return token.AccessToken, project, nil
}
