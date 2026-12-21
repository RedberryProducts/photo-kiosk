package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"go.laravel.com/db"
	"time"
)

type Kiosk struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	TokenHash string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	PrintLimit         *int              `json:"print_limit"`
	PrintWarnAt        int               `json:"print_warn_at" db:",default"`
	SMSPhones          db.JSON[[]string] `json:"sms_phones" db:",default"`
	PrintedCount       int               `json:"printed_count"`
	LowPaperNotifiedAt *time.Time        `json:"low_paper_notified_at"`
}

// DefaultPrintWarnAt is how many receipts are left when the low-paper SMS goes out.
const DefaultPrintWarnAt = 20

// PaperLow reports whether the printed count has reached the kiosk's warning point.
func (k Kiosk) PaperLow() bool {
	return k.PrintLimit != nil && k.PrintedCount >= *k.PrintLimit-k.PrintWarnAt
}

func NewKioskToken() string {
	return "pk_" + rand.Text() + rand.Text()
}

func HashKioskToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
