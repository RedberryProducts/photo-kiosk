package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"go.laravel.com/model"
)

type Kiosk struct {
	model.Model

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

// Kiosks use a stateless request guard. They have no password or remember cookie.
func (k Kiosk) AuthIdentifier() string  { return strconv.FormatInt(k.ID, 10) }
func (Kiosk) AuthPassword() string      { return "" }
func (Kiosk) AuthRememberToken() string { return "" }

// KioskChannel is the private channel a kiosk and its web terminal talk on.
func KioskChannel(kioskID int64) string {
	return "kiosk." + strconv.FormatInt(kioskID, 10)
}
