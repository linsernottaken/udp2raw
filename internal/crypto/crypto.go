package crypto2

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/binary"
	"errors"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

var (
	ErrHMACMismatch = errors.New("HMAC mismatch: possible tampering or replay")
	ErrReplay       = errors.New("replay detected: packet too old")
	ErrInvalidKey   = errors.New("invalid key length")
	ErrFailedUnpad  = errors.New("failed to unpad")
)

const (
	BlockSize    = aes.BlockSize // 16
	HMACSize     = sha1.Size     // 20
	TsSize       = 8             // uint64 timestamp
	ReplayWindow = time.Minute   // Max age for anti-replay
	SaltSize     = 16            // For PBKDF2
	Iterations   = 1000          // PBKDF2 rounds
	KeySize      = 16            // AES-128
	IVSize       = BlockSize     // Per-packet IV
)

// Key holds the derived secret.
type Key [KeySize]byte

// NewKey derives a 16-byte key from password using PBKDF2-SHA1.
const (
	DefaultSalt = "udp2rawsalt123456" // 16 bytes, fixed for simplicity
)

func NewKey(password, salt string) Key {
	if salt == "" {
		salt = DefaultSalt // Fallback to fixed salt
	}
	dk := pbkdf2.Key([]byte(password), []byte(salt), Iterations, KeySize, sha1.New)
	var k Key
	copy(k[:], dk)
	return k
}

// Encrypt: IV + padded ciphertext + ts + HMAC(ts + ciphertext)
func (k Key) Encrypt(data []byte) ([]byte, error) {
	iv := make([]byte, IVSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	mode := cipher.NewCBCEncrypter(block, iv)
	padded := pkcs7Pad(data)
	ciphertext := make([]byte, len(padded))
	mode.CryptBlocks(ciphertext, padded)

	ts := make([]byte, TsSize)
	binary.BigEndian.PutUint64(ts, uint64(time.Now().UnixNano()))

	h := hmac.New(sha1.New, k[:])
	h.Write(ts)
	h.Write(ciphertext)
	mac := h.Sum(nil)

	out := make([]byte, IVSize+len(ciphertext)+TsSize+HMACSize)
	copy(out[0:], iv)
	copy(out[IVSize:], ciphertext)
	copy(out[IVSize+len(ciphertext):], ts)
	copy(out[IVSize+len(ciphertext)+TsSize:], mac)
	return out, nil
}

// Decrypt: Verify HMAC, check ts, decrypt.
func (k Key) Decrypt(data []byte) ([]byte, error) {
	if len(data) < IVSize+TsSize+HMACSize {
		return nil, errors.New("encrypted data too short")
	}

	iv := data[:IVSize]
	ciphertextLen := len(data) - IVSize - TsSize - HMACSize
	ciphertext := data[IVSize : IVSize+ciphertextLen]
	ts := data[IVSize+ciphertextLen : IVSize+ciphertextLen+TsSize]
	mac := data[IVSize+ciphertextLen+TsSize:]

	// Verify HMAC
	h := hmac.New(sha1.New, k[:])
	h.Write(ts)
	h.Write(ciphertext)
	if !hmac.Equal(mac, h.Sum(nil)) {
		return nil, ErrHMACMismatch
	}

	// Anti-replay
	decTs := int64(binary.BigEndian.Uint64(ts))
	if time.Since(time.Unix(0, decTs)) > ReplayWindow {
		return nil, ErrReplay
	}

	// Decrypt
	block, err := aes.NewCipher(k[:])
	if err != nil {
		return nil, err
	}
	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)
	unpad, err := pkcs7Unpad(plaintext)
	if err != nil {
		return nil, ErrFailedUnpad
	}
	return unpad, nil
}

// pkcs7Pad/Unpad (unchanged from previous)
func pkcs7Pad(data []byte) []byte {
	padLen := BlockSize - len(data)%BlockSize
	pad := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(data, pad...)
}

func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}
	padLen := int(data[len(data)-1])
	if padLen > BlockSize || padLen > len(data) {
		return nil, errors.New("invalid padding")
	}
	for i := len(data) - padLen; i < len(data); i++ {
		if data[i] != byte(padLen) {
			return nil, errors.New("invalid padding")
		}
	}
	return data[:len(data)-padLen], nil
}
