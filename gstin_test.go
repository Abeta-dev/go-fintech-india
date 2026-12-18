package fintechin

import (
	"testing"
)

func TestGSTINValidation(t *testing.T) {
	validGSTINs := []string{
		"29AACCG0527D1Z0", // Google India - Karnataka
		"27AACCG0527D1Z4", // Google India - Maharashtra
		"33AACCG0527D1ZB", // Google India - Tamil Nadu
		"06AACCG0527D1Z8", // Google India - Haryana
	}

	for _, g := range validGSTINs {
		if err := ValidateGSTIN(g); err != nil {
			t.Errorf("expected valid GSTIN for %s, got error: %v", g, err)
		}
		if !IsValidGSTIN(g) {
			t.Errorf("expected IsValidGSTIN to be true for %s", g)
		}
	}

	validEntityA, err := CalculateGSTINChecksum("29AACCG0527DAZ")
	if err != nil {
		t.Fatalf("CalculateGSTINChecksum failed: %v", err)
	}
	if err := ValidateGSTIN("29AACCG0527DAZ" + string(validEntityA)); err != nil {
		t.Errorf("expected valid GSTIN with entity code 'A', got %v", err)
	}

	// Position 13 == '0' must be rejected with ErrInvalidGSTINFormat even when Mod-36 checksum matches.
	zeroEntityCheck, err := CalculateGSTINChecksum("29AACCG0527D0Z")
	if err != nil {
		t.Fatalf("CalculateGSTINChecksum failed: %v", err)
	}
	zeroEntityGSTIN := "29AACCG0527D0Z" + string(zeroEntityCheck)

	invalidCases := []struct {
		input       string
		expectedErr error
	}{
		{"", ErrInvalidGSTINLength},
		{"29AACCG0527D1Z", ErrInvalidGSTINLength},
		{"29AACCG0527D1Z00", ErrInvalidGSTINLength},
		{"00AACCG0527D1Z0", ErrInvalidStateCode},     // 00 is not a valid state code
		{"45AACCG0527D1Z0", ErrInvalidStateCode},     // 45 is not a valid state code
		{"29123CG0527D1Z0", ErrInvalidPANFormat},     // Invalid PAN
		{"29AACCG0527D-Z0", ErrInvalidGSTINFormat},   // Invalid 13th char
		{zeroEntityGSTIN, ErrInvalidGSTINFormat},     // '0' at pos 13 disallowed by GSTN
		{"29AACCG0527D1A0", ErrInvalidGSTINFormat},   // 14th char not 'Z'
		{"29AACCG0527D1Z1", ErrInvalidGSTINChecksum}, // Corrupted checksum digit
		{"27AACCG0527D1Z0", ErrInvalidGSTINChecksum}, // Wrong check digit for state 27
	}

	for _, tc := range invalidCases {
		err := ValidateGSTIN(tc.input)
		if err != tc.expectedErr {
			t.Errorf("ValidateGSTIN(%q) expected error %v, got %v", tc.input, tc.expectedErr, err)
		}
		if IsValidGSTIN(tc.input) {
			t.Errorf("IsValidGSTIN(%q) expected false, got true", tc.input)
		}
	}
}

func TestStateNameAndCode(t *testing.T) {
	// Test StateName
	tests := []struct {
		code         string
		expectedName string
	}{
		{"01", "Jammu and Kashmir"},
		{"07", "Delhi"},
		{"27", "Maharashtra"},
		{"29", "Karnataka"},
		{"33", "Tamil Nadu"},
		{"38", "Ladakh"},
		{"97", "Other Territory"},
		{"99", "Centre Jurisdiction"},
	}

	for _, tc := range tests {
		name, err := StateName(tc.code)
		if err != nil {
			t.Errorf("StateName(%q) unexpected error: %v", tc.code, err)
		}
		if name != tc.expectedName {
			t.Errorf("StateName(%q) = %q, expected %q", tc.code, name, tc.expectedName)
		}
	}

	_, err := StateName("98")
	if err != ErrInvalidStateCode {
		t.Errorf("expected ErrInvalidStateCode for code 98, got %v", err)
	}

	// Test StateCode
	if code := StateCode("29AACCG0527D1Z0"); code != "29" {
		t.Errorf("StateCode() = %q, expected 29", code)
	}
	if code := StateCode("2"); code != "" {
		t.Errorf("StateCode() expected empty string for short input, got %q", code)
	}
}

func TestStateCodeFromAbbrev(t *testing.T) {
	tests := []struct {
		abbrev string
		want   string
	}{
		{"JK", "01"},
		{"HP", "02"},
		{"PB", "03"},
		{"CH", "04"},
		{"UK", "05"},
		{"UT", "05"},
		{"UA", "05"},
		{"HR", "06"},
		{"DL", "07"},
		{"RJ", "08"},
		{"UP", "09"},
		{"BR", "10"},
		{"SK", "11"},
		{"AR", "12"},
		{"NL", "13"},
		{"MN", "14"},
		{"MZ", "15"},
		{"TR", "16"},
		{"ML", "17"},
		{"AS", "18"},
		{"WB", "19"},
		{"JH", "20"},
		{"OD", "21"},
		{"OR", "21"},
		{"CG", "22"},
		{"CT", "22"},
		{"MP", "23"},
		{"GJ", "24"},
		{"DNHDD", "26"},
		{"DH", "26"},
		{"DN", "26"},
		{"DD", "26"},
		{"DNH", "26"},
		{"MH", "27"},
		{"KA", "29"},
		{"GA", "30"},
		{"LD", "31"},
		{"KL", "32"},
		{"TN", "33"},
		{"PY", "34"},
		{"AN", "35"},
		{"TG", "36"},
		{"TS", "36"},
		{"AP", "37"},
		{"AD", "37"},
		{"LA", "38"},
		{"OT", "97"},
		{"CJ", "99"},
		// Case-insensitive and whitespace-trimmed
		{" mh ", "27"},
		{"dl", "07"},
		{"ts", "36"},
		{"dnhdd", "26"},
	}

	seenCodes := make(map[string]bool)
	for _, tc := range tests {
		got, err := StateCodeFromAbbrev(tc.abbrev)
		if err != nil {
			t.Errorf("StateCodeFromAbbrev(%q) unexpected error: %v", tc.abbrev, err)
			continue
		}
		if got != tc.want {
			t.Errorf("StateCodeFromAbbrev(%q) = %q, want %q", tc.abbrev, got, tc.want)
		}
		if _, err := StateName(got); err != nil {
			t.Errorf("StateCodeFromAbbrev(%q) returned invalid GST state code %q: %v", tc.abbrev, got, err)
		}
		seenCodes[got] = true
	}
	if len(seenCodes) != 38 {
		t.Errorf("expected 38 distinct GST state/UT/jurisdiction codes, got %d", len(seenCodes))
	}

	for _, bad := range []string{"", "   ", "XX", "ZZ", "27"} {
		if _, err := StateCodeFromAbbrev(bad); err != ErrInvalidStateCode {
			t.Errorf("StateCodeFromAbbrev(%q) error = %v, want ErrInvalidStateCode", bad, err)
		}
	}
}

func TestExtractPAN(t *testing.T) {
	gstin := "29AACCG0527D1Z0"
	pan := ExtractPAN(gstin)
	if pan != "AACCG0527D" {
		t.Errorf("ExtractPAN(%q) = %q, expected AACCG0527D", gstin, pan)
	}

	// Invalid GSTIN should return empty string
	if ExtractPAN("INVALID") != "" {
		t.Errorf("expected empty string for invalid GSTIN")
	}
	if ExtractPAN("2912345678901Z0") != "" {
		t.Errorf("expected empty string for invalid embedded PAN")
	}
	if _, err := CalculateGSTINChecksum("29AACCG0527D1"); err != ErrInvalidGSTINLength {
		t.Errorf("CalculateGSTINChecksum short expected ErrInvalidGSTINLength, got %v", err)
	}
	if _, err := CalculateGSTINChecksum("29AACCG0527D1!"); err != ErrInvalidGSTINFormat {
		t.Errorf("CalculateGSTINChecksum invalid char expected ErrInvalidGSTINFormat, got %v", err)
	}
}

func BenchmarkValidateGSTIN(b *testing.B) {
	testGSTIN := "29AACCG0527D1Z0"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ValidateGSTIN(testGSTIN); err != nil {
			b.Fatal(err)
		}
	}
}
