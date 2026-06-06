package model

import (
	"regexp"
	"time"
)

var shortCodePattern = regexp.MustCompile(`^[a-zA-Z0-9]+$`)

const MaxShortCodeLength = 20

type URL struct {
	ID        uint       `gorm:"primaryKey;autoIncrement"`
	ShortCode *string    `gorm:"type:varchar(20);uniqueIndex"`
	LongURL   string     `gorm:"type:text;not null"`
	ExpiresAt *time.Time `gorm:"index"`
	CreatedAt time.Time  `gorm:"not null;autoCreateTime"`
}

func (URL) TableName() string { return "url_tab" }

func (u *URL) IsExpired() bool {
	return u.ExpiresAt != nil && time.Now().After(*u.ExpiresAt)
}

// ValidateShortCode checks the length and character constraints applied at the
// DB level, so application code can reject invalid input before hitting the DB.
func ValidateShortCode(code string) bool {
	return len(code) > 0 && len(code) <= MaxShortCodeLength && shortCodePattern.MatchString(code)
}
