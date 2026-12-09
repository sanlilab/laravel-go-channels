# Testing

- [Introduction](#introduction)
- [Faking notifications](#faking-notifications)
- [Faking Google and FCM](#faking-google-and-fcm)
    - [A local FCM](#a-local-fcm)

<a name="introduction"></a>
## Introduction

Most tests should check that your code sent a notification with the right message, not that FCM delivered it. The framework's `notificationtest.Fake` records notifications instead of sending them, and you inspect the `fcm.Message` each one built. To test the requests the channel makes, fake Google's token endpoint and FCM with `httpclienttest`, or point the channel at local servers. No test should call Google.

<a name="faking-notifications"></a>
## Faking notifications

Install the fake with `notificationtest.New` before the code that sends, then assert on what it recorded. The fake needs no credentials, since nothing is sent:

```go
func TestPayingAnInvoiceNotifiesTheDevice(t *testing.T) {
	client := tests.New(t)
	sent := notificationtest.New(client)

	device := &models.Device{FCMToken: "test-token"}
	err := notification.Send(client.Context(), notifications.InvoicePaid{InvoiceID: 42}, device)
	if err != nil {
		t.Fatal(err)
	}

	sent.AssertSentTo(device, func(s notificationtest.Sent[notifications.InvoicePaid]) bool {
		message, ok := s.Message[fcm.Message]()

		return ok && message.Data["invoice_id"] == "42"
	})
}
```

The fake builds every message as a real send does, and runs `Validate`, so a reserved data key or a payload over 4,096 bytes fails `notification.Send` with a `*fcm.InvalidMessageError` in your test.

<a name="faking-google-and-fcm"></a>
## Faking Google and FCM

The channel sends through Laravel's HTTP client, the access token requests included, so `httpclienttest` sees them all. Point `FCM_CREDENTIALS` at a test key file whose `token_uri` is Google's, and answer both hosts:

```go
func TestTheInvoiceReachesFCM(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"FCM_CREDENTIALS": "tests/fixtures/firebase.json"}))
	http := httpclienttest.New(client).
		PreventStrayRequests().
		Respond("oauth2.googleapis.com/token", httpclienttest.JSON(map[string]any{"access_token": "test-token", "expires_in": 3600, "token_type": "Bearer"})).
		Respond("fcm.googleapis.com/*", httpclienttest.JSON(map[string]any{"name": "projects/acme/messages/1"}))

	device := &models.Device{FCMToken: "device-token"}
	if err := notification.Send(client.Context(), notifications.InvoicePaid{InvoiceID: 42}, device); err != nil {
		t.Fatal(err)
	}

	http.AssertSent(func(req *httpclienttest.Request) bool {
		body, err := req.JSON[map[string]map[string]any]()

		return err == nil && strings.HasSuffix(req.URL, "/messages:send") && body["message"]["token"] == "device-token"
	})
}
```

The key file needs `"type": "service_account"`, a `project_id`, a `client_email`, and a `private_key` in PEM form; generate a throwaway key for it with `openssl genpkey -algorithm RSA`, never a real one. To test a stale token, answer FCM with `httpclienttest.JSON(...).WithStatus(404)` and a body whose `error.details` holds `{"errorCode": "UNREGISTERED"}`.

<a name="a-local-fcm"></a>
### A local FCM

To test against a real HTTP server, start an `httptest.Server`, write a key file whose `token_uri` is the server's `/token`, and point `FCM_API_URL` at the server with `laraveltest.Env`. The channel posts a form to `/token` for the access token, then the message to `/v1/projects/<project>/messages:send`.
