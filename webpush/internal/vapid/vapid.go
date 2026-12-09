// Package vapid signs the Authorization header that identifies an
// application to a push service (RFC 8292).
package vapid

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Lifetime is how long a signed token is valid. RFC 8292 allows 24 hours.
const Lifetime = 12 * time.Hour

const header = `{"typ":"JWT","alg":"ES256"}`

// ParsePrivateKey reads a private key as URL-safe base64 of its 32-byte
// scalar. Its errors name only what kind of problem the key has, since the
// decoders' errors quote the key.
func ParsePrivateKey(key string) (*ecdsa.PrivateKey, error) {
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(key, "="))
	if err != nil {
		return nil, errors.New("it isn't URL-safe base64")
	}
	if len(raw) != 32 {
		return nil, fmt.Errorf("it decodes to %d bytes instead of 32", len(raw))
	}
	private, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, errors.New("it's zero or not below the order of the P-256 curve")
	}

	return private, nil
}

// PublicKey returns the key's public half as URL-safe base64 of its
// uncompressed point, as browsers take it.
func PublicKey(key *ecdsa.PrivateKey) (string, error) {
	point, err := key.PublicKey.Bytes()
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(point), nil
}

// Authorization returns the header value for a request to a push service at
// audience, the endpoint's origin.
func Authorization(key *ecdsa.PrivateKey, audience, subject string, now time.Time) (string, error) {
	claims, err := json.Marshal(map[string]any{"aud": audience, "exp": now.Add(Lifetime).Unix(), "sub": subject})
	if err != nil {
		return "", err
	}
	unsigned := base64.RawURLEncoding.EncodeToString([]byte(header)) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(unsigned))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	public, err := PublicKey(key)
	if err != nil {
		return "", err
	}

	return "vapid t=" + unsigned + "." + base64.RawURLEncoding.EncodeToString(signature) + ", k=" + public, nil
}
