package product

import (
	"testing"
)

func TestParsePrice(t *testing.T) {
	tests := []struct {
		text    string
		want    int64
		wantErr bool
	}{
		{"1999,90", 199990, false},
		{"1999.9", 199990, false},
		{" 5 ", 500, false},
		{"0,01", 1, false},
		{"0", 0, true},
		{"-5", 0, true},
		{"10,999", 0, true},
		{"abc", 0, true},
		{"", 0, true},
		{"1 000", 0, true},
	}
	for _, tc := range tests {
		got, err := parsePrice(tc.text)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("parsePrice(%q) = %d, %v; want %d, error=%v", tc.text, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestParseDiscount(t *testing.T) {
	for _, text := range []string{"0", "15", "100"} {
		if _, err := parseDiscount(text); err != nil {
			t.Errorf("parseDiscount(%q) failed: %v", text, err)
		}
	}
	for _, text := range []string{"-1", "101", "1.5", "", "x"} {
		if _, err := parseDiscount(text); err == nil {
			t.Errorf("parseDiscount(%q) succeeded, want an error", text)
		}
	}
}
