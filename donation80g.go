// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	cashDonation80GLimitPaise int64 = 200_000
	donationRate50PctBps      int64 = 5000
	donationRate100PctBps     int64 = 10000
)

// CashDonation80GLimit is the statutory cash donation ceiling (₹2,000.00 = 200,000 paise)
// under Section 80G(5D) of the Income-tax Act, 1961 and Section 133 of the Income-tax Act, 2025.
// Cash donations strictly exceeding this amount are ineligible for tax deduction.
var CashDonation80GLimit = NewMoney(cashDonation80GLimitPaise)

// DonationPaymentMode identifies the payment instrument used for a charitable donation.
type DonationPaymentMode string

const (
	// DonationModeCash represents a physical cash payment (subject to the ₹2,000 statutory ceiling).
	DonationModeCash DonationPaymentMode = "CASH"
	// DonationModeUPI represents an NPCI Unified Payments Interface transfer.
	DonationModeUPI DonationPaymentMode = "UPI"
	// DonationModeNEFT represents an RBI National Electronic Funds Transfer.
	DonationModeNEFT DonationPaymentMode = "NEFT"
	// DonationModeRTGS represents an RBI Real Time Gross Settlement transfer.
	DonationModeRTGS DonationPaymentMode = "RTGS"
	// DonationModeIMPS represents an NPCI Immediate Payment Service transfer.
	DonationModeIMPS DonationPaymentMode = "IMPS"
	// DonationModeCheque represents an account-payee or clearing cheque.
	DonationModeCheque DonationPaymentMode = "CHEQUE"
	// DonationModeDD represents a bank demand draft.
	DonationModeDD DonationPaymentMode = "DD"
	// DonationModeCard represents a debit or credit card payment.
	DonationModeCard DonationPaymentMode = "CARD"
	// DonationModeBankTransfer represents a direct banking transfer.
	DonationModeBankTransfer DonationPaymentMode = "BANK_TRANSFER"
)

// Donation80GInput captures the donation amount, payment instrument, date, optional donor PAN,
// optional donee URN, and deduction rate (5000 bps / 50% default, or 10000 bps / 100%).
type Donation80GInput struct {
	Amount           Money
	Mode             DonationPaymentMode
	DonationDate     time.Time
	DonorPAN         string
	DoneeURN         string
	DeductionRateBps int64 // Defaults to 5000 bps (50%) when 0; supports 5000 or 10000 bps.
}

// Donation80GResult holds the statutory cash-cap and deduction eligibility evaluation
// along with date-aware Income-tax Act, 1961 / Income-tax Act, 2025 section and form labels.
type Donation80GResult struct {
	Eligible        bool
	CashCapExceeded bool
	DeductionAmount Money
	ApplicableAct   TaxActVersion
	SectionLabel    string
	CertificateForm string
	StatementForm   string
	Reason          string
}

var (
	// ErrInvalidDonationAmount indicates the donation amount is zero or negative.
	ErrInvalidDonationAmount = errors.New("donation80g: donation amount must be positive")
	// ErrInvalidDonationMode indicates the provided DonationPaymentMode is unrecognized.
	ErrInvalidDonationMode = errors.New("donation80g: unsupported donation payment mode")
	// ErrInvalidDonationDate indicates the donation date is missing (zero time.Time).
	ErrInvalidDonationDate = errors.New("donation80g: donation date is required")
	// ErrInvalidDoneeURN indicates DoneeURN does not match the 16-character Form 10AC/10AD URN format (10-char PAN + 6 uppercase alphanumerics).
	ErrInvalidDoneeURN = errors.New("donation80g: invalid donee URN format")
	// ErrInvalidDeductionRate indicates DeductionRateBps is not 0 (default 5000 bps), 5000 bps, or 10000 bps.
	ErrInvalidDeductionRate = errors.New("donation80g: deduction rate must be 0, 5000, or 10000 bps")
)

func isValidDonationPaymentMode(mode DonationPaymentMode) bool {
	switch mode {
	case DonationModeCash,
		DonationModeUPI,
		DonationModeNEFT,
		DonationModeRTGS,
		DonationModeIMPS,
		DonationModeCheque,
		DonationModeDD,
		DonationModeCard,
		DonationModeBankTransfer:
		return true
	default:
		return false
	}
}

func validateDoneeURN(urn string) error {
	if len(urn) != 16 {
		return ErrInvalidDoneeURN
	}
	if err := ValidatePAN(urn[:10]); err != nil {
		return ErrInvalidDoneeURN
	}
	for i := 10; i < 16; i++ {
		c := urn[i]
		if (c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return ErrInvalidDoneeURN
		}
	}
	return nil
}

// IsCashDonationOver80GCap reports whether a donation exceeds the statutory ₹2,000.00 cash ceiling
// under Section 80G(5D) of the Income-tax Act, 1961 and Section 133 of the Income-tax Act, 2025.
// Cash donations of exactly ₹2,000.00 (200,000 paise) remain within the statutory limit.
// Payment mode comparison is case-insensitive and ignores surrounding whitespace.
func IsCashDonationOver80GCap(mode DonationPaymentMode, amount Money) bool {
	return strings.EqualFold(strings.TrimSpace(string(mode)), string(DonationModeCash)) &&
		amount.Paise() > cashDonation80GLimitPaise
}

// EvaluateDonation80G validates a charitable donation for statutory deduction eligibility under
// Section 80G of the Income-tax Act, 1961 (before 1 April 2026) or Section 133 of the
// Income-tax Act, 2025 (on or after 1 April 2026).
//
// Validation and calculation rules:
//   - Amount must be strictly positive (ErrInvalidDonationAmount).
//   - Mode must be a supported DonationPaymentMode (ErrInvalidDonationMode).
//   - DonationDate must be non-zero (ErrInvalidDonationDate) so Income-tax Act, 1961 vs. 2025 routing is deterministic.
//   - DeductionRateBps defaults to 5000 bps (50%) when 0 and accepts only 5000 or 10000 bps (ErrInvalidDeductionRate).
//   - If DonorPAN is non-blank, it is validated via ValidatePAN.
//   - If DoneeURN is non-blank, it is validated as a 16-character Form 10AC/10AD URN (10-char PAN + 6 uppercase alphanumerics, ErrInvalidDoneeURN).
//   - Cash donations strictly above ₹2,000.00 return Eligible=false, CashCapExceeded=true, DeductionAmount=0.
//   - Eligible deductions are computed in exact overflow-safe integer paise, with date-aware
//     SectionLabel, CertificateForm (Form 10BE vs Form 114), and StatementForm (Form 10BD vs Form 113)
//     resolved via ResolveTaxReference.
func EvaluateDonation80G(in Donation80GInput) (Donation80GResult, error) {
	if in.Amount.Paise() <= 0 {
		return Donation80GResult{}, ErrInvalidDonationAmount
	}
	if !isValidDonationPaymentMode(in.Mode) {
		return Donation80GResult{}, ErrInvalidDonationMode
	}
	if in.DonationDate.IsZero() {
		return Donation80GResult{}, ErrInvalidDonationDate
	}

	rateBps := in.DeductionRateBps
	if rateBps == 0 {
		rateBps = donationRate50PctBps
	}
	if rateBps != donationRate50PctBps && rateBps != donationRate100PctBps {
		return Donation80GResult{}, ErrInvalidDeductionRate
	}

	if pan := strings.TrimSpace(in.DonorPAN); pan != "" {
		if err := ValidatePAN(pan); err != nil {
			return Donation80GResult{}, fmt.Errorf("donation80g: invalid donor PAN: %w", err)
		}
	}

	if urn := strings.TrimSpace(in.DoneeURN); urn != "" {
		if err := validateDoneeURN(urn); err != nil {
			return Donation80GResult{}, err
		}
	}

	secRef, _ := ResolveTaxReference(TaxRefSection80G, in.DonationDate)
	certRef, _ := ResolveTaxReference(TaxRefForm10BE, in.DonationDate)
	stmtRef, _ := ResolveTaxReference(TaxRefForm10BD, in.DonationDate)

	if IsCashDonationOver80GCap(in.Mode, in.Amount) {
		return Donation80GResult{
			Eligible:        false,
			CashCapExceeded: true,
			DeductionAmount: NewMoney(0),
			ApplicableAct:   secRef.Act,
			SectionLabel:    secRef.DualLabel,
			CertificateForm: certRef.ActiveLabel,
			StatementForm:   stmtRef.ActiveLabel,
			Reason:          "cash donation exceeds statutory ₹2,000.00 ceiling under Section 80G(5D) / Section 133",
		}, nil
	}

	deductionPaise := mulDivBpsHalfUp(in.Amount.Paise(), rateBps)

	return Donation80GResult{
		Eligible:        true,
		CashCapExceeded: false,
		DeductionAmount: NewMoney(deductionPaise),
		ApplicableAct:   secRef.Act,
		SectionLabel:    secRef.DualLabel,
		CertificateForm: certRef.ActiveLabel,
		StatementForm:   stmtRef.ActiveLabel,
		Reason:          "eligible for statutory donation deduction",
	}, nil
}
