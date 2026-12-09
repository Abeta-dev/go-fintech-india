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
		{name: "eligible 10000", gross: NewMoneyFromRupees(10000), wantEligible: true, wantEmployee: 7_500, wantEmployer: 32_500},
		{name: "eligible 15000", gross: NewMoneyFromRupees(15000), wantEligible: true, wantEmployee: 11_250, wantEmployer: 48_750},
		{name: "exact ceiling 21000", gross: NewMoneyFromRupees(21000), wantEligible: true, wantEmployee: 15_750, wantEmployer: 68_250},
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
