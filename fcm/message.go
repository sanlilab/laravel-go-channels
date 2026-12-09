package fcm

import (
	"encoding/json/v2"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Message is an FCM message, shaped as HTTP v1's Message resource without
// its target, which the [Route] gives:
//
//	fcm.Message{
//		Notification: &fcm.Notification{Title: "Invoice paid", Body: "Invoice #42 is paid."},
//		Data:         map[string]string{"invoice_id": "42"},
//		Android:      &fcm.AndroidConfig{Priority: fcm.High, Notification: &fcm.AndroidNotification{ChannelID: "billing"}},
//	}
//
// A message with a Notification is shown by the device's system, even when
// the app isn't running. A message with only Data is handed to the app,
// which decides what to do. Laravel checks the message with
// [Message.Validate] before it sends or queues it.
type Message struct {
	// Notification is the title, body, and image every platform shows.
	Notification *Notification `json:"notification,omitzero"`
	// Data is handed to the app. Keys from, notification, message_type, and
	// any starting with google or gcm are reserved.
	Data map[string]string `json:"data,omitzero"`
	// Android holds options for Android devices.
	Android *AndroidConfig `json:"android,omitzero"`
	// APNS holds options for Apple devices, passed to APNs.
	APNS *APNSConfig `json:"apns,omitzero"`
	// Webpush holds options for web apps.
	Webpush *WebpushConfig `json:"webpush,omitzero"`
}

// Notification is what every platform shows.
type Notification struct {
	Title string `json:"title,omitzero"`
	Body  string `json:"body,omitzero"`
	// Image is the URL of an image to show with the notification.
	Image string `json:"image,omitzero"`
}

// AndroidConfig holds options for Android devices. It encodes as FCM's
// AndroidConfig, with TTL in seconds such as "90s".
type AndroidConfig struct {
	// CollapseKey groups messages, so a device that was offline receives
	// only the last of each group.
	CollapseKey string
	// Priority is [Normal] or [High]. Empty leaves FCM's default.
	Priority Priority
	// TTL is how long FCM keeps the message for an offline device. Zero
	// leaves FCM's default of four weeks.
	TTL time.Duration
	// Notification holds the Android notification's options.
	Notification *AndroidNotification
}

// Priority is an Android message's delivery priority.
type Priority string

const (
	// Normal delivers when the device is awake, which saves its battery.
	Normal Priority = "NORMAL"
	// High wakes a sleeping device, for messages the user acts on now.
	High Priority = "HIGH"
)

// AndroidNotification holds an Android notification's options.
type AndroidNotification struct {
	// ChannelID is the app's notification channel, which Android 8 and later
	// require.
	ChannelID string `json:"channel_id,omitzero"`
	// Icon is a drawable resource in the app.
	Icon string `json:"icon,omitzero"`
	// Color is the icon's color, as #rrggbb.
	Color string `json:"color,omitzero"`
	// Sound is a sound resource in the app, or "default".
	Sound string `json:"sound,omitzero"`
	// Tag replaces an earlier notification with the same tag in the
	// notification drawer.
	Tag string `json:"tag,omitzero"`
	// ClickAction is the activity's intent filter action that opens when
	// the user taps the notification.
	ClickAction string `json:"click_action,omitzero"`
}

// APNSConfig holds options for Apple devices, passed to APNs as they are.
type APNSConfig struct {
	// Headers are APNs request headers, such as apns-priority.
	Headers map[string]string `json:"headers,omitzero"`
	// Payload is the APNs payload, such as {"aps": {"badge": 3}}.
	Payload map[string]any `json:"payload,omitzero"`
}

// WebpushConfig holds options for web apps.
type WebpushConfig struct {
	// Headers are Web Push request headers, such as TTL or Urgency.
	Headers map[string]string `json:"headers,omitzero"`
	// Notification holds Web Notification options, such as icon or
	// requireInteraction.
	Notification map[string]any `json:"notification,omitzero"`
	// Link is the https:// URL that opens when the user clicks the
	// notification.
	Link string `json:"link,omitzero"`
}

const payloadLimit = 4096

// Validate checks the message against FCM's documented limits. The error
// lists every problem:
//
//	fcm: the message can't be sent: the data key "from" is reserved
func (m Message) Validate() error {
	var problems []string
	if m.Notification == nil && len(m.Data) == 0 && m.Android == nil && m.APNS == nil && m.Webpush == nil {
		problems = append(problems, "it has no notification, data, or platform options")
	}
	for key := range m.Data {
		if key == "from" || key == "notification" || key == "message_type" || strings.HasPrefix(key, "google") || strings.HasPrefix(key, "gcm") {
			problems = append(problems, fmt.Sprintf("the data key %q is reserved", key))
		}
	}
	if m.Android != nil {
		switch m.Android.Priority {
		case "", Normal, High:
		default:
			problems = append(problems, fmt.Sprintf("the Android priority %q isn't NORMAL or HIGH", string(m.Android.Priority)))
		}
		if m.Android.TTL < 0 {
			problems = append(problems, "the Android TTL is negative")
		}
		if n := m.Android.Notification; n != nil && n.Color != "" && !isHexColor(n.Color) {
			problems = append(problems, fmt.Sprintf("the Android color %q isn't in #rrggbb form", n.Color))
		}
	}
	if m.Webpush != nil && m.Webpush.Link != "" && !strings.HasPrefix(m.Webpush.Link, "https://") {
		problems = append(problems, fmt.Sprintf("the web push link %q isn't an HTTPS URL", m.Webpush.Link))
	}
	payload, err := json.Marshal(m.wire(), json.Deterministic(true))
	if err != nil {
		problems = append(problems, "it doesn't encode as JSON: "+err.Error())
	} else if len(payload) > payloadLimit {
		problems = append(problems, fmt.Sprintf("the payload has %d bytes; FCM allows %d", len(payload), payloadLimit))
	}
	if len(problems) == 0 {
		return nil
	}

	return &InvalidMessageError{Problems: problems}
}

func isHexColor(color string) bool {
	hex, ok := strings.CutPrefix(color, "#")
	if !ok || len(hex) != 6 {
		return false
	}
	_, err := strconv.ParseUint(hex, 16, 32)

	return err == nil
}

// wireMessage is the message as FCM's HTTP v1 API takes it.
type wireMessage struct {
	Token        string            `json:"token,omitzero"`
	Topic        string            `json:"topic,omitzero"`
	Condition    string            `json:"condition,omitzero"`
	Notification *Notification     `json:"notification,omitzero"`
	Data         map[string]string `json:"data,omitzero"`
	Android      *wireAndroid      `json:"android,omitzero"`
	APNS         *APNSConfig       `json:"apns,omitzero"`
	Webpush      *wireWebpush      `json:"webpush,omitzero"`
}

type wireAndroid struct {
	CollapseKey  string               `json:"collapse_key,omitzero"`
	Priority     Priority             `json:"priority,omitzero"`
	TTL          string               `json:"ttl,omitzero"`
	Notification *AndroidNotification `json:"notification,omitzero"`
}

type wireWebpush struct {
	Headers      map[string]string `json:"headers,omitzero"`
	Notification map[string]any    `json:"notification,omitzero"`
	FCMOptions   *struct {
		Link string `json:"link"`
	} `json:"fcm_options,omitzero"`
}

func (m Message) wire() wireMessage {
	w := wireMessage{Notification: m.Notification, Data: m.Data, APNS: m.APNS}
	if m.Android != nil {
		android := m.Android.wire()
		w.Android = &android
	}
	if p := m.Webpush; p != nil {
		w.Webpush = &wireWebpush{Headers: p.Headers, Notification: p.Notification}
		if p.Link != "" {
			w.Webpush.FCMOptions = &struct {
				Link string `json:"link"`
			}{p.Link}
		}
	}

	return w
}

func (a AndroidConfig) wire() wireAndroid {
	w := wireAndroid{CollapseKey: a.CollapseKey, Priority: a.Priority, Notification: a.Notification}
	if a.TTL > 0 {
		w.TTL = strconv.FormatFloat(a.TTL.Seconds(), 'f', -1, 64) + "s"
	}

	return w
}

// MarshalJSON encodes a as FCM's AndroidConfig, with TTL in seconds such as
// "90s".
func (a AndroidConfig) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.wire())
}

// UnmarshalJSON decodes what [AndroidConfig.MarshalJSON] encodes, such as
// when a queue worker loads a queued notification.
func (a *AndroidConfig) UnmarshalJSON(data []byte) error {
	var w wireAndroid
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	*a = AndroidConfig{CollapseKey: w.CollapseKey, Priority: w.Priority, Notification: w.Notification}
	if w.TTL != "" {
		ttl, err := time.ParseDuration(w.TTL)
		if err != nil {
			return fmt.Errorf("fcm: the Android TTL %q isn't a duration: %w", w.TTL, err)
		}
		a.TTL = ttl
	}

	return nil
}
