package fintechin

import (
	"math"
	"testing"
	"time"
)

func TestFinancialYearProperties(t *testing.T) {
	fy := FinancialYear{Year: 2024}

	if got := fy.Label(); got != "FY 2024-25" {
		t.Fatalf("fy.Label() = %q, want 'FY 2024-25'", got)
	}
	if got := fy.AssessmentYear(); got != "AY 2025-26" {
		t.Fatalf("fy.AssessmentYear() = %q, want 'AY 2025-26'", got)
	}

	start := fy.StartDate()
	if start.Year() != 2024 || start.Month() != time.April || start.Day() != 1 {
		t.Fatalf("expected StartDate 2024-04-01, got %v", start)
	}

	end := fy.EndDate()
	if end.Year() != 2025 || end.Month() != time.March || end.Day() != 31 {
		t.Fatalf("expected EndDate 2025-03-31, got %v", end)
	}

	// Contains
	if !fy.Contains(time.Date(2024, 4, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("expected Contains(2024-04-01) to be true")
	}
	if !fy.Contains(time.Date(2024, 10, 15, 12, 0, 0, 0, time.UTC)) {
		t.Error("expected Contains(2024-10-15) to be true")
	}
	if !fy.Contains(time.Date(2025, 3, 31, 23, 59, 59, 0, time.UTC)) {
		t.Error("expected Contains(2025-03-31) to be true")
	}
	if fy.Contains(time.Date(2024, 3, 31, 23, 59, 59, 0, time.UTC)) {
		t.Error("expected Contains(2024-03-31) to be false")
	}
	if fy.Contains(time.Date(2025, 4, 1, 0, 0, 0, 0, time.UTC)) {
		t.Error("expected Contains(2025-04-01) to be false")
	}
}

func TestQuarters(t *testing.T) {
	fy := FinancialYear{Year: 2024}

	tests := []struct {
		t    time.Time
		want int
	}{
		{time.Date(2024, time.April, 1, 0, 0, 0, 0, time.UTC), 1},
		{time.Date(2024, time.May, 15, 0, 0, 0, 0, time.UTC), 1},
		{time.Date(2024, time.June, 30, 0, 0, 0, 0, time.UTC), 1},
		{time.Date(2024, time.July, 1, 0, 0, 0, 0, time.UTC), 2},
		{time.Date(2024, time.September, 30, 0, 0, 0, 0, time.UTC), 2},
		{time.Date(2024, time.October, 1, 0, 0, 0, 0, time.UTC), 3},
		{time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC), 3},
		{time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC), 4},
		{time.Date(2025, time.March, 31, 0, 0, 0, 0, time.UTC), 4},
	}

	for _, tt := range tests {
		if got := fy.Quarter(tt.t); got != tt.want {
			t.Errorf("fy.Quarter(%v) = %d, want %d", tt.t, got, tt.want)
		}
		if got := Quarter(tt.t); got != tt.want {
			t.Errorf("Quarter(%v) = %d, want %d", tt.t, got, tt.want)
		}
	}
}

func TestFYFromDate(t *testing.T) {
	tests := []struct {
		t    time.Time
		want int
	}{
		{time.Date(2024, time.April, 1, 0, 0, 0, 0, time.UTC), 2024},
		{time.Date(2024, time.December, 31, 0, 0, 0, 0, time.UTC), 2024},
		{time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC), 2024},
		{time.Date(2025, time.March, 31, 0, 0, 0, 0, time.UTC), 2024},
		{time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC), 2025},
	}

	for _, tt := range tests {
		fy := FYFromDate(tt.t)
		if fy.Year != tt.want {
			t.Errorf("FYFromDate(%v) = %d, want %d", tt.t, fy.Year, tt.want)
		}
	}

	curr := CurrentFY()
	if curr.Year < 2020 {
		t.Errorf("unexpected CurrentFY: %v", curr)
	}

	// FYFromDateIST: 2026-03-31 18:29:59 UTC (23:59:59 IST) -> FY 2025-26; 18:30:00 UTC (Apr 1 00:00:00 IST) -> FY 2026-27
	// Verify cutoff independence across arbitrary non-UTC / non-IST input zones (UTC-07:00, UTC+09:00).
	pdt := time.FixedZone("PDT", -7*3600)
	jst := time.FixedZone("JST", 9*3600)
	for _, tc := range []struct {
		t    time.Time
		want int
	}{
		{time.Date(2026, time.March, 31, 18, 29, 59, 0, time.UTC), 2025},
		{time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC), 2026},
		{time.Date(2026, time.March, 31, 11, 29, 59, 0, pdt), 2025},
		{time.Date(2026, time.March, 31, 11, 30, 0, 0, pdt), 2026},
		{time.Date(2026, time.April, 1, 3, 29, 59, 0, jst), 2025},
		{time.Date(2026, time.April, 1, 3, 30, 0, 0, jst), 2026},
	} {
		if got := FYFromDateIST(tc.t); got.Year != tc.want {
			t.Errorf("FYFromDateIST(%v) = %d, want %d", tc.t, got.Year, tc.want)
		}
	}
	if allocs := testing.AllocsPerRun(1000, func() {
		_ = FYFromDateIST(time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC))
	}); allocs != 0 {
		t.Errorf("FYFromDateIST allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestParseFY(t *testing.T) {
	valid := []struct {
		input string
		want  int
	}{
		{"FY 2024-25", 2024},
		{"FY2024-25", 2024},
		{"2024-25", 2024},
		{"2024-2025", 2024},
		{"2024/25", 2024},
		{"AY 2025-26", 2024},
		{"2024", 2024},
		{"  fy 2023-24  ", 2023},
	}

	for _, tt := range valid {
		fy, err := ParseFY(tt.input)
		if err != nil {
			t.Errorf("ParseFY(%q) unexpected error: %v", tt.input, err)
			continue
		}
		if fy.Year != tt.want {
			t.Errorf("ParseFY(%q) = %d, want %d", tt.input, fy.Year, tt.want)
		}
	}

	invalid := []string{
		"",
		"   ",
		"FY 2024-26",
		"2024-2026",
		"FY abc",
		"2024-25-26",
		"FY abcd-25",
		"FY 2024-xy",
		"FY 2024-250",
	}

	for _, s := range invalid {
		if _, err := ParseFY(s); err == nil {
			t.Errorf("ParseFY(%q) expected error, got nil", s)
		}
	}
}

func TestAdvanceTaxDueDates(t *testing.T) {
	fy := FinancialYear{Year: 2024}
	installments := AdvanceTaxDueDates(fy)

	if len(installments) != 4 {
		t.Fatalf("expected 4 installments, got %d", len(installments))
	}

	// Q1: June 15 - 15%
	if installments[0].Quarter != 1 ||
		installments[0].DueDate != time.Date(2024, time.June, 15, 0, 0, 0, 0, time.UTC) ||
		installments[0].PercentageCum != 15 {
		t.Errorf("Q1 installment mismatch: %+v", installments[0])
	}

	// Q2: September 15 - 45%
	if installments[1].Quarter != 2 ||
		installments[1].DueDate != time.Date(2024, time.September, 15, 0, 0, 0, 0, time.UTC) ||
		installments[1].PercentageCum != 45 {
		t.Errorf("Q2 installment mismatch: %+v", installments[1])
	}

	// Q3: December 15 - 75%
	if installments[2].Quarter != 3 ||
		installments[2].DueDate != time.Date(2024, time.December, 15, 0, 0, 0, 0, time.UTC) ||
		installments[2].PercentageCum != 75 {
		t.Errorf("Q3 installment mismatch: %+v", installments[2])
	}

	// Q4: March 15 - 100%
	if installments[3].Quarter != 4 ||
		installments[3].DueDate != time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC) ||
		installments[3].PercentageCum != 100 {
		t.Errorf("Q4 installment mismatch: %+v", installments[3])
	}

	// Method on fy
	methodInst := fy.AdvanceTaxDueDates()
	if len(methodInst) != 4 || methodInst[0].PercentageCum != 15 {
		t.Errorf("fy.AdvanceTaxDueDates() mismatch")
	}
}

func assertFYBoundsISTAlignment(t *testing.T, fy FinancialYear, startUTC, endUTC time.Time) {
	t.Helper()

	startIST := startUTC.In(istLocation)
	if startIST.Year() != fy.StartDate().Year() || startIST.Month() != fy.StartDate().Month() || startIST.Day() != fy.StartDate().Day() ||
		startIST.Hour() != 0 || startIST.Minute() != 0 || startIST.Second() != 0 || startIST.Nanosecond() != 0 {
		t.Fatalf("startIST = %v, want %d-04-01 00:00:00 IST", startIST, fy.Year)
	}
	lastIST := endUTC.Add(-time.Nanosecond).In(istLocation)
	if lastIST.Year() != fy.EndDate().Year() || lastIST.Month() != fy.EndDate().Month() || lastIST.Day() != fy.EndDate().Day() ||
		lastIST.Hour() != 23 || lastIST.Minute() != 59 || lastIST.Second() != 59 || lastIST.Nanosecond() != 999999999 {
		t.Fatalf("lastIST = %v, want %d-03-31 23:59:59.999999999 IST", lastIST, fy.Year+1)
	}
}

func assertFYBoundsPartition(t *testing.T, fy FinancialYear, startUTC, endUTC time.Time) {
	t.Helper()

	pdt := time.FixedZone("PDT", -7*3600)
	jst := time.FixedZone("JST", 9*3600)
	boundaryChecks := []struct {
		instant time.Time
		wantFY  FinancialYear
		wantIn  bool
	}{
		{startUTC.Add(-time.Nanosecond), FinancialYear{Year: fy.Year - 1}, false},
		{startUTC, fy, true},
		{startUTC.In(pdt), fy, true},
		{endUTC.Add(-time.Nanosecond), fy, true},
		{endUTC.Add(-time.Nanosecond).In(jst), fy, true},
		{endUTC, FinancialYear{Year: fy.Year + 1}, false},
	}
	for _, bc := range boundaryChecks {
		if gotFY := FYFromDateIST(bc.instant); gotFY != bc.wantFY {
			t.Errorf("FYFromDateIST(%v) = %v, want %v", bc.instant, gotFY, bc.wantFY)
		}
		if inRange := !bc.instant.Before(startUTC) && bc.instant.Before(endUTC); inRange != bc.wantIn {
			t.Errorf("half-open containment(%v) = %t, want %t", bc.instant, inRange, bc.wantIn)
		}
	}

	if fy.Year < maxFYBoundsYear {
		nextStartUTC, _ := (FinancialYear{Year: fy.Year + 1}).BoundsUTCIST()
		if !endUTC.Equal(nextStartUTC) || endUTC != nextStartUTC {
			t.Fatalf("endUTC (%v) != nextStartUTC (%v)", endUTC, nextStartUTC)
		}
	}
}

func TestFinancialYearBoundsUTCIST(t *testing.T) {
	cases := []struct {
		name     string
		year     int
		wantDays int
	}{
		{"min valid RFC 3339 FY 0001-02", 1, 365},
		{"400-year leap FY 1999-00", 1999, 366},
		{"leap FY 2023-24", 2023, 366},
		{"standard FY 2024-25", 2024, 365},
		{"standard FY 2025-26", 2025, 365},
		{"standard FY 2026-27", 2026, 365},
		{"leap FY 2027-28", 2027, 366},
		{"century non-leap FY 2099-00", 2099, 365},
		{"max valid RFC 3339 FY 9998-99", 9998, 365},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fy := FinancialYear{Year: tc.year}
			startUTC, endUTC := fy.BoundsUTCIST()

			wantStart := time.Date(tc.year, time.March, 31, 18, 30, 0, 0, time.UTC)
			wantEnd := time.Date(tc.year+1, time.March, 31, 18, 30, 0, 0, time.UTC)

			if startUTC.Location() != time.UTC || endUTC.Location() != time.UTC {
				t.Fatalf("locations = (%v, %v), want (UTC, UTC)", startUTC.Location(), endUTC.Location())
			}
			if !startUTC.Equal(wantStart) || !endUTC.Equal(wantEnd) {
				t.Fatalf("BoundsUTCIST() = (%v, %v), want (%v, %v)", startUTC, endUTC, wantStart, wantEnd)
			}
			if gotDur, wantDur := endUTC.Sub(startUTC), time.Duration(tc.wantDays)*24*time.Hour; gotDur != wantDur {
				t.Fatalf("duration = %v, want %v (%d days)", gotDur, wantDur, tc.wantDays)
			}
			if _, err := startUTC.MarshalJSON(); err != nil {
				t.Fatalf("startUTC.MarshalJSON() failed: %v", err)
			}
			if _, err := endUTC.MarshalJSON(); err != nil {
				t.Fatalf("endUTC.MarshalJSON() failed: %v", err)
			}

			assertFYBoundsISTAlignment(t, fy, startUTC, endUTC)
			assertFYBoundsPartition(t, fy, startUTC, endUTC)
		})
	}
}

func TestFinancialYearBoundsUTCISTInvalid(t *testing.T) {
	invalidYears := []int{
		math.MinInt,
		-100000,
		-2025,
		-1,
		0,
		9999,
		10000,
		math.MaxInt - 1,
		math.MaxInt,
	}
	probes := []time.Time{
		{},
		time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC),
	}

	for _, y := range invalidYears {
		startUTC, endUTC := (FinancialYear{Year: y}).BoundsUTCIST()
		if !startUTC.IsZero() || !endUTC.IsZero() {
			t.Fatalf("FinancialYear{Year: %d}.BoundsUTCIST() = (%v, %v), want (zero, zero)", y, startUTC, endUTC)
		}
		if startUTC.Location() != time.UTC || endUTC.Location() != time.UTC {
			t.Fatalf("FinancialYear{Year: %d} locations = (%v, %v), want (UTC, UTC)", y, startUTC.Location(), endUTC.Location())
		}
		if _, err := startUTC.MarshalJSON(); err != nil {
			t.Fatalf("invalid year %d startUTC.MarshalJSON() failed: %v", y, err)
		}
		if _, err := endUTC.MarshalJSON(); err != nil {
			t.Fatalf("invalid year %d endUTC.MarshalJSON() failed: %v", y, err)
		}
		for _, p := range probes {
			if !p.Before(startUTC) && p.Before(endUTC) {
				t.Fatalf("invalid year %d half-open interval falsely contained %v", y, p)
			}
		}
	}
}

var (
	benchmarkFYBoundsStartSink time.Time
	benchmarkFYBoundsEndSink   time.Time
)

func TestFinancialYearBoundsUTCISTZeroAllocs(t *testing.T) {
	for _, fy := range []FinancialYear{{Year: 2026}, {}, {Year: math.MaxInt}} {
		if allocs := testing.AllocsPerRun(1000, func() {
			benchmarkFYBoundsStartSink, benchmarkFYBoundsEndSink = fy.BoundsUTCIST()
		}); allocs != 0 {
			t.Fatalf("FinancialYear{Year: %d}.BoundsUTCIST allocated %.2f allocs/op, want 0", fy.Year, allocs)
		}
	}
}

func BenchmarkFinancialYearBoundsUTCIST(b *testing.B) {
	fy := FinancialYear{Year: 2026}
	b.ReportAllocs()
	for b.Loop() {
		benchmarkFYBoundsStartSink, benchmarkFYBoundsEndSink = fy.BoundsUTCIST()
	}
}
