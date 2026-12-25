package fcm_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/notification"

	"github.com/sanlilab/laravel-go-channels/fcm"
)

const accessToken = "ya29.SECRET-access-token"

type device struct {
	route fcm.Route
}

func (d device) FCMRoute() fcm.Route { return d.route }

// invoicePaid sends the message it holds.
type invoicePaid struct {
	message fcm.Message
}

func (n invoicePaid) Messages(context.Context, device) (notification.Messages, error) {
	return notification.Messages{Channels: []any{n.message}}, nil
}

type request struct {
	path, auth string
	body       map[string]any
}

// google is a local Google token endpoint and FCM API. It records each send
// and answers it with status and body.
type google struct {
	*httptest.Server
	mu         sync.Mutex
	tokens     int
	sends      []request
	status     int
	body       string
	tokenReply int
}

func newGoogle(t *testing.T) *google {
	t.Helper()
	g := &google{status: http.StatusOK, body: `{"name":"projects/acme/messages/1"}`, tokenReply: http.StatusOK}
	g.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			g.tokens++
			w.WriteHeader(g.tokenReply)
			if g.tokenReply != http.StatusOK {
				_, _ = io.WriteString(w, `{"error":"invalid_grant","error_description":"Invalid JWT Signature."}`)
				return
			}
			_, _ = io.WriteString(w, `{"access_token":"`+accessToken+`","expires_in":3600,"token_type":"Bearer"}`)
			return
		}
		data, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("the body isn't JSON: %s", data)
		}
		g.sends = append(g.sends, request{path: r.URL.Path, auth: r.Header.Get("Authorization"), body: body})
		w.WriteHeader(g.status)
		_, _ = io.WriteString(w, g.body)
	}))
	t.Cleanup(g.Close)

	return g
}

func (g *google) answer(status int, body string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.status, g.body = status, body
}

func (g *google) sent() []request {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.sends
}

// keyFile writes a service account key for project whose token endpoint is
// tokenURL, and returns its path.
func keyFile(t *testing.T, project, tokenURL string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]string{
		"type":           "service_account",
		"project_id":     project,
		"private_key_id": "1",
		"private_key":    string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		"client_email":   "fcm@" + project + ".iam.gserviceaccount.com",
		"client_id":      "1",
		"token_uri":      tokenURL,
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "firebase.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func newApp(t *testing.T, env map[string]string, configure ...func(cfg *fcm.Config)) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{fcm.New(configure...)},
	}, laraveltest.Env(env))
}

func appFor(t *testing.T, g *google) *laraveltest.Client {
	t.Helper()

	return newApp(t, map[string]string{
		"FCM_CREDENTIALS": keyFile(t, "acme", g.URL+"/token"),
		"FCM_API_URL":     g.URL,
		"FCM_PROJECT_ID":  "",
	})
}

func writeFile(path, data string) error {
	return os.WriteFile(path, []byte(data), 0o600)
}
