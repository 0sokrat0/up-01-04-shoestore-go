package order

import (
	"testing"
)

func TestParseComposition(t *testing.T) {
	known := map[string]bool{"А112Т4": true, "G843H5": true}
	tests := []struct {
		text    string
		want    int
		wantErr bool
	}{
		{"А112Т4, 2, G843H5, 1", 2, false},
		{"А112Т4,2", 1, false},
		{"", 0, true},
		{"А112Т4", 0, true},
		{"А112Т4, 2, G843H5", 0, true},
		{"Z000, 1", 0, true},
		{"А112Т4, 0", 0, true},
		{"А112Т4, x", 0, true},
		{"А112Т4, 1, А112Т4, 2", 0, true},
	}
	for _, tc := range tests {
		lines, err := parseComposition(tc.text, known)
		if (err != nil) != tc.wantErr || len(lines) != tc.want {
			t.Errorf("parseComposition(%q) = %v, %v; want %d lines, error=%v", tc.text, lines, err, tc.want, tc.wantErr)
		}
	}
}

func TestParseDates(t *testing.T) {
	if _, _, err := parseDates("2026-12-01", "2026-12-05"); err != nil {
		t.Errorf("valid dates rejected: %v", err)
	}
	if _, _, err := parseDates("2026-12-05", "2026-12-01"); err == nil {
		t.Error("delivery before order accepted")
	}
	if _, _, err := parseDates("", "2026-12-01"); err == nil {
		t.Error("empty date accepted")
	}
}
