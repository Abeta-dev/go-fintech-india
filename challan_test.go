// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"math"
	"math/big"
	"testing"
	"time"
)

func TestStatutoryChallanDueDate(t *testing.T) {
	tests := []struct {
		name    string
		kind    StatutoryChallanType
		year    int
		month   time.Month
		want    time.Time
		wantErr error
	}{
		{
			name:  "EPF April due May 15",
			kind:  ChallanTypeEPF,
			year:  2026,
			month: time.April,
			want:  time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "ESIC March due April 15",
			kind:  ChallanTypeESIC,
			year:  2026,
			month: time.March,
			want:  time.Date(2026, time.April, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "EPF December rolls over to January 15",
			kind:  ChallanTypeEPF,
			year:  2025,
			month: time.December,
			want:  time.Date(2026, time.January, 15, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "TDS192 April due May 7",
			kind:  ChallanTypeTDS192,
			year:  2026,
			month: time.April,
			want:  time.Date(2026, time.May, 7, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "TDS192 December rolls over to January 7",
			kind:  ChallanTypeTDS192,
			year:  2025,
			month: time.December,
			want:  time.Date(2026, time.January, 7, 0, 0, 0, 0, time.UTC),
		},
		{
			name:  "TDS192 March due April 30 per Rule 30(2)",
			kind:  ChallanTypeTDS192,
			year:  2026,
			month: time.March,
			want:  time.Date(2026, time.April, 30, 0, 0, 0, 0, time.UTC),
		},
		{
			name:    "invalid year",
			kind:    ChallanTypeEPF,
			year:    0,
			month:   time.April,
			wantErr: ErrInvalidWagePeriod,
		},
		{
			name:    "invalid month low",
			kind:    ChallanTypeEPF,
			year:    2026,
			month:   0,
			wantErr: ErrInvalidWagePeriod,
		},
		{
			name:    "invalid month high",
			kind:    ChallanTypeEPF,
			year:    2026,
			month:   13,
			wantErr: ErrInvalidWagePeriod,
		},
		{
			name:    "unsupported challan type",
			kind:    StatutoryChallanType("PT"),
			year:    2026,
			month:   time.April,
			wantErr: ErrUnsupportedChallanType,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := StatutoryChallanDueDate(tc.kind, tc.year, tc.month)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !got.Equal(tc.want) {
				t.Errorf("due date = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCalculateSimpleAnnualInterest(t *testing.T) {
	if EPFInterestRateAnnualBps != 1200 || ESICInterestRateAnnualBps != 1200 || TDS201LateDepositMonthlyRateBps != 150 {
		t.Fatalf("unexpected statutory interest constants")
	}

	tests := []struct {
		name      string
		principal Money
		rateBps   int64
		daysLate  int
		wantPaise int64
	}{
		{"zero principal", NewMoney(0), 1200, 10, 0},
		{"negative principal", NewMoneyFromRupees(-1000), 1200, 10, 0},
		{"zero rate", NewMoneyFromRupees(100_000), 0, 10, 0},
		{"negative rate", NewMoneyFromRupees(100_000), -1200, 10, 0},
		{"zero days", NewMoneyFromRupees(100_000), 1200, 0, 0},
		{"negative days", NewMoneyFromRupees(100_000), 1200, -5, 0},
		{"1 year exact 12% on ₹1,00,000", NewMoneyFromRupees(100_000), EPFInterestRateAnnualBps, 365, 1_200_000},
		{"30 days 12% on ₹1,00,000", NewMoneyFromRupees(100_000), ESICInterestRateAnnualBps, 30, 98_630},
		{"large principal overflow-free ₹10,00,000 Cr", NewMoney(100_000_000_000_000), 1200, 365, 12_000_000_000_000},
		{
			name:      "MaxInt64 12% 1 day exact overflow-free",
			principal: NewMoney(math.MaxInt64),
			rateBps:   1200,
			daysLate:  1,
			wantPaise: func() int64 {
				n := new(big.Int).Mul(big.NewInt(math.MaxInt64), big.NewInt(1200))
				n.Add(n, big.NewInt(3_650_000/2))
				n.Div(n, big.NewInt(3_650_000))
				return n.Int64()
			}(),
		},
		{"MaxInt64 12% 3650 days saturates to MaxInt64", NewMoney(math.MaxInt64), 1200, 3650, math.MaxInt64},
		{"MaxInt64 extreme rateBps saturates to MaxInt64", NewMoney(math.MaxInt64), math.MaxInt64, 1, math.MaxInt64},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateSimpleAnnualInterest(tc.principal, tc.rateBps, tc.daysLate)
			if got.Paise() != tc.wantPaise {
				t.Errorf("CalculateSimpleAnnualInterest = %d, want %d", got.Paise(), tc.wantPaise)
			}
		})
	}
}

func TestCalculateTDS201Interest(t *testing.T) {
	apr30 := time.Date(2026, time.April, 30, 0, 0, 0, 0, time.UTC)
	may07 := time.Date(2026, time.May, 7, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		tax           Money
		deductionDate time.Time
		dueDate       time.Time
		paymentDate   time.Time
		wantMonths    int
		wantPaise     int64
	}{
		{
			name:          "zero tax",
			tax:           NewMoney(0),
			deductionDate: apr30,
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			name:          "zero dates",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: time.Time{},
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			name:          "zero due date",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: apr30,
			dueDate:       time.Time{},
			paymentDate:   time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			name:          "zero payment date",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: apr30,
			dueDate:       may07,
			paymentDate:   time.Time{},
		},
		{
			name:          "leap year Feb 29 deducted, Mar 7 due, Mar 8 paid = 2 calendar months",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC),
			dueDate:       time.Date(2024, time.March, 7, 0, 0, 0, 0, time.UTC),
			paymentDate:   time.Date(2024, time.March, 8, 0, 0, 0, 0, time.UTC),
			wantMonths:    2,
			wantPaise:     300_000,
		},
		{
			name:          "paid before due date",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: apr30,
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
		},
		{
			name:          "paid on exact due date",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: apr30,
			dueDate:       may07,
			paymentDate:   may07,
		},
		{
			name:          "payment before deduction date guard",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC),
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 10, 0, 0, 0, 0, time.UTC),
		},
		{
			name:          "Apr 30 deducted, May 7 due, May 8 paid = 2 calendar months (3.0%)",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: apr30,
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 8, 0, 0, 0, 0, time.UTC),
			wantMonths:    2,
			wantPaise:     300_000,
		},
		{
			name:          "Mar 31 deducted, Apr 30 due, May 1 paid = 3 calendar months (4.5%)",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC),
			dueDate:       time.Date(2026, time.April, 30, 0, 0, 0, 0, time.UTC),
			paymentDate:   time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
			wantMonths:    3,
			wantPaise:     450_000,
		},
		{
			name:          "Dec 31 deducted, Jan 7 due, Jan 10 paid = 2 calendar months across year boundary",
			tax:           NewMoneyFromRupees(100_000),
			deductionDate: time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
			dueDate:       time.Date(2026, time.January, 7, 0, 0, 0, 0, time.UTC),
			paymentDate:   time.Date(2026, time.January, 10, 0, 0, 0, 0, time.UTC),
			wantMonths:    2,
			wantPaise:     300_000,
		},
		{
			name:          "same-month late deposit = 1 month with exact rounding",
			tax:           NewMoney(33_333),
			deductionDate: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC),
			wantMonths:    1,
			wantPaise:     500,
		},
		{
			name:          "large multi-year late deposit overflow-free",
			tax:           NewMoney(100_000_000_000_000_000), // ₹1,000,000 Cr
			deductionDate: time.Date(2025, time.April, 30, 0, 0, 0, 0, time.UTC),
			dueDate:       time.Date(2025, time.May, 7, 0, 0, 0, 0, time.UTC),
			paymentDate:   time.Date(2026, time.March, 15, 0, 0, 0, 0, time.UTC),
			wantMonths:    12,
			wantPaise:     18_000_000_000_000_000, // 12 * 1.5% = 18%
		},
		{
			name:          "MaxInt64 1 month exact overflow-free",
			tax:           NewMoney(math.MaxInt64),
			deductionDate: time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC),
			dueDate:       may07,
			paymentDate:   time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC),
			wantMonths:    1,
			wantPaise: func() int64 {
				n := new(big.Int).Mul(big.NewInt(math.MaxInt64), big.NewInt(150))
				n.Add(n, big.NewInt(5000))
				n.Div(n, big.NewInt(10_000))
				return n.Int64()
			}(),
		},
		{
			name:          "MaxInt64 100 months saturates cleanly to MaxInt64",
			tax:           NewMoney(math.MaxInt64),
			deductionDate: time.Date(2020, time.January, 10, 0, 0, 0, 0, time.UTC),
			dueDate:       time.Date(2020, time.February, 7, 0, 0, 0, 0, time.UTC),
			paymentDate:   time.Date(2028, time.April, 10, 0, 0, 0, 0, time.UTC),
			wantMonths:    100,
			wantPaise:     math.MaxInt64,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			months, interest := CalculateTDS201Interest(tc.tax, tc.deductionDate, tc.dueDate, tc.paymentDate)
			if months != tc.wantMonths || interest.Paise() != tc.wantPaise {
				t.Errorf("CalculateTDS201Interest = (%d, %d), want (%d, %d)",
					months, interest.Paise(), tc.wantMonths, tc.wantPaise)
			}
		})
	}
}

func TestCalculateTDS201InterestRule119A(t *testing.T) {
	ded := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	due := time.Date(2026, time.May, 7, 0, 0, 0, 0, time.UTC)
	pay := time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		tax        Money
		wantMonths int
		wantPaise  int64
	}{
		{"₹15,480 truncates to ₹15,400 -> 1.5% = ₹231", NewMoneyFromRupees(15_480), 1, 23_100},
		{"₹333.33 truncates to ₹300 -> 1.5% = ₹4.50", NewMoney(33_333), 1, 450},
		{"₹99.99 truncates to ₹0 -> 1 late month, zero interest", NewMoney(9_999), 1, 0},
		{"zero tax -> zero months and zero interest", NewMoney(0), 0, 0},
		{"negative tax -> zero months and zero interest", NewMoney(-50_000), 0, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			months, interest := CalculateTDS201InterestRule119A(tc.tax, ded, due, pay)
			if months != tc.wantMonths || interest.Paise() != tc.wantPaise {
				t.Errorf("CalculateTDS201InterestRule119A(%s) = (%d, %d), want (%d, %d)",
					tc.tax, months, interest.Paise(), tc.wantMonths, tc.wantPaise)
			}
		})
	}

	// Paid on time: even positive tax below ₹100 yields 0 months and 0 interest.
	if m, interest := CalculateTDS201InterestRule119A(NewMoney(9_999), ded, due, due); m != 0 || !interest.IsZero() {
		t.Errorf("on-time Rule119A(₹99.99) = (%d, %s), want (0, 0.00)", m, interest)
	}
	// Multi-month late deposit below ₹100 preserves accurate late month count while interest stays 0.
	if m, interest := CalculateTDS201InterestRule119A(NewMoney(9_999), ded, due, time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)); m != 3 || !interest.IsZero() {
		t.Errorf("3-month late Rule119A(₹99.99) = (%d, %s), want (3, 0.00)", m, interest)
	}
}
