package fcm_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"github.com/sanlilab/laravel-go-channels/fcm"
)

var fullMessage = fcm.Message{
	Notification: &fcm.Notification{Title: "Invoice paid", Body: "Invoice #42 is paid.", Image: "https://example.com/i.png"},
	Data:         map[string]string{"invoice_id": "42"},
	Android: &fcm.AndroidConfig{
		CollapseKey:  "invoices",
		Priority:     fcm.High,
		TTL:          90 * time.Second,
		Notification: &fcm.AndroidNotification{ChannelID: "billing", Icon: "ic_invoice", Color: "#2ecc71", Sound: "default", Tag: "invoice-42", ClickAction: "OPEN_INVOICE"},
	},
	APNS:    &fcm.APNSConfig{Headers: map[string]string{"apns-priority": "10"}, Payload: map[string]any{"aps": map[string]any{"badge": 3}}},
	Webpush: &fcm.WebpushConfig{Headers: map[string]string{"Urgency": "high"}, Notification: map[string]any{"requireInteraction": true}, Link: "https://example.com/invoices/42"},
}

const wantFullMessage = `{"message":{
	"token":"device-token",
	"notification":{"title":"Invoice paid","body":"Invoice #42 is paid.","image":"https://example.com/i.png"},
	"data":{"invoice_id":"42"},
	"android":{"collapse_key":"invoices","priority":"HIGH","ttl":"90s","notification":{"channel_id":"billing","icon":"ic_invoice","color":"#2ecc71","sound":"default","tag":"invoice-42","click_action":"OPEN_INVOICE"}},
	"apns":{"headers":{"apns-priority":"10"},"payload":{"aps":{"badge":3}}},
	"webpush":{"headers":{"Urgency":"high"},"notification":{"requireInteraction":true},"fcm_options":{"link":"https://example.com/invoices/42"}}
}}`

func TestSendsTheMessageToTheTokenWithAnAccessToken(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	if err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "device-token"}}); err != nil {
		t.Fatal(err)
	}

	sent := onlySend(t, g)
	if sent.path != "/v1/projects/acme/messages:send" || sent.auth != "Bearer "+accessToken {
		t.Errorf("request = %s with Authorization %q", sent.path, sent.auth)
	}
	assertJSON(t, sent.body, wantFullMessage)
}

func TestTopicsAndConditionsAreTargets(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	message := fcm.Message{Data: map[string]string{"deploy": "42"}}
	for _, route := range []fcm.Route{{Topic: "deploys"}, {Condition: "'deploys' in topics"}} {
		if err := notification.Send(client.Context(), invoicePaid{message}, device{route}); err != nil {
			t.Fatal(err)
		}
	}

	sent := g.sent()
	assertJSON(t, sent[0].body, `{"message":{"topic":"deploys","data":{"deploy":"42"}}}`)
	assertJSON(t, sent[1].body, `{"message":{"condition":"'deploys' in topics","data":{"deploy":"42"}}}`)
}

func TestTheAccessTokenIsFetchedOnceAndReused(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	for range 3 {
		if err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t"}}); err != nil {
			t.Fatal(err)
		}
	}
	if g.tokens != 1 {
		t.Errorf("Google issued %d access tokens, want 1", g.tokens)
	}
}

func TestFCMProjectIDReplacesTheKeyFilesProject(t *testing.T) {
	g := newGoogle(t)
	client := newApp(t, map[string]string{
		"FCM_CREDENTIALS": keyFile(t, "acme", g.URL+"/token"),
		"FCM_API_URL":     g.URL,
		"FCM_PROJECT_ID":  "other-project",
	})

	if err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t"}}); err != nil {
		t.Fatal(err)
	}
	if sent := onlySend(t, g); sent.path != "/v1/projects/other-project/messages:send" {
		t.Errorf("path = %s", sent.path)
	}
}

func TestQueuedMessagesReachFCMFromTheWorker(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	if err := notification.Queue(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "device-token"}}); err != nil {
		t.Fatal(err)
	}

	assertJSON(t, onlySend(t, g).body, wantFullMessage)
}

func TestADeviceWithoutARouteIsSkipped(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	if err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{}); err != nil {
		t.Fatal(err)
	}
	if n := len(g.sent()); n != 0 || g.tokens != 0 {
		t.Errorf("FCM received %d messages and %d token requests, want none", n, g.tokens)
	}
}

func refusal(t *testing.T, status int, body string) error {
	t.Helper()
	g := newGoogle(t)
	g.answer(status, body)
	client := appFor(t, g)

	err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t"}})
	if err == nil {
		t.Fatal("the send succeeded, want an error")
	}
	if strings.Contains(err.Error(), "SECRET") {
		t.Errorf("the error holds the access token: %v", err)
	}

	return err
}

func TestAStaleTokenIsAPermanentRefusal(t *testing.T) {
	err := refusal(t, http.StatusNotFound, `{"error":{"code":404,"message":"Requested entity was not found.","status":"NOT_FOUND","details":[{"@type":"type.googleapis.com/google.firebase.fcm.v1.FcmError","errorCode":"UNREGISTERED"}]}}`)

	var rejected *fcm.RejectedError
	if !errors.As(err, &rejected) || rejected.Status != 404 || rejected.Code != "UNREGISTERED" || rejected.Message != "Requested entity was not found." {
		t.Fatalf("err = %v, want a 404 UNREGISTERED", err)
	}
	if !rejected.Permanent() || !rejected.Unregistered() {
		t.Error("a stale token isn't permanent and unregistered")
	}
	var status *httpclient.StatusError
	if !errors.As(err, &status) || status.Response.Status != 404 {
		t.Errorf("err = %v, want the HTTP client's StatusError inside", err)
	}
}

func TestAQuotaOrOutageMaySucceedWhenSentAgain(t *testing.T) {
	for status, body := range map[int]string{
		http.StatusTooManyRequests:    `{"error":{"code":429,"message":"Quota exceeded.","status":"RESOURCE_EXHAUSTED","details":[{"errorCode":"QUOTA_EXCEEDED"}]}}`,
		http.StatusServiceUnavailable: `<html>Unavailable</html>`,
	} {
		err := refusal(t, status, body)
		var rejected *fcm.RejectedError
		if !errors.As(err, &rejected) || rejected.Status != status || rejected.Permanent() {
			t.Errorf("err = %v, want a retried %d", err, status)
		}
	}
}

func TestGoogleRefusingTheKeyIsPermanent(t *testing.T) {
	g := newGoogle(t)
	g.tokenReply = http.StatusBadRequest
	client := appFor(t, g)

	err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t"}})

	var tokenErr *fcm.TokenError
	if !errors.As(err, &tokenErr) || !tokenErr.Permanent() {
		t.Fatalf("err = %v, want a permanent TokenError", err)
	}
	if n := len(g.sent()); n != 0 {
		t.Errorf("FCM received %d messages, want none", n)
	}
	if strings.Contains(err.Error(), "PRIVATE KEY") {
		t.Errorf("the error holds the key: %v", err)
	}
}

func TestAnUnreachableAPIMaySucceedWhenSentAgain(t *testing.T) {
	g := newGoogle(t)
	client := newApp(t, map[string]string{
		"FCM_CREDENTIALS": keyFile(t, "acme", g.URL+"/token"),
		"FCM_API_URL":     "http://127.0.0.1:1",
	})

	err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t"}})
	if err == nil || isPermanent(err) || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("err = %v, want a retried error without the access token", err)
	}
}

func TestARouteWithTwoTargetsFails(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)

	err := notification.Send(client.Context(), invoicePaid{fullMessage}, device{fcm.Route{Token: "t", Topic: "x"}})
	if !errors.Is(err, fcm.ErrInvalidRoute) || !isPermanent(err) {
		t.Fatalf("err = %v, want ErrInvalidRoute", err)
	}
}

func TestBadSettingsStopTheApplication(t *testing.T) {
	g := newGoogle(t)
	broken := t.TempDir() + "/broken.json"
	if err := writeFile(broken, `{"type":"authorized_user"}`); err != nil {
		t.Fatal(err)
	}
	noProject := keyFile(t, "", g.URL+"/token")
	for name, cfg := range map[string]fcm.Config{
		"FCM_API_URL":     {APIURL: "fcm.googleapis.com"},
		"FCM_CREDENTIALS": {Credentials: t.TempDir() + "/missing.json"},
		"service account": {Credentials: broken},
		"FCM_PROJECT_ID":  {Credentials: noProject},
	} {
		_, err := laravel.New(laravel.Options{Packages: []laravel.Package{fcm.New(func(c *fcm.Config) {
			if cfg.APIURL != "" {
				c.APIURL = cfg.APIURL
			}
			c.Credentials = cfg.Credentials
		})}})
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("err = %v, want %s named", err, name)
		}
	}
}

func TestTheNotificationFakeRecordsTheMessage(t *testing.T) {
	g := newGoogle(t)
	client := appFor(t, g)
	sent := notificationtest.New(client)

	recipient := device{fcm.Route{Token: "device-token"}}
	if err := notification.Send(client.Context(), invoicePaid{fullMessage}, recipient); err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(recipient, func(s notificationtest.Sent[invoicePaid]) bool {
		message, ok := s.Message[fcm.Message]()
		return ok && reflect.DeepEqual(message, fullMessage)
	})
	if g.tokens != 0 {
		t.Errorf("the fake asked Google for %d access tokens, want none", g.tokens)
	}
}

func TestOutputHidesTheRegistrationToken(t *testing.T) {
	route := fcm.Route{Token: "SECRET-device"}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{route, &route} {
			if out := fmt.Sprintf(format, value); strings.Contains(out, "SECRET") {
				t.Errorf("%s of %T = %q, want the token redacted", format, value, out)
			}
		}
	}
}

func onlySend(t *testing.T, g *google) request {
	t.Helper()
	sent := g.sent()
	if len(sent) != 1 {
		t.Fatalf("FCM received %d messages, want 1", len(sent))
	}

	return sent[0]
}

func assertJSON(t *testing.T, got map[string]any, want string) {
	t.Helper()
	var expected map[string]any
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, expected) {
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(expected)
		t.Errorf("body =\n%s\nwant\n%s", a, b)
	}
}

func isPermanent(err error) bool {
	var p interface{ Permanent() bool }
	return errors.As(err, &p) && p.Permanent()
}
