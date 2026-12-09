package webpush

import (
	"encoding/json/v2"
	"fmt"
	"strings"
	"time"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/ece"
)

// Message is a browser notification, with options for the push service:
//
//	webpush.Message{
//		Title:   "Deploy finished",
//		Body:    "forge-1 is live.",
//		Tag:     "deploy-42",
//		Actions: []webpush.Action{{Action: "logs", Title: "View logs"}},
//		Data:    map[string]any{"url": "/deploys/42"},
//		Urgency: webpush.High,
//	}
//
// The browser receives the display fields as the [Message.Payload] JSON,
// whose keys are the Notification API's options. TTL, Urgency, and Topic go
// to the push service as headers. Laravel checks the message with
// [Message.Validate] before it sends or queues it.
type Message struct {
	// Title is the notification's title.
	Title string `json:"title"`
	// Body is the notification's text.
	Body string `json:"body,omitzero"`
	// Icon is the URL of the image beside the text.
	Icon string `json:"icon,omitzero"`
	// Badge is the URL of a small monochrome image for the status bar.
	Badge string `json:"badge,omitzero"`
	// Image is the URL of a large image in the notification.
	Image string `json:"image,omitzero"`
	// Tag replaces a displayed notification with the same tag.
	Tag string `json:"tag,omitzero"`
	// RequireInteraction keeps the notification until the user acts on it.
	RequireInteraction bool `json:"requireInteraction,omitzero"`
	// Silent shows the notification without a sound or vibration.
	Silent bool `json:"silent,omitzero"`
	// Renotify alerts the user again when a notification replaces one with
	// the same Tag. It needs a Tag.
	Renotify bool `json:"renotify,omitzero"`
	// Actions are buttons on the notification.
	Actions []Action `json:"actions,omitzero"`
	// Data is handed to the service worker as the notification's data, such
	// as {"url": "/deploys/42"} to open on click.
	Data map[string]any `json:"data,omitzero"`

	// TTL is how long the push service keeps the message for an offline
	// browser. Zero uses WEBPUSH_TTL.
	TTL time.Duration `json:"-"`
	// Urgency lets a browser on battery decide when to wake for the
	// message. Empty sends no Urgency header, which push services treat as
	// normal.
	Urgency Urgency `json:"-"`
	// Topic replaces an undelivered message with the same topic, at most 32
	// URL-safe base64 characters.
	Topic string `json:"-"`
}

// Action is a button on the notification.
type Action struct {
	// Action identifies the button to the service worker's
	// notificationclick handler.
	Action string `json:"action"`
	// Title is the button's label.
	Title string `json:"title"`
	// Icon is the URL of the button's icon.
	Icon string `json:"icon,omitzero"`
}

// Urgency is how soon a browser should wake for a message (RFC 8030).
type Urgency string

const (
	// VeryLow is for messages such as advertisements.
	VeryLow Urgency = "very-low"
	// Low is for messages such as topic updates.
	Low Urgency = "low"
	// Normal is for messages such as chat messages.
	Normal Urgency = "normal"
	// High is for messages such as incoming calls.
	High Urgency = "high"
)

// Payload returns the JSON the service worker receives: the display fields,
// keyed as the Notification API's options, without fields that aren't set.
func (m Message) Payload() ([]byte, error) {
	return json.Marshal(payload(m), json.Deterministic(true))
}

// payload is m without its push service options, which encode with the
// display fields' tags.
type payload Message

// queued is how a queued message stores its push service options, which
// the payload leaves out.
type queued struct {
	payload
	TTL     int64   `json:"ttl,omitzero"`
	Urgency Urgency `json:"urgency,omitzero"`
	Topic   string  `json:"topic,omitzero"`
}

// MarshalJSON encodes the payload and the push service options, such as for
// a queued notification.
func (m Message) MarshalJSON() ([]byte, error) {
	return json.Marshal(queued{payload: payload(m), TTL: int64(m.TTL), Urgency: m.Urgency, Topic: m.Topic})
}

// UnmarshalJSON decodes what [Message.MarshalJSON] encodes.
func (m *Message) UnmarshalJSON(data []byte) error {
	var q queued
	if err := json.Unmarshal(data, &q); err != nil {
		return err
	}
	*m = Message(q.payload)
	m.TTL, m.Urgency, m.Topic = time.Duration(q.TTL), q.Urgency, q.Topic

	return nil
}

// Validate checks the message against what push services and browsers
// accept. The error lists every problem:
//
//	webpush: the message can't be sent: the payload has 4,210 bytes; push services allow 3,993
func (m Message) Validate() error {
	var problems []string
	if strings.TrimSpace(m.Title) == "" {
		problems = append(problems, "the title is empty")
	}
	if m.Renotify && m.Tag == "" {
		problems = append(problems, "it renotifies without a tag; browsers refuse renotify without one")
	}
	for i, action := range m.Actions {
		if action.Action == "" || action.Title == "" {
			problems = append(problems, fmt.Sprintf("action %d needs an action and a title", i+1))
		}
	}
	switch m.Urgency {
	case "", VeryLow, Low, Normal, High:
	default:
		problems = append(problems, fmt.Sprintf("the urgency %q isn't very-low, low, normal, or high", string(m.Urgency)))
	}
	if m.TTL < 0 {
		problems = append(problems, "the TTL is negative")
	}
	if m.Topic != "" && (len(m.Topic) > 32 || strings.ContainsFunc(m.Topic, notURLSafe)) {
		problems = append(problems, fmt.Sprintf("the topic %q isn't at most 32 URL-safe base64 characters", m.Topic))
	}
	if body, err := m.Payload(); err != nil {
		problems = append(problems, "the payload doesn't encode as JSON: "+err.Error())
	} else if len(body) > ece.PayloadLimit {
		problems = append(problems, fmt.Sprintf("the payload has %d bytes; push services allow %d", len(body), ece.PayloadLimit))
	}
	if len(problems) == 0 {
		return nil
	}

	return &InvalidMessageError{Problems: problems}
}

func notURLSafe(r rune) bool {
	return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
}
