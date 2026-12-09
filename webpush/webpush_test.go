package webpush_test

import (
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/notification"
	"go.laravel.com/notificationtest"

	"github.com/sanlilab/laravel-go-channels/webpush"
)

var deployMessage = webpush.Message{
	Title:              "Deploy finished",
	Body:               "forge-1 is live.",
	Icon:               "/icon.png",
	Badge:              "/badge.png",
	Image:              "/image.png",
	Tag:                "deploy-42",
	RequireInteraction: true,
	Silent:             true,
	Renotify:           true,
	Actions:            []webpush.Action{{Action: "logs", Title: "View logs", Icon: "/logs.png"}},
	Data:               map[string]any{"url": "/deploys/42"},
	TTL:                15 * time.Minute,
	Urgency:            webpush.High,
	Topic:              "deploy-status",
}

const deployPayload = `{"title":"Deploy finished","body":"forge-1 is live.","icon":"/icon.png","badge":"/badge.png","image":"/image.png","tag":"deploy-42","requireInteraction":true,"silent":true,"renotify":true,"actions":[{"action":"logs","title":"View logs","icon":"/logs.png"}],"data":{"url":"/deploys/42"}}`

func publicKey(t *testing.T) string {
	t.Helper()
	raw, _ := base64.RawURLEncoding.DecodeString(privateKey)
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		t.Fatal(err)
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
}

func TestSendsTheEncryptedPayloadWithVAPID(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, nil)

	if err := notification.Send(client.Context(), deployFinished{deployMessage}, browser{service.subscription("/push/SECRET-capability")}); err != nil {
		t.Fatal(err)
	}

	got := onlyRequest(t, service)
	if got.path != "/push/SECRET-capability" {
		t.Errorf("path = %s", got.path)
	}
	assertSameJSON(t, got.payload, deployPayload)
	for name, want := range map[string]string{
		"Content-Encoding": "aes128gcm",
		"Content-Type":     "application/octet-stream",
		"Ttl":              "900",
		"Urgency":          "high",
		"Topic":            "deploy-status",
	} {
		if v := got.header.Get(name); v != want {
			t.Errorf("%s = %q, want %q", name, v, want)
		}
	}
	claims, key := vapidOf(t, got.header.Get("Authorization"))
	if key != publicKey(t) || claims["aud"] != service.URL || claims["sub"] != subject {
		t.Errorf("VAPID k = %s, claims = %v", key, claims)
	}
}

func TestAMessageWithoutOptionsUsesWEBPUSH_TTL(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, map[string]string{"WEBPUSH_TTL": "60"})

	if err := notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{service.subscription("/p")}); err != nil {
		t.Fatal(err)
	}

	got := onlyRequest(t, service)
	assertSameJSON(t, got.payload, `{"title":"Hi"}`)
	if got.header.Get("Ttl") != "60" || got.header.Get("Urgency") != "" || got.header.Get("Topic") != "" {
		t.Errorf("headers = %v", got.header)
	}
}

func TestTheDefaultTTLIs28Days(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, nil)

	if err := notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{service.subscription("/p")}); err != nil {
		t.Fatal(err)
	}
	if ttl := onlyRequest(t, service).header.Get("Ttl"); ttl != "2419200" {
		t.Errorf("TTL = %s, want 2419200", ttl)
	}
}

func TestQueuedMessagesKeepTheirPushServiceOptions(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, nil)

	if err := notification.Queue(client.Context(), deployFinished{deployMessage}, browser{service.subscription("/p")}); err != nil {
		t.Fatal(err)
	}

	got := onlyRequest(t, service)
	assertSameJSON(t, got.payload, deployPayload)
	if got.header.Get("Ttl") != "900" || got.header.Get("Urgency") != "high" || got.header.Get("Topic") != "deploy-status" {
		t.Errorf("headers = %v", got.header)
	}
}

func TestABrowserWithoutASubscriptionIsSkipped(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, nil)

	if err := notification.Send(client.Context(), deployFinished{deployMessage}, browser{}); err != nil {
		t.Fatal(err)
	}
	if n := len(service.requests()); n != 0 {
		t.Errorf("the push service received %d requests, want none", n)
	}
}

func sendTo(t *testing.T, service *pushService, subscription webpush.Subscription) error {
	t.Helper()
	client := newApp(t, nil)

	return notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{subscription})
}

func TestAGoneSubscriptionIsAPermanentRefusal(t *testing.T) {
	for _, status := range []int{http.StatusNotFound, http.StatusGone} {
		service := newPushService(t)
		service.answer(status)

		err := sendTo(t, service, service.subscription("/push/SECRET-capability"))

		var rejected *webpush.RejectedError
		if !errors.As(err, &rejected) || rejected.Status != status || !rejected.Gone() || !rejected.Permanent() {
			t.Fatalf("err = %v, want a permanent gone %d", err, status)
		}
		assertNoSecret(t, err)
	}
}

func TestARateLimitOrOutageMaySucceedWhenSentAgain(t *testing.T) {
	for _, status := range []int{http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		service := newPushService(t)
		service.answer(status)

		err := sendTo(t, service, service.subscription("/p"))

		var rejected *webpush.RejectedError
		if !errors.As(err, &rejected) || rejected.Gone() || rejected.Permanent() || !strings.Contains(rejected.Body, "unsubscribed") {
			t.Errorf("err = %v, want a retried %d with the reply", err, status)
		}
	}
}

func TestAnUnreachablePushServiceMaySucceedWhenSentAgain(t *testing.T) {
	service := newPushService(t)
	subscription := service.subscription("/push/SECRET-capability")
	service.Close()

	err := sendTo(t, service, subscription)
	if err == nil || isPermanent(err) {
		t.Fatalf("err = %v, want a retried error", err)
	}
	assertNoSecret(t, err)
}

func TestAMalformedSubscriptionFailsPermanentlyWithoutQuotingItsKeys(t *testing.T) {
	service := newPushService(t)
	good := service.subscription("/p")
	for name, change := range map[string]func(s *webpush.Subscription){
		"endpoint": func(s *webpush.Subscription) { s.Endpoint = "wss://push.example.net/SECRET" },
		"p256dh":   func(s *webpush.Subscription) { s.Keys.P256dh = "SECRET-not-a-key" },
		"auth":     func(s *webpush.Subscription) { s.Keys.Auth = "U0VDUkVU" },
	} {
		subscription := good
		change(&subscription)
		err := sendTo(t, service, subscription)

		var invalid *webpush.InvalidSubscriptionError
		if !errors.As(err, &invalid) || !invalid.Permanent() || !strings.Contains(invalid.Problem, name) {
			t.Errorf("%s: err = %v, want a permanent InvalidSubscriptionError naming it", name, err)
		}
		assertNoSecret(t, err)
	}
	if n := len(service.requests()); n != 0 {
		t.Errorf("the push service received %d requests, want none", n)
	}
}

func TestSendingWithoutTheKeyOrSubjectFails(t *testing.T) {
	service := newPushService(t)
	for env, want := range map[string]error{
		"WEBPUSH_VAPID_PRIVATE_KEY": webpush.ErrMissingPrivateKey,
		"WEBPUSH_SUBJECT":           webpush.ErrMissingSubject,
	} {
		client := newApp(t, map[string]string{env: ""})
		err := notification.Send(client.Context(), deployFinished{webpush.Message{Title: "Hi"}}, browser{service.subscription("/p")})
		if !errors.Is(err, want) || !isPermanent(err) {
			t.Errorf("without %s: err = %v, want %v", env, err, want)
		}
	}
}

func TestBadKeysStopTheApplication(t *testing.T) {
	for want, cfg := range map[string]webpush.Config{
		"isn't a URL-safe base64 P-256 private key": {PrivateKey: "SECRET-short"},
		"doesn't match":   {PrivateKey: privateKey, PublicKey: "BAAA"},
		"WEBPUSH_SUBJECT": {Subject: "ops@example.com"},
		"WEBPUSH_TTL":     {TTL: -time.Second},
	} {
		_, err := laravel.New(laravel.Options{Packages: []laravel.Package{webpush.New(func(c *webpush.Config) { *c = cfg })}})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v, want %q", err, want)
		}
		if err != nil && strings.Contains(err.Error(), "SECRET") {
			t.Errorf("the error quotes the key: %v", err)
		}
	}
}

func TestThePublicKeyIsCheckedAndShared(t *testing.T) {
	client := newApp(t, map[string]string{"WEBPUSH_VAPID_PUBLIC_KEY": publicKey(t) + "="})
	if got := webpush.From(client.Context()).PublicKey(); got != publicKey(t) {
		t.Errorf("PublicKey = %s", got)
	}

	derived := newApp(t, nil)
	if got := webpush.From(derived.Context()).PublicKey(); got != publicKey(t) {
		t.Errorf("the derived PublicKey = %s", got)
	}
}

func TestTheNotificationFakeRecordsTheMessage(t *testing.T) {
	service := newPushService(t)
	client := newApp(t, nil)
	sent := notificationtest.New(client)

	recipient := browser{service.subscription("/p")}
	if err := notification.Queue(client.Context(), deployFinished{deployMessage}, recipient); err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(recipient, func(s notificationtest.Sent[deployFinished]) bool {
		message, ok := s.Message[webpush.Message]()
		return ok && s.Queued && reflect.DeepEqual(message, deployMessage)
	})
}

func TestOutputHidesTheEndpointAndPrivateKey(t *testing.T) {
	subscription := webpush.Subscription{Endpoint: "https://push.example.net/SECRET", Keys: webpush.Keys{P256dh: "p", Auth: "a"}}
	cfg := webpush.Config{PrivateKey: "SECRET-key"}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		for _, value := range []any{subscription, &subscription, cfg, &cfg, webpush.New()} {
			if out := fmt.Sprintf(format, value); strings.Contains(out, "SECRET") {
				t.Errorf("%s of %T = %q, want secrets redacted", format, value, out)
			}
		}
	}
}

func TestASubscriptionDecodesFromTheBrowsersJSON(t *testing.T) {
	var s webpush.Subscription
	err := json.Unmarshal([]byte(`{"endpoint":"https://push.example.net/x","expirationTime":null,"keys":{"p256dh":"BK","auth":"ab"}}`), &s)
	if err != nil || s.Endpoint != "https://push.example.net/x" || s.Keys.P256dh != "BK" || s.Keys.Auth != "ab" {
		t.Errorf("s = %#v, err = %v", s.Keys, err)
	}
}

func onlyRequest(t *testing.T, s *pushService) request {
	t.Helper()
	got := s.requests()
	if len(got) != 1 {
		t.Fatalf("the push service received %d requests, want 1", len(got))
	}

	return got[0]
}

func vapidOf(t *testing.T, header string) (map[string]any, string) {
	t.Helper()
	token, key, ok := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	parts := strings.Split(token, ".")
	if !ok || len(parts) != 3 {
		t.Fatalf("Authorization = %q", header)
	}
	data, _ := base64.RawURLEncoding.DecodeString(parts[1])
	var claims map[string]any
	if err := json.Unmarshal(data, &claims); err != nil {
		t.Fatal(err)
	}

	return claims, key
}

func assertSameJSON(t *testing.T, got, want string) {
	t.Helper()
	var a, b any
	if err := json.Unmarshal([]byte(got), &a); err != nil {
		t.Fatalf("%q isn't JSON", got)
	}
	_ = json.Unmarshal([]byte(want), &b)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("payload =\n%s\nwant\n%s", got, want)
	}
}

func assertNoSecret(t *testing.T, err error) {
	t.Helper()
	if err != nil && strings.Contains(err.Error(), "SECRET") {
		t.Errorf("the error holds a secret: %v", err)
	}
}

func isPermanent(err error) bool {
	var p interface{ Permanent() bool }
	return errors.As(err, &p) && p.Permanent()
}
