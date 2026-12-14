// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"errors"
	"strings"
	"testing"
)

type failingPayrollWriter struct {
	failAfter int
	writes    int
}

func (f *failingPayrollWriter) Write(p []byte) (int, error) {
	if f.writes >= f.failAfter {
		return 0, errors.New("write error")
	}
	f.writes++
	return len(p), nil
}

func TestStatutoryPayrollConstants(t *testing.T) {
	if EPFWageCeilingPaise != 1_500_000 {
		t.Fatalf("EPFWageCeilingPaise = %d, want 1500000", EPFWageCeilingPaise)
	}
	if EPSMonthlyCapPaise != 125_000 {
		t.Fatalf("EPSMonthlyCapPaise = %d, want 125000", EPSMonthlyCapPaise)
	}
	if ESICWageCeilingPaise != 2_100_000 {
		t.Fatalf("ESICWageCeilingPaise = %d, want 2100000", ESICWageCeilingPaise)
	}
	if ESICPwDWageCeilingPaise != 2_500_000 {
		t.Fatalf("ESICPwDWageCeilingPaise = %d, want 2500000", ESICPwDWageCeilingPaise)
	}
	if EPFEDLIRateBps != 50 {
		t.Fatalf("EPFEDLIRateBps = %d, want 50", EPFEDLIRateBps)
	}
	if EPFAdminChargeRateBps != 50 {
		t.Fatalf("EPFAdminChargeRateBps = %d, want 50", EPFAdminChargeRateBps)
	}
}

func TestCalculateEPF(t *testing.T) {
	tests := []struct {
		name            string
		basic           Money
		wantEmployee    int64
		wantEmployerEPS int64
		wantEmployerDif int64
		wantEPSWages    int64
		wantAboveCeil   bool
	}{
		{
			name:  "zero basic",
			basic: NewMoney(0),
		},
		{
			name:  "negative basic",
			basic: NewMoneyFromRupees(-5000),
		},
		{
			name:  "sub-rupee basic rounds to zero",
			basic: NewMoney(10),
		},
		{
			name:            "below ceiling 10000",
			basic:           NewMoneyFromRupees(10000),
			wantEmployee:    120_000,
			wantEmployerEPS: 83_300,
			wantEmployerDif: 36_700,
			wantEPSWages:    1_000_000,
			wantAboveCeil:   false,
		},
		{
			name:            "exact ceiling 15000",
			basic:           NewMoneyFromRupees(15000),
			wantEmployee:    180_000,
			wantEmployerEPS: 125_000,
			wantEmployerDif: 55_000,
			wantEPSWages:    1_500_000,
			wantAboveCeil:   false,
		},
		{
			name:            "above ceiling 25000",
			basic:           NewMoneyFromRupees(25000),
			wantEmployee:    300_000,
			wantEmployerEPS: 125_000,
			wantEmployerDif: 175_000,
			wantEPSWages:    1_500_000,
			wantAboveCeil:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateEPF(tc.basic)
			if got.EmployeeEPF.Paise() != tc.wantEmployee {
				t.Errorf("EmployeeEPF = %d, want %d", got.EmployeeEPF.Paise(), tc.wantEmployee)
			}
			if got.EmployerEPS.Paise() != tc.wantEmployerEPS {
				t.Errorf("EmployerEPS = %d, want %d", got.EmployerEPS.Paise(), tc.wantEmployerEPS)
			}
			if got.EmployerEPFDiff.Paise() != tc.wantEmployerDif {
				t.Errorf("EmployerEPFDiff = %d, want %d", got.EmployerEPFDiff.Paise(), tc.wantEmployerDif)
			}
			if got.EPSWages.Paise() != tc.wantEPSWages {
				t.Errorf("EPSWages = %d, want %d", got.EPSWages.Paise(), tc.wantEPSWages)
			}
			if got.AboveWageCeiling != tc.wantAboveCeil {
				t.Errorf("AboveWageCeiling = %v, want %v", got.AboveWageCeiling, tc.wantAboveCeil)
			}
			if got.EmployerEPS.Paise()+got.EmployerEPFDiff.Paise() != got.TotalEmployer.Paise() {
				t.Errorf("EPS + Diff (%d) != TotalEmployer (%d)",
					got.EmployerEPS.Paise()+got.EmployerEPFDiff.Paise(), got.TotalEmployer.Paise())
			}
			if got.EmployeeEPF.Paise()+got.TotalEmployer.Paise() != got.TotalContribution.Paise() {
				t.Errorf("Employee + TotalEmployer != TotalContribution")
			}
		})
	}
}

func TestCalculateESIC(t *testing.T) {
	tests := []struct {
		name         string
		gross        Money
		wantEligible bool
		wantEmployee int64
		wantEmployer int64
	}{
		{name: "zero", gross: NewMoney(0), wantEligible: false},
		{name: "negative", gross: NewMoneyFromRupees(-100), wantEligible: false},
		{name: "eligible 10000 exact whole rupees", gross: NewMoneyFromRupees(10000), wantEligible: true, wantEmployee: 7_500, wantEmployer: 32_500},
		// Per ESIC Regulation 31A / s.39(5), fractional rupee contributions round UP to the next higher whole rupee:
		// ₹15,000: 0.75% = ₹112.50 -> ₹113.00; 3.25% = ₹487.50 -> ₹488.00
		{name: "eligible 15000 reg 31A next rupee ceiling", gross: NewMoneyFromRupees(15000), wantEligible: true, wantEmployee: 11_300, wantEmployer: 48_800},
		// ₹21,000: 0.75% = ₹157.50 -> ₹158.00; 3.25% = ₹682.50 -> ₹683.00
		{name: "exact ceiling 21000 reg 31A next rupee ceiling", gross: NewMoneyFromRupees(21000), wantEligible: true, wantEmployee: 15_800, wantEmployer: 68_300},
		// ₹100.01: 0.75% = ₹0.750075 -> ₹1.00; 3.25% = ₹3.250325 -> ₹4.00
		{name: "fractional paisa gross rounds up to next whole rupee", gross: NewMoney(10_001), wantEligible: true, wantEmployee: 100, wantEmployer: 400},
		{name: "above ceiling 21000.01", gross: NewMoney(2_100_001), wantEligible: false},
		{name: "above ceiling 30000", gross: NewMoneyFromRupees(30000), wantEligible: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateESIC(tc.gross)
			if got.Eligible != tc.wantEligible {
				t.Errorf("Eligible = %v, want %v", got.Eligible, tc.wantEligible)
			}
			if got.EmployeeContribution.Paise() != tc.wantEmployee {
				t.Errorf("EmployeeContribution = %d, want %d", got.EmployeeContribution.Paise(), tc.wantEmployee)
			}
			if got.EmployerContribution.Paise() != tc.wantEmployer {
				t.Errorf("EmployerContribution = %d, want %d", got.EmployerContribution.Paise(), tc.wantEmployer)
			}
			if got.TotalContribution.Paise() != tc.wantEmployee+tc.wantEmployer {
				t.Errorf("TotalContribution = %d, want %d", got.TotalContribution.Paise(), tc.wantEmployee+tc.wantEmployer)
			}
		})
	}
}

func TestRenderEPFECR(t *testing.T) {
	if got := RenderEPFECR(nil); got != "" {
		t.Fatalf("RenderEPFECR(nil) = %q, want empty", got)
	}

	rows := []PayrollStatutoryRow{
		{
			UAN:            "100123456789",
			EmployeeName:   "Aarav Sharma",
			GrossSalary:    NewMoneyFromRupees(20000),
			BasicSalary:    NewMoneyFromRupees(15000),
			NCPDays:        0,
			RefundAdvances: 0,
		},
		{
			UAN:            "100987654321",
			EmployeeName:   "Priya#~#Nair\nOps",
			GrossSalary:    NewMoneyFromRupees(18000),
			BasicSalary:    NewMoneyFromRupees(25000), // intentional gross < basic fallback test
			NCPDays:        -2,
			RefundAdvances: -10,
		},
	}

	ecr := RenderEPFECR(rows)
	lines := strings.Split(ecr, "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d ECR lines, want 2: %q", len(lines), ecr)
	}

	wantLine1 := "100123456789#~#Aarav Sharma#~#20000#~#15000#~#15000#~#15000#~#1800#~#1250#~#550#~#0#~#0"
	if lines[0] != wantLine1 {
		t.Errorf("line 0 = %q, want %q", lines[0], wantLine1)
	}

	cols := strings.Split(lines[1], "#~#")
	if len(cols) != 11 {
		t.Fatalf("line 1 has %d columns, want 11: %v", len(cols), cols)
	}
	if cols[1] != "Priya Nair Ops" {
		t.Errorf("sanitized name = %q, want %q", cols[1], "Priya Nair Ops")
	}
	if cols[2] != "25000" || cols[4] != "15000" || cols[6] != "3000" || cols[7] != "1250" || cols[8] != "1750" || cols[9] != "0" || cols[10] != "0" {
		t.Errorf("unexpected line 1 columns: %v", cols)
	}
}

func TestRenderAndWriteESICCSV(t *testing.T) {
	emptyBytes, err := RenderESICCSV(nil)
	if err != nil {
		t.Fatalf("RenderESICCSV(nil) unexpected error: %v", err)
	}
	emptyRecords, err := csv.NewReader(bytes.NewReader(emptyBytes)).ReadAll()
	if err != nil || len(emptyRecords) != 1 {
		t.Fatalf("empty CSV records = %d, err = %v", len(emptyRecords), err)
	}

	rows := []PayrollStatutoryRow{
		{
			ESICNumber:   "3112345678",
			EmployeeName: "Rohan Kulkarni",
			GrossSalary:  NewMoneyFromRupees(18000),
			BasicSalary:  NewMoneyFromRupees(10000),
			NCPDays:      1,
		},
		{
			ESICNumber:   "3199999999",
			EmployeeName: "Meera Iyer",
			GrossSalary:  NewMoneyFromRupees(35000), // ineligible (> 21000)
			BasicSalary:  NewMoneyFromRupees(17500),
		},
	}

	data, err := RenderESICCSV(rows)
	if err != nil {
		t.Fatalf("RenderESICCSV unexpected error: %v", err)
	}

	records, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("csv.ReadAll error: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d CSV records (header + 1 eligible), want 2", len(records))
	}
	if records[1][0] != "3112345678" || records[1][2] != "18000.00" || records[1][3] != "135.00" || records[1][4] != "585.00" || records[1][5] != "720.00" || records[1][6] != "1" {
		t.Errorf("unexpected ESIC CSV row: %v", records[1])
	}

	if err := WriteESICCSV(&failingPayrollWriter{failAfter: 0}, rows); err == nil {
		t.Errorf("expected write error on header flush")
	}
	longNameRows := []PayrollStatutoryRow{
		{
			ESICNumber:   "3112345678",
			EmployeeName: strings.Repeat("A", 5000),
			GrossSalary:  NewMoneyFromRupees(18000),
		},
	}
	if err := WriteESICCSV(&failingPayrollWriter{failAfter: 1}, longNameRows); err == nil {
		t.Errorf("expected write error on row write")
	}
}

func TestCalculateEPFWithOptions(t *testing.T) {
	// Zero/negative wages (only excluded HRA/StatutoryBonus provided)
	zero := CalculateEPFWithOptions(EPFWagesInput{
		BasicPlusDA:       NewMoneyFromRupees(-1000),
		SpecialAllowances: NewMoney(0),
		StatutoryBonus:    NewMoneyFromRupees(5000),
		HRA:               NewMoneyFromRupees(8000),
	}, EPFOptions{IncludeEDLIAndAdmin: true})
	if zero.EmployeeEPF.Paise() != 0 || zero.TotalEmployerCost.Paise() != 0 {
		t.Fatalf("expected zero EPF breakdown when only excluded/non-positive components supplied, got %+v", zero)
	}

	// Section 2(b): BasicPlusDA + RetainingAllowance + SpecialAllowances included; HRA & StatutoryBonus excluded.
	sec2b := CalculateEPFWithOptions(EPFWagesInput{
		BasicPlusDA:        NewMoneyFromRupees(10000),
		RetainingAllowance: NewMoneyFromRupees(1000),
		SpecialAllowances:  NewMoneyFromRupees(4000),
		StatutoryBonus:     NewMoneyFromRupees(3000),
		HRA:                NewMoneyFromRupees(6000),
	}, EPFOptions{IncludeEDLIAndAdmin: true})
	if sec2b.EPFWages.Paise() != 1_500_000 {
		t.Fatalf("EPFWages = %d, want 1500000", sec2b.EPFWages.Paise())
	}
	if sec2b.EmployeeEPF.Paise() != 180_000 || sec2b.EmployerEPS.Paise() != 125_000 || sec2b.EmployerEPFDiff.Paise() != 55_000 {
		t.Fatalf("unexpected EPF split: %+v", sec2b)
	}
	if sec2b.EmployerEDLI.Paise() != 7_500 || sec2b.EmployerAdminCharges.Paise() != 7_500 || sec2b.TotalEmployerCost.Paise() != 195_000 {
		t.Fatalf("unexpected EDLI/Admin/Cost: %+v", sec2b)
	}

	// Above ceiling uncapped + EDLI (capped at ₹15k -> ₹75) + Admin (0.50% of ₹25k -> ₹125)
	uncapped := CalculateEPFWithOptions(
		EPFWagesInput{BasicPlusDA: NewMoneyFromRupees(25000)},
		EPFOptions{IncludeEDLIAndAdmin: true},
	)
	if !uncapped.AboveWageCeiling || uncapped.EPFWages.Paise() != 2_500_000 || uncapped.EPSWages.Paise() != 1_500_000 {
		t.Fatalf("unexpected uncapped wages: %+v", uncapped)
	}
	if uncapped.EmployerEDLI.Paise() != 7_500 || uncapped.EmployerAdminCharges.Paise() != 12_500 || uncapped.TotalEmployerCost.Paise() != 320_000 {
		t.Fatalf("unexpected uncapped EDLI/Admin/Cost: %+v", uncapped)
	}

	// CapAtWageCeiling + ExcludeEPSPost2014High + IncludeEDLIAndAdmin on wages > ₹15,000
	cappedPost2014 := CalculateEPFWithOptions(
		EPFWagesInput{BasicPlusDA: NewMoneyFromRupees(25000)},
		EPFOptions{
			CapAtWageCeiling:       true,
			IncludeEDLIAndAdmin:    true,
			ExcludeEPSPost2014High: true,
		},
	)
	if !cappedPost2014.AboveWageCeiling || cappedPost2014.EPFWages.Paise() != 1_500_000 {
		t.Fatalf("expected EPF wages capped at 1500000, got %+v", cappedPost2014)
	}
	if cappedPost2014.EPSWages.Paise() != 0 || cappedPost2014.EmployerEPS.Paise() != 0 || cappedPost2014.EmployerEPFDiff.Paise() != 180_000 {
		t.Fatalf("expected full 12%% employer PF when ExcludeEPSPost2014High applies: %+v", cappedPost2014)
	}
	if cappedPost2014.EmployerEDLI.Paise() != 7_500 || cappedPost2014.EmployerAdminCharges.Paise() != 7_500 || cappedPost2014.TotalEmployerCost.Paise() != 195_000 {
		t.Fatalf("unexpected EDLI/Admin/Cost on capped post-2014: %+v", cappedPost2014)
	}

	// ExcludeEPSPost2014High does NOT exclude EPS when wages <= ₹15,000
	withinPost2014 := CalculateEPFWithOptions(
		EPFWagesInput{BasicPlusDA: NewMoneyFromRupees(15000)},
		EPFOptions{ExcludeEPSPost2014High: true},
	)
	if withinPost2014.EPSWages.Paise() != 1_500_000 || withinPost2014.EmployerEPS.Paise() != 125_000 {
		t.Fatalf("EPS must still apply at/below ₹15,000 even with ExcludeEPSPost2014High: %+v", withinPost2014)
	}
}

func TestCalculateESICWithOptions(t *testing.T) {
	if got := ceilToNextRupeePaise(0); got != 0 {
		t.Fatalf("ceilToNextRupeePaise(0) = %d, want 0", got)
	}
	if got := ceilToNextRupeePaise(-50); got != 0 {
		t.Fatalf("ceilToNextRupeePaise(-50) = %d, want 0", got)
	}

	// PwD ceiling raised to ₹25,000
	pwdEligible := CalculateESICWithOptions(NewMoneyFromRupees(25000), ESICOptions{IsPersonWithDisability: true})
	if !pwdEligible.Eligible || pwdEligible.EmployeeContribution.Paise() != 18_800 || pwdEligible.EmployerContribution.Paise() != 81_300 {
		t.Fatalf("PwD ₹25,000 ESIC = %+v, want Eligible=true Emp=18800 Er=81300", pwdEligible)
	}
	pwdIneligible := CalculateESICWithOptions(NewMoney(2_500_001), ESICOptions{IsPersonWithDisability: true})
	if pwdIneligible.Eligible {
		t.Fatalf("PwD ₹25,000.01 must be ineligible, got %+v", pwdIneligible)
	}

	// ActiveContributionPeriod preserves coverage even when gross > ceiling mid-period
	activePeriod := CalculateESICWithOptions(NewMoneyFromRupees(30000), ESICOptions{ActiveContributionPeriod: true})
	if !activePeriod.Eligible || activePeriod.EmployeeContribution.Paise() != 22_500 || activePeriod.EmployerContribution.Paise() != 97_500 {
		t.Fatalf("ActiveContributionPeriod ₹30,000 ESIC = %+v, want Eligible=true Emp=22500 Er=97500", activePeriod)
	}

	// Overflow-free arithmetic under ActiveContributionPeriod for extreme int64 gross salary
	hugeESIC := CalculateESICWithOptions(NewMoney(1_000_000_000_000_000_000), ESICOptions{ActiveContributionPeriod: true})
	if !hugeESIC.Eligible || hugeESIC.EmployeeContribution.Paise() != 7_500_000_000_000_000 || hugeESIC.EmployerContribution.Paise() != 32_500_000_000_000_000 {
		t.Fatalf("extreme ActiveContributionPeriod ESIC overflowed: %+v", hugeESIC)
	}

	// Overflow-free roundToNearestRupeePaise on <= 0 and extreme EPF wages
	if got := roundToNearestRupeePaise(0); got != 0 {
		t.Fatalf("roundToNearestRupeePaise(0) = %d, want 0", got)
	}
	if got := roundToNearestRupeePaise(-50); got != 0 {
		t.Fatalf("roundToNearestRupeePaise(-50) = %d, want 0", got)
	}
	hugeEPF := CalculateEPFWithOptions(
		EPFWagesInput{BasicPlusDA: NewMoney(1_000_000_000_000_000_000)},
		EPFOptions{IncludeEDLIAndAdmin: true},
	)
	if hugeEPF.EmployeeEPF.Paise() != 120_000_000_000_000_000 || hugeEPF.EmployerAdminCharges.Paise() != 5_000_000_000_000_000 {
		t.Fatalf("extreme EPF overflowed: %+v", hugeEPF)
	}

	// Control character sanitization in ECR fields
	if got := sanitizeECRField("Priya\x00\t#\x00~#Nair"); got != "Priya  # ~#Nair" {
		t.Fatalf("sanitizeECRField control char handling = %q", got)
	}
}

func TestSanitizeCSVCellAndESICCSVFormulaInjection(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"Aarav Sharma", "Aarav Sharma"},
		{"  Aarav Sharma  ", "Aarav Sharma"},
		{"\ufeffAarav", "Aarav"},
		{"0", "0"},
		{"18000.00", "18000.00"},
		{"-123", "-123"},
		{"-123.45", "-123.45"},
		{"-", "'-"},
		{"-.5", "'-.5"},
		{"-1.", "'-1."},
		{"-1.2.3", "'-1.2.3"},
		{"-1+1", "'-1+1"},
		{"+123", "'+123"},
		{"=CMD|' /C calc'!A0", "'=CMD|' /C calc'!A0"},
		{"@SUM(1+1)", "'@SUM(1+1)"},
		{"|calc", "'|calc"},
		{"%OS%", "'%OS%"},
		{"\t=1+1", "'\t=1+1"},
		{"\r=1+1", "'\r=1+1"},
		{"\n=1+1", "'\n=1+1"},
		{" =1+1", "' =1+1"},
		{"\x00=1+1", "'\x00=1+1"},
		{"\u00a0+1+1", "'\u00a0+1+1"},
		{"\u200b-SUM(A1:A2)", "'\u200b-SUM(A1:A2)"},
		{"\ufeff@SUM(A1)", "'\ufeff@SUM(A1)"},
		{"\x00-123", "'\x00-123"},
		{"\t-123.45", "'\t-123.45"},
		{" -123.45", "' -123.45"},
		{"123abc", "123abc"},
		// Regression tests: Unicode whitespace & invisible format runes (CWE-1236 bypass hardening)
		{"\u3000=CMD|' /C calc'!A0", "'\u3000=CMD|' /C calc'!A0"},
		{"\u0085=1+1", "'\u0085=1+1"},
		{"\u2000+SUM(A1:A2)", "'\u2000+SUM(A1:A2)"},
		{"\u2028@SUM(A1)", "'\u2028@SUM(A1)"},
		{"\u200c=1+1", "'\u200c=1+1"},
		{"\u2060-SUM(A1:A2)", "'\u2060-SUM(A1:A2)"},
		{"\x7f=1+1", "'\x7f=1+1"},
		{"\u3000-123.45", "'\u3000-123.45"},
		{"\u200b", ""},
	}

	for _, tc := range cases {
		if got := sanitizeCSVCell(tc.in); got != tc.want {
			t.Errorf("sanitizeCSVCell(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if isPureFiniteNumber("") {
		t.Errorf("isPureFiniteNumber(\"\") should be false")
	}

	rows := []PayrollStatutoryRow{
		{
			ESICNumber:   "\ufeff=1+1",
			EmployeeName: "\u200b+cmd|'/C calc'!A0",
			GrossSalary:  NewMoneyFromRupees(18000),
		},
	}
	data, err := RenderESICCSV(rows)
	if err != nil {
		t.Fatalf("RenderESICCSV injection test error: %v", err)
	}
	recs, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(recs) != 2 {
		t.Fatalf("csv.ReadAll records=%d err=%v", len(recs), err)
	}
	if recs[1][0] != "'\ufeff=1+1" || recs[1][1] != "'\u200b+cmd|'/C calc'!A0" {
		t.Errorf("CWE-1236 sanitization failed in WriteESICCSV: %q", recs[1])
	}
}
