// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"math"
	"math/bits"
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

// mulMulDivHalfUpSat computes round_half_up(a * b * c / denom) for positive int64 inputs
// using exact 128-bit unsigned arithmetic via math/bits, saturating at math.MaxInt64 if the
// final rounded quotient exceeds math.MaxInt64. Intermediate products never overflow int64.
func mulMulDivHalfUpSat(a, b, c, denom int64) int64 {
	if a <= 0 || b <= 0 || c <= 0 || denom <= 0 {
		return 0
	}
	ua, ub, uc, ud := uint64(a), uint64(b), uint64(c), uint64(denom)

	p1Hi, p1Lo := bits.Mul64(ua, ub)
	q1Hi, remHi := p1Hi/ud, p1Hi%ud
	if q1Hi > 0 {
		return math.MaxInt64
	}
	q1, r1 := bits.Div64(remHi, p1Lo, ud)

	q2Hi, q2Lo := bits.Mul64(q1, uc)
	rProdHi, rProdLo := bits.Mul64(r1, uc)
	rSumLo, carry := bits.Add64(rProdLo, ud/2, 0)
	rSumHi := rProdHi + carry
	qRem, _ := bits.Div64(rSumHi, rSumLo, ud)

	totalLo, carry := bits.Add64(q2Lo, qRem, 0)
	totalHi := q2Hi + carry
	if totalHi > 0 || totalLo > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(totalLo)
}

// CalculateSimpleAnnualInterest computes exact integer-paise simple annual interest on
// principal for daysLate days at annualRateBps (100 bps = 1.00%) using a 365-day year
// (applicable to EPF Section 7Q and ESIC Section 39(5)(a) 12% p.a. statutory interest).
// Uses overflow-safe 128-bit arithmetic and saturates at math.MaxInt64 if the result exceeds int64.
func CalculateSimpleAnnualInterest(principal Money, annualRateBps int64, daysLate int) Money {
	const denom int64 = 10_000 * 365
	return NewMoney(mulMulDivHalfUpSat(principal.Paise(), annualRateBps, int64(daysLate), denom))
}

func calculateTDS201Interest(taxPaise, principalPaise int64, deductionDate, dueDate, paymentDate time.Time) (months int, interest Money) {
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
	return months, NewMoney(mulMulDivHalfUpSat(principalPaise, TDS201LateDepositMonthlyRateBps, int64(months), denom))
}

// CalculateTDS201Interest computes statutory late-deposit interest under Section 201(1A)(ii)
// of the Income Tax Act, 1961 at 1.50% per calendar month or part of a calendar month counted
// from deductionDate through paymentDate (Rule 119A(b)). Returns (0, 0) when paid on or before dueDate.
//
// Computes interest on exact paise of taxAmount with overflow-safe 128-bit arithmetic (saturating
// at math.MaxInt64 if the final interest exceeds int64). For IT portal / TRACES filings that
// truncate the principal down to the nearest multiple of ₹100 per Income-tax Rules, 1962
// Rule 119A(c), use CalculateTDS201InterestRule119A.
func CalculateTDS201Interest(taxAmount Money, deductionDate, dueDate, paymentDate time.Time) (months int, interest Money) {
	p := taxAmount.Paise()
	return calculateTDS201Interest(p, p, deductionDate, dueDate, paymentDate)
}

// CalculateTDS201InterestRule119A computes statutory Section 201(1A)(ii) late-deposit interest
// applying Income-tax Rules, 1962 Rule 119A(c): any fraction of ₹100 in taxAmount is ignored
// (principal is truncated down to the nearest multiple of ₹100 = 10,000 paise) prior to applying
// 1.50% per calendar month or part of a month (Rule 119A(b)). When a positive taxAmount is deposited
// late but truncates to ₹0 (< ₹100), interest is zero while months still reflects the late calendar months.
func CalculateTDS201InterestRule119A(taxAmount Money, deductionDate, dueDate, paymentDate time.Time) (months int, interest Money) {
	const hundredRupeesPaise int64 = 10_000
	p := taxAmount.Paise()
	truncated := (p / hundredRupeesPaise) * hundredRupeesPaise
	return calculateTDS201Interest(p, truncated, deductionDate, dueDate, paymentDate)
}
