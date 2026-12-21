package model

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
)

// Sealed is a message as it goes between viewer-connector and
// reporter-connector: Encrypted of rest-api-connector.json.
//
//	AES-256-GCM with a key derived from the passphrase by PBKDF2 with
//	HMAC-SHA256, and a salt and an iv of its own per message - what the Web
//	Crypto API of the browser writes and reads without a library of its own.
//	The systems file stays OpenPGP, see Encrypt: only this service reads it.
type Sealed struct {
	Salt       string `json:"salt"`
	IV         string `json:"iv"`
	Ciphertext string `json:"ciphertext"`
}

// sealIterations, saltSize and ivSize are those of Encrypted in
// rest-api-connector.json; viewer-connector uses the same.
const (
	sealIterations = 600000
	saltSize       = 16
	ivSize         = 12
)

// Seal encrypts plaintext with the passphrase as Sealed, as json.
//
// @implements SR_10@1.1.1
func Seal(plaintext, password []byte) ([]byte, error) {

	salt := make([]byte, saltSize)
	iv := make([]byte, ivSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	gcm, err := sealCipher(password, salt)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Sealed{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		IV:         base64.StdEncoding.EncodeToString(iv),
		Ciphertext: base64.StdEncoding.EncodeToString(gcm.Seal(nil, iv, plaintext, nil)),
	})
}

// Open decrypts a Sealed message, as json, with the passphrase; what is no
// such message, or was sealed with another passphrase, is an error.
//
// @implements SR_9@1.1.1, SR_12@1.1.1, SR_14@1.1.1
func Open(body, password []byte) ([]byte, error) {

	var sealed Sealed
	if err := json.Unmarshal(body, &sealed); err != nil {
		return nil, errors.New("no encrypted message: " + err.Error())
	}
	salt, err := base64.StdEncoding.DecodeString(sealed.Salt)
	if err != nil || len(salt) != saltSize {
		return nil, errors.New("no encrypted message: the salt is no 16 bytes in base64")
	}
	iv, err := base64.StdEncoding.DecodeString(sealed.IV)
	if err != nil || len(iv) != ivSize {
		return nil, errors.New("no encrypted message: the iv is no 12 bytes in base64")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(sealed.Ciphertext)
	if err != nil {
		return nil, errors.New("no encrypted message: the ciphertext is no base64")
	}
	gcm, err := sealCipher(password, salt)
	if err != nil {
		return nil, err
	}
	plaintext, err := gcm.Open(nil, iv, ciphertext, nil)
	if err != nil {
		return nil, errors.New("decryption failed")
	}
	return plaintext, nil
}

// sealCipher is AES-256-GCM with the key PBKDF2 derives from the passphrase
// and the salt.
func sealCipher(password, salt []byte) (cipher.AEAD, error) {

	key, err := pbkdf2.Key(sha256.New, string(password), salt, sealIterations, 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
