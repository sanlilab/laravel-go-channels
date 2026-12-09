package webpush_test

import (
	"crypto/ecdh"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/webpush"
)

func fakeSubscription(t *testing.T) webpush.Subscription {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	return webpush.Subscription{
		Endpoint: "https://push.example.net/test",
		Keys: webpush.Keys{
			P256dh: base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
		},
	}
}

func TestTheFrameworksHTTPFakeAnswersThePushService(t *testing.T) {
	client := newApp(t, nil)
	http := httpclienttest.New(client).PreventStrayRequests().Respond("push.example.net/*", httpclienttest.Status(201))

	if err := notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{fakeSubscription(t)}); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Content-Encoding", "aes128gcm") && strings.HasPrefix(req.Header.Get("Authorization"), "vapid t=")
	})
}

func TestAFakedGoneAnswerIsRejected(t *testing.T) {
	client := newApp(t, nil)
	httpclienttest.New(client).Respond("push.example.net/*", httpclienttest.Status(410))

	err := notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{fakeSubscription(t)})

	var rejected *webpush.RejectedError
	if !errors.As(err, &rejected) || !rejected.Gone() {
		t.Fatalf("err = %v, want a gone subscription", err)
	}
}
