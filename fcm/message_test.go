package fcm_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sanlilab/laravel-go-channels/fcm"
)

func problems(t *testing.T, message fcm.Message) []string {
	t.Helper()
	err := message.Validate()
	if err == nil {
		return nil
	}
	var invalid *fcm.InvalidMessageError
	if !errors.As(err, &invalid) || !invalid.Permanent() {
		t.Fatalf("err = %v, want a permanent InvalidMessageError", err)
	}

	return invalid.Problems
}

func TestValidateRejectsAnEmptyMessage(t *testing.T) {
	if p := problems(t, fcm.Message{}); len(p) != 1 || p[0] != "it has no notification, data, or platform options" {
		t.Errorf("problems = %v", p)
	}
	for _, message := range []fcm.Message{
		{Notification: &fcm.Notification{Title: "t"}},
		{Data: map[string]string{"a": "b"}},
		{Android: &fcm.AndroidConfig{Priority: fcm.High}},
		{APNS: &fcm.APNSConfig{}},
		{Webpush: &fcm.WebpushConfig{}},
	} {
		if p := problems(t, message); p != nil {
			t.Errorf("%+v: %v, want none", message, p)
		}
	}
}

func TestValidateRejectsReservedDataKeys(t *testing.T) {
	for _, key := range []string{"from", "notification", "message_type", "google.c.a", "gcm.n.e"} {
		p := problems(t, fcm.Message{Data: map[string]string{key: "x"}})
		if len(p) != 1 || p[0] != `the data key "`+key+`" is reserved` {
			t.Errorf("%s: %v", key, p)
		}
	}
}

func TestValidateChecksPlatformOptions(t *testing.T) {
	message := fcm.Message{
		Android: &fcm.AndroidConfig{Priority: "URGENT", TTL: -1, Notification: &fcm.AndroidNotification{Color: "green"}},
		Webpush: &fcm.WebpushConfig{Link: "http://example.com"},
	}

	want := []string{
		`the Android priority "URGENT" isn't NORMAL or HIGH`,
		"the Android TTL is negative",
		`the Android color "green" isn't in #rrggbb form`,
		`the web push link "http://example.com" isn't an HTTPS URL`,
	}
	if got := problems(t, message); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if p := problems(t, fcm.Message{Android: &fcm.AndroidConfig{Notification: &fcm.AndroidNotification{Color: "#A1b2C3"}}}); p != nil {
		t.Errorf("#A1b2C3: %v, want none", p)
	}
}

func TestValidateLimitsThePayloadTo4096Bytes(t *testing.T) {
	// {"data":{"k":"…"}} is 17 bytes around the value.
	if p := problems(t, fcm.Message{Data: map[string]string{"k": strings.Repeat("a", 4096-17)}}); p != nil {
		t.Errorf("4,096 bytes: %v", p)
	}
	p := problems(t, fcm.Message{Data: map[string]string{"k": strings.Repeat("a", 4096-16)}})
	if len(p) != 1 || p[0] != "the payload has 4097 bytes; FCM allows 4096" {
		t.Errorf("4,097 bytes: %v", p)
	}
}
