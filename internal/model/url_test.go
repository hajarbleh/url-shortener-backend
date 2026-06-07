package model

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// ── IsExpired ─────────────────────────────────────────────────────────────────

func TestIsExpired_NilExpiresAt(t *testing.T) {
	u := URL{LongURL: "https://example.com"}
	assert.False(t, u.IsExpired())
}

func TestIsExpired_FutureExpiresAt(t *testing.T) {
	future := time.Now().Add(time.Hour)
	u := URL{LongURL: "https://example.com", ExpiresAt: &future}
	assert.False(t, u.IsExpired())
}

func TestIsExpired_PastExpiresAt(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	u := URL{LongURL: "https://example.com", ExpiresAt: &past}
	assert.True(t, u.IsExpired())
}

// ── ValidateShortCode ─────────────────────────────────────────────────────────

func TestValidateShortCode(t *testing.T) {
	tests := []struct {
		name  string
		code  string
		valid bool
	}{
		{"single letter", "a", true},
		{"single digit", "9", true},
		{"alphanumeric mix", "abc123XYZ", true},
		{"all digits", "12345", true},
		{"all uppercase", "ABCDEF", true},
		{"exactly 20 chars", strings.Repeat("a", MaxShortCodeLength), true},
		{"empty string", "", false},
		{"21 chars — over limit", strings.Repeat("a", MaxShortCodeLength+1), false},
		{"hyphen", "my-code", false},
		{"underscore", "my_code", false},
		{"space", "my code", false},
		{"special chars", "abc!@#", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.valid, ValidateShortCode(tt.code), "code: %q", tt.code)
		})
	}
}
