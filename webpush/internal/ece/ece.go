// Package ece encrypts Web Push messages with the aes128gcm content coding of
// RFC 8188, keyed as RFC 8291 describes.
package ece

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
)

const (
	recordSize = 4096
	saltLength = 16
	keyLength  = 65
	tagLength  = 16
	header     = saltLength + 4 + 1 + keyLength
)

// PayloadLimit is the largest payload whose encrypted body fits in the 4,096
// bytes every push service accepts (RFC 8030): the body adds a header, a
// delimiter, and an authentication tag.
const PayloadLimit = recordSize - header - 1 - tagLength

// Receiver is a browser's subscription keys.
type Receiver struct {
	// PublicKey is the subscription's p256dh key.
	PublicKey *ecdh.PublicKey
	// Auth is the subscription's 16-byte authentication secret.
	Auth []byte
}

// Encrypt encrypts plaintext for receiver with a new sender key and salt.
func Encrypt(plaintext []byte, receiver Receiver) ([]byte, error) {
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	return EncryptWith(plaintext, receiver, sender, salt)
}

// EncryptWith encrypts plaintext for receiver with the given sender key and
// salt, so a test can check RFC 8291's example byte for byte.
func EncryptWith(plaintext []byte, receiver Receiver, sender *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(plaintext) > PayloadLimit {
		return nil, errors.New("the payload is too large for one record")
	}
	shared, err := sender.ECDH(receiver.PublicKey)
	if err != nil {
		return nil, err
	}
	receiverKey := receiver.PublicKey.Bytes()
	senderKey := sender.PublicKey().Bytes()
	ikm, err := hkdf.Key(sha256.New, shared, receiver.Auth, "WebPush: info\x00"+string(receiverKey)+string(senderKey), 32)
	if err != nil {
		return nil, err
	}
	key, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	body := make([]byte, 0, header+len(plaintext)+1+tagLength)
	body = append(body, salt...)
	body = binary.BigEndian.AppendUint32(body, recordSize)
	body = append(body, byte(len(senderKey)))
	body = append(body, senderKey...)
	record := append(append([]byte{}, plaintext...), 0x02)

	return gcm.Seal(body, nonce, record, nil), nil
}
