package webpush_test

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/webpush"
)

const (
	privateKey = "IQ9Ur0ykXoHS9gzfYX0aBjy9lvdrjx_PFUXmie9YRcY"
	subject    = "mailto:ops@example.com"
)

type browser struct {
	subscription webpush.Subscription
}

func (b browser) WebPushSubscription() webpush.Subscription { return b.subscription }

// deployFinished sends the message it holds.
type deployFinished struct {
	message webpush.Message
}

func (n deployFinished) Messages(context.Context, browser) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.message}}, nil
}

type request struct {
	path    string
	header  http.Header
	payload string
}

// pushService is a local push service with one browser's keys. It decrypts
// each message it receives, and answers with status.
type pushService struct {
	*httptest.Server
	key    *ecdh.PrivateKey
	auth   []byte
	mu     sync.Mutex
	status int
	got    []request
}

func newPushService(t *testing.T) *pushService {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	s := &pushService{key: key, auth: []byte("0123456789abcdef"), status: http.StatusCreated}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		payload, err := s.decrypt(body)
		if err != nil {
			t.Errorf("the body doesn't decrypt: %v", err)
		}
		s.mu.Lock()
		s.got = append(s.got, request{path: r.URL.Path, header: r.Header, payload: string(payload)})
		status := s.status
		s.mu.Unlock()
		w.WriteHeader(status)
		if status >= 400 {
			_, _ = io.WriteString(w, "push subscription has unsubscribed or expired.")
		}
	}))
	t.Cleanup(s.Close)

	return s
}

// subscription is the browser's subscription at path on the service.
func (s *pushService) subscription(path string) webpush.Subscription {
	return webpush.Subscription{
		Endpoint: s.URL + path,
		Keys: webpush.Keys{
			P256dh: base64.RawURLEncoding.EncodeToString(s.key.PublicKey().Bytes()),
			Auth:   base64.RawURLEncoding.EncodeToString(s.auth),
		},
	}
}

func (s *pushService) answer(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *pushService) requests() []request {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.got
}

// decrypt reads an aes128gcm body as a browser does (RFC 8188, RFC 8291).
func (s *pushService) decrypt(body []byte) ([]byte, error) {
	salt, recordSize, keyLength := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if recordSize != 4096 || keyLength != 65 {
		return nil, io.ErrUnexpectedEOF
	}
	senderKey, err := ecdh.P256().NewPublicKey(body[21 : 21+keyLength])
	if err != nil {
		return nil, err
	}
	shared, err := s.key.ECDH(senderKey)
	if err != nil {
		return nil, err
	}
	ikm, err := hkdf.Key(sha256.New, shared, s.auth, "WebPush: info\x00"+string(s.key.PublicKey().Bytes())+string(senderKey.Bytes()), 32)
	if err != nil {
		return nil, err
	}
	key, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	record, err := gcm.Open(nil, nonce, body[21+keyLength:], nil)
	if err != nil {
		return nil, err
	}
	if record[len(record)-1] != 0x02 {
		return nil, io.ErrUnexpectedEOF
	}

	return record[:len(record)-1], nil
}

func newApp(t *testing.T, env map[string]string, configure ...func(cfg *webpush.Config)) *laraveltest.Client {
	t.Helper()
	vars := map[string]string{"WEBPUSH_VAPID_PRIVATE_KEY": privateKey, "WEBPUSH_SUBJECT": subject, "WEBPUSH_VAPID_PUBLIC_KEY": "", "WEBPUSH_TTL": ""}
	for k, v := range env {
		vars[k] = v
	}

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{webpush.New(configure...)},
	}, laraveltest.Env(vars))
}
