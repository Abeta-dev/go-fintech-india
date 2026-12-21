package fintechin

import (
	"math"
	"testing"
)

func TestFormatINR(t *testing.T) {
	tests := []struct {
		paise int64
		want  string
	}{
		{0, "0.00"},
		{1, "0.01"},
		{50, "0.50"},
		{100, "1.00"},
		{100000, "1,000.00"},
		{10000000, "1,00,000.00"},      // 1 Lakh Rupees
		{1000000000, "1,00,00,000.00"}, // 1 Crore Rupees
		{123456789, "12,34,567.89"},
		{-5000000, "-50,000.00"},
		{-1, "-0.01"},
		{-100, "-1.00"},
	}

	for _, tt := range tests {
		got := FormatINR(tt.paise)
		if got != tt.want {
			t.Errorf("FormatINR(%d) = %q, want %q", tt.paise, got, tt.want)
		}
	}
}

func TestFormatINRSymbol(t *testing.T) {
	tests := []struct {
		paise int64
		want  string
	}{
		{0, "₹0.00"},
		{123456789, "₹12,34,567.89"},
		{-5000000, "-₹50,000.00"},
		{100, "₹1.00"},
		{-100, "-₹1.00"},
	}

	for _, tt := range tests {
		got := FormatINRSymbol(tt.paise)
		if got != tt.want {
			t.Errorf("FormatINRSymbol(%d) = %q, want %q", tt.paise, got, tt.want)
		}
	}
}

func TestParseINR(t *testing.T) {
	valid := []struct {
		input string
		want  int64
	}{
		{"₹12,34,567.89", 123456789},
		{"12,34,567.89", 123456789},
		{"1234567.89", 123456789},
		{"-₹50,000.00", -5000000},
		{"₹ -50,000.00", -5000000},
		{"-50,000.00", -5000000},
		{"Rs. 1,000.50", 100050},
		{"Rs 1,000.50", 100050},
		{"INR 500", 50000},
		{"(500.00)", -50000},
		{"(₹500.00)", -50000},
		{"+100", 10000},
		{"+₹1,000.50", 100050},
		{"0.5", 50},
		{".5", 50},
		{".05", 5},
		{"0.05", 5},
		{"0", 0},
		{"-0", 0},
		{"-0.00", 0},
		{"100", 10000},
		{"-100", -10000},
		{"100.555", 10056},
		{"100.554", 10055},
		{"0.285", 29},
		{"-0.285", -29},
		{"0.995", 100},
		{"-0.995", -100},
		{"100.", 10000},
		{"-.5", -50},
		{"92233720368547758.07", math.MaxInt64},
		{"-92233720368547758.08", math.MinInt64},
		{"-92233720368547758.084", math.MinInt64},
		{"92233720368547757.995", 9223372036854775800},
	}

	for _, tt := range valid {
		m, err := ParseINR(tt.input)
		if err != nil {
			t.Errorf("ParseINR(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if m.Paise() != tt.want {
			t.Errorf("ParseINR(%q) = %d paise, want %d paise", tt.input, m.Paise(), tt.want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"₹",
		".",
		",",
		"abc",
		"1.2.3",
		"12a34",
		"100.5a",
		"₹ --50",
		"++100",
		"+-100",
		"-+100",
		"(+100)",
		"(-100)",
		"(₹ +100)",
		"(₹ -100)",
		"((100))",
		"()",
		"99999999999999999999999999999.00",
		"92233720368547759.00",
		"92233720368547758.08",
		"92233720368547758.075",
		"-92233720368547758.085",
		"-92233720368547758.09",
		"-92233720368547759.00",
		"100.5,0",
		"100.50,",
		"1e309",
		"₹ Rs. 100",
		"₹ Rs 100",
		"₹ INR 100",
		"1.\u0660",
		"1.१",
		"१२३",
	}

	for _, s := range invalid {
		if _, err := ParseINR(s); err == nil {
			t.Errorf("ParseINR(%q) expected error, got nil", s)
		}
	}
}

func TestAppendINR(t *testing.T) {
	buf := make([]byte, 0, 64)
	got := AppendINR(buf, 123456789)
	if string(got) != "12,34,567.89" {
		t.Errorf("AppendINR = %q, want %q", string(got), "12,34,567.89")
	}

	gotSymbol := AppendINRSymbol(buf, -5000000)
	if string(gotSymbol) != "-₹50,000.00" {
		t.Errorf("AppendINRSymbol = %q, want %q", string(gotSymbol), "-₹50,000.00")
	}

	// Verify zero allocations when buffer is pre-allocated
	allocs := testing.AllocsPerRun(100, func() {
		b := make([]byte, 0, 48)
		_ = AppendINR(b, 123456789)
	})
	// The only alloc is the make([]byte), AppendINR itself adds 0.
	if allocs > 1 {
		t.Errorf("expected at most 1 alloc for make, got %f", allocs)
	}
}

func BenchmarkFormatINR(b *testing.B) {
	paise := int64(123456789)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = FormatINR(paise)
	}
}

func BenchmarkAppendINR(b *testing.B) {
	paise := int64(123456789)
	buf := make([]byte, 0, 48)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = AppendINR(buf[:0], paise)
	}
}

func BenchmarkParseINR(b *testing.B) {
	s := "₹12,34,567.89"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = ParseINR(s)
	}
}
