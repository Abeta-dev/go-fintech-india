// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"math"
	"time"
)

const (
	runwayDaysPerMonth      int64 = 30
	runwayMonthsScale       int64 = 100
	runwayMaxRFC3339Year          = 9999
	cashflowBpsDenominator  int64 = 10_000
	cashflowMinGrowthBps    int64 = -cashflowBpsDenominator
	cashflowMaxGrowthBps    int64 = math.MaxInt64 - cashflowBpsDenominator
	cashflowMaxHorizonYears       = 10
)

// CashRunwayInput specifies current liquid cash, recurring monthly inflow, and monthly
// fixed/variable outflows in exact integer paise for treasury cash runway analysis.
type CashRunwayInput struct {
	LiquidCash             Money
	MonthlyRecurringInflow Money
	MonthlyFixedOutflow    Money
	MonthlyVariableOutflow Money
	AsOfDate               time.Time
}

// CashRunwayReport holds deterministic exact-integer cash runway metrics.
// RunwayMonthsHundredths stores the estimated runway in hundredths of a month
// (e.g. 650 = 6.50 months; 0 when SelfSustaining is true or cash is depleted),
// accessible as a decimal via RunwayMonths().
type CashRunwayReport struct {
	LiquidCash             Money
	MonthlyGrossOutflow    Money
	MonthlyNetBurn         Money
	SelfSustaining         bool
	RunwayMonthsHundredths int64
	RunwayDays             int
	DepletionDate          *time.Time
}

// RunwayMonths returns the estimated cash runway in months (to two decimal places),
// or 0 when SelfSustaining is true or liquid cash is depleted.
func (r CashRunwayReport) RunwayMonths() float64 {
	return float64(r.RunwayMonthsHundredths) / float64(runwayMonthsScale)
}

// CashflowScenarioInput defines the baseline Indian FinancialYear metrics, annual
// basis-point growth/contraction assumptions, and projection horizon (1..10 years).
type CashflowScenarioInput struct {
	BaseFY                FinancialYear
	BaseRevenue           Money
	BaseFixedCost         Money
	BaseVariableCost      Money
	RevenueGrowthBps      int64 // Annual growth/contraction in basis points (1000 = +10.00%, must be >= -10000).
	FixedCostGrowthBps    int64
	VariableCostGrowthBps int64
	HorizonYears          int // Number of projected financial years (1..10).
}

// CashflowYearProjection holds one projected Indian FinancialYear of compounded
// revenue, fixed/variable/total costs, surplus/deficit, and fixed-cost share in basis points.
type CashflowYearProjection struct {
	FY                    FinancialYear
	ProjectedRevenue      Money
	ProjectedFixedCost    Money
	ProjectedVariableCost Money
	ProjectedTotalCost    Money
	ProjectedSurplus      Money
	FixedCostRatioBps     int64
}

var (
	// ErrInvalidRunwayInput indicates a negative monetary amount, invalid financial year,
	// or growth rate below -10000 bps (-100.00%).
	ErrInvalidRunwayInput = errors.New("runway: invalid cash runway or cashflow input")
	// ErrInvalidHorizon indicates HorizonYears is outside the supported 1..10 year range.
	ErrInvalidHorizon = errors.New("runway: projection horizon must be between 1 and 10 years")
	// ErrProjectionOverflow indicates an exact int64 paise or runway duration calculation exceeded bounds.
	ErrProjectionOverflow = errors.New("runway: projection calculation overflows int64 bounds")
)

// mulDivHalfUpSigned computes round_half_up(num * mult / denom) in pure signed int64 arithmetic
// without intermediate overflow for any num >= 0, mult >= 0, and denom > 0.
// Returns (result, true) on success, or (0, false) if the rounded result exceeds math.MaxInt64.
func mulDivHalfUpSigned(num, mult, denom int64) (int64, bool) {
	q := num / denom
	r := num % denom

	if mult > 0 && q > math.MaxInt64/mult {
		return 0, false
	}
	base := q * mult

	var accQ, accRem int64
	if r > 0 && mult > 0 {
		var mask int64 = 1
		for mask <= mult/2 {
			mask <<= 1
		}
		for mask > 0 {
			accQ <<= 1
			if accRem >= denom-accRem {
				accRem -= denom - accRem
				accQ++
			} else {
				accRem += accRem
			}
			if mult&mask != 0 {
				if accRem >= denom-r {
					accRem -= denom - r
					accQ++
				} else {
					accRem += r
				}
			}
			mask >>= 1
		}
		if accRem >= denom-accRem {
			accQ++
		}
	}

	if accQ > math.MaxInt64-base {
		return 0, false
	}
	return base + accQ, true
}

// CalculateCashRunway computes exact integer-paise monthly gross outflow, monthly net burn,
// self-sustainability status, runway duration (months and 30-day banking-month days), and
// deterministic UTC calendar DepletionDate (left nil when AsOfDate is zero or when the
// projected depletion date exceeds RFC 3339 calendar bounds [0000, 9999]).
func CalculateCashRunway(in CashRunwayInput) (CashRunwayReport, error) {
	liquid := in.LiquidCash.Paise()
	inflow := in.MonthlyRecurringInflow.Paise()
	fixed := in.MonthlyFixedOutflow.Paise()
	variable := in.MonthlyVariableOutflow.Paise()

	if liquid < 0 || inflow < 0 || fixed < 0 || variable < 0 {
		return CashRunwayReport{}, ErrInvalidRunwayInput
	}
	if fixed > math.MaxInt64-variable {
		return CashRunwayReport{}, ErrProjectionOverflow
	}
	grossOutflow := fixed + variable

	if grossOutflow <= inflow {
		return CashRunwayReport{
			LiquidCash:          in.LiquidCash,
			MonthlyGrossOutflow: NewMoney(grossOutflow),
			MonthlyNetBurn:      NewMoney(0),
			SelfSustaining:      true,
		}, nil
	}

	netBurn := grossOutflow - inflow
	report := CashRunwayReport{
		LiquidCash:          in.LiquidCash,
		MonthlyGrossOutflow: NewMoney(grossOutflow),
		MonthlyNetBurn:      NewMoney(netBurn),
		SelfSustaining:      false,
	}

	if liquid > 0 {
		monthsHundredths, ok := mulDivHalfUpSigned(liquid, runwayMonthsScale, netBurn)
		if !ok {
			return CashRunwayReport{}, ErrProjectionOverflow
		}
		days64, _ := mulDivHalfUpSigned(liquid, runwayDaysPerMonth, netBurn)
		if days64 < 0 || days64 > math.MaxInt32 {
			return CashRunwayReport{}, ErrProjectionOverflow
		}
		report.RunwayMonthsHundredths = monthsHundredths
		report.RunwayDays = int(days64)
	}

	if !in.AsOfDate.IsZero() {
		baseDate := time.Date(in.AsOfDate.Year(), in.AsOfDate.Month(), in.AsOfDate.Day(), 0, 0, 0, 0, time.UTC)
		dep := baseDate.AddDate(0, 0, report.RunwayDays)
		if dep.Year() >= 0 && dep.Year() <= runwayMaxRFC3339Year {
			report.DepletionDate = &dep
		}
	}

	return report, nil
}

// ProjectCashflow projects multi-year Indian FinancialYear revenue, fixed/variable/total costs,
// surplus/deficit, and fixed-cost ratio (in basis points) using overflow-safe exact integer-paise
// compounding over a 1..10 year horizon advancing from BaseFY+1 through BaseFY+HorizonYears.
func ProjectCashflow(in CashflowScenarioInput) ([]CashflowYearProjection, error) {
	if in.HorizonYears < 1 || in.HorizonYears > cashflowMaxHorizonYears {
		return nil, ErrInvalidHorizon
	}

	rev := in.BaseRevenue.Paise()
	fixed := in.BaseFixedCost.Paise()
	variable := in.BaseVariableCost.Paise()

	if in.BaseFY.Year <= 0 ||
		rev < 0 || fixed < 0 || variable < 0 ||
		in.RevenueGrowthBps < cashflowMinGrowthBps ||
		in.FixedCostGrowthBps < cashflowMinGrowthBps ||
		in.VariableCostGrowthBps < cashflowMinGrowthBps {
		return nil, ErrInvalidRunwayInput
	}

	if in.BaseFY.Year > math.MaxInt-in.HorizonYears ||
		in.RevenueGrowthBps > cashflowMaxGrowthBps ||
		in.FixedCostGrowthBps > cashflowMaxGrowthBps ||
		in.VariableCostGrowthBps > cashflowMaxGrowthBps {
		return nil, ErrProjectionOverflow
	}

	revFactor := cashflowBpsDenominator + in.RevenueGrowthBps
	fixedFactor := cashflowBpsDenominator + in.FixedCostGrowthBps
	variableFactor := cashflowBpsDenominator + in.VariableCostGrowthBps

	projections := make([]CashflowYearProjection, 0, in.HorizonYears)
	for i := range in.HorizonYears {
		nextRev, ok := mulDivHalfUpSigned(rev, revFactor, cashflowBpsDenominator)
		if !ok {
			return nil, ErrProjectionOverflow
		}
		nextFixed, ok := mulDivHalfUpSigned(fixed, fixedFactor, cashflowBpsDenominator)
		if !ok {
			return nil, ErrProjectionOverflow
		}
		nextVariable, ok := mulDivHalfUpSigned(variable, variableFactor, cashflowBpsDenominator)
		if !ok {
			return nil, ErrProjectionOverflow
		}
		if nextFixed > math.MaxInt64-nextVariable {
			return nil, ErrProjectionOverflow
		}

		totalCost := nextFixed + nextVariable
		surplus := nextRev - totalCost
		var fixedRatioBps int64
		if totalCost > 0 {
			fixedRatioBps, _ = mulDivHalfUpSigned(nextFixed, cashflowBpsDenominator, totalCost)
		}

		projections = append(projections, CashflowYearProjection{
			FY:                    FinancialYear{Year: in.BaseFY.Year + i + 1},
			ProjectedRevenue:      NewMoney(nextRev),
			ProjectedFixedCost:    NewMoney(nextFixed),
			ProjectedVariableCost: NewMoney(nextVariable),
			ProjectedTotalCost:    NewMoney(totalCost),
			ProjectedSurplus:      NewMoney(surplus),
			FixedCostRatioBps:     fixedRatioBps,
		})

		rev = nextRev
		fixed = nextFixed
		variable = nextVariable
	}

	return projections, nil
}
