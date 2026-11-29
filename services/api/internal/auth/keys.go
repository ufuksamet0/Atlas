package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"atlas/api/internal/store"
)

func Generate() (raw, prefix, hash string, err error) {
	var b [24]byte
	if _, err = rand.Read(b[:]); err != nil {
		return "", "", "", err
	}
	raw = "at_" + hex.EncodeToString(b[:])
	h := sha256.Sum256([]byte(raw))
	return raw, raw[:8], hex.EncodeToString(h[:]), nil
}

func HashOf(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func Validate(s *store.Memory, raw string) (store.APIKey, error) {
	raw = strings.TrimPrefix(raw, "Bearer ")
	h := HashOf(raw)
	for _, k := range s.Keys {
		if k.Hash == h {
			if k.Revoked {
				return store.APIKey{}, errors.New("revoked")
			}
			return k, nil
		}
	}
	return store.APIKey{}, errors.New("invalid")
}

// Seal encrypts with AES-GCM; key padded/truncated to 32 bytes (dev default documented).
func Seal(key, plaintext string) ([]byte, error) {
	k := make([]byte, 32)
	copy(k, []byte(key))
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, []byte(plaintext), nil), nil
}

func Open(key string, sealed []byte) (string, error) {
	k := make([]byte, 32)
	copy(k, []byte(key))
	block, err := aes.NewCipher(k)
	if err != nil {
		return "", err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	plain, err := g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], nil)
	return string(plain), err
}

func ValidateEnroll(s *store.Memory, raw string) (store.NodeCert, error) {
	raw = strings.TrimPrefix(raw, "Bearer ")
	h := HashOf(raw)
	for _, e := range s.Certs {
		if e.TokenHash == h {
			if e.Revoked {
				return store.NodeCert{}, errors.New("revoked")
			}
			return e, nil
		}
	}
	return store.NodeCert{}, errors.New("invalid")
}
