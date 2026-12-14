// SPDX-License-Identifier: MIT

package fintechin

import "time"

// GratuityCeilingPaise is the statutory maximum gratuity ceiling under Section 4(3)
// of the Payment of Gratuity Act, 1972 (₹20,00,000 = 200,000,000 paise).
const GratuityCeilingPaise int64 = 20_00_000 * 100

const (
	gratuitySixDayWeekFifthYearDays  = 240
	gratuityFiveDayWeekFifthYearDays = 190
)

// GratuityInput specifies employment tenure and last-drawn wage details for
// statutory gratuity calculation under the Payment of Gratuity Act, 1972 and
// the Code on Social Security, 2020.
type GratuityInput struct {
	DateOfJoining      time.Time
	AsOf               time.Time
	MonthlyBasicPlusDA Money
	Ceiling            Money // Optional override; defaults to GratuityCeilingPaise (₹20,00,000) when <= 0.
	FixedTerm          bool  // Code on Social Security, 2020: 1-year vesting for fixed-term employment.
	FiveDayWorkWeek    bool  // Section 2A(2)(a)(ii): 190-day 5th-year threshold (vs 240 days for 6-day week).
	DeathOrDisablement bool  // Section 4(1) proviso: waives minimum continuous service vesting requirement.
}

// GratuityBreakdown holds the deterministic integer-paise statutory gratuity breakdown.
type GratuityBreakdown struct {
	CompletedYears   int
	RemainderMonths  int
	RemainderDays    int
	CountedYears     int
	Eligible         bool
	UncappedGratuity Money
	CeilingApplied   Money
	PayableGratuity  Money
	Capped           bool
}

// CalculateGratuity computes statutory gratuity in exact integer paise using the
// Payment of Gratuity Act, 1972 formula ((MonthlyBasicPlusDA * 15 * CountedYears + 13) / 26):
//   - Section 2A(2): 4 years + 240 days (6-day week) or 4 years + 190 days (5-day week)
//     is deemed 5 years of continuous service.
//   - Section 4(2): service remainder strictly exceeding 6 months rounds up to the next year.
//   - Section 4(1) proviso: DeathOrDisablement waives the minimum service requirement.
//   - Code on Social Security, 2020: FixedTerm employees vest after 1 completed year.
func CalculateGratuity(in GratuityInput) GratuityBreakdown {
	if in.DateOfJoining.IsZero() || in.AsOf.IsZero() || in.MonthlyBasicPlusDA.Paise() <= 0 {
		return GratuityBreakdown{}
	}

	doj := time.Date(in.DateOfJoining.Year(), in.DateOfJoining.Month(), in.DateOfJoining.Day(), 0, 0, 0, 0, time.UTC)
	asOf := time.Date(in.AsOf.Year(), in.AsOf.Month(), in.AsOf.Day(), 0, 0, 0, 0, time.UTC)
	if asOf.Before(doj) {
		return GratuityBreakdown{}
	}

	completedYears := asOf.Year() - doj.Year()
	anniversary := doj.AddDate(completedYears, 0, 0)
	if anniversary.After(asOf) {
		completedYears--
		anniversary = doj.AddDate(completedYears, 0, 0)
	}

	daysSinceAnniversary := int(asOf.Sub(anniversary) / (24 * time.Hour))

	remMonths := 0
	for m := 1; m <= 11; m++ {
		if anniversary.AddDate(0, m, 0).After(asOf) {
			break
		}
		remMonths = m
	}
	monthAnchor := anniversary.AddDate(0, remMonths, 0)
	remDays := int(asOf.Sub(monthAnchor) / (24 * time.Hour))

	fifthYearThreshold := gratuitySixDayWeekFifthYearDays
	if in.FiveDayWorkWeek {
		fifthYearThreshold = gratuityFiveDayWeekFifthYearDays
	}

	eligible := in.DeathOrDisablement ||
		completedYears >= 5 ||
		(completedYears == 4 && daysSinceAnniversary >= fifthYearThreshold) ||
		(in.FixedTerm && completedYears >= 1)

	if !eligible {
		return GratuityBreakdown{
			CompletedYears:  completedYears,
			RemainderMonths: remMonths,
			RemainderDays:   remDays,
			Eligible:        false,
		}
	}

	countedYears := completedYears
	if remMonths > 6 || (remMonths == 6 && remDays > 0) {
		countedYears++
	}
	if countedYears == 0 {
		countedYears = 1
	}

	uncappedPaise := (in.MonthlyBasicPlusDA.Paise()*15*int64(countedYears) + 13) / 26

	ceilingPaise := in.Ceiling.Paise()
	if ceilingPaise <= 0 {
		ceilingPaise = GratuityCeilingPaise
	}

	payablePaise := uncappedPaise
	capped := false
	if payablePaise > ceilingPaise {
		payablePaise = ceilingPaise
		capped = true
	}

	return GratuityBreakdown{
		CompletedYears:   completedYears,
		RemainderMonths:  remMonths,
		RemainderDays:    remDays,
		CountedYears:     countedYears,
		Eligible:         true,
		UncappedGratuity: NewMoney(uncappedPaise),
		CeilingApplied:   NewMoney(ceilingPaise),
		PayableGratuity:  NewMoney(payablePaise),
		Capped:           capped,
	}
}
