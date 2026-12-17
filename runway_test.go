// SPDX-License-Identifier: MIT

package fintechin

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
)

func TestCalculateCashRunway(t *testing.T) {
	asOf := time.Date(2026, time.May, 1, 14, 30, 0, 0, time.UTC)

	t.Run("standard finite runway with depletion date", func(t *testing.T) {
		report, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:             NewMoneyFromRupees(600_000),
			MonthlyRecurringInflow: NewMoneyFromRupees(100_000),
			MonthlyFixedOutflow:    NewMoneyFromRupees(200_000),
			MonthlyVariableOutflow: NewMoneyFromRupees(100_000),
			AsOfDate:               asOf,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.SelfSustaining {
			t.Fatal("expected SelfSustaining=false")
		}
		if report.MonthlyGrossOutflow != NewMoneyFromRupees(300_000) ||
			report.MonthlyNetBurn != NewMoneyFromRupees(200_000) {
			t.Errorf("unexpected outflows/burn: %+v", report)
		}
		if report.RunwayMonthsHundredths != 300 || report.RunwayMonths() != 3.0 {
			t.Errorf("RunwayMonths = (%d, %.2f), want (300, 3.00)", report.RunwayMonthsHundredths, report.RunwayMonths())
		}
		if report.RunwayDays != 90 {
			t.Errorf("RunwayDays = %d, want 90", report.RunwayDays)
		}
		wantDep := time.Date(2026, time.July, 30, 0, 0, 0, 0, time.UTC)
		if report.DepletionDate == nil || !report.DepletionDate.Equal(wantDep) {
			t.Errorf("DepletionDate = %v, want %v", report.DepletionDate, wantDep)
		}
	})

	t.Run("fractional runway half-up rounding and zero AsOfDate", func(t *testing.T) {
		report, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:          NewMoneyFromRupees(100_000),
			MonthlyFixedOutflow: NewMoneyFromRupees(30_000),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.RunwayMonthsHundredths != 333 || report.RunwayMonths() != 3.33 {
			t.Errorf("RunwayMonths = (%d, %.2f), want (333, 3.33)", report.RunwayMonthsHundredths, report.RunwayMonths())
		}
		if report.RunwayDays != 100 {
			t.Errorf("RunwayDays = %d, want 100", report.RunwayDays)
		}
		if report.DepletionDate != nil {
			t.Errorf("expected nil DepletionDate for zero AsOfDate, got %v", report.DepletionDate)
		}
	})

	t.Run("exact half-up tie rounds up", func(t *testing.T) {
		// 1 paisa / 200 paise -> 1 * 100 / 200 = 0.5 hundredths -> rounds up to 1 hundredth (0.01 months)
		report, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:          NewMoney(1),
			MonthlyFixedOutflow: NewMoney(200),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.RunwayMonthsHundredths != 1 || report.RunwayMonths() != 0.01 {
			t.Errorf("RunwayMonths = (%d, %.2f), want (1, 0.01)", report.RunwayMonthsHundredths, report.RunwayMonths())
		}
	})

	t.Run("zero cash with positive burn depletes on AsOfDate", func(t *testing.T) {
		report, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:          NewMoney(0),
			MonthlyFixedOutflow: NewMoneyFromRupees(50_000),
			AsOfDate:            asOf,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.SelfSustaining || report.RunwayDays != 0 || report.RunwayMonthsHundredths != 0 {
			t.Errorf("unexpected zero-cash report: %+v", report)
		}
		wantDep := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
		if report.DepletionDate == nil || !report.DepletionDate.Equal(wantDep) {
			t.Errorf("DepletionDate = %v, want %v", report.DepletionDate, wantDep)
		}
	})

	t.Run("runway exceeding RFC 3339 year 9999 leaves DepletionDate nil for safe JSON marshaling", func(t *testing.T) {
		report, err := CalculateCashRunway(CashRunwayInput{
			LiquidCash:          NewMoney(100_000),
			MonthlyFixedOutflow: NewMoney(1),
			AsOfDate:            asOf,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if report.RunwayDays != 3_000_000 {
			t.Errorf("RunwayDays = %d, want 3000000", report.RunwayDays)
		}
		if report.DepletionDate != nil {
			t.Errorf("expected nil DepletionDate beyond year 9999, got %v", report.DepletionDate)
		}
		if _, err := json.Marshal(report); err != nil {
			t.Errorf("json.Marshal(report) failed: %v", err)
		}
	})

	t.Run("self-sustaining net-positive and break-even", func(t *testing.T) {
		for _, tc := range []CashRunwayInput{
			{
				LiquidCash:             NewMoneyFromRupees(500_000),
				MonthlyRecurringInflow: NewMoneyFromRupees(400_000),
				MonthlyFixedOutflow:    NewMoneyFromRupees(200_000),
				MonthlyVariableOutflow: NewMoneyFromRupees(100_000),
				AsOfDate:               asOf,
			},
			{
				LiquidCash:             NewMoney(0),
				MonthlyRecurringInflow: NewMoneyFromRupees(100_000),
				MonthlyFixedOutflow:    NewMoneyFromRupees(100_000),
				AsOfDate:               asOf,
			},
			{},
		} {
			report, err := CalculateCashRunway(tc)
			if err != nil {
				t.Fatalf("unexpected error for %+v: %v", tc, err)
			}
			if !report.SelfSustaining || !report.MonthlyNetBurn.IsZero() ||
				report.RunwayMonths() != 0 || report.RunwayDays != 0 || report.DepletionDate != nil {
				t.Errorf("expected self-sustaining report, got %+v", report)
			}
		}
	})
}

func TestCalculateCashRunwayErrors(t *testing.T) {
	tests := []struct {
		name    string
		in      CashRunwayInput
		wantErr error
	}{
		{"negative cash", CashRunwayInput{LiquidCash: NewMoney(-1)}, ErrInvalidRunwayInput},
		{"negative inflow", CashRunwayInput{MonthlyRecurringInflow: NewMoney(-1)}, ErrInvalidRunwayInput},
		{"negative fixed outflow", CashRunwayInput{MonthlyFixedOutflow: NewMoney(-1)}, ErrInvalidRunwayInput},
		{"negative variable outflow", CashRunwayInput{MonthlyVariableOutflow: NewMoney(-1)}, ErrInvalidRunwayInput},
		{
			name: "outflow addition overflow",
			in: CashRunwayInput{
				MonthlyFixedOutflow:    NewMoney(math.MaxInt64),
				MonthlyVariableOutflow: NewMoney(1),
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "runway months overflow",
			in: CashRunwayInput{
				LiquidCash:          NewMoney(math.MaxInt64),
				MonthlyFixedOutflow: NewMoney(1),
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "runway days exceeds MaxInt32",
			in: CashRunwayInput{
				LiquidCash:          NewMoney(100_000_000_000),
				MonthlyFixedOutflow: NewMoney(1),
			},
			wantErr: ErrProjectionOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CalculateCashRunway(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("CalculateCashRunway() err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestProjectCashflow(t *testing.T) {
	t.Run("3-year compounding across Indian FYs", func(t *testing.T) {
		rows, err := ProjectCashflow(CashflowScenarioInput{
			BaseFY:                FinancialYear{Year: 2025},
			BaseRevenue:           NewMoneyFromRupees(10_00_000), // ₹10L
			BaseFixedCost:         NewMoneyFromRupees(6_00_000),  // ₹6L
			BaseVariableCost:      NewMoneyFromRupees(2_00_000),  // ₹2L
			RevenueGrowthBps:      1000,                          // +10%
			FixedCostGrowthBps:    500,                           // +5%
			VariableCostGrowthBps: 1000,                          // +10%
			HorizonYears:          3,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(rows) != 3 {
			t.Fatalf("len(rows) = %d, want 3", len(rows))
		}

		// Year 1: FY 2026-27: Rev=11L, Fixed=6.3L, Var=2.2L, Total=8.5L, Surplus=2.5L, Ratio=630/850=7412 bps
		if rows[0].FY.Label() != "FY 2026-27" ||
			rows[0].ProjectedRevenue != NewMoneyFromRupees(11_00_000) ||
			rows[0].ProjectedFixedCost != NewMoneyFromRupees(6_30_000) ||
			rows[0].ProjectedVariableCost != NewMoneyFromRupees(2_20_000) ||
			rows[0].ProjectedTotalCost != NewMoneyFromRupees(8_50_000) ||
			rows[0].ProjectedSurplus != NewMoneyFromRupees(2_50_000) ||
			rows[0].FixedCostRatioBps != 7412 {
			t.Errorf("year 1 mismatch: %+v", rows[0])
		}

		// Year 2: FY 2027-28: Rev=12.1L, Fixed=6.615L, Var=2.42L, Total=9.035L, Surplus=3.065L
		if rows[1].FY.Label() != "FY 2027-28" ||
			rows[1].ProjectedRevenue != NewMoneyFromRupees(12_10_000) ||
			rows[1].ProjectedFixedCost != NewMoneyFromRupees(6_61_500) ||
			rows[1].ProjectedVariableCost != NewMoneyFromRupees(2_42_000) ||
			rows[1].ProjectedTotalCost != NewMoneyFromRupees(9_03_500) ||
			rows[1].ProjectedSurplus != NewMoneyFromRupees(3_06_500) {
			t.Errorf("year 2 mismatch: %+v", rows[1])
		}

		// Year 3: FY 2028-29: Rev=13.31L
		if rows[2].FY.Label() != "FY 2028-29" || rows[2].ProjectedRevenue != NewMoneyFromRupees(13_31_000) {
			t.Errorf("year 3 mismatch: %+v", rows[2])
		}
	})

	t.Run("full 10-year horizon with contraction and zero total cost", func(t *testing.T) {
		rows, err := ProjectCashflow(CashflowScenarioInput{
			BaseFY:                FinancialYear{Year: 2026},
			BaseRevenue:           NewMoneyFromRupees(1_00_000),
			BaseFixedCost:         NewMoneyFromRupees(50_000),
			BaseVariableCost:      NewMoneyFromRupees(50_000),
			RevenueGrowthBps:      -10_000,
			FixedCostGrowthBps:    -10_000,
			VariableCostGrowthBps: -10_000,
			HorizonYears:          10,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(rows) != 10 || rows[9].FY.Year != 2036 {
			t.Fatalf("unexpected 10-year horizon bounds: len=%d lastFY=%+v", len(rows), rows[len(rows)-1].FY)
		}
		if !rows[0].ProjectedTotalCost.IsZero() || rows[0].FixedCostRatioBps != 0 || !rows[0].ProjectedSurplus.IsZero() {
			t.Errorf("expected zeroed row on -100%% contraction, got %+v", rows[0])
		}
	})

	t.Run("deficit scenario and extreme large-denom fixed ratio", func(t *testing.T) {
		rows, err := ProjectCashflow(CashflowScenarioInput{
			BaseFY:           FinancialYear{Year: 2026},
			BaseRevenue:      NewMoneyFromRupees(1_00_000),
			BaseFixedCost:    NewMoney(math.MaxInt64/2 + 1),
			BaseVariableCost: NewMoney(math.MaxInt64/2 - 1),
			HorizonYears:     1,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !rows[0].ProjectedSurplus.IsNegative() {
			t.Errorf("expected negative surplus, got %s", rows[0].ProjectedSurplus)
		}
		if rows[0].FixedCostRatioBps != 5000 {
			t.Errorf("FixedCostRatioBps = %d, want 5000", rows[0].FixedCostRatioBps)
		}
	})
}

func TestProjectCashflowErrors(t *testing.T) {
	validFY := FinancialYear{Year: 2026}

	// Exact boundary where q*mult fits in int64, but base + accQ overflows math.MaxInt64:
	// denom=10000, mult=10001 -> q = math.MaxInt64/10001 = 922244979187558, r = 9999.
	boundaryAmount := NewMoney((math.MaxInt64/10_001)*10_000 + 9_999)

	tests := []struct {
		name    string
		in      CashflowScenarioInput
		wantErr error
	}{
		{"horizon 0", CashflowScenarioInput{BaseFY: validFY, HorizonYears: 0}, ErrInvalidHorizon},
		{"horizon negative", CashflowScenarioInput{BaseFY: validFY, HorizonYears: -3}, ErrInvalidHorizon},
		{"horizon 11", CashflowScenarioInput{BaseFY: validFY, HorizonYears: 11}, ErrInvalidHorizon},
		{"invalid FY 0", CashflowScenarioInput{BaseFY: FinancialYear{Year: 0}, HorizonYears: 1}, ErrInvalidRunwayInput},
		{"negative revenue", CashflowScenarioInput{BaseFY: validFY, BaseRevenue: NewMoney(-1), HorizonYears: 1}, ErrInvalidRunwayInput},
		{"negative fixed cost", CashflowScenarioInput{BaseFY: validFY, BaseFixedCost: NewMoney(-1), HorizonYears: 1}, ErrInvalidRunwayInput},
		{"negative variable cost", CashflowScenarioInput{BaseFY: validFY, BaseVariableCost: NewMoney(-1), HorizonYears: 1}, ErrInvalidRunwayInput},
		{"revenue growth < -100%", CashflowScenarioInput{BaseFY: validFY, RevenueGrowthBps: -10_001, HorizonYears: 1}, ErrInvalidRunwayInput},
		{"fixed growth < -100%", CashflowScenarioInput{BaseFY: validFY, FixedCostGrowthBps: -10_001, HorizonYears: 1}, ErrInvalidRunwayInput},
		{"variable growth < -100%", CashflowScenarioInput{BaseFY: validFY, VariableCostGrowthBps: -10_001, HorizonYears: 1}, ErrInvalidRunwayInput},
		{"FY year overflow", CashflowScenarioInput{BaseFY: FinancialYear{Year: math.MaxInt}, HorizonYears: 1}, ErrProjectionOverflow},
		{"growth bps overflow", CashflowScenarioInput{BaseFY: validFY, RevenueGrowthBps: math.MaxInt64, HorizonYears: 1}, ErrProjectionOverflow},
		{
			name: "revenue compounding overflow",
			in: CashflowScenarioInput{
				BaseFY:           validFY,
				BaseRevenue:      NewMoney(math.MaxInt64),
				RevenueGrowthBps: 5_000,
				HorizonYears:     1,
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "revenue base+accQ boundary overflow",
			in: CashflowScenarioInput{
				BaseFY:           validFY,
				BaseRevenue:      boundaryAmount,
				RevenueGrowthBps: 1,
				HorizonYears:     1,
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "fixed cost compounding overflow",
			in: CashflowScenarioInput{
				BaseFY:             validFY,
				BaseFixedCost:      NewMoney(math.MaxInt64),
				FixedCostGrowthBps: 5_000,
				HorizonYears:       1,
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "variable cost compounding overflow",
			in: CashflowScenarioInput{
				BaseFY:                validFY,
				BaseVariableCost:      NewMoney(math.MaxInt64),
				VariableCostGrowthBps: 5_000,
				HorizonYears:          1,
			},
			wantErr: ErrProjectionOverflow,
		},
		{
			name: "total cost addition overflow",
			in: CashflowScenarioInput{
				BaseFY:           validFY,
				BaseFixedCost:    NewMoney(math.MaxInt64),
				BaseVariableCost: NewMoney(1),
				HorizonYears:     1,
			},
			wantErr: ErrProjectionOverflow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ProjectCashflow(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ProjectCashflow() err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkCalculateCashRunway(b *testing.B) {
	in := CashRunwayInput{
		LiquidCash:             NewMoneyFromRupees(12_00_000),
		MonthlyRecurringInflow: NewMoneyFromRupees(2_00_000),
		MonthlyFixedOutflow:    NewMoneyFromRupees(3_50_000),
		MonthlyVariableOutflow: NewMoneyFromRupees(1_50_000),
		AsOfDate:               time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = CalculateCashRunway(in)
	}
}

func BenchmarkProjectCashflow(b *testing.B) {
	in := CashflowScenarioInput{
		BaseFY:                FinancialYear{Year: 2026},
		BaseRevenue:           NewMoneyFromRupees(50_00_000),
		BaseFixedCost:         NewMoneyFromRupees(25_00_000),
		BaseVariableCost:      NewMoneyFromRupees(15_00_000),
		RevenueGrowthBps:      1500,
		FixedCostGrowthBps:    600,
		VariableCostGrowthBps: 1000,
		HorizonYears:          5,
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = ProjectCashflow(in)
	}
}
