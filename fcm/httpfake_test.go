package fcm_test

import (
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/fcm"
)

func TestTheFrameworksHTTPFakeAnswersGoogleAndFCM(t *testing.T) {
	client := newApp(t, map[string]string{"FCM_CREDENTIALS": keyFile(t, "acme", "https://oauth2.googleapis.com/token")})
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("oauth2.googleapis.com/token", httpclienttest.JSON(map[string]any{"access_token": "test-token", "expires_in": 3600, "token_type": "Bearer"})).
		Respond("fcm.googleapis.com/*", httpclienttest.JSON(map[string]any{"name": "projects/acme/messages/1"}))

	message := fcm.Message{Notification: &fcm.Notification{Title: "Invoice paid", Body: "Invoice #42 is paid."}}
	if err := notification.Send(client.Context(), invoicePaid{message}, device{fcm.Route{Token: "device-token"}}); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		body, err := req.JSON[map[string]map[string]any]()
		return err == nil && strings.HasSuffix(req.URL, "/v1/projects/acme/messages:send") &&
			req.HasHeader("Authorization", "Bearer test-token") && body["message"]["token"] == "device-token"
	})
}
