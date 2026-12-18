// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestCashDonation80GLimit(t *testing.T) {
	if CashDonation80GLimit.Paise() != 200_000 {
		t.Fatalf("CashDonation80GLimit = %d paise, want 200000", CashDonation80GLimit.Paise())
	}
}

func TestIsCashDonationOver80GCap(t *testing.T) {
	tests := []struct {
		name   string
		mode   DonationPaymentMode
		amount Money
		want   bool
	}{
		{"cash zero", DonationModeCash, NewMoney(0), false},
		{"cash below ceiling", DonationModeCash, NewMoney(199_999), false},
		{"cash exact ceiling ₹2,000.00", DonationModeCash, CashDonation80GLimit, false},
		{"cash 1 paisa above ceiling", DonationModeCash, NewMoney(200_001), true},
		{"cash ₹5,000", DonationModeCash, NewMoneyFromRupees(5_000), true},
		{"lowercase cash above ceiling", DonationPaymentMode("cash"), NewMoney(200_001), true},
		{"trimmed mixed-case cash above ceiling", DonationPaymentMode(" CaSh \t"), NewMoneyFromRupees(3_000), true},
		{"lowercase cash at ceiling", DonationPaymentMode(" cash "), CashDonation80GLimit, false},
		{"UPI above ₹2,000", DonationModeUPI, NewMoneyFromRupees(50_000), false},
		{"NEFT above ₹2,000", DonationModeNEFT, NewMoneyFromRupees(100_000), false},
		{"RTGS above ₹2,000", DonationModeRTGS, NewMoneyFromRupees(500_000), false},
		{"IMPS above ₹2,000", DonationModeIMPS, NewMoneyFromRupees(25_000), false},
		{"Cheque above ₹2,000", DonationModeCheque, NewMoneyFromRupees(10_000), false},
		{"DD above ₹2,000", DonationModeDD, NewMoneyFromRupees(10_000), false},
		{"Card above ₹2,000", DonationModeCard, NewMoneyFromRupees(15_000), false},
		{"BankTransfer above ₹2,000", DonationModeBankTransfer, NewMoneyFromRupees(75_000), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsCashDonationOver80GCap(tt.mode, tt.amount); got != tt.want {
				t.Errorf("IsCashDonationOver80GCap(%q, %s) = %t, want %t", tt.mode, tt.amount, got, tt.want)
			}
		})
	}
}

func TestEvaluateDonation80G(t *testing.T) {
	pre2026 := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	post2026 := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	t.Run("eligible cash at exact ₹2,000 ceiling under ITA 1961", func(t *testing.T) {
		res, err := EvaluateDonation80G(Donation80GInput{
			Amount:       CashDonation80GLimit,
			Mode:         DonationModeCash,
			DonationDate: pre2026,
			DonorPAN:     "  ABCPE1234F ",
			DoneeURN:     "AAATA1234EF20214",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.Eligible || res.CashCapExceeded {
			t.Fatalf("expected eligible donation, got %+v", res)
		}
		if res.DeductionAmount != NewMoneyFromRupees(1_000) {
			t.Errorf("DeductionAmount = %s, want 1000.00", res.DeductionAmount)
		}
		if res.ApplicableAct != TaxAct1961 || res.SectionLabel != "Section 80G" ||
			res.CertificateForm != "Form 10BE" || res.StatementForm != "Form 10BD" {
			t.Errorf("unexpected 1961 statutory metadata: %+v", res)
		}
		if res.Reason == "" {
			t.Error("expected non-empty Reason")
		}
	})

	t.Run("ineligible cash exceeding ₹2,000 under ITA 2025", func(t *testing.T) {
		res, err := EvaluateDonation80G(Donation80GInput{
			Amount:       NewMoney(200_001),
			Mode:         DonationModeCash,
			DonationDate: post2026,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Eligible || !res.CashCapExceeded || !res.DeductionAmount.IsZero() {
			t.Fatalf("expected ineligible cash-capped result, got %+v", res)
		}
		if res.ApplicableAct != TaxAct2025 ||
			res.SectionLabel != "Section 133 (80G of the 1961 Act)" ||
			res.CertificateForm != "Form 114" ||
			res.StatementForm != "Form 113" {
			t.Errorf("unexpected 2025 statutory metadata: %+v", res)
		}
		if res.Reason == "" {
			t.Error("expected non-empty Reason")
		}
	})

	t.Run("all non-cash modes at 50% and 100% under ITA 2025", func(t *testing.T) {
		nonCashModes := []DonationPaymentMode{
			DonationModeUPI,
			DonationModeNEFT,
			DonationModeRTGS,
			DonationModeIMPS,
			DonationModeCheque,
			DonationModeDD,
			DonationModeCard,
			DonationModeBankTransfer,
		}
		for _, mode := range nonCashModes {
			res50, err := EvaluateDonation80G(Donation80GInput{
				Amount:           NewMoney(10_001), // ₹100.01 -> half-up 50% = ₹50.01 (5001 paise)
				Mode:             mode,
				DonationDate:     post2026,
				DeductionRateBps: 5000,
			})
			if err != nil {
				t.Fatalf("mode %q 50%% error: %v", mode, err)
			}
			if !res50.Eligible || res50.CashCapExceeded || res50.DeductionAmount != NewMoney(5_001) {
				t.Errorf("mode %q 50%% got %+v", mode, res50)
			}

			res100, err := EvaluateDonation80G(Donation80GInput{
				Amount:           NewMoneyFromRupees(50_000),
				Mode:             mode,
				DonationDate:     post2026,
				DeductionRateBps: 10_000,
			})
			if err != nil {
				t.Fatalf("mode %q 100%% error: %v", mode, err)
			}
			if !res100.Eligible || res100.DeductionAmount != NewMoneyFromRupees(50_000) {
				t.Errorf("mode %q 100%% got %+v", mode, res100)
			}
		}
	})

	t.Run("overflow-safe deduction at math.MaxInt64", func(t *testing.T) {
		res, err := EvaluateDonation80G(Donation80GInput{
			Amount:           NewMoney(math.MaxInt64),
			Mode:             DonationModeRTGS,
			DonationDate:     post2026,
			DeductionRateBps: 10_000,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.DeductionAmount.Paise() != math.MaxInt64 {
			t.Errorf("DeductionAmount = %d, want %d", res.DeductionAmount.Paise(), int64(math.MaxInt64))
		}
	})
}

func TestEvaluateDonation80GErrors(t *testing.T) {
	validDate := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		in      Donation80GInput
		wantErr error
	}{
		{
			name:    "zero amount",
			in:      Donation80GInput{Amount: NewMoney(0), Mode: DonationModeUPI, DonationDate: validDate},
			wantErr: ErrInvalidDonationAmount,
		},
		{
			name:    "negative amount",
			in:      Donation80GInput{Amount: NewMoney(-100), Mode: DonationModeUPI, DonationDate: validDate},
			wantErr: ErrInvalidDonationAmount,
		},
		{
			name:    "invalid mode",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationPaymentMode("CRYPTO"), DonationDate: validDate},
			wantErr: ErrInvalidDonationMode,
		},
		{
			name:    "empty mode",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: "", DonationDate: validDate},
			wantErr: ErrInvalidDonationMode,
		},
		{
			name:    "invalid deduction rate 2500",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DeductionRateBps: 2500},
			wantErr: ErrInvalidDeductionRate,
		},
		{
			name:    "negative deduction rate",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DeductionRateBps: -5000},
			wantErr: ErrInvalidDeductionRate,
		},
		{
			name:    "invalid donor PAN length",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DonorPAN: "SHORT"},
			wantErr: ErrInvalidPANLength,
		},
		{
			name:    "zero donation date",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI},
			wantErr: ErrInvalidDonationDate,
		},
		{
			name:    "invalid donor PAN format",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DonorPAN: "12345ABCDE"},
			wantErr: ErrInvalidPANFormat,
		},
		{
			name:    "invalid donee URN length",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DoneeURN: "AAATA1234E"},
			wantErr: ErrInvalidDoneeURN,
		},
		{
			name:    "invalid donee URN PAN prefix",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DoneeURN: "12345ABCDE000001"},
			wantErr: ErrInvalidDoneeURN,
		},
		{
			name:    "invalid donee URN suffix",
			in:      Donation80GInput{Amount: NewMoneyFromRupees(1000), Mode: DonationModeUPI, DonationDate: validDate, DoneeURN: "AAATA1234Ef20214"},
			wantErr: ErrInvalidDoneeURN,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EvaluateDonation80G(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("EvaluateDonation80G() err = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func BenchmarkEvaluateDonation80G(b *testing.B) {
	in := Donation80GInput{
		Amount:           NewMoneyFromRupees(25_000),
		Mode:             DonationModeUPI,
		DonationDate:     time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
		DonorPAN:         "ABCPE1234F",
		DeductionRateBps: 5000,
	}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = EvaluateDonation80G(in)
	}
}
