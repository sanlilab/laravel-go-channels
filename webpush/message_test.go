package webpush_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sanlilab/laravel-go-channels/webpush"
)

func problems(t *testing.T, message webpush.Message) []string {
	t.Helper()
	err := message.Validate()
	if err == nil {
		return nil
	}
	var invalid *webpush.InvalidMessageError
	if !errors.As(err, &invalid) || !invalid.Permanent() {
		t.Fatalf("err = %v, want a permanent InvalidMessageError", err)
	}

	return invalid.Problems
}

func TestValidateChecksEveryRule(t *testing.T) {
	message := webpush.Message{
		Title:    " ",
		Renotify: true,
		Actions:  []webpush.Action{{Action: "ok", Title: "Ok"}, {Action: "", Title: "No"}},
		Urgency:  "urgent",
		TTL:      -1,
		Topic:    "has spaces",
	}

	want := []string{
		"the title is empty",
		"it renotifies without a tag; browsers refuse renotify without one",
		"action 2 needs an action and a title",
		`the urgency "urgent" isn't very-low, low, normal, or high`,
		"the TTL is negative",
		`the topic "has spaces" isn't at most 32 URL-safe base64 characters`,
	}
	if got := problems(t, message); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("problems =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if p := problems(t, webpush.Message{Title: "Hi", Topic: strings.Repeat("a", 33)}); len(p) != 1 {
		t.Errorf("a 33-character topic: %v", p)
	}
}

func TestValidateLimitsThePayloadTo3993Bytes(t *testing.T) {
	// {"title":"…"} is 12 bytes around the title.
	if p := problems(t, webpush.Message{Title: strings.Repeat("a", 3993-12)}); p != nil {
		t.Errorf("3,993 bytes: %v", p)
	}
	p := problems(t, webpush.Message{Title: strings.Repeat("a", 3993-11)})
	if len(p) != 1 || p[0] != "the payload has 3994 bytes; push services allow 3993" {
		t.Errorf("3,994 bytes: %v", p)
	}
}

func TestThePayloadLeavesOutUnsetFieldsAndPushServiceOptions(t *testing.T) {
	payload, err := webpush.Message{Title: "Hi", Tag: "t", TTL: 60, Urgency: webpush.Low, Topic: "x"}.Payload()
	if err != nil || string(payload) != `{"title":"Hi","tag":"t"}` {
		t.Errorf("Payload = %s, %v", payload, err)
	}
}
