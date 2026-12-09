package webpush

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/ece"
	"github.com/sanlilab/laravel-go-channels/webpush/internal/vapid"
)

func (p *Package) send(ctx context.Context, subscription Subscription, message Message) error {
	if err := message.Validate(); err != nil {
		return err
	}
	if p.key == nil {
		return ErrMissingPrivateKey
	}
	if p.cfg.Subject == "" {
		return ErrMissingSubject
	}
	audience, err := subscription.origin()
	if err != nil {
		return err
	}
	receiver, err := subscription.receiver()
	if err != nil {
		return err
	}
	plaintext, err := message.Payload()
	if err != nil {
		return err
	}
	body, err := ece.Encrypt(plaintext, receiver)
	if err != nil {
		return fmt.Errorf("webpush: couldn't encrypt the message: %w", err)
	}
	authorization, err := vapid.Authorization(p.key, audience, p.cfg.Subject, date.Now(ctx))
	if err != nil {
		return fmt.Errorf("webpush: couldn't sign the request: %w", err)
	}

	ttl := message.TTL
	if ttl == 0 {
		ttl = p.cfg.TTL
	}
	headers := map[string]string{
		"Authorization":    authorization,
		"Content-Encoding": "aes128gcm",
		"TTL":              strconv.FormatInt(int64(ttl/time.Second), 10),
	}
	if message.Urgency != "" {
		headers["Urgency"] = string(message.Urgency)
	}
	if message.Topic != "" {
		headers["Topic"] = message.Topic
	}
	// The endpoint is a capability URL, so RedactURL keeps its path out of
	// traces, logs, and errors.
	res, err := httpclient.Timeout(p.cfg.Timeout).
		RedactURL().
		Headers(headers).
		Body(body, "application/octet-stream").
		Post(ctx, subscription.Endpoint)
	if err != nil {
		return fmt.Errorf("webpush: couldn't reach the push service: %w", err)
	}
	if res.Successful() {
		return nil
	}
	reply := strings.TrimSpace(res.Text())
	if len(reply) > 200 {
		reply = strings.ToValidUTF8(reply[:200], "") + "..."
	}

	return &RejectedError{Status: res.Status, Body: reply}
}
