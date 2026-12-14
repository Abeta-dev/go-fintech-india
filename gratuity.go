// SPDX-License-Identifier: MIT

package fintechin

import (
	"math"
	"time"
)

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

// addCalendarYearsMonths adds whole calendar years and months to base without
// rolling month-end dates into the following month (e.g., Mar 31 + 6m -> Sep 30,
// Aug 31 + 6m -> Feb 28/29, Feb 29 + 1y -> Feb 28).
func addCalendarYearsMonths(base time.Time, years, months int) time.Time {
	totalMonths := base.Year()*12 + int(base.Month()-1) + years*12 + months
	y := totalMonths / 12
	m := time.Month(totalMonths%12 + 1)
	lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
	d := min(base.Day(), lastDay)
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// mulDivGratuity26 computes round_half_up(basicPaise * 15 * countedYears / 26)
// without intermediate int64 overflow, saturating at math.MaxInt64 if exceeded.
func mulDivGratuity26(basicPaise int64, countedYears int) int64 {
	mult := int64(15) * int64(countedYears)
	q, r := basicPaise/26, basicPaise%26
	remTerm := (r*mult + 13) / 26
	if q > (math.MaxInt64-remTerm)/mult {
		return math.MaxInt64
	}
	return q*mult + remTerm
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
	anniversary := addCalendarYearsMonths(doj, completedYears, 0)
	if anniversary.After(asOf) {
		completedYears--
		anniversary = addCalendarYearsMonths(doj, completedYears, 0)
	}

	daysSinceAnniversary := int(asOf.Sub(anniversary) / (24 * time.Hour))

	remMonths := 0
	for m := 1; m <= 11; m++ {
		if addCalendarYearsMonths(doj, completedYears, m).After(asOf) {
			break
		}
		remMonths = m
	}
	monthAnchor := addCalendarYearsMonths(doj, completedYears, remMonths)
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

	uncappedPaise := mulDivGratuity26(in.MonthlyBasicPlusDA.Paise(), countedYears)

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
