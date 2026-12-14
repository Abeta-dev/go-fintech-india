// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"time"
)

// StatutoryChallanType identifies an Indian statutory payroll remittance challan.
type StatutoryChallanType string

const (
	// ChallanTypeEPF is the EPFO Electronic Challan cum Return (ECR) remittance (due 15th of following month).
	ChallanTypeEPF StatutoryChallanType = "EPF"
	// ChallanTypeESIC is the ESIC monthly contribution remittance challan (due 15th of following month).
	ChallanTypeESIC StatutoryChallanType = "ESIC"
	// ChallanTypeTDS192 is the Income Tax Section 192 salary TDS challan ITNS 281
	// (due 7th of following month, except March deductions due April 30 under Rule 30(2)).
	ChallanTypeTDS192 StatutoryChallanType = "TDS_192"
)

const (
	// EPFInterestRateAnnualBps is the statutory EPF Section 7Q simple annual interest rate (12.00% = 1200 bps).
	EPFInterestRateAnnualBps int64 = 1200
	// ESICInterestRateAnnualBps is the statutory ESIC Section 39(5)(a) simple annual interest rate (12.00% = 1200 bps).
	ESICInterestRateAnnualBps int64 = 1200
	// TDS201LateDepositMonthlyRateBps is the statutory Income Tax Section 201(1A)(ii) monthly interest rate
	// for tax deducted but deposited after the due date (1.50% per month or part of a calendar month = 150 bps).
	TDS201LateDepositMonthlyRateBps int64 = 150
)

var (
	// ErrUnsupportedChallanType indicates the provided StatutoryChallanType is not recognized.
	ErrUnsupportedChallanType = errors.New("challan: unsupported statutory challan type")
	// ErrInvalidWagePeriod indicates the provided wage year or month is outside valid bounds.
	ErrInvalidWagePeriod = errors.New("challan: invalid wage year or month")
)

// StatutoryChallanDueDate returns the statutory deposit due date (00:00:00 UTC) for
// a given wage period (wageYear, wageMonth):
//   - ChallanTypeEPF and ChallanTypeESIC: 15th of the following calendar month.
//   - ChallanTypeTDS192: 7th of the following calendar month, except March deductions
//     which are due on April 30 under Income Tax Rules, 1962 Rule 30(2).
func StatutoryChallanDueDate(kind StatutoryChallanType, wageYear int, wageMonth time.Month) (time.Time, error) {
	if wageYear <= 0 || wageMonth < time.January || wageMonth > time.December {
		return time.Time{}, ErrInvalidWagePeriod
	}

	nextYear := wageYear
	nextMonth := wageMonth + 1
	if wageMonth == time.December {
		nextYear = wageYear + 1
		nextMonth = time.January
	}

	switch kind {
	case ChallanTypeEPF, ChallanTypeESIC:
		return time.Date(nextYear, nextMonth, 15, 0, 0, 0, 0, time.UTC), nil
	case ChallanTypeTDS192:
		if wageMonth == time.March {
			return time.Date(nextYear, nextMonth, 30, 0, 0, 0, 0, time.UTC), nil
		}
		return time.Date(nextYear, nextMonth, 7, 0, 0, 0, 0, time.UTC), nil
	default:
		return time.Time{}, ErrUnsupportedChallanType
	}
}

// CalculateSimpleAnnualInterest computes exact integer-paise simple annual interest on
// principal for daysLate days at annualRateBps (100 bps = 1.00%) using a 365-day year
// (applicable to EPF Section 7Q and ESIC Section 39(5)(a) 12% p.a. statutory interest).
func CalculateSimpleAnnualInterest(principal Money, annualRateBps int64, daysLate int) Money {
	p := principal.Paise()
	if p <= 0 || annualRateBps <= 0 || daysLate <= 0 {
		return NewMoney(0)
	}

	const denom int64 = 10_000 * 365
	q1, r1 := p/denom, p%denom
	prod1 := r1 * annualRateBps
	q2 := q1*annualRateBps + prod1/denom
	r2 := prod1 % denom
	days := int64(daysLate)
	interestPaise := q2*days + (r2*days+denom/2)/denom
	return NewMoney(interestPaise)
}

// CalculateTDS201Interest computes statutory late-deposit interest under Section 201(1A)(ii)
// of the Income Tax Act, 1961 at 1.50% per calendar month or part of a calendar month counted
// from deductionDate through paymentDate. Returns (0, 0) when paid on or before dueDate.
func CalculateTDS201Interest(taxAmount Money, deductionDate, dueDate, paymentDate time.Time) (months int, interest Money) {
	taxPaise := taxAmount.Paise()
	if taxPaise <= 0 || deductionDate.IsZero() || dueDate.IsZero() || paymentDate.IsZero() {
		return 0, NewMoney(0)
	}

	ded := time.Date(deductionDate.Year(), deductionDate.Month(), deductionDate.Day(), 0, 0, 0, 0, time.UTC)
	due := time.Date(dueDate.Year(), dueDate.Month(), dueDate.Day(), 0, 0, 0, 0, time.UTC)
	pay := time.Date(paymentDate.Year(), paymentDate.Month(), paymentDate.Day(), 0, 0, 0, 0, time.UTC)

	if !pay.After(due) || pay.Before(ded) {
		return 0, NewMoney(0)
	}

	months = (pay.Year()-ded.Year())*12 + int(pay.Month()-ded.Month()) + 1
	const denom int64 = 10_000
	q1, r1 := taxPaise/denom, taxPaise%denom
	prod1 := r1 * TDS201LateDepositMonthlyRateBps
	q2 := q1*TDS201LateDepositMonthlyRateBps + prod1/denom
	r2 := prod1 % denom
	m := int64(months)
	interestPaise := q2*m + (r2*m+denom/2)/denom
	return months, NewMoney(interestPaise)
}
