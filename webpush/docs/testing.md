# Testing

- [Introduction](#introduction)
- [Faking notifications](#faking-notifications)
- [Faking the push service](#faking-the-push-service)

<a name="introduction"></a>
## Introduction

Most tests should check that your code sent a notification with the right message, not that a browser showed it. The framework's `notificationtest.Fake` records notifications instead of sending them, and you inspect the `webpush.Message` each one built. To test the request the channel makes, fake the push service with `httpclienttest`, or point a subscription's endpoint at a local server. No test should call a real push service.

<a name="faking-notifications"></a>
## Faking notifications

Install the fake with `notificationtest.New` before the code that sends, then assert on what it recorded. The fake needs no VAPID keys, since nothing is sent:

```go
func TestFinishingADeployNotifiesTheBrowser(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	subscription := &models.PushSubscription{Endpoint: "https://push.example.net/test", P256dh: "test", Auth: "test"}
	err := notification.Send(client.Context(), notifications.DeployFinished{DeployID: 42}, subscription)
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(subscription, func(s notificationtest.Sent[notifications.DeployFinished]) bool {
		message, ok := s.Message[webpush.Message]()

		return ok && message.Data["url"] == "/deploys/42"
	})
}
```

The fake builds every message as a real send does, and runs `Validate`, so a payload over 3,993 bytes or `Renotify` without a `Tag` fails `notification.Send` with a `*webpush.InvalidMessageError` in your test. To check the JSON the browser receives, call the message's `Payload` method.

<a name="faking-the-push-service"></a>
## Faking the push service

The channel sends through Laravel's HTTP client, so `httpclienttest` sees its requests. A real send needs VAPID keys and a subscription with a valid P-256 `p256dh` key and a 16-byte `auth`; generate a key pair for tests with `npx web-push generate-vapid-keys`, and a subscription's keys with `crypto/ecdh` in the test:

```go
func TestTheDeployReachesThePushService(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"WEBPUSH_VAPID_PRIVATE_KEY": "<a test private key>",
		"WEBPUSH_SUBJECT":           "mailto:tests@example.com",
	}))
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("push.example.net/*", httpclienttest.Status(201))

	browser, _ := ecdh.P256().GenerateKey(nil)
	subscription := &models.PushSubscription{
		Endpoint: "https://push.example.net/test",
		P256dh:   base64.RawURLEncoding.EncodeToString(browser.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}
	if err := notification.Send(client.Context(), notifications.DeployFinished{DeployID: 42}, subscription); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Content-Encoding", "aes128gcm") && strings.HasPrefix(req.Header.Get("Authorization"), "vapid t=")
	})
}
```

The body is encrypted, so check the payload through `Payload` rather than the request. To test a gone subscription, answer with `httpclienttest.Status(410)`.
