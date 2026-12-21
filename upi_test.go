package fintechin

import (
	"strings"
	"testing"
)

func TestUPIValidation(t *testing.T) {
	validVPAs := []string{
		"merchant@okhdfcbank",
		"user.name@okaxis",
		"9876543210@paytm",
		"user-sub_acc@ybl",
		"test1234@upi",
		"john.doe.123@icici",
	}

	for _, vpa := range validVPAs {
		if err := ValidateUPI(vpa); err != nil {
			t.Errorf("expected valid UPI for %s, got error: %v", vpa, err)
		}
		if !IsValidUPI(vpa) {
			t.Errorf("expected IsValidUPI to be true for %s", vpa)
		}
	}

	invalidCases := []struct {
		input       string
		expectedErr error
	}{
		{"", ErrInvalidUPIFormat},
		{"noatsign", ErrInvalidUPIFormat},
		{"multiple@@signs", ErrInvalidUPIFormat},
		{"@nohandle", ErrInvalidUPIFormat},
		{"nouser@", ErrInvalidUPIFormat},
		{".startwithdot@upi", ErrInvalidUPIUsername},
		{"endwithdot.@upi", ErrInvalidUPIUsername},
		{"consecutive..dots@upi", ErrInvalidUPIUsername},
		{"invalid char@upi", ErrInvalidUPIUsername},
		{"user@a", ErrInvalidUPIHandle}, // handle < 2 chars
		{"user@bad#handle", ErrInvalidUPIHandle},
	}

	for _, tc := range invalidCases {
		err := ValidateUPI(tc.input)
		if err != tc.expectedErr {
			t.Errorf("ValidateUPI(%q) expected error %v, got %v", tc.input, tc.expectedErr, err)
		}
		if IsValidUPI(tc.input) {
			t.Errorf("IsValidUPI(%q) expected false, got true", tc.input)
		}
	}
}

func TestKnownPSPHandle(t *testing.T) {
	if !IsKnownPSPHandle("okaxis") {
		t.Errorf("expected okaxis to be recognized as known PSP")
	}
	if !IsKnownPSPHandle("OKHDFCBANK") {
		t.Errorf("expected case-insensitive match for OKHDFCBANK")
	}
	if !IsKnownPSPHandle("paytm") {
		t.Errorf("expected paytm to be recognized as known PSP")
	}
	if IsKnownPSPHandle("unknownpsp123") {
		t.Errorf("expected unknownpsp123 to not be recognized as known PSP")
	}
}

func TestGenerateAndParseUPIURI(t *testing.T) {
	params := UPIParams{
		PayeeAddress: "store@okhdfcbank",
		PayeeName:    "Super Mart",
		Amount:       "500.50",
		Currency:     "INR",
		Note:         "Groceries & Essentials",
		RefID:        "TXN123456789",
		MerchantCode: "5411",
		URL:          "https://example.com/order/123",
	}

	uri, err := GenerateUPIURI(params)
	if err != nil {
		t.Fatalf("GenerateUPIURI failed: %v", err)
	}

	if !strings.HasPrefix(uri, "upi://pay?") {
		t.Fatalf("expected URI to start with 'upi://pay?', got %q", uri)
	}

	parsed, err := ParseUPIURI(uri)
	if err != nil {
		t.Fatalf("ParseUPIURI failed: %v", err)
	}

	if parsed.PayeeAddress != params.PayeeAddress {
		t.Errorf("PayeeAddress = %q, expected %q", parsed.PayeeAddress, params.PayeeAddress)
	}
	if parsed.PayeeName != params.PayeeName {
		t.Errorf("PayeeName = %q, expected %q", parsed.PayeeName, params.PayeeName)
	}
	if parsed.Amount != params.Amount {
		t.Errorf("Amount = %q, expected %q", parsed.Amount, params.Amount)
	}
	if parsed.Currency != params.Currency {
		t.Errorf("Currency = %q, expected %q", parsed.Currency, params.Currency)
	}
	if parsed.Note != params.Note {
		t.Errorf("Note = %q, expected %q", parsed.Note, params.Note)
	}
	if parsed.RefID != params.RefID {
		t.Errorf("RefID = %q, expected %q", parsed.RefID, params.RefID)
	}
	if parsed.MerchantCode != params.MerchantCode {
		t.Errorf("MerchantCode = %q, expected %q", parsed.MerchantCode, params.MerchantCode)
	}
	if parsed.URL != params.URL {
		t.Errorf("URL = %q, expected %q", parsed.URL, params.URL)
	}

	// Test ParseUPIURI with path "/pay" (no host), trailing slash, and default currency
	for _, validURI := range []string{
		"upi:///pay?pa=store@okhdfcbank",
		"upi:///pay/?pa=store@okhdfcbank",
		"upi://pay/?pa=store@okhdfcbank",
		"upi://pay?pa=store@okhdfcbank&url=http://example.com/receipt",
	} {
		parsedPath, err := ParseUPIURI(validURI)
		if err != nil {
			t.Fatalf("ParseUPIURI(%q) failed: %v", validURI, err)
		}
		if parsedPath.Currency != "INR" {
			t.Errorf("ParseUPIURI(%q) Currency = %q, want INR", validURI, parsedPath.Currency)
		}
	}

	// Test ParseUPIURI error cases
	if _, err := ParseUPIURI("upi://pay?pn=Store"); err != ErrInvalidUPIMissingPayee {
		t.Errorf("expected ErrInvalidUPIMissingPayee, got %v", err)
	}
	if _, err := ParseUPIURI("upi://pay?pa=invalid_vpa"); err == nil {
		t.Error("expected error for invalid pa in ParseUPIURI")
	}

	// AB-HR-04: Reject unexpected path segments, userinfo, and malformed query encodings
	badSchemeURIs := []string{
		"http://pay?pa=store@okhdfcbank",
		"upi://evil?pa=store@okhdfcbank",
		"upi://pay/evil?pa=store@okhdfcbank",
		"upi://pay/evil/path?pa=store@okhdfcbank",
		"upi:///pay/evil?pa=store@okhdfcbank",
		"upi://user@pay?pa=store@okhdfcbank",
		"upi://pay//?pa=store@okhdfcbank",
	}
	for _, raw := range badSchemeURIs {
		if _, err := ParseUPIURI(raw); err != ErrInvalidUPIScheme {
			t.Errorf("ParseUPIURI(%q) err = %v, want ErrInvalidUPIScheme", raw, err)
		}
	}
	if _, err := ParseUPIURI("upi://pay?pa=store@okhdfcbank&tn=%ZZ"); err == nil {
		t.Error("expected error for malformed query percent-encoding in ParseUPIURI")
	}

	// AB-HR-04: Reject percent-encoded CR/LF in decoded parameters
	crlfURIs := []string{
		"upi://pay?pa=store@okhdfcbank&tn=hello%0d%0aInjected:evil",
		"upi://pay?pa=store@okhdfcbank&pn=Store%0aLine2",
		"upi://pay?pa=store@okhdfcbank&tr=REF%0d123",
		"upi://pay?pa=store@okhdfcbank%0a&pn=Store",
	}
	for _, raw := range crlfURIs {
		if _, err := ParseUPIURI(raw); err != ErrInvalidUPICRLF {
			t.Errorf("ParseUPIURI(%q) err = %v, want ErrInvalidUPICRLF", raw, err)
		}
	}

	// AB-HR-04: Validate 'am' in ParseUPIURI with isValidUPIAmount
	badAmountURIs := []string{
		"upi://pay?pa=store@okhdfcbank&am=-10.00",
		"upi://pay?pa=store@okhdfcbank&am=0",
		"upi://pay?pa=store@okhdfcbank&am=NaN",
		"upi://pay?pa=store@okhdfcbank&am=Inf",
		"upi://pay?pa=store@okhdfcbank&am=10.999",
		"upi://pay?pa=store@okhdfcbank&am=1e5",
		"upi://pay?pa=store@okhdfcbank&am=abc",
	}
	for _, raw := range badAmountURIs {
		if _, err := ParseUPIURI(raw); err != ErrInvalidUPIAmount {
			t.Errorf("ParseUPIURI(%q) err = %v, want ErrInvalidUPIAmount", raw, err)
		}
	}

	// AB-HR-04: Validate 'url' scheme (http:// or https:// with host only) in both GenerateUPIURI and ParseUPIURI
	badURLs := []string{
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"file:///etc/passwd",
		"ftp://example.com/order",
		"https://",
		"http://",
		"/relative/path",
		"://bad-url",
	}
	for _, badURL := range badURLs {
		if _, err := GenerateUPIURI(UPIParams{
			PayeeAddress: "store@okhdfcbank",
			URL:          badURL,
		}); err != ErrInvalidUPIURL {
			t.Errorf("GenerateUPIURI(url=%q) err = %v, want ErrInvalidUPIURL", badURL, err)
		}
		if _, err := ParseUPIURI("upi://pay?pa=store@okhdfcbank&url=" + badURL); err != ErrInvalidUPIURL {
			t.Errorf("ParseUPIURI(url=%q) err = %v, want ErrInvalidUPIURL", badURL, err)
		}
	}
}

func TestGenerateUPIURICRLFInjection(t *testing.T) {
	malicious := UPIParams{
		PayeeAddress: "hacker@upi\r\nInjected-Header: evil",
		PayeeName:    "Hacker",
	}

	_, err := GenerateUPIURI(malicious)
	if err != ErrInvalidUPICRLF {
		t.Errorf("expected ErrInvalidUPICRLF, got %v", err)
	}
}

func TestGenerateUPIURIInvalidAmount(t *testing.T) {
	validAmounts := []string{"1", "100", "0.01", "0.5", "500.50", "99999.99"}
	for _, amt := range validAmounts {
		p := UPIParams{
			PayeeAddress: "merchant@upi",
			Amount:       amt,
		}
		if _, err := GenerateUPIURI(p); err != nil {
			t.Errorf("GenerateUPIURI(amount=%q) unexpected error: %v", amt, err)
		}
	}

	invalidAmounts := []string{
		"-10.00", "0", "0.00", "abc", "10.999",
		"NaN", "nan", "+Inf", "-Inf", "Inf", "infinity",
		"1e99", "1e2", "1_000", "0x1p10",
		".50", "10.", "1.2.3", "+10.00", " 10.00",
		strings.Repeat("9", 400),
	}
	for _, amt := range invalidAmounts {
		p := UPIParams{
			PayeeAddress: "merchant@upi",
			Amount:       amt,
		}
		_, err := GenerateUPIURI(p)
		if err != ErrInvalidUPIAmount {
			t.Errorf("GenerateUPIURI(amount=%q) expected ErrInvalidUPIAmount, got %v", amt, err)
		}
	}
}

func BenchmarkValidateUPI(b *testing.B) {
	vpa := "merchant.store-123@okhdfcbank"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ValidateUPI(vpa); err != nil {
			b.Fatal(err)
		}
	}
}
