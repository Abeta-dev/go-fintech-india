// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"io"
	"math"
	"strings"
)

// TaxRegime selects the Indian Income Tax regime for Section 192 salary TDS estimation.
type TaxRegime string

const (
	// TaxRegimeNew selects the default New Tax Regime (Section 115BAC, FY 2025-26 / FY 2026-27).
	TaxRegimeNew TaxRegime = "NEW"
	// TaxRegimeOld selects the Old Tax Regime (with Chapter VI-A, HRA, and Section 24(b) deductions).
	TaxRegimeOld TaxRegime = "OLD"
)

// AgeBracket selects the resident taxpayer age category for Old Tax Regime basic exemption slabs.
type AgeBracket int

const (
	// AgeBelow60 represents resident individuals below 60 years of age (Old Regime ₹2,50,000 basic exemption).
	AgeBelow60 AgeBracket = iota
	// AgeSenior60 represents resident senior citizens aged 60 to 79 years (Old Regime ₹3,00,000 basic exemption).
	AgeSenior60
	// AgeSuperSenior represents resident super senior citizens aged 80 years and above (Old Regime ₹5,00,000 basic exemption).
	AgeSuperSenior
)

const (
	// NewRegimeStandardDeductionPaise is the salaried standard deduction under the New Tax Regime
	// for FY 2025-26 / FY 2026-27 (₹75,000 = 7,500,000 paise).
	NewRegimeStandardDeductionPaise int64 = 75_000 * 100
	// NewRegimeRebate87ALimitPaise is the Section 87A resident rebate taxable income threshold
	// under the New Tax Regime for FY 2025-26 / FY 2026-27 (₹12,00,000 = 120,000,000 paise).
	NewRegimeRebate87ALimitPaise int64 = 12_00_000 * 100
	// OldRegimeStandardDeductionPaise is the salaried standard deduction under the Old Tax Regime
	// (₹50,000 = 5,000,000 paise).
	OldRegimeStandardDeductionPaise int64 = 50_000 * 100
	// OldRegimeRebate87ALimitPaise is the Section 87A resident rebate taxable income threshold
	// under the Old Tax Regime (₹5,00,000 = 50,000,000 paise).
	OldRegimeRebate87ALimitPaise int64 = 5_00_000 * 100
	// OldRegimeRebate87AMaxPaise is the maximum Section 87A rebate under the Old Tax Regime
	// (₹12,500 = 1,250,000 paise).
	OldRegimeRebate87AMaxPaise int64 = 12_500 * 100
	// HealthEducationCessRateBps is the statutory 4% Health and Education Cess in basis points.
	HealthEducationCessRateBps int64 = 400

	surchargeThreshold50LPaise int64 = 50_00_000 * 100
	surchargeThreshold1CrPaise int64 = 1_00_00_000 * 100
	surchargeThreshold2CrPaise int64 = 2_00_00_000 * 100
	surchargeThreshold5CrPaise int64 = 5_00_00_000 * 100

	surchargeRate10Bps int64 = 1000
	surchargeRate15Bps int64 = 1500
	surchargeRate25Bps int64 = 2500
	surchargeRate37Bps int64 = 3700
)

type taxSlab struct {
	upperPaise int64
	rateBps    int64
}

// Union Budget 2025/2026 New Tax Regime slabs (FY 2025-26 and FY 2026-27).
var newRegimeSlabs = []taxSlab{
	{upperPaise: 4_00_000 * 100, rateBps: 0},
	{upperPaise: 8_00_000 * 100, rateBps: 500},
	{upperPaise: 12_00_000 * 100, rateBps: 1000},
	{upperPaise: 16_00_000 * 100, rateBps: 1500},
	{upperPaise: 20_00_000 * 100, rateBps: 2000},
	{upperPaise: 24_00_000 * 100, rateBps: 2500},
}

var oldRegimeSlabsBelow60 = []taxSlab{
	{upperPaise: 2_50_000 * 100, rateBps: 0},
	{upperPaise: 5_00_000 * 100, rateBps: 500},
	{upperPaise: 10_00_000 * 100, rateBps: 2000},
}

var oldRegimeSlabsSenior60 = []taxSlab{
	{upperPaise: 3_00_000 * 100, rateBps: 0},
	{upperPaise: 5_00_000 * 100, rateBps: 500},
	{upperPaise: 10_00_000 * 100, rateBps: 2000},
}

var oldRegimeSlabsSuperSenior = []taxSlab{
	{upperPaise: 5_00_000 * 100, rateBps: 0},
	{upperPaise: 10_00_000 * 100, rateBps: 2000},
}

const topSlabRateBps int64 = 3000

// TDS24QInput specifies recurring monthly salary, one-time bonuses, regime, age bracket,
// PAN, deductions, and year-to-date figures for Section 192 / Form 24Q TDS calculation.
type TDS24QInput struct {
	MonthlyRecurringGross Money
	OneTimeBonus          Money // Added once to annual income; never multiplied by 12.
	Regime                TaxRegime
	Age                   AgeBracket
	PAN                   string
	AnnualDeductions      Money // Regime-eligible annual deductions (e.g., Chapter VI-A/HRA/24(b) in Old Regime).
	RemainingMonths       int   // Remaining payroll months in FY including current month (1..12; defaults to 12 when <= 0).
	TaxAlreadyDeductedYTD Money
	GrossEarnedYTD        Money
}

// TDS24QEstimate holds the annualized and monthly salary TDS breakdown under
// Section 192 / Form 24Q across New and Old Tax Regimes.
type TDS24QEstimate struct {
	MonthlyGross            Money
	AnnualGross             Money
	StandardDeduction       Money
	TaxableIncome           Money
	SlabTax                 Money
	Rebate87A               Money
	MarginalRelief          Money
	TaxAfterRebate          Money
	Surcharge               Money // Net surcharge payable after SurchargeMarginalRelief.
	SurchargeMarginalRelief Money
	HealthEducationCess     Money
	AnnualTax               Money
	MonthlyTDS              Money
	Section206AAApplied     bool
	Regime                  TaxRegime
}

// TDS24QRow represents a single employee salary TDS line item for Form 24Q CSV export.
type TDS24QRow struct {
	PAN          string
	EmployeeName string
	SectionCode  string
	PaymentDate  string
	MonthlyGross Money
}

func slabConfig(regime TaxRegime, age AgeBracket) []taxSlab {
	if regime == TaxRegimeOld {
		switch age {
		case AgeSenior60:
			return oldRegimeSlabsSenior60
		case AgeSuperSenior:
			return oldRegimeSlabsSuperSenior
		default:
			return oldRegimeSlabsBelow60
		}
	}
	return newRegimeSlabs
}

func computeSlabTaxPaise(taxablePaise int64, slabs []taxSlab) int64 {
	if taxablePaise <= 0 {
		return 0
	}

	var (
		totalTaxPaise int64
		prevUpper     int64
	)

	for _, slab := range slabs {
		if taxablePaise <= prevUpper {
			break
		}
		sliceUpper := min(taxablePaise, slab.upperPaise)
		sliceAmount := sliceUpper - prevUpper
		if sliceAmount > 0 && slab.rateBps > 0 {
			totalTaxPaise += mulDivBpsHalfUp(sliceAmount, slab.rateBps)
		}
		prevUpper = slab.upperPaise
	}

	if taxablePaise > prevUpper {
		excess := taxablePaise - prevUpper
		totalTaxPaise += mulDivBpsHalfUp(excess, topSlabRateBps)
	}

	return totalTaxPaise
}

func computeNewRegimeSlabTaxPaise(taxablePaise int64) int64 {
	return computeSlabTaxPaise(taxablePaise, newRegimeSlabs)
}

func computeTaxAfterRebate(
	taxablePaise int64,
	regime TaxRegime,
	slabs []taxSlab,
) (slabTax, rebate87A, marginalRelief, taxAfterRebate int64) {
	slabTax = computeSlabTaxPaise(taxablePaise, slabs)
	taxAfterRebate = slabTax

	if regime == TaxRegimeOld {
		if taxablePaise <= OldRegimeRebate87ALimitPaise {
			rebate87A = min(slabTax, OldRegimeRebate87AMaxPaise)
			taxAfterRebate = slabTax - rebate87A
		}
		return slabTax, rebate87A, 0, taxAfterRebate
	}

	if taxablePaise <= NewRegimeRebate87ALimitPaise {
		rebate87A = slabTax
		taxAfterRebate = 0
		return slabTax, rebate87A, 0, taxAfterRebate
	}

	excessOverLimit := taxablePaise - NewRegimeRebate87ALimitPaise
	if slabTax > excessOverLimit {
		marginalRelief = slabTax - excessOverLimit
		taxAfterRebate = excessOverLimit
	}
	return slabTax, rebate87A, marginalRelief, taxAfterRebate
}

func computeSurchargePaise(
	taxablePaise int64,
	taxAfterRebatePaise int64,
	regime TaxRegime,
	slabs []taxSlab,
) (netSurcharge, marginalRelief int64) {
	if taxAfterRebatePaise <= 0 || taxablePaise <= surchargeThreshold50LPaise {
		return 0, 0
	}

	var thresholdPaise, rateBps, prevRateBps int64
	switch {
	case regime == TaxRegimeOld && taxablePaise > surchargeThreshold5CrPaise:
		thresholdPaise = surchargeThreshold5CrPaise
		rateBps = surchargeRate37Bps
		prevRateBps = surchargeRate25Bps
	case taxablePaise > surchargeThreshold2CrPaise:
		thresholdPaise = surchargeThreshold2CrPaise
		rateBps = surchargeRate25Bps
		prevRateBps = surchargeRate15Bps
	case taxablePaise > surchargeThreshold1CrPaise:
		thresholdPaise = surchargeThreshold1CrPaise
		rateBps = surchargeRate15Bps
		prevRateBps = surchargeRate10Bps
	default:
		thresholdPaise = surchargeThreshold50LPaise
		rateBps = surchargeRate10Bps
		prevRateBps = 0
	}

	grossSurcharge := mulDivBpsHalfUp(taxAfterRebatePaise, rateBps)
	taxAtThreshold := computeSlabTaxPaise(thresholdPaise, slabs)
	surchargeAtThreshold := mulDivBpsHalfUp(taxAtThreshold, prevRateBps)

	maxTotal := taxAtThreshold + surchargeAtThreshold + (taxablePaise - thresholdPaise)
	actualTotal := taxAfterRebatePaise + grossSurcharge
	if actualTotal > maxTotal {
		marginalRelief = actualTotal - maxTotal
		return grossSurcharge - marginalRelief, marginalRelief
	}
	return grossSurcharge, 0
}

func saturatingAddNonNeg(a, b int64) int64 {
	if a > math.MaxInt64-b {
		return math.MaxInt64
	}
	return a + b
}

func saturatingMulNonNeg(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	if a > math.MaxInt64/b {
		return math.MaxInt64
	}
	return a * b
}

func calculateTDS24QInternal(in TDS24QInput, enforce206AA bool) TDS24QEstimate {
	regime := in.Regime
	if regime != TaxRegimeOld {
		regime = TaxRegimeNew
	}

	monthlyRecurring := max(0, in.MonthlyRecurringGross.Paise())
	oneTimeBonus := max(0, in.OneTimeBonus.Paise())
	grossYTD := max(0, in.GrossEarnedYTD.Paise())
	taxDeductedYTD := max(0, in.TaxAlreadyDeductedYTD.Paise())

	remainingMonths := in.RemainingMonths
	if remainingMonths <= 0 || remainingMonths > 12 {
		remainingMonths = 12
	}

	projectedRecurring := saturatingMulNonNeg(monthlyRecurring, int64(remainingMonths))
	annualGrossPaise := saturatingAddNonNeg(saturatingAddNonNeg(grossYTD, projectedRecurring), oneTimeBonus)
	if annualGrossPaise <= 0 {
		return TDS24QEstimate{Regime: regime}
	}

	stdDeductionCap := NewRegimeStandardDeductionPaise
	if regime == TaxRegimeOld {
		stdDeductionCap = OldRegimeStandardDeductionPaise
	}
	stdDeductionPaise := min(annualGrossPaise, stdDeductionCap)
	annualDeductionsPaise := max(0, in.AnnualDeductions.Paise())
	taxablePaise := max(0, annualGrossPaise-stdDeductionPaise-annualDeductionsPaise)

	slabs := slabConfig(regime, in.Age)
	slabTaxPaise, rebate87APaise, marginalReliefPaise, taxAfterRebatePaise :=
		computeTaxAfterRebate(taxablePaise, regime, slabs)

	surchargePaise, surchargeReliefPaise := computeSurchargePaise(
		taxablePaise, taxAfterRebatePaise, regime, slabs,
	)

	taxPlusSurchargePaise := taxAfterRebatePaise + surchargePaise
	cessPaise := mulDivBpsHalfUp(taxPlusSurchargePaise, HealthEducationCessRateBps)
	annualTaxPaise := taxPlusSurchargePaise + cessPaise

	section206AAApplied := false
	if enforce206AA && taxAfterRebatePaise > 0 && ValidatePAN(strings.TrimSpace(in.PAN)) != nil {
		floor206AAPaise := mulDivBpsHalfUp(taxablePaise, Section206AARateBps)
		if floor206AAPaise > annualTaxPaise {
			annualTaxPaise = floor206AAPaise
			cessPaise = 0
			section206AAApplied = true
		}
	}

	remainingTaxPaise := max(0, annualTaxPaise-taxDeductedYTD)
	remMonths64 := int64(remainingMonths)
	monthlyTDSPaise := (remainingTaxPaise + remMonths64/2) / remMonths64

	return TDS24QEstimate{
		MonthlyGross:            NewMoney(saturatingAddNonNeg(monthlyRecurring, oneTimeBonus)),
		AnnualGross:             NewMoney(annualGrossPaise),
		StandardDeduction:       NewMoney(stdDeductionPaise),
		TaxableIncome:           NewMoney(taxablePaise),
		SlabTax:                 NewMoney(slabTaxPaise),
		Rebate87A:               NewMoney(rebate87APaise),
		MarginalRelief:          NewMoney(marginalReliefPaise),
		TaxAfterRebate:          NewMoney(taxAfterRebatePaise),
		Surcharge:               NewMoney(surchargePaise),
		SurchargeMarginalRelief: NewMoney(surchargeReliefPaise),
		HealthEducationCess:     NewMoney(cessPaise),
		AnnualTax:               NewMoney(annualTaxPaise),
		MonthlyTDS:              NewMoney(monthlyTDSPaise),
		Section206AAApplied:     section206AAApplied,
		Regime:                  regime,
	}
}

// CalculateTDS24Q computes Section 192 / Form 24Q annualized and monthly salary TDS
// across New (Section 115BAC) and Old Tax Regimes, supporting age brackets, one-time
// bonuses (added once, never annualized x12), surcharge with exact marginal relief,
// YTD gross/tax projection, and the Section 206AA 20% floor when PAN is empty or invalid
// and tax is deductible after Section 87A rebate (TaxAfterRebate > 0; per CBDT Section 192
// guidance, no Health & Education Cess is added on top of the flat 20% Section 206AA rate).
func CalculateTDS24Q(in TDS24QInput) TDS24QEstimate {
	return calculateTDS24QInternal(in, true)
}

// CalculateMonthlyTDS24Q estimates monthly salary TDS under Section 192 using the
// FY 2025-26 / FY 2026-27 New Tax Regime (₹75,000 standard deduction, Section 87A
// rebate up to ₹12,00,000 taxable income with marginal relief, surcharge with marginal
// relief, and 4% Health & Education Cess).
func CalculateMonthlyTDS24Q(monthlyGross Money) TDS24QEstimate {
	if monthlyGross.Paise() <= 0 {
		return TDS24QEstimate{}
	}
	return calculateTDS24QInternal(TDS24QInput{
		MonthlyRecurringGross: monthlyGross,
		Regime:                TaxRegimeNew,
	}, false)
}

// WriteTDS24QCSV writes an RFC 4180 CSV summary for monthly Form 24Q salary TDS deductions to dst,
// neutralizing CWE-1236 spreadsheet formula injection across all string cells.
func WriteTDS24QCSV(dst io.Writer, rows []TDS24QRow) error {
	records := make([][]string, 0, len(rows)+1)
	records = append(records, []string{
		"PAN",
		"Employee Name",
		"Section",
		"Payment Date",
		"Monthly Gross (INR)",
		"Annual Taxable (INR)",
		"Annual Tax (INR)",
		"Monthly TDS (INR)",
	})

	for _, row := range rows {
		est := CalculateMonthlyTDS24Q(row.MonthlyGross)
		section := row.SectionCode
		if strings.TrimLeftFunc(section, isCSVLeadingControlOrSpace) == "" {
			section = "192"
		}
		records = append(records, []string{
			sanitizeCSVCell(strings.ToUpper(row.PAN)),
			sanitizeCSVCell(row.EmployeeName),
			sanitizeCSVCell(section),
			sanitizeCSVCell(row.PaymentDate),
			est.MonthlyGross.String(),
			est.TaxableIncome.String(),
			est.AnnualTax.String(),
			est.MonthlyTDS.String(),
		})
	}

	return csv.NewWriter(dst).WriteAll(records)
}

// RenderTDS24QCSV generates an RFC 4180 CSV summary for monthly Form 24Q salary TDS deductions.
func RenderTDS24QCSV(rows []TDS24QRow) ([]byte, error) {
	var buf bytes.Buffer
	err := WriteTDS24QCSV(&buf, rows)
	return buf.Bytes(), err
}
