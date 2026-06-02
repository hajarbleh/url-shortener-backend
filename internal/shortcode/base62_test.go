package shortcode

import (
	"regexp"
	"testing"
)

func TestRandom(t *testing.T) {
	pattern := regexp.MustCompile(`^[a-zA-Z0-9]+$`)

	seen := make(map[string]bool)
	for range 100 {
		code, err := Random(DefaultRandomLength)
		if err != nil {
			t.Fatalf("Random() error: %v", err)
		}
		if len(code) != DefaultRandomLength {
			t.Errorf("Random() length = %d, want %d", len(code), DefaultRandomLength)
		}
		if !pattern.MatchString(code) {
			t.Errorf("Random() = %q contains non-alphanumeric characters", code)
		}
		seen[code] = true
	}

	// 100 draws from a 56-billion space — any collision would be extraordinary
	if len(seen) < 99 {
		t.Errorf("Random() produced too many duplicates across 100 calls")
	}
}

func TestEncode(t *testing.T) {
	cases := []struct {
		id   uint
		want string
	}{
		{0, "0"},
		{1, "1"},
		{9, "9"},
		{10, "a"},
		{61, "Z"},
		{62, "10"},
		{1_000_000, "4c92"},
		{1_000_000_000, "15FTGg"},
	}

	for _, tc := range cases {
		got := Encode(tc.id)
		if got != tc.want {
			t.Errorf("Encode(%d) = %q, want %q", tc.id, got, tc.want)
		}
	}
}
