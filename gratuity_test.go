// SPDX-License-Identifier: MIT

package fintechin

import (
	"math"
	"testing"
	"time"
)

func TestCalculateGratuity(t *testing.T) {
	if GratuityCeilingPaise != 200_000_000 {
		t.Fatalf("GratuityCeilingPaise = %d, want 200000000", GratuityCeilingPaise)
	}

	doj := time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		in            GratuityInput
		wantEligible  bool
		wantCompleted int
		wantCounted   int
		wantUncapped  int64
		wantPayable   int64
		wantCeiling   int64
		wantCapped    bool
		wantRemMonths int
		wantRemDays   int
	}{
		{
			name: "zero joining date",
			in: GratuityInput{
				AsOf:               time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(50_000),
			},
		},
		{
			name: "zero asOf date",
			in: GratuityInput{
				DateOfJoining:      doj,
				MonthlyBasicPlusDA: NewMoneyFromRupees(50_000),
			},
		},
		{
			name: "non-positive salary",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoney(0),
			},
		},
		{
			name: "asOf before joining date",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2019, time.December, 31, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(50_000),
			},
		},
		{
			name: "ineligible 3 years 11 months",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2023, time.December, 15, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(50_000),
			},
			wantEligible:  false,
			wantCompleted: 3,
			wantRemMonths: 11,
			wantRemDays:   14,
		},
		{
			name: "6-day week 4y + 239d ineligible",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 239),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  false,
			wantCompleted: 4,
			wantRemMonths: 7,
			wantRemDays:   26,
		},
		{
			name: "6-day week s.2A(2) 4y + 240d deemed 5 years",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 240),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 4,
			wantCounted:   5,
			wantUncapped:  15_000_000, // 52000 * 15 * 5 / 26 = 1,50,000
			wantPayable:   15_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 7,
			wantRemDays:   27,
		},
		{
			name: "5-day week 4y + 189d ineligible",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 189),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
				FiveDayWorkWeek:    true,
			},
			wantEligible:  false,
			wantCompleted: 4,
			wantRemMonths: 6,
			wantRemDays:   7,
		},
		{
			name: "5-day week s.2A(2) 4y + 190d deemed 5 years",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, 190),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
				FiveDayWorkWeek:    true,
			},
			wantEligible:  true,
			wantCompleted: 4,
			wantCounted:   5,
			wantUncapped:  15_000_000,
			wantPayable:   15_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   8,
		},
		{
			name: "s.4(2) exactly 5y 6m 0d does NOT round up",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2025, time.July, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   5,
			wantUncapped:  15_000_000,
			wantPayable:   15_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   0,
		},
		{
			name: "s.4(2) 5y 6m 1d rounds up to 6 years",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2025, time.July, 2, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   6,
			wantUncapped:  18_000_000,
			wantPayable:   18_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   1,
		},
		{
			name: "exact integer paise rounding 10y at ₹50,000",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(50_000),
			},
			wantEligible:  true,
			wantCompleted: 10,
			wantCounted:   10,
			wantUncapped:  28_846_154, // (5000000 * 15 * 10 + 13) / 26 = 28846154
			wantPayable:   28_846_154,
			wantCeiling:   GratuityCeilingPaise,
		},
		{
			name: "s.4(1) proviso death waiver under 6 months counts minimum 1 year",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2020, time.April, 15, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(26_000),
				DeathOrDisablement: true,
			},
			wantEligible:  true,
			wantCompleted: 0,
			wantCounted:   1,
			wantUncapped:  1_500_000, // 26000 * 15 * 1 / 26 = 15,000
			wantPayable:   1_500_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 3,
			wantRemDays:   14,
		},
		{
			name: "Code on Social Security 2020 fixed-term 1-year vesting",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2021, time.January, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(26_000),
				FixedTerm:          true,
			},
			wantEligible:  true,
			wantCompleted: 1,
			wantCounted:   1,
			wantUncapped:  1_500_000,
			wantPayable:   1_500_000,
			wantCeiling:   GratuityCeilingPaise,
		},
		{
			name: "fixed-term under 1 year ineligible",
			in: GratuityInput{
				DateOfJoining:      doj,
				AsOf:               time.Date(2020, time.December, 31, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(26_000),
				FixedTerm:          true,
			},
			wantEligible:  false,
			wantCompleted: 0,
			wantRemMonths: 11,
			wantRemDays:   30,
		},
		{
			name: "capped at statutory ₹20,00,000 ceiling",
			in: GratuityInput{
				DateOfJoining:      time.Date(2005, time.April, 1, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(260_000),
			},
			wantEligible:  true,
			wantCompleted: 20,
			wantCounted:   20,
			wantUncapped:  300_000_000, // ₹30,00,000
			wantPayable:   200_000_000, // ₹20,00,000 statutory cap
			wantCeiling:   GratuityCeilingPaise,
			wantCapped:    true,
		},
		{
			name: "anniversary later in calendar year than asOf (Aug 15 -> Mar 10 = 5y 6m 23d -> 6y)",
			in: GratuityInput{
				DateOfJoining:      time.Date(2020, time.August, 15, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2026, time.March, 10, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   6,
			wantUncapped:  18_000_000,
			wantPayable:   18_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   23,
		},
		{
			name: "custom higher employer ceiling override",
			in: GratuityInput{
				DateOfJoining:      time.Date(2005, time.April, 1, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(260_000),
				Ceiling:            NewMoneyFromRupees(2_500_000),
			},
			wantEligible:  true,
			wantCompleted: 20,
			wantCounted:   20,
			wantUncapped:  300_000_000,
			wantPayable:   250_000_000,
			wantCeiling:   250_000_000,
			wantCapped:    true,
		},
		{
			name: "month-end DOJ Mar 31 -> Sep 30 is exact 5y 6m 0d (no roundup)",
			in: GratuityInput{
				DateOfJoining:      time.Date(2020, time.March, 31, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2025, time.September, 30, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   5,
			wantUncapped:  15_000_000,
			wantPayable:   15_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   0,
		},
		{
			name: "month-end DOJ Mar 31 -> Oct 1 is 5y 6m 1d (rounds up to 6y)",
			in: GratuityInput{
				DateOfJoining:      time.Date(2020, time.March, 31, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2025, time.October, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   6,
			wantUncapped:  18_000_000,
			wantPayable:   18_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   1,
		},
		{
			name: "month-end DOJ Aug 31 -> Mar 1 is 5y 6m 1d (rounds up to 6y)",
			in: GratuityInput{
				DateOfJoining:      time.Date(2020, time.August, 31, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(52_000),
			},
			wantEligible:  true,
			wantCompleted: 5,
			wantCounted:   6,
			wantUncapped:  18_000_000,
			wantPayable:   18_000_000,
			wantCeiling:   GratuityCeilingPaise,
			wantRemMonths: 6,
			wantRemDays:   1,
		},
		{
			name: "leap-day DOJ Feb 29 -> Feb 28 next year fixed-term vests at 1y",
			in: GratuityInput{
				DateOfJoining:      time.Date(2020, time.February, 29, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2021, time.February, 28, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoneyFromRupees(26_000),
				FixedTerm:          true,
			},
			wantEligible:  true,
			wantCompleted: 1,
			wantCounted:   1,
			wantUncapped:  1_500_000,
			wantPayable:   1_500_000,
			wantCeiling:   GratuityCeilingPaise,
		},
		{
			name: "extreme salary saturates uncapped gratuity safely and caps at statutory ceiling",
			in: GratuityInput{
				DateOfJoining:      time.Date(2005, time.April, 1, 0, 0, 0, 0, time.UTC),
				AsOf:               time.Date(2025, time.April, 1, 0, 0, 0, 0, time.UTC),
				MonthlyBasicPlusDA: NewMoney(math.MaxInt64),
			},
			wantEligible:  true,
			wantCompleted: 20,
			wantCounted:   20,
			wantUncapped:  math.MaxInt64,
			wantPayable:   GratuityCeilingPaise,
			wantCeiling:   GratuityCeilingPaise,
			wantCapped:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateGratuity(tc.in)
			if got.Eligible != tc.wantEligible {
				t.Errorf("Eligible = %v, want %v", got.Eligible, tc.wantEligible)
			}
			if got.CompletedYears != tc.wantCompleted {
				t.Errorf("CompletedYears = %d, want %d", got.CompletedYears, tc.wantCompleted)
			}
			if got.RemainderMonths != tc.wantRemMonths {
				t.Errorf("RemainderMonths = %d, want %d", got.RemainderMonths, tc.wantRemMonths)
			}
			if got.RemainderDays != tc.wantRemDays {
				t.Errorf("RemainderDays = %d, want %d", got.RemainderDays, tc.wantRemDays)
			}
			if got.CountedYears != tc.wantCounted {
				t.Errorf("CountedYears = %d, want %d", got.CountedYears, tc.wantCounted)
			}
			if got.UncappedGratuity.Paise() != tc.wantUncapped {
				t.Errorf("UncappedGratuity = %d, want %d", got.UncappedGratuity.Paise(), tc.wantUncapped)
			}
			if got.PayableGratuity.Paise() != tc.wantPayable {
				t.Errorf("PayableGratuity = %d, want %d", got.PayableGratuity.Paise(), tc.wantPayable)
			}
			if got.CeilingApplied.Paise() != tc.wantCeiling {
				t.Errorf("CeilingApplied = %d, want %d", got.CeilingApplied.Paise(), tc.wantCeiling)
			}
			if got.Capped != tc.wantCapped {
				t.Errorf("Capped = %v, want %v", got.Capped, tc.wantCapped)
			}
		})
	}
}
