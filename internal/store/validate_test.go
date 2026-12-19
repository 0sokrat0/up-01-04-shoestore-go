package store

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
		got, err := ParsePrice(tc.text)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("ParsePrice(%q) = %d, %v; want %d, error=%v", tc.text, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestParseDiscount(t *testing.T) {
	for _, text := range []string{"0", "15", "100"} {
		if _, err := ParseDiscount(text); err != nil {
			t.Errorf("ParseDiscount(%q) failed: %v", text, err)
		}
	}
	for _, text := range []string{"-1", "101", "1.5", "", "x"} {
		if _, err := ParseDiscount(text); err == nil {
			t.Errorf("ParseDiscount(%q) succeeded, want an error", text)
		}
	}
}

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
		lines, err := ParseComposition(tc.text, known)
		if (err != nil) != tc.wantErr || len(lines) != tc.want {
			t.Errorf("ParseComposition(%q) = %v, %v; want %d lines, error=%v", tc.text, lines, err, tc.want, tc.wantErr)
		}
	}
}

func TestParseDates(t *testing.T) {
	if _, _, err := ParseDates("2026-12-01", "2026-12-05"); err != nil {
		t.Errorf("valid dates rejected: %v", err)
	}
	if _, _, err := ParseDates("2026-12-05", "2026-12-01"); err == nil {
		t.Error("delivery before order accepted")
	}
	if _, _, err := ParseDates("", "2026-12-01"); err == nil {
		t.Error("empty date accepted")
	}
}

func TestFilterProducts(t *testing.T) {
	products := []Product{
		{Article: "A1", Title: "Ботинки", Supplier: "Kari", Stock: 5},
		{Article: "A2", Title: "Туфли", Supplier: "Обувь для вас", Stock: 1},
		{Article: "A3", Title: "Сапоги", Supplier: "Kari", Stock: 9},
	}
	got := FilterProducts(products, Query{Supplier: "Kari", Sort: SortStockDesc})
	if len(got) != 2 || got[0].Article != "A3" {
		t.Errorf("filter by supplier with sorting = %v", got)
	}
	got = FilterProducts(products, Query{Search: "тУфЛи"})
	if len(got) != 1 || got[0].Article != "A2" {
		t.Errorf("case-insensitive search = %v", got)
	}
}
