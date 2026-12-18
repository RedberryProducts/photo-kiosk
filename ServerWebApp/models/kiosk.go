package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type Kiosk struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	TokenHash string    `json:"-"`
	EventID   *int64    `json:"event_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewKioskToken returns a random token for a kiosk's .env file. Only its hash is stored.
func NewKioskToken() string {
	return rand.Text() + rand.Text()
}

// HashKioskToken is unsalted SHA-256 so a kiosk can be looked up by its token; the token is random, not a password.
func HashKioskToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
