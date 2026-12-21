// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"math"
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

	// Verify CWE-1236 CSV formula injection neutralization in WriteTDS24QCSV
	malicious := []TDS24QRow{
		{
			PAN:          "=cmd|'/C calc'!A0",
			EmployeeName: "\ufeff+SUM(A1:A2)",
			SectionCode:  "\u00a0@192",
			PaymentDate:  " -2026-04-30",
			MonthlyGross: NewMoneyFromRupees(150_000),
		},
	}
	injData, err := RenderTDS24QCSV(malicious)
	if err != nil {
		t.Fatalf("RenderTDS24QCSV injection test error: %v", err)
	}
	injRecs, err := csv.NewReader(bytes.NewReader(injData)).ReadAll()
	if err != nil || len(injRecs) != 2 {
		t.Fatalf("csv.ReadAll records=%d err=%v", len(injRecs), err)
	}
	if injRecs[1][0] != "'=CMD|'/C CALC'!A0" || injRecs[1][1] != "'\ufeff+SUM(A1:A2)" ||
		injRecs[1][2] != "'\u00a0@192" || injRecs[1][3] != "' -2026-04-30" {
		t.Errorf("CWE-1236 sanitization failed in WriteTDS24QCSV: %q", injRecs[1])
	}
}

func TestCalculateTDS24Q(t *testing.T) {
	// Zero/negative gross returns zero estimate preserving normalized regime
	zeroNew := CalculateTDS24Q(TDS24QInput{})
	if zeroNew.Regime != TaxRegimeNew || !zeroNew.AnnualTax.IsZero() {
		t.Fatalf("zero input = %+v, want Regime=NEW AnnualTax=0", zeroNew)
	}
	zeroOld := CalculateTDS24Q(TDS24QInput{Regime: TaxRegimeOld, MonthlyRecurringGross: NewMoneyFromRupees(-100)})
	if zeroOld.Regime != TaxRegimeOld || !zeroOld.AnnualTax.IsZero() {
		t.Fatalf("negative old regime input = %+v, want Regime=OLD AnnualTax=0", zeroOld)
	}

	// One-time bonus is added ONCE to annual income, never multiplied by 12
	withBonus := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(100_000),
		OneTimeBonus:          NewMoneyFromRupees(200_000),
		Regime:                TaxRegimeNew,
		PAN:                   "ABCDE1234F",
	})
	if withBonus.MonthlyGross.Paise() != 30_000_000 || withBonus.AnnualGross.Paise() != 140_000_000 {
		t.Fatalf("bonus annualization wrong: MonthlyGross=%d AnnualGross=%d", withBonus.MonthlyGross.Paise(), withBonus.AnnualGross.Paise())
	}
	// Taxable = 14L - 75k = 13.25L -> SlabTax = 60k + 15% of 1.25L (18,750) = 78,750; Cess = 3,150; Annual = 81,900; Monthly = 6,825
	if withBonus.AnnualTax.Paise() != 8_190_000 || withBonus.MonthlyTDS.Paise() != 682_500 || withBonus.Section206AAApplied {
		t.Fatalf("bonus tax mismatch: %+v", withBonus)
	}

	// Mid-year RemainingMonths + GrossEarnedYTD + TaxAlreadyDeductedYTD (and RemainingMonths > 12 clamp)
	midYear := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(150_000),
		OneTimeBonus:          NewMoneyFromRupees(100_000),
		GrossEarnedYTD:        NewMoneyFromRupees(1_350_000),
		TaxAlreadyDeductedYTD: NewMoneyFromRupees(113_100),
		RemainingMonths:       3,
		Regime:                TaxRegimeNew,
		PAN:                   "ABCDE1234F",
	})
	// AnnualGross = 13.5L + 4.5L + 1L = 19L; Taxable = 18.25L; Slab = 1.65L; Cess = 6,600; AnnualTax = 1,71,600; Rem = 58,500 / 3 = 19,500
	if midYear.AnnualGross.Paise() != 190_000_000 || midYear.AnnualTax.Paise() != 17_160_000 || midYear.MonthlyTDS.Paise() != 1_950_000 {
		t.Fatalf("mid-year projection mismatch: %+v", midYear)
	}
	clampedRem := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(150_000),
		RemainingMonths:       15, // clamped to 12
		PAN:                   "ABCDE1234F",
	})
	if clampedRem.AnnualGross.Paise() != 180_000_000 {
		t.Fatalf("RemainingMonths > 12 should clamp to 12, got AnnualGross=%d", clampedRem.AnnualGross.Paise())
	}

	// Old Tax Regime: AgeBelow60 (rebate at ₹5L, deductions, and > ₹10L slab)
	oldRebate := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(55_000), // 6.6L annual
		Regime:                TaxRegimeOld,
		Age:                   AgeBelow60,
		AnnualDeductions:      NewMoneyFromRupees(110_000), // Taxable = 6.6L - 50k - 1.1L = 5.0L
		PAN:                   "ABCDE1234F",
	})
	if oldRebate.StandardDeduction.Paise() != 5_000_000 || oldRebate.TaxableIncome.Paise() != 50_000_000 ||
		oldRebate.SlabTax.Paise() != 1_250_000 || oldRebate.Rebate87A.Paise() != 1_250_000 || oldRebate.AnnualTax.Paise() != 0 {
		t.Fatalf("Old Regime 87A rebate mismatch: %+v", oldRebate)
	}

	// Old Tax Regime across all 3 age brackets at ₹12,50,000 annual gross (Taxable = ₹12,00,000)
	// Below 60: 0–2.5L: 0, 2.5–5L: 12.5k, 5–10L: 1L, 10–12L: 60k => 1,72,500; Cess 6,900 => 1,79,400
	oldBelow60 := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(100_000),
		OneTimeBonus:          NewMoneyFromRupees(50_000),
		Regime:                TaxRegimeOld,
		Age:                   AgeBelow60,
		PAN:                   "ABCDE1234F",
	})
	if oldBelow60.SlabTax.Paise() != 17_250_000 || oldBelow60.AnnualTax.Paise() != 17_940_000 {
		t.Fatalf("Old Regime Below60 mismatch: %+v", oldBelow60)
	}
	// Senior 60+: 0–3L: 0, 3–5L: 10k, 5–10L: 1L, 10–12L: 60k => 1,70,000; Cess 6,800 => 1,76,800
	oldSenior := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(100_000),
		OneTimeBonus:          NewMoneyFromRupees(50_000),
		Regime:                TaxRegimeOld,
		Age:                   AgeSenior60,
		PAN:                   "ABCDE1234F",
	})
	if oldSenior.SlabTax.Paise() != 17_000_000 || oldSenior.AnnualTax.Paise() != 17_680_000 {
		t.Fatalf("Old Regime Senior60 mismatch: %+v", oldSenior)
	}
	// Super Senior 80+: 0–5L: 0, 5–10L: 1L, 10–12L: 60k => 1,60,000; Cess 6,400 => 1,66,400
	oldSuper := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(100_000),
		OneTimeBonus:          NewMoneyFromRupees(50_000),
		Regime:                TaxRegimeOld,
		Age:                   AgeSuperSenior,
		PAN:                   "ABCDE1234F",
	})
	if oldSuper.SlabTax.Paise() != 16_000_000 || oldSuper.AnnualTax.Paise() != 16_640_000 {
		t.Fatalf("Old Regime SuperSenior mismatch: %+v", oldSuper)
	}

	// Surcharge & Surcharge Marginal Relief tests
	// 1. New Regime Taxable = ₹51,00,000 (Gross = ₹51,75,000):
	//    Tax@50L = ₹10,80,000; Tax@51L = ₹11,10,000; Gross Surcharge 10% = ₹1,11,000;
	//    Max Tax+Sur = ₹10,80,000 + ₹1,00,000 = ₹11,80,000; Relief = ₹41,000; Net Surcharge = ₹70,000; Cess = ₹47,200; Annual = ₹12,27,200
	new51L := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoneyFromRupees(5_175_000),
		Regime:       TaxRegimeNew,
		PAN:          "ABCDE1234F",
	})
	if new51L.TaxableIncome.Paise() != 510_000_000 || new51L.SlabTax.Paise() != 111_000_000 ||
		new51L.SurchargeMarginalRelief.Paise() != 4_100_000 || new51L.Surcharge.Paise() != 7_000_000 ||
		new51L.HealthEducationCess.Paise() != 4_720_000 || new51L.AnnualTax.Paise() != 122_720_000 {
		t.Fatalf("New Regime 51L surcharge marginal relief mismatch: %+v", new51L)
	}

	// 2. Old Regime Taxable = ₹1,01,00,000 (Gross = ₹1,01,50,000):
	//    Tax@1Cr = ₹28,12,500 + 10% sur (₹2,81,250) = ₹30,93,750
	//    Tax@1.01Cr = ₹28,42,500; Gross 15% sur = ₹4,26,375; Total = ₹32,68,875
	//    Max = ₹31,93,750 => Relief = ₹75,125; Net Surcharge = ₹3,51,250
	old101L := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoneyFromRupees(10_150_000),
		Regime:       TaxRegimeOld,
		Age:          AgeBelow60,
		PAN:          "ABCDE1234F",
	})
	if old101L.SurchargeMarginalRelief.Paise() != 7_512_500 || old101L.Surcharge.Paise() != 35_125_000 {
		t.Fatalf("Old Regime 1.01Cr surcharge marginal relief mismatch: %+v", old101L)
	}

	// 3. New Regime Taxable = ₹6,00,00,000 (Gross = ₹6,00,75,000): Surcharge capped at 25% (NOT 37%)
	new6Cr := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoneyFromRupees(60_075_000),
		Regime:       TaxRegimeNew,
		PAN:          "ABCDE1234F",
	})
	// Tax@6Cr New = 3L (up to 24L) + 30% of 5.76Cr (1,72,80,000) = 1,75,80,000; 25% surcharge = 43,95,000
	if new6Cr.SlabTax.Paise() != 1_758_000_000 || new6Cr.Surcharge.Paise() != 439_500_000 || new6Cr.SurchargeMarginalRelief.Paise() != 0 {
		t.Fatalf("New Regime 6Cr 25%% surcharge cap mismatch: %+v", new6Cr)
	}

	// 4. Old Regime Taxable = ₹5,01,00,000 (Gross = ₹5,01,50,000): 37% surcharge WITH marginal relief
	old501L := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoneyFromRupees(50_150_000),
		Regime:       TaxRegimeOld,
		Age:          AgeBelow60,
		PAN:          "ABCDE1234F",
	})
	if old501L.SurchargeMarginalRelief.Paise() <= 0 || old501L.Surcharge.Paise() <= 0 {
		t.Fatalf("Old Regime 5.01Cr must apply 37%% surcharge with marginal relief: %+v", old501L)
	}
	// Old Regime Taxable = ₹6,00,00,000 (Gross = ₹6,00,50,000): 37% surcharge without marginal relief
	old6Cr := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoneyFromRupees(60_050_000),
		Regime:       TaxRegimeOld,
		Age:          AgeBelow60,
		PAN:          "ABCDE1234F",
	})
	// Tax@6Cr Old Below60 = 1,12,500 + 30% of 5.9Cr (1,77,00,000) = 1,78,12,500; 37% sur = 65,90,625
	if old6Cr.SlabTax.Paise() != 1_781_250_000 || old6Cr.Surcharge.Paise() != 659_062_500 || old6Cr.SurchargeMarginalRelief.Paise() != 0 {
		t.Fatalf("Old Regime 6Cr 37%% surcharge mismatch: %+v", old6Cr)
	}

	// 5. Section 206AA 20% floor when PAN is empty or invalid (ONLY when tax is deductible after 87A rebate)
	// Under Section 192 + Section 87A, zero-tax employees have no deductible tax, so Section 206AA must NOT trigger.
	noPANRebateNew := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(100_000), // Annual 12L, Taxable 11.25L -> 87A rebate makes TaxAfterRebate == 0
		Regime:                TaxRegimeNew,
		PAN:                   "",
	})
	if noPANRebateNew.Section206AAApplied || noPANRebateNew.AnnualTax.Paise() != 0 || noPANRebateNew.MonthlyTDS.Paise() != 0 {
		t.Fatalf("Section 206AA must not trigger on zero-tax New Regime 87A rebate employee: %+v", noPANRebateNew)
	}

	noPANRebateOld := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(55_000), // 6.6L - 50k std - 1.1L ded = 5L -> full Old Regime 87A rebate
		Regime:                TaxRegimeOld,
		Age:                   AgeBelow60,
		AnnualDeductions:      NewMoneyFromRupees(110_000),
		PAN:                   "",
	})
	if noPANRebateOld.Section206AAApplied || noPANRebateOld.AnnualTax.Paise() != 0 {
		t.Fatalf("Section 206AA must not trigger on zero-tax Old Regime 87A rebate employee: %+v", noPANRebateOld)
	}

	// Just above 87A rebate ceiling (marginal relief band): TaxAfterRebate > 0, so missing PAN triggers 206AA with 0 cess.
	noPANMarginal := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(107_000), // Taxable = 12.09L -> TaxAfterRebate = 9k > 0; 206AA = 20% of 12.09L = 2,41,800
		Regime:                TaxRegimeNew,
		PAN:                   "",
	})
	if !noPANMarginal.Section206AAApplied || noPANMarginal.AnnualTax.Paise() != 24_180_000 || noPANMarginal.HealthEducationCess.Paise() != 0 {
		t.Fatalf("Section 206AA empty PAN above 87A mismatch: %+v", noPANMarginal)
	}

	badPAN := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(150_000),
		Regime:                TaxRegimeNew,
		PAN:                   "INVALID",
	})
	// Taxable = 17.25L; normal tax = 1.508L; 206AA flat 20% floor = 3.45L (no cess added on top per CBDT guidance)
	if !badPAN.Section206AAApplied || badPAN.AnnualTax.Paise() != 34_500_000 || badPAN.HealthEducationCess.Paise() != 0 {
		t.Fatalf("Section 206AA invalid PAN mismatch: %+v", badPAN)
	}

	// High earner (> 20% effective rate) without PAN keeps higher normal tax (Section206AAApplied == false)
	highNoPAN := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(500_000), // 60L annual
		Regime:                TaxRegimeNew,
		PAN:                   "",
	})
	if highNoPAN.Section206AAApplied || highNoPAN.AnnualTax.Paise() <= (highNoPAN.TaxableIncome.Paise()*20)/100 {
		t.Fatalf("high earner normal rate > 20%% must prevail over 206AA floor: %+v", highNoPAN)
	}

	// Below basic exemption limit without PAN: no tax deductible u/s 192
	belowExemptNoPAN := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoneyFromRupees(25_000), // 3L annual, Taxable 2.25L <= 4L
		Regime:                TaxRegimeNew,
		PAN:                   "",
	})
	if belowExemptNoPAN.Section206AAApplied || belowExemptNoPAN.AnnualTax.Paise() != 0 {
		t.Fatalf("below basic exemption limit should have zero TDS even without PAN: %+v", belowExemptNoPAN)
	}

	// Overflow-free bps arithmetic on very large one-time income (no int64 wrap-around)
	hugeIncome := CalculateTDS24Q(TDS24QInput{
		OneTimeBonus: NewMoney(100_000_000_000_000_000), // ₹1,000,000 Cr
		Regime:       TaxRegimeOld,
		Age:          AgeBelow60,
		PAN:          "ABCDE1234F",
	})
	if hugeIncome.SlabTax.Paise() <= 0 || hugeIncome.Surcharge.Paise() <= 0 || hugeIncome.HealthEducationCess.Paise() <= 0 || hugeIncome.AnnualTax.Paise() <= 0 {
		t.Fatalf("extreme income TDS24Q overflowed: %+v", hugeIncome)
	}

	// Extreme recurring salary * remainingMonths + YTD + bonus must saturate at math.MaxInt64 (never wrap negative)
	extremeRecurring := CalculateTDS24Q(TDS24QInput{
		MonthlyRecurringGross: NewMoney(math.MaxInt64 / 2),
		OneTimeBonus:          NewMoney(math.MaxInt64),
		GrossEarnedYTD:        NewMoney(math.MaxInt64),
		RemainingMonths:       12,
		Regime:                TaxRegimeOld,
		Age:                   AgeBelow60,
		PAN:                   "ABCDE1234F",
	})
	if extremeRecurring.AnnualGross.Paise() != math.MaxInt64 ||
		extremeRecurring.MonthlyGross.Paise() != math.MaxInt64 ||
		extremeRecurring.AnnualTax.Paise() <= 0 ||
		extremeRecurring.MonthlyTDS.Paise() <= 0 {
		t.Fatalf("extreme recurring TDS24Q overflowed: %+v", extremeRecurring)
	}
}
