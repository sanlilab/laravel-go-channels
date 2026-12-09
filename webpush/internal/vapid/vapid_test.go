package vapid_test

import (
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/vapid"
)

const privateKey = "IQ9Ur0ykXoHS9gzfYX0aBjy9lvdrjx_PFUXmie9YRcY"

// publicKey derives the public key with crypto/ecdh, apart from the code
// under test.
func publicKey(t *testing.T) string {
	t.Helper()
	raw, _ := base64.RawURLEncoding.DecodeString(privateKey)
	key, err := ecdh.P256().NewPrivateKey(raw)
	if err != nil {
		t.Fatal(err)
	}

	return base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
}

func TestThePublicKeyIsTheUncompressedPoint(t *testing.T) {
	key, err := vapid.ParsePrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	got, err := vapid.PublicKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if want := publicKey(t); got != want || len(want) != 87 {
		t.Errorf("PublicKey = %s, want %s", got, want)
	}
}

func TestMalformedKeysNameTheProblemButNotTheKey(t *testing.T) {
	for key, want := range map[string]string{
		"not base64!":           "it isn't URL-safe base64",
		"AAAA":                  "it decodes to 3 bytes instead of 32",
		strings.Repeat("A", 43): "it's zero or not below the order of the P-256 curve",
	} {
		_, err := vapid.ParsePrivateKey(key)
		if err == nil || err.Error() != want {
			t.Errorf("%q: err = %v, want %q", key, err, want)
		}
	}
}

func TestTheAuthorizationIsAJWTSignedByTheKey(t *testing.T) {
	key, err := vapid.ParsePrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)

	header, err := vapid.Authorization(key, "https://push.example.net", "mailto:ops@example.com", now)
	if err != nil {
		t.Fatal(err)
	}

	token, public, ok := strings.Cut(strings.TrimPrefix(header, "vapid t="), ", k=")
	if !ok || public != publicKey(t) {
		t.Fatalf("header = %s", header)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token = %s", token)
	}
	decode := func(s string) []byte {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if string(decode(parts[0])) != `{"typ":"JWT","alg":"ES256"}` {
		t.Errorf("JWT header = %s", decode(parts[0]))
	}
	var claims map[string]any
	if err := json.Unmarshal(decode(parts[1]), &claims); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"aud": "https://push.example.net", "exp": float64(1_700_000_000 + 12*3600), "sub": "mailto:ops@example.com"}
	for k, v := range want {
		if claims[k] != v {
			t.Errorf("%s = %v, want %v", k, claims[k], v)
		}
	}
	signature := decode(parts[2])
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
	if len(signature) != 64 || !ecdsa.Verify(&key.PublicKey, digest[:], r, s) {
		t.Error("the signature doesn't verify with the key")
	}
}
