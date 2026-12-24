package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/model"
)

type Kiosk struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	PrintingDisabled bool       `json:"printing_disabled"`
	TokenHash        string     `json:"-"`
	DeletedAt        *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Kiosks leaves out deleted kiosks. Their rows stay because photo sessions and assignment history point at them.
func Kiosks() *model.Builder[Kiosk] {
	return model.Query[Kiosk]().WhereNull("deleted_at")
}

func NewKioskToken() string {
	return "pk_" + rand.Text() + rand.Text()
}

func HashKioskToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
