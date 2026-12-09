# Platform Options

- [Introduction](#introduction)
- [Android](#android)
- [Apple devices](#apple-devices)
- [Web apps](#web-apps)

<a name="introduction"></a>
## Introduction

FCM delivers one message to Android, Apple, and web apps, and each platform takes options of its own. Set them on the message's `Android`, `APNS`, and `Webpush` fields. A platform's options apply only when the message reaches that platform, so one message may set all three.

<a name="android"></a>
## Android

```go
Android: &fcm.AndroidConfig{
	Priority:    fcm.High,
	TTL:         time.Hour,
	CollapseKey: "deploys",
	Notification: &fcm.AndroidNotification{ChannelID: "deploys", Color: "#e74c3c", Sound: "default", Tag: "deploy-42"},
},
```

| Field | Sends | Effect |
| --- | --- | --- |
| `Priority` | `android.priority` | `fcm.High` delivers at once and wakes a sleeping device. Use it for messages the user must see now. `fcm.Normal` waits for the device to wake |
| `TTL` | `android.ttl`, such as `"3600s"` | How long FCM keeps the message for an offline device. Zero leaves FCM's default of four weeks |
| `CollapseKey` | `android.collapse_key` | Replaces an undelivered message with the same key, so an offline device receives only the latest |
| `Notification.ChannelID` | `android.notification.channel_id` | The Android notification channel the notification posts to. Your app creates the channel |
| `Notification.Icon` | `android.notification.icon` | The notification's small icon, a drawable resource in your app |
| `Notification.Color` | `android.notification.color` | The icon's color, in `#rrggbb` form |
| `Notification.Sound` | `android.notification.sound` | The sound to play: `default`, or a raw resource in your app |
| `Notification.Tag` | `android.notification.tag` | Replaces a displayed notification with the same tag |
| `Notification.ClickAction` | `android.notification.click_action` | The intent filter action to open when the user taps the notification |

<a name="apple-devices"></a>
## Apple devices

FCM passes Apple options to APNs as they are:

```go
APNS: &fcm.APNSConfig{
	Headers: map[string]string{"apns-priority": "10", "apns-collapse-id": "deploy-42"},
	Payload: map[string]any{"aps": map[string]any{"badge": 3, "sound": "default"}},
},
```

| Field | Sends | Effect |
| --- | --- | --- |
| `Headers` | `apns.headers` | APNs headers, such as `apns-priority` or `apns-collapse-id` |
| `Payload` | `apns.payload` | The APNs payload, a JSON object with an `aps` dictionary |

<a name="web-apps"></a>
## Web apps

```go
Webpush: &fcm.WebpushConfig{
	Headers:      map[string]string{"Urgency": "high"},
	Notification: map[string]any{"icon": "https://example.com/icon.png", "requireInteraction": true},
	Link:         "https://example.com/deploys/42",
},
```

| Field | Sends | Effect |
| --- | --- | --- |
| `Headers` | `webpush.headers` | Web Push protocol headers, such as `TTL` or `Urgency` |
| `Notification` | `webpush.notification` | The browser notification's options, as the Notification API takes them, such as `icon` and `actions` |
| `Link` | `webpush.fcm_options.link` | The page to open when the user clicks the notification. It must be `https://` |

To send to browsers without Firebase, use the `webpush` package of this repository instead.
