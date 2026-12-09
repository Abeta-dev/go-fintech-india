// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
)

func TestCalculateMonthlyTDS24Q(t *testing.T) {
	tests := []struct {
		name               string
		monthlyGross       Money
		wantTaxablePaise   int64
		wantSlabTaxPaise   int64
		wantRebate87APaise int64
		wantReliefPaise    int64
		wantCessPaise      int64
		wantAnnualTaxPaise int64
		wantMonthlyPaise   int64
	}{
		{
			name:         "zero salary",
			monthlyGross: NewMoney(0),
		},
		{
			name:         "negative salary",
			monthlyGross: NewMoneyFromRupees(-25000),
		},
		{
			name:               "within 87A rebate 100000 per month",
			monthlyGross:       NewMoneyFromRupees(100_000),
			wantTaxablePaise:   112_500_000,
			wantSlabTaxPaise:   5_250_000,
			wantRebate87APaise: 5_250_000,
			wantAnnualTaxPaise: 0,
			wantMonthlyPaise:   0,
		},
		{
			name:               "exact 12L taxable ceiling 106250 per month",
			monthlyGross:       NewMoneyFromRupees(106_250),
			wantTaxablePaise:   120_000_000,
			wantSlabTaxPaise:   6_000_000,
			wantRebate87APaise: 6_000_000,
			wantAnnualTaxPaise: 0,
			wantMonthlyPaise:   0,
		},
		{
			name:               "marginal relief just above 12L taxable 107000 per month",
			monthlyGross:       NewMoneyFromRupees(107_000),
			wantTaxablePaise:   120_900_000,
			wantSlabTaxPaise:   6_135_000,
			wantReliefPaise:    5_235_000,
			wantCessPaise:      36_000,
			wantAnnualTaxPaise: 936_000,
			wantMonthlyPaise:   78_000,
		},
		{
			name:               "mid slab 150000 per month",
			monthlyGross:       NewMoneyFromRupees(150_000),
			wantTaxablePaise:   172_500_000,
			wantSlabTaxPaise:   14_500_000,
			wantCessPaise:      580_000,
			wantAnnualTaxPaise: 15_080_000,
			wantMonthlyPaise:   1_256_667,
		},
		{
			name:               "top slab 250000 per month",
			monthlyGross:       NewMoneyFromRupees(250_000),
			wantTaxablePaise:   292_500_000,
			wantSlabTaxPaise:   45_750_000,
			wantCessPaise:      1_830_000,
			wantAnnualTaxPaise: 47_580_000,
			wantMonthlyPaise:   3_965_000,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateMonthlyTDS24Q(tc.monthlyGross)
			if got.TaxableIncome.Paise() != tc.wantTaxablePaise {
				t.Errorf("TaxableIncome = %d, want %d", got.TaxableIncome.Paise(), tc.wantTaxablePaise)
			}
			if got.SlabTax.Paise() != tc.wantSlabTaxPaise {
				t.Errorf("SlabTax = %d, want %d", got.SlabTax.Paise(), tc.wantSlabTaxPaise)
			}
			if got.Rebate87A.Paise() != tc.wantRebate87APaise {
				t.Errorf("Rebate87A = %d, want %d", got.Rebate87A.Paise(), tc.wantRebate87APaise)
			}
			if got.MarginalRelief.Paise() != tc.wantReliefPaise {
				t.Errorf("MarginalRelief = %d, want %d", got.MarginalRelief.Paise(), tc.wantReliefPaise)
			}
			if got.HealthEducationCess.Paise() != tc.wantCessPaise {
				t.Errorf("HealthEducationCess = %d, want %d", got.HealthEducationCess.Paise(), tc.wantCessPaise)
			}
			if got.AnnualTax.Paise() != tc.wantAnnualTaxPaise {
				t.Errorf("AnnualTax = %d, want %d", got.AnnualTax.Paise(), tc.wantAnnualTaxPaise)
			}
			if got.MonthlyTDS.Paise() != tc.wantMonthlyPaise {
				t.Errorf("MonthlyTDS = %d, want %d", got.MonthlyTDS.Paise(), tc.wantMonthlyPaise)
			}
		})
	}
}

func TestComputeNewRegimeSlabTaxPaiseEdge(t *testing.T) {
	if got := computeNewRegimeSlabTaxPaise(0); got != 0 {
		t.Fatalf("computeNewRegimeSlabTaxPaise(0) = %d, want 0", got)
	}
	if got := computeNewRegimeSlabTaxPaise(-100); got != 0 {
		t.Fatalf("computeNewRegimeSlabTaxPaise(-100) = %d, want 0", got)
	}
	if got := computeNewRegimeSlabTaxPaise(300_000 * 100); got != 0 {
		t.Fatalf("computeNewRegimeSlabTaxPaise(300000) = %d, want 0", got)
	}
}

func TestRenderAndWriteTDS24QCSV(t *testing.T) {
	emptyBytes, err := RenderTDS24QCSV(nil)
	if err != nil {
		t.Fatalf("RenderTDS24QCSV(nil) error: %v", err)
	}
	emptyRecs, err := csv.NewReader(bytes.NewReader(emptyBytes)).ReadAll()
	if err != nil || len(emptyRecs) != 1 {
		t.Fatalf("empty CSV records = %d, err = %v", len(emptyRecs), err)
	}

	rows := []TDS24QRow{
		{
			PAN:          "abcde1234f",
			EmployeeName: "Aarav Sharma",
			PaymentDate:  "2026-04-30",
			MonthlyGross: NewMoneyFromRupees(100_000),
		},
		{
			PAN:          "BNZPM2501F",
			EmployeeName: "Priya Nair",
			SectionCode:  "192",
			PaymentDate:  "2026-04-30",
			MonthlyGross: NewMoneyFromRupees(250_000),
		},
	}

	data, err := RenderTDS24QCSV(rows)
	if err != nil {
		t.Fatalf("RenderTDS24QCSV error: %v", err)
	}

	recs, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil {
		t.Fatalf("csv.ReadAll error: %v", err)
	}
	if len(recs) != 3 {
		t.Fatalf("got %d CSV records, want 3", len(recs))
	}
	if recs[1][0] != "ABCDE1234F" || recs[1][2] != "192" || recs[1][7] != "0.00" {
		t.Errorf("unexpected row 1: %v", recs[1])
	}
	if recs[2][0] != "BNZPM2501F" || recs[2][6] != "475800.00" || recs[2][7] != "39650.00" {
		t.Errorf("unexpected row 2: %v", recs[2])
	}

	if err := WriteTDS24QCSV(&failingPayrollWriter{failAfter: 0}, rows); err == nil {
		t.Errorf("expected write error on flush")
	}
	longRows := []TDS24QRow{
		{
			PAN:          "BNZPM2501F",
			EmployeeName: strings.Repeat("B", 5000),
			MonthlyGross: NewMoneyFromRupees(250_000),
		},
	}
	if err := WriteTDS24QCSV(&failingPayrollWriter{failAfter: 1}, longRows); err == nil {
		t.Errorf("expected write error on row write")
	}
}
