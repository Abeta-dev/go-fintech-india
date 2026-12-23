package fintechin

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

// FuzzValidateAadhaar fuzzes Aadhaar validation and formatting logic.
// Tests random strings, non-ASCII runes, extremely long strings, and boundary prefixes.
// Asserts that no combination causes panics or unexpected crashes.
func FuzzValidateAadhaar(f *testing.F) {
	seeds := []string{
		"3675 9834 6012",
		"367598346012",
		"3675-9834-6012",
		"012345678901",
		"112345678901",
		"",
		"1",
		"123",
		"12345678901",
		"1234567890123",
		"abcdefghijkl",
		"1234 5678 901",
		"1234  5678 9012",
		"1234-5678_9012",
		"३६७५९८३४६०१२",
		"1234 5678 901\x00",
		"\xff\xfe\xfd",
		strings.Repeat("9", 1000),
		strings.Repeat("0", 14),
		"            ",
		" 367598346012 ",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, s string) {
		_ = ValidateAadhaar(s)
		_ = IsValidAadhaar(s)
		_, _ = CalculateVerhoeffCheckDigit(s)
		_ = MaskAadhaar(s)
		_ = FormatAadhaar(s)
	})
}

// FuzzValidateGSTIN fuzzes GSTIN validation, checksum, and PAN extraction logic.
// Tests arbitrary byte slices, malformed lengths, invalid state codes, and non-alphanumerics.
// Asserts no panics or slice bounds errors.
func FuzzValidateGSTIN(f *testing.F) {
	seeds := []string{
		"27AABCU9603R1ZM",
		"29ABCDE1234F1Z5",
		"00AABCU9603R1ZM",
		"99AABCU9603R1ZM",
		"40AABCU9603R1ZM",
		"XXAABCU9603R1ZM",
		"27AABCU9603R1AM",
		"27AABCU9603R1Z\x00",
		"",
		"27",
		"27AABCU9603R1",
		"27AABCU9603R1ZMM",
		strings.Repeat("A", 1000),
		"२७AABCU9603R1ZM",
		"\x00\x01\x02",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, s string) {
		_ = ValidateGSTIN(s)
		_ = IsValidGSTIN(s)
		_ = ExtractPAN(s)
		_ = StateCode(s)
		if len(s) == 14 {
			_, _ = CalculateGSTINChecksum(s)
		}
	})
}

// FuzzValidatePAN fuzzes PAN validation, entity classification, surname matching, and masking.
// Asserts no panics on arbitrary string inputs.
func FuzzValidatePAN(f *testing.F) {
	seeds := []string{
		"ABCDE1234F",
		"AAAPL1234C",
		"BCDPF9876Z",
		"abcde1234f",
		"AbCdE1234f",
		"ABCDE12345",
		"12345ABCDE",
		"ABCDE1234\x00",
		"ABCDE१२३४F",
		"",
		"A",
		"ABCDE1234",
		"ABCDE1234FF",
		strings.Repeat("A", 1000),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, s string) {
		_ = ValidatePAN(s)
		_ = IsValidPAN(s)
		_, _ = EntityType(s)
		_, _ = EntityTypeFromPAN(s)
		_ = MatchesSurname(s, "Sharma")
		_ = MatchesSurname(s, "")
		_ = MatchesSurname(s, s)
		_ = MaskPAN(s)
	})
}

// FuzzValidateUPI fuzzes UPI VPA validation, URI generation, and URI parsing.
// Injects malicious URLs, CRLF injections, percent encodings, and malformed VPAs.
// Asserts no panics or uncontrolled allocations.
func FuzzValidateUPI(f *testing.F) {
	seeds := []string{
		"user@okaxis",
		"merchant.store-1@okhdfcbank",
		"alice_bob@paytm",
		"john.doe@upi",
		"user@invalid_handle",
		"user\r\n@okaxis",
		"user@okhdfcbank\r\nSet-Cookie: admin=true",
		"user%40okaxis",
		"%00%0a%0d@okhdfcbank",
		"user@@okhdfcbank",
		"a@b@c",
		"@",
		"@handle",
		"user@",
		"user..name@handle",
		".user@handle",
		"user.@handle",
		strings.Repeat("a", 100) + "@okaxis",
		"upi://pay?pa=user@okhdfcbank&pn=Test&am=100.00",
		"upi://pay?pa=user@okhdfcbank\r\nInjected: Header",
		"upi://invalid?pa=user@okhdfcbank",
		"http://evil.com/pay?pa=user@okhdfcbank",
		"",
		"   ",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, s string) {
		_ = ValidateUPI(s)
		_ = IsValidUPI(s)
		_ = IsKnownPSPHandle(s)

		_, _ = ParseUPIURI(s)

		params := UPIParams{
			PayeeAddress: s,
			PayeeName:    s,
			Amount:       "100.00",
			Currency:     "INR",
			Note:         s,
			RefID:        s,
			URL:          s,
		}
		_, _ = GenerateUPIURI(params)
	})
}

// FuzzMoneyJSON fuzzes json.Unmarshal for Money with arbitrary byte payloads.
// Injects garbage JSON, giant numbers, exponents, null, negative signs, and weird structures.
// Asserts no panics occur.
func FuzzMoneyJSON(f *testing.F) {
	seeds := []string{
		`{"paise": 12345, "inr": "123.45"}`,
		`{"paise": -50000, "inr": "-500.00"}`,
		`{"inr": "₹12,34,567.89"}`,
		`{"inr": "(5,000.00)"}`,
		`{"paise": null}`,
		`{"paise": 999999999999999999999999999999999999999999999999}`,
		`{"inr": true}`,
		`{"inr": {}}`,
		`{"inr": []}`,
		`{"inr": 123.45678}`,
		`{"inr": "12.34.56"}`,
		`{"inr": "++123"}`,
		`{"inr": "--123"}`,
		`{"inr": "₹₹100"}`,
		`null`,
		`""`,
		`12345`,
		`-12345`,
		`123.45`,
		`-123.45`,
		`"12,34,567.89"`,
		`"-₹50,000.00"`,
		`1e20`,
		`1e-5`,
		`NaN`,
		`Infinity`,
		`[1, 2, 3]`,
		`"garbage string"`,
		`{"random": "key"}`,
		`{`,
		`}`,
		`"`,
		"\\x00\\x01\\x02",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(_ *testing.T, data []byte) {
		var m Money
		err := json.Unmarshal(data, &m)
		if err == nil {
			_ = m.Paise()
			_ = m.Rupees()
			_ = m.Float64()
			_ = m.String()
			_, _ = m.MarshalJSON()
			_, _ = m.MarshalText()
		}

		var m2 Money
		_ = m2.UnmarshalText(data)

		var m3 Money
		_ = m3.Scan(string(data))
		_ = m3.Scan(data)
	})
}

// FuzzInWords fuzzes InWords and NumberToIndianWords with extreme integer ranges and paise values.
// Tests math.MinInt64, math.MaxInt64, 0, negative values, and random integers.
// Asserts no panics or slice bounds errors.
func FuzzInWords(f *testing.F) {
	seeds := []int64{
		0,
		1,
		-1,
		50,
		-50,
		100,
		-100,
		12345678,
		-12345678,
		math.MinInt64,
		math.MaxInt64,
		math.MinInt64 + 1,
		math.MaxInt64 - 1,
		10000000,
		-10000000,
		9999999999,
		-9999999999,
	}
	for _, p := range seeds {
		f.Add(p)
	}

	f.Fuzz(func(t *testing.T, paise int64) {
		m := NewMoney(paise)
		_ = InWords(m)
		_ = NumberToIndianWords(paise)
		inr := FormatINR(paise)
		inrSym := FormatINRSymbol(paise)
		str := m.String()
		if strings.Contains(str, "--") || strings.Contains(str, ".-") {
			t.Fatalf("Money(%d).String() produced malformed output %q", paise, str)
		}
		if (paise < 0) != strings.HasPrefix(str, "-") {
			t.Fatalf("Money(%d).String() sign mismatch: %q", paise, str)
		}
		if strings.Contains(inr, "--") || strings.Contains(inr, ".-") ||
			strings.Contains(inrSym, "--") || strings.Contains(inrSym, ".-") {
			t.Fatalf("FormatINR(%d) produced malformed output: %q / %q", paise, inr, inrSym)
		}
		_ = m.Abs()
		_ = m.Negate()
	})
}

// FuzzRedactText fuzzes ScanText and RedactText on arbitrary unstructured text inputs.
// Asserts that byte offsets remain strictly within bounds and no panics occur.
func FuzzRedactText(f *testing.F) {
	seeds := []string{
		"",
		"PAN BNZPM2501F and Aadhaar 9999 4105 7058",
		"GSTIN 29AACCG0527D1Z0, IFSC SBIN0000691, UPI user@okhdfcbank.",
		"Your OTP is 482910 and phone is +91 98765-43210",
		"Email alice@sbi.co.in and support@hdfcbank.com",
		"नमस्ते +91-9876543210 \x00 \xff",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, text string) {
		matches := ScanText(text, WithDefaultTestAllowlist())
		for _, m := range matches {
			if m.Start < 0 || m.End > len(text) || m.Start > m.End {
				t.Fatalf("invalid match bounds [%d:%d] for len %d", m.Start, m.End, len(text))
			}
		}
		_, _ = RedactText(text, WithRedactionMode(RedactMask))
		_, _ = RedactText(text, WithRedactionMode(RedactHash), WithRedactionSalt("fuzz"))
	})
}

// FuzzCalculateTDS fuzzes CalculateTDS and CalculateTDSWithThreshold across extreme int64 paise
// boundaries, FY years, and PAN strings, asserting zero panics, zero silent int64 overflow,
// non-negative TDS amounts, and exact accounting conservation (NetPayable + TDSAmount == GrossAmount).
func FuzzCalculateTDS(f *testing.F) {
	sections := []TDSSection{
		TDSSection194CIndividual,
		TDSSection194COther,
		TDSSection194JTechnical,
		TDSSection194JProfessional,
		TDSSection194HCommission,
		TDSSection194IPlant,
		TDSSection194ILandBuilding,
		TDSSection194RBenefit,
		TDSSection194QPurchase,
		TDSSection194OECommerce,
		TDSSection("UNKNOWN"),
	}

	f.Add(int64(0), int64(0), 2026, "ABCPE1234F", 0)
	f.Add(int64(math.MaxInt64), int64(0), 2026, "", 3)
	f.Add(int64(math.MaxInt64), int64(1), 2026, "ABCCE1234F", 9)
	f.Add(int64(math.MinInt64), int64(0), 2025, "ABCDE1234F", 7)
	f.Add(int64(5500000), int64(55000000), 2025, "ABCPE1234F", 6)
	f.Add(int64(150000000), int64(400000000), 2026, "", 8)
	f.Add(int64(100000), int64(0), 0, "ABCPE1234F", 7)

	f.Fuzz(func(t *testing.T, grossPaise, priorPaise int64, fyYear int, pan string, secIdx int) {
		sec := sections[int(uint(secIdx)%uint(len(sections)))]
		gross := NewMoney(grossPaise)
		prior := NewMoney(priorPaise)

		if tds, err := CalculateBaseTDS(gross, int64(fyYear)); err == nil {
			if tds.Paise() < 0 || tds.Paise() > grossPaise {
				t.Fatalf("CalculateBaseTDS out of range: tds=%d gross=%d", tds.Paise(), grossPaise)
			}
		}

		if res, err := CalculateTDS(gross, sec, pan); err == nil {
			if res.TDSAmount.Paise() < 0 {
				t.Fatalf("CalculateTDS returned negative TDS %d for gross=%d", res.TDSAmount.Paise(), grossPaise)
			}
			if res.NetPayable.Add(res.TDSAmount) != gross {
				t.Fatalf("CalculateTDS accounting violation: net=%d + tds=%d != gross=%d", res.NetPayable.Paise(), res.TDSAmount.Paise(), grossPaise)
			}
		}

		if res, err := CalculateTDSWithThreshold(gross, prior, sec, pan, FinancialYear{Year: fyYear}); err == nil {
			if res.TDSAmount.Paise() < 0 || res.CumulativeAmount.Paise() < 0 {
				t.Fatalf("CalculateTDSWithThreshold negative output: tds=%d cum=%d", res.TDSAmount.Paise(), res.CumulativeAmount.Paise())
			}
			if grossPaise == 0 && (res.ThresholdExceeded || res.Section206AAApplied || res.TDSAmount.Paise() != 0) {
				t.Fatalf("CalculateTDSWithThreshold zero-gross false trigger: %+v", res)
			}
			if res.NetPayable.Add(res.TDSAmount) != gross {
				t.Fatalf("CalculateTDSWithThreshold accounting violation: net=%d + tds=%d != gross=%d", res.NetPayable.Paise(), res.TDSAmount.Paise(), grossPaise)
			}
		}
	})
}

// FuzzCalculateTDSWithAggregates fuzzes CalculateTDSWithAggregates with independent PriorFYTotal
// and PriorMonthTotal inputs across extreme int64 paise boundaries, asserting zero panics,
// overflow safety, exact accounting conservation, Section 194I monthly exemption invariants,
// and exact equivalence with CalculateTDSWithThreshold when PriorMonthTotal is zero.
func FuzzCalculateTDSWithAggregates(f *testing.F) {
	sections := []TDSSection{
		TDSSection194CIndividual,
		TDSSection194COther,
		TDSSection194JTechnical,
		TDSSection194JProfessional,
		TDSSection194HCommission,
		TDSSection194IPlant,
		TDSSection194ILandBuilding,
		TDSSection194RBenefit,
		TDSSection194QPurchase,
		TDSSection194OECommerce,
		TDSSection("UNKNOWN"),
	}

	f.Add(int64(0), int64(0), int64(0), 2026, "ABCPE1234F", 0)
	f.Add(int64(3000000), int64(43000000), int64(3000000), 2026, "ABCCE1234F", 6)
	f.Add(int64(3000000), int64(0), int64(3000000), 2025, "ABCCE1234F", 5)
	f.Add(int64(1), int64(0), int64(4999999), 2026, "ABCCE1234F", 6)
	f.Add(int64(2), int64(0), int64(4999999), 2026, "ABCCE1234F", 6)
	f.Add(int64(100000), int64(50000000), int64(5000001), 2026, "ABCCE1234F", 6)
	f.Add(int64(100), int64(0), int64(-1), 2026, "ABCCE1234F", 6)
	f.Add(int64(1), int64(0), int64(math.MaxInt64), 2026, "ABCCE1234F", 6)
	f.Add(int64(1), int64(math.MaxInt64), int64(0), 2026, "ABCCE1234F", 6)
	f.Add(int64(math.MaxInt64-3000000), int64(3000000), int64(3000000), 2026, "", 6)
	f.Add(int64(5000000), int64(20000000), int64(3000000), 2024, "ABCCE1234F", 6)

	f.Fuzz(func(t *testing.T, grossPaise, priorFYPaise, priorMonthPaise int64, fyYear int, pan string, secIdx int) {
		sec := sections[int(uint(secIdx)%uint(len(sections)))]
		gross := NewMoney(grossPaise)
		priorFY := NewMoney(priorFYPaise)
		priorMonth := NewMoney(priorMonthPaise)
		fy := FinancialYear{Year: fyYear}

		res, err := CalculateTDSWithAggregates(TDSThresholdInput{
			Gross:           gross,
			PriorFYTotal:    priorFY,
			PriorMonthTotal: priorMonth,
			Section:         sec,
			DeducteePAN:     pan,
			FinancialYear:   fy,
		})

		if priorMonthPaise == 0 {
			legacyRes, legacyErr := CalculateTDSWithThreshold(gross, priorFY, sec, pan, fy)
			if !errors.Is(err, legacyErr) || (err == nil && res != legacyRes) {
				t.Fatalf("PriorMonthTotal=0 diverged from CalculateTDSWithThreshold: agg=(%+v,%v) legacy=(%+v,%v)", res, err, legacyRes, legacyErr)
			}
		}

		if err != nil {
			return
		}

		if res.TDSAmount.Paise() < 0 || res.CumulativeAmount.Paise() < 0 || res.MonthlyCumulativeAmount.Paise() < 0 {
			t.Fatalf("negative aggregate output: tds=%d cum=%d monthCum=%d", res.TDSAmount.Paise(), res.CumulativeAmount.Paise(), res.MonthlyCumulativeAmount.Paise())
		}
		if res.NetPayable.Add(res.TDSAmount) != gross {
			t.Fatalf("accounting conservation violation: net=%d + tds=%d != gross=%d", res.NetPayable.Paise(), res.TDSAmount.Paise(), grossPaise)
		}
		if grossPaise == 0 && (res.ThresholdExceeded || res.Section206AAApplied || res.TDSAmount.Paise() != 0) {
			t.Fatalf("zero-gross false trigger: %+v", res)
		}
		if !res.ThresholdExceeded {
			if res.TaxableBase.Paise() != 0 || res.TDSAmount.Paise() != 0 || res.EffectiveRateBps != 0 || res.Section206AAApplied || res.NetPayable != gross {
				t.Fatalf("below-threshold invariant violation: %+v", res)
			}
		}
		if (sec == TDSSection194IPlant || sec == TDSSection194ILandBuilding) && fyYear >= 2025 {
			const monthlyLimitPaise int64 = 5000000
			if res.MonthlyLimit.Paise() != monthlyLimitPaise || res.AnnualLimit.Paise() != 0 {
				t.Fatalf("194I FY%d limits mismatch: monthly=%d annual=%d", fyYear, res.MonthlyLimit.Paise(), res.AnnualLimit.Paise())
			}
			if res.MonthlyCumulativeAmount.Paise() <= monthlyLimitPaise && res.ThresholdExceeded {
				t.Fatalf("194I FY%d falsely exceeded monthly limit: monthCum=%d priorFY=%d", fyYear, res.MonthlyCumulativeAmount.Paise(), priorFYPaise)
			}
		}
	})
}

// FuzzCalculateGST fuzzes CalculateGSTAmount, CalculateTaxableFromInclusive, and CalculateGSTByState
// across extreme int64 paise boundaries and basis-point rates, asserting zero panics, zero silent
// int64 overflow, non-negative tax values, and exact accounting conservation.
func FuzzCalculateGST(f *testing.F) {
	f.Add(int64(0), int64(0))
	f.Add(int64(100000), GSTSlab18)
	f.Add(int64(118000), GSTSlab18)
	f.Add(int64(math.MaxInt64/100), GSTSlab18)
	f.Add(int64(math.MaxInt64/100), GSTSlab28)
	f.Add(int64(math.MaxInt64), GSTSlab18)
	f.Add(int64(math.MaxInt64), int64(10000))
	f.Add(int64(-1), GSTSlab18)
	f.Add(int64(100), int64(-1))
	f.Add(int64(100), int64(10001))

	f.Fuzz(func(t *testing.T, paise, rateBps int64) {
		m := NewMoney(paise)

		if tax, err := CalculateGSTAmount(m, rateBps); err == nil {
			if tax.Paise() < 0 || tax.Paise() > paise {
				t.Fatalf("CalculateGSTAmount out of bounds: tax=%d taxable=%d rate=%d", tax.Paise(), paise, rateBps)
			}
		}

		if taxable, gst, err := CalculateTaxableFromInclusive(m, rateBps); err == nil {
			if taxable.Paise() < 0 || gst.Paise() < 0 || taxable.Add(gst) != m {
				t.Fatalf("CalculateTaxableFromInclusive conservation violation: taxable=%d gst=%d gross=%d", taxable.Paise(), gst.Paise(), paise)
			}
		}

		if br, err := CalculateGSTByState(m, rateBps, "29", "29"); err == nil {
			if br.TotalTax.Paise() < 0 || br.TotalInvoiceAmount.Paise() < paise || br.CGST.Add(br.SGST) != br.TotalTax {
				t.Fatalf("CalculateGSTByState intra invariant violated: %+v", br)
			}
		}
		if br, err := CalculateGSTByState(m, rateBps, "29", "27"); err == nil {
			if br.IGST != br.TotalTax || br.TotalInvoiceAmount.Paise() < paise {
				t.Fatalf("CalculateGSTByState inter invariant violated: %+v", br)
			}
		}

		if br, err := CalculateGSTFromInclusiveByState(m, rateBps, "29", "29"); err == nil {
			if br.TotalTax.Paise() < 0 || br.TaxableAmount.Paise() < 0 || br.CGST.Add(br.SGST) != br.TotalTax || br.TaxableAmount.Add(br.TotalTax) != m || br.TotalInvoiceAmount != m {
				t.Fatalf("CalculateGSTFromInclusiveByState intra invariant violated: %+v", br)
			}
		}
		if br, err := CalculateGSTFromInclusiveByState(m, rateBps, "29", "27"); err == nil {
			if br.IGST != br.TotalTax || br.TaxableAmount.Add(br.IGST) != m || br.TotalInvoiceAmount != m {
				t.Fatalf("CalculateGSTFromInclusiveByState inter invariant violated: %+v", br)
			}
		}
		if br, err := CalculateGSTByState(m, rateBps, "99", "99"); err == nil {
			if br.SupplyType != SupplyInterState || br.IGST != br.TotalTax || !br.CGST.IsZero() || !br.SGST.IsZero() {
				t.Fatalf("CalculateGSTByState Centre Jurisdiction 99->99 must be IGST: %+v", br)
			}
		}
		rounded := RoundToNearestRupee(m)
		if rounded.Paise()%100 != 0 {
			t.Fatalf("RoundToNearestRupee(%d) = %d is not a whole rupee", paise, rounded.Paise())
		}
	})
}

// FuzzMoneyAllocate fuzzes Money.Allocate across extreme int64 paise boundaries (including
// math.MinInt64 and math.MaxInt64) and arbitrary integer ratios, asserting zero panics,
// exact paise conservation, and sign preservation.
func FuzzMoneyAllocate(f *testing.F) {
	f.Add(int64(100), 1, 1, 1)
	f.Add(int64(math.MaxInt64), 50, 30, 20)
	f.Add(int64(math.MinInt64), 1, 2, 0)
	f.Add(int64(math.MaxInt64), 1<<60, (1<<60)+3, 0)
	f.Add(int64(math.MinInt64), 1<<60, (1<<60)+3, 0)
	f.Add(int64(100), math.MaxInt, 1, 0)
	f.Add(int64(-100), -1, 2, 3)

	f.Fuzz(func(t *testing.T, paise int64, r1, r2, r3 int) {
		shares, err := NewMoney(paise).Allocate(r1, r2, r3)
		if err != nil {
			return
		}
		var sum int64
		for _, s := range shares {
			if paise >= 0 && s.Paise() < 0 {
				t.Fatalf("negative share %d for non-negative paise %d", s.Paise(), paise)
			}
			if paise <= 0 && s.Paise() > 0 {
				t.Fatalf("positive share %d for non-positive paise %d", s.Paise(), paise)
			}
			sum += s.Paise()
		}
		if sum != paise {
			t.Fatalf("conservation violated: sum=%d != paise=%d for ratios=(%d,%d,%d)", sum, paise, r1, r2, r3)
		}
	})
}

// FuzzCalculateCashRunwayAndProjection fuzzes CalculateCashRunway and ProjectCashflow across
// extreme int64 paise boundaries and growth rates, asserting zero panics, zero silent int64
// overflows, and exact accounting conservation across projected financial years.
func FuzzCalculateCashRunwayAndProjection(f *testing.F) {
	f.Add(int64(60_000_000), int64(10_000_000), int64(20_000_000), int64(10_000_000), int64(1000), int64(500), int64(1000), 3)
	f.Add(int64(math.MaxInt64), int64(0), int64(1), int64(0), int64(5000), int64(0), int64(0), 10)
	f.Add(int64(0), int64(0), int64(math.MaxInt64), int64(1), int64(-10_000), int64(-10_000), int64(-10_000), 1)
	f.Add(int64(-1), int64(100), int64(100), int64(100), int64(math.MaxInt64), int64(0), int64(0), 5)

	f.Fuzz(func(t *testing.T, cash, inflow, fixed, variable, revG, fixG, varG int64, horizon int) {
		if rep, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:             NewMoney(cash),
			MonthlyRecurringInflow: NewMoney(inflow),
			MonthlyFixedOutflow:    NewMoney(fixed),
			MonthlyVariableOutflow: NewMoney(variable),
		}); err == nil {
			if rep.MonthlyGrossOutflow.IsNegative() || rep.MonthlyNetBurn.IsNegative() || rep.RunwayDays < 0 || rep.RunwayMonthsHundredths < 0 {
				t.Fatalf("negative runway output: %+v", rep)
			}
		}

		if rows, err := ProjectCashflow(CashflowScenarioInput{
			BaseFY:                FinancialYear{Year: 2026},
			BaseRevenue:           NewMoney(cash),
			BaseFixedCost:         NewMoney(fixed),
			BaseVariableCost:      NewMoney(variable),
			RevenueGrowthBps:      revG,
			FixedCostGrowthBps:    fixG,
			VariableCostGrowthBps: varG,
			HorizonYears:          horizon,
		}); err == nil {
			for _, r := range rows {
				if r.ProjectedTotalCost != r.ProjectedFixedCost.Add(r.ProjectedVariableCost) {
					t.Fatalf("total cost mismatch: %+v", r)
				}
				if r.ProjectedSurplus != r.ProjectedRevenue.Sub(r.ProjectedTotalCost) {
					t.Fatalf("surplus mismatch: %+v", r)
				}
				if r.FixedCostRatioBps < 0 || r.FixedCostRatioBps > 10_000 {
					t.Fatalf("FixedCostRatioBps out of bounds: %d", r.FixedCostRatioBps)
				}
			}
		}
	})
}

// FuzzTDSPaymentCode fuzzes TDSPaymentCode and DeducteeKindFromPAN across arbitrary section labels,
// deductee kinds, and calendar timestamps, asserting zero panics and strict output invariants.
func FuzzTDSPaymentCode(f *testing.F) {
	f.Add("194C", "INDIVIDUAL_HUF", int64(1775001600))
	f.Add("194-C", "OTHER", int64(1774915200))
	f.Add("194A", "", int64(1775001600))
	f.Add(" 194-A (OTHER) ", "", int64(1775001600))
	f.Add("194A(BANK_SENIOR)", "INDIVIDUAL_HUF", int64(1775001600))
	f.Add("194J(DIRECTOR)", "", int64(1775001600))
	f.Add("194R(INKIND)", "", int64(1775001600))
	f.Add("194C_IND", "", int64(1775001600))
	f.Add("194J_PROF", "BOGUS", int64(1775001600))
	f.Add(strings.Repeat("194C-", 20), "OTHER", int64(0))
	f.Add("ABCPE1234F", "", int64(-62135596800))

	f.Fuzz(func(t *testing.T, section, kind string, unixSec int64) {
		// Clamp timestamps to safe calendar range for time.Unix.
		const minSec = -62135596800 // 0001-01-01
		const maxSec = 253402300799 // 9999-12-31
		if unixSec < minSec {
			unixSec = minSec
		} else if unixSec > maxSec {
			unixSec = maxSec
		}
		asOf := time.Unix(unixSec, 0).UTC()

		if res, err := TDSPaymentCode(section, DeducteeKind(kind), asOf); err == nil {
			if res.Section == "" || res.Citation == "" {
				t.Fatalf("empty section/citation for (%q,%q): %+v", section, kind, res)
			}
			if res.Act != ActiveTaxAct(asOf) {
				t.Fatalf("Act mismatch: got %q want %q", res.Act, ActiveTaxAct(asOf))
			}
			if res.Act == TaxAct1961 {
				if res.PaymentCode != "" || res.ChallanCode != "" {
					t.Fatalf("1961 result must have empty codes: %+v", res)
				}
			} else {
				if !strings.HasPrefix(res.PaymentCode, "393(1)-") || len(res.ChallanCode) != 4 || !strings.HasSuffix(res.PaymentCode, "-"+res.ChallanCode) {
					t.Fatalf("invalid 2025 payment/challan code: %+v", res)
				}
			}
		}

		if resIST, err := TDSPaymentCodeIST(section, DeducteeKind(kind), asOf); err == nil {
			if resIST.Act != ActiveTaxActIST(asOf) {
				t.Fatalf("IST Act mismatch: got %q want %q", resIST.Act, ActiveTaxActIST(asOf))
			}
		}

		if dk, err := DeducteeKindFromPAN(section); err == nil {
			if dk != DeducteeKindIndividualHUF && dk != DeducteeKindOther {
				t.Fatalf("unexpected DeducteeKindFromPAN(%q) = %q", section, dk)
			}
		}
	})
}

// FuzzFinancialYearBoundsUTCIST fuzzes FinancialYear.BoundsUTCIST across the full int
// domain, verifying fail-closed zero UTC intervals outside [1, 9998] and exact UTC location,
// RFC 3339 serializability, 365/366-day IST duration, contiguity, and FYFromDateIST partition
// inside [1, 9998].
func FuzzFinancialYearBoundsUTCIST(f *testing.F) {
	for _, y := range []int{math.MinInt, -2025, -1, 0, 1, 1999, 2000, 2023, 2024, 2025, 2026, 2027, 2099, 2400, 9998, 9999, math.MaxInt} {
		f.Add(y)
	}

	f.Fuzz(func(t *testing.T, year int) {
		fy := FinancialYear{Year: year}
		startUTC, endUTC := fy.BoundsUTCIST()

		if startUTC.Location() != time.UTC || endUTC.Location() != time.UTC {
			t.Fatalf("non-UTC locations for year %d: (%v, %v)", year, startUTC.Location(), endUTC.Location())
		}
		if year < minFYBoundsYear || year > maxFYBoundsYear {
			if !startUTC.IsZero() || !endUTC.IsZero() {
				t.Fatalf("out-of-range year %d did not fail closed: (%v, %v)", year, startUTC, endUTC)
			}
			if !startUTC.Before(startUTC) && startUTC.Before(endUTC) {
				t.Fatalf("out-of-range year %d produced non-empty half-open interval", year)
			}
			return
		}
		if _, err := startUTC.MarshalJSON(); err != nil {
			t.Fatalf("startUTC.MarshalJSON failed for year %d: %v", year, err)
		}
		if _, err := endUTC.MarshalJSON(); err != nil {
			t.Fatalf("endUTC.MarshalJSON failed for year %d: %v", year, err)
		}
		dur := endUTC.Sub(startUTC)
		if dur != 365*24*time.Hour && dur != 366*24*time.Hour {
			t.Fatalf("unexpected FY duration for year %d: %v", year, dur)
		}
		if FYFromDateIST(startUTC.Add(-time.Nanosecond)).Year != year-1 {
			t.Fatalf("startUTC-1ns mapped outside previous FY for year %d", year)
		}
		if FYFromDateIST(startUTC) != fy || FYFromDateIST(endUTC.Add(-time.Nanosecond)) != fy {
			t.Fatalf("boundary instant mapped outside FY %d", year)
		}
		if FYFromDateIST(endUTC).Year != year+1 {
			t.Fatalf("endUTC mapped outside next FY for year %d", year)
		}
		if year < maxFYBoundsYear {
			nextStartUTC, _ := (FinancialYear{Year: year + 1}).BoundsUTCIST()
			if endUTC != nextStartUTC {
				t.Fatalf("non-contiguous bounds between %d and %d: %v != %v", year, year+1, endUTC, nextStartUTC)
			}
		}
	})
}

// FuzzFlexPaiseJSON fuzzes FlexPaise.UnmarshalJSON and MarshalJSON with arbitrary JSON tokens,
// verifying zero panics, zero signed overflow, and exact lossless round-tripping on valid inputs.
func FuzzFlexPaiseJSON(f *testing.F) {
	seeds := []string{
		`499.95`,
		`"499.95"`,
		`500`,
		`"500"`,
		`"12.5"`,
		`0`,
		`-0.00`,
		`-499.95`,
		`92233720368547758.07`,
		`-92233720368547758.08`,
		`92233720368547758.08`,
		`-92233720368547758.09`,
		`null`,
		`""`,
		`1e2`,
		`12.345`,
		`"NaN"`,
		`"Inf"`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		var fp FlexPaise
		err := fp.UnmarshalJSON(data)
		if err != nil {
			if !errors.Is(err, ErrInvalidFlexPaise) {
				t.Fatalf("FlexPaise.UnmarshalJSON(%q) returned non-ErrInvalidFlexPaise error: %v", data, err)
			}
			return
		}
		marshaled, err := fp.MarshalJSON()
		if err != nil {
			t.Fatalf("FlexPaise(%d).MarshalJSON() failed: %v", fp, err)
		}
		var roundTrip FlexPaise
		if err := roundTrip.UnmarshalJSON(marshaled); err != nil {
			t.Fatalf("round-trip FlexPaise.UnmarshalJSON(%q) failed: %v", marshaled, err)
		}
		if roundTrip != fp {
			t.Fatalf("round-trip mismatch: got %d want %d", roundTrip, fp)
		}
	})
}

// FuzzValidateCashfreeWebhookAt fuzzes ValidateCashfreeWebhookAt across arbitrary payloads,
// signatures, timestamps, secrets, tolerances, and clock offsets, asserting zero panics.
func FuzzValidateCashfreeWebhookAt(f *testing.F) {
	f.Add([]byte(`{"type":"PAYMENT_SUCCESS_WEBHOOK"}`), "sig", "1775001600", "secret", int64(300), int64(1775001600))
	f.Add([]byte(`{}`), "", "99999999999999999", "s", int64(0), int64(0))
	f.Add([]byte(`x`), "deadbeef", "-9223372036854775808", "s", int64(60), int64(1775001600))

	f.Fuzz(func(_ *testing.T, payload []byte, sig, ts, secret string, tolSec, nowUnix int64) {
		var now time.Time
		if nowUnix != 0 {
			const minSec = -62135596800
			const maxSec = 253402300799
			if nowUnix < minSec {
				nowUnix = minSec
			} else if nowUnix > maxSec {
				nowUnix = maxSec
			}
			now = time.Unix(nowUnix, 0).UTC()
		}
		_ = ValidateCashfreeWebhookAt(payload, sig, ts, secret, time.Duration(tolSec)*time.Second, now)
		_ = VerifyCashfreeWebhookAt(payload, sig, ts, secret, time.Duration(tolSec)*time.Second, now)
	})
}
