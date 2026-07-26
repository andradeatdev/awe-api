package password

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"

	"golang.org/x/crypto/bcrypt"
)

type Hasher struct {
	secret []byte
	cost   int
}

// NewHasher returns a new password hasher.
func NewHasher(secret string, cost int) *Hasher {
	return &Hasher{
		secret: []byte(secret),
		cost:   cost,
	}
}

func (h *Hasher) prepare(password string) string {
	mac := hmac.New(sha256.New, h.secret)
	mac.Write([]byte(password))

	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Hash hashes the given password using bcrypt.
func (h *Hasher) Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(h.prepare(password)), h.cost)
	if err != nil {
		return "", err
	}

	return string(bytes), nil
}

// Compare compares the given password with the hash.
func (h *Hasher) Compare(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(h.prepare(password)))
}
