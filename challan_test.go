// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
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
		{"zero days", NewMoneyFromRupees(100_000), 1200, 0, 0},
		{"1 year exact 12% on ₹1,00,000", NewMoneyFromRupees(100_000), EPFInterestRateAnnualBps, 365, 1_200_000},
		{"30 days 12% on ₹1,00,000", NewMoneyFromRupees(100_000), ESICInterestRateAnnualBps, 30, 98_630},
		{"large principal overflow-free ₹10,00,000 Cr", NewMoney(100_000_000_000_000), 1200, 365, 12_000_000_000_000},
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
