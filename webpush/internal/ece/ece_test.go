package ece_test

import (
	"crypto/ecdh"
	"encoding/base64"
	"testing"

	"github.com/sanlilab/laravel-go-channels/webpush/internal/ece"
)

func decode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// The example in RFC 8291, section 5.
func TestEncryptsTheRFC8291ExampleByteForByte(t *testing.T) {
	receiverKey, err := ecdh.P256().NewPublicKey(decode(t, "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4"))
	if err != nil {
		t.Fatal(err)
	}
	sender, err := ecdh.P256().NewPrivateKey(decode(t, "yfWPiYE-n46HLnH0KqZOF1fJJU3MYrct3AELtAQ-oRw"))
	if err != nil {
		t.Fatal(err)
	}

	body, err := ece.EncryptWith(
		decode(t, "V2hlbiBJIGdyb3cgdXAsIEkgd2FudCB0byBiZSBhIHdhdGVybWVsb24"),
		ece.Receiver{PublicKey: receiverKey, Auth: decode(t, "BTBZMqHH6r4Tts7J_aSIgg")},
		sender,
		decode(t, "DGv6ra1nlYgDCS1FRnbzlw"),
	)
	if err != nil {
		t.Fatal(err)
	}

	want := "DGv6ra1nlYgDCS1FRnbzlwAAEABBBP4z9KsN6nGRTbVYI_c7VJSPQTBtkgcy27ml" +
		"mlMoZIIgDll6e3vCYLocInmYWAmS6TlzAC8wEqKK6PBru3jl7A_yl95bQpu6cVPT" +
		"pK4Mqgkf1CXztLVBSt2Ks3oZwbuwXPXLWyouBWLVWGNWQexSgSxsj_Qulcy4a-fN"
	if got := base64.RawURLEncoding.EncodeToString(body); got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}
}

func TestTheLargestPayloadFillsA4096ByteBody(t *testing.T) {
	key, _ := ecdh.P256().GenerateKey(nil)
	receiver := ece.Receiver{PublicKey: key.PublicKey(), Auth: make([]byte, 16)}

	body, err := ece.Encrypt(make([]byte, ece.PayloadLimit), receiver)
	if err != nil || len(body) != 4096 {
		t.Errorf("len(body) = %d, err = %v, want 4096", len(body), err)
	}
	if _, err := ece.Encrypt(make([]byte, ece.PayloadLimit+1), receiver); err == nil {
		t.Error("one byte more encrypted, want an error")
	}
	if ece.PayloadLimit != 3993 {
		t.Errorf("PayloadLimit = %d, want 3993", ece.PayloadLimit)
	}
}
