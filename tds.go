package fintechin

import (
	"errors"
	"math"
)

// TDSSection represents an Indian Income Tax Act Section for Tax Deducted at Source (TDS).
type TDSSection string

const (
	// TDSSection194CIndividual is Section 194C for Individual/HUF contractors (1.00% = 100 bps).
	// Under Income Tax Act, 2025 Section 393(1) Table Sl. No. 6(i) and Challan ITNS 281N / TRACES,
	// this maps to payment code 393(1)-1023 (distinct from 1021, which is Section 194A interest).
	TDSSection194CIndividual TDSSection = "194C_IND"
	// TDSSection194COther is Section 194C for Company/Firm/LLP/other contractors (2.00% = 200 bps).
	// Under Income Tax Act, 2025 Section 393(1) Table Sl. No. 6(i) and Challan ITNS 281N / TRACES,
	// this maps to payment code 393(1)-1024 (distinct from 1021, which is Section 194A interest).
	TDSSection194COther TDSSection = "194C_OTH"
	// TDSSection194JTechnical is Section 194J for fees for technical services / royalty (2.00% = 200 bps).
	TDSSection194JTechnical TDSSection = "194J_TECH"
	// TDSSection194JProfessional is Section 194J for professional services (10.00% = 1000 bps).
	TDSSection194JProfessional TDSSection = "194J_PROF"
	// TDSSection194HCommission is Section 194H for commission or brokerage (2.00% = 200 bps).
	TDSSection194HCommission TDSSection = "194H"
	// TDSSection194IPlant is Section 194I(a) for rent of plant, machinery, or equipment (2.00% = 200 bps).
	TDSSection194IPlant TDSSection = "194I_PLANT"
	// TDSSection194ILandBuilding is Section 194I(b) for rent of land, building, or furniture (10.00% = 1000 bps).
	TDSSection194ILandBuilding TDSSection = "194I_LAND"
	// TDSSection194QPurchase is Section 194Q for purchase of goods above statutory threshold (0.10% = 10 bps).
	TDSSection194QPurchase TDSSection = "194Q"
	// TDSSection194OECommerce is Section 194O for e-commerce operator payments to participants (0.10% = 10 bps).
	TDSSection194OECommerce TDSSection = "194O"
	// TDSSection194RBenefit is Section 194R for benefit or perquisite in cash or kind arising from business or profession (10.00% = 1000 bps).
	TDSSection194RBenefit TDSSection = "194R"
)

const (
	// Section206AARateBps is the statutory higher TDS rate (20.00% = 2000 bps) under Section 206AA
	// of the Income Tax Act, 1961 (and Section 397(2) of the Income Tax Act, 2025) when the deductee
	// fails to furnish a valid PAN.
	Section206AARateBps int64 = 2000

	// Section206AA194OQRateBps is the statutory reduced higher TDS rate (5.00% = 500 bps) under the
	// second proviso to Section 206AA(1) of the Income Tax Act, 1961 (and Section 397(2) of the
	// Income Tax Act, 2025) when the deductee fails to furnish a valid PAN under Section 194O or 194Q.
	Section206AA194OQRateBps int64 = 500
)

var (
	// ErrUnsupportedTDSSection indicates the provided TDSSection is not recognized.
	ErrUnsupportedTDSSection = errors.New("tds: unsupported statutory TDS section")
	// ErrNegativeTDSAmount indicates a payment, prior financial year total, or prior calendar month total amount in paise is negative.
	ErrNegativeTDSAmount = errors.New("tds: gross payment amount cannot be negative")
	// ErrTDSAmountOverflow indicates that summing a prior financial year or calendar month total and gross payment overflows int64 paise.
	ErrTDSAmountOverflow = errors.New("tds: cumulative amount overflows int64 paise")
	// ErrInvalidFinancialYear indicates the provided FinancialYear has a non-positive starting year.
	ErrInvalidFinancialYear = errors.New("tds: financial year must be positive")
	// ErrInvalidTDSRate indicates the TDS rate in basis points is outside [0, 10000].
	ErrInvalidTDSRate = errors.New("tds: rate in basis points must be between 0 and 10000")
)

// TDSBreakdown holds the deterministic integer-paise TDS deduction and net payable amount.
type TDSBreakdown struct {
	GrossAmount         Money
	Section             TDSSection
	BaseRateBps         int64
	EffectiveRateBps    int64
	Section206AAApplied bool
	TDSAmount           Money
	NetPayable          Money
}

// TDSThresholdRule defines the statutory single-payment, monthly aggregate (for Section 194I
// w.e.f. FY 2025-26), and annual aggregate TDS exemption limits along with the governing
// statutory code for a TDSSection in an Indian FinancialYear.
//
// For Section 194I from FY 2025-26 onward, MonthlyAggregateLimit carries the statutory ₹50,000
// per-month-or-part-of-a-month limit (SinglePaymentLimit mirrors ₹50,000 for backward compatibility
// with v0.10.0 callers).
type TDSThresholdRule struct {
	SinglePaymentLimit    Money
	MonthlyAggregateLimit Money
	AnnualAggregateLimit  Money
	StatutoryCode         string
}

// TDSThresholdInput carries the GST-exclusive payment amount, prior financial-year and
// calendar-month aggregates, statutory section, deductee PAN, and Indian FinancialYear
// for threshold-aware TDS evaluation via CalculateTDSWithAggregates.
//
// For Section 194I from FY 2025-26 onward (Finance Act 2025 / Income-tax Act 2025 Section 393(1)),
// set PriorMonthTotal to the aggregate rent credited or paid to the same deductee earlier in the
// same calendar month (PriorFYTotal may be left zero when only evaluating monthly rent).
type TDSThresholdInput struct {
	Gross           Money
	PriorFYTotal    Money
	PriorMonthTotal Money
	Section         TDSSection
	DeducteePAN     string
	FinancialYear   FinancialYear
}

// TDSThresholdBreakdown holds the deterministic integer-paise TDS calculation result
// evaluated against statutory single-payment, monthly aggregate, and annual aggregate
// exemption thresholds for a specific Indian FinancialYear.
type TDSThresholdBreakdown struct {
	GrossAmount             Money
	PriorFYTotal            Money
	PriorMonthTotal         Money
	CumulativeAmount        Money
	MonthlyCumulativeAmount Money
	TaxableBase             Money
	SingleLimit             Money
	MonthlyLimit            Money
	AnnualLimit             Money
	Section                 TDSSection
	StatutoryCode           string
	FinancialYear           FinancialYear
	BaseRateBps             int64
	EffectiveRateBps        int64
	Section206AAApplied     bool
	ThresholdExceeded       bool
	TDSAmount               Money
	NetPayable              Money
}

type tdsSectionSpec struct {
	rateBps             int64
	preFA2024RateBps    int64 // historical base rate for fy.Year <= 2023 (pre-1 Oct 2024 Finance (No. 2) Act, 2024)
	noPANRateBps        int64
	singlePreFA2025     int64
	annualPreFA2025     int64
	singleFA2025        int64
	monthlyFA2025       int64
	annualFA2025        int64
	legacyStatutoryCode string
	ita2025Code         string
}

func (s tdsSectionSpec) baseRateBps(fy FinancialYear) int64 {
	if s.preFA2024RateBps > 0 && fy.Year <= 2023 {
		return s.preFA2024RateBps
	}
	return s.rateBps
}

func (s tdsSectionSpec) thresholdRule(fy FinancialYear) TDSThresholdRule {
	singleRupees := s.singlePreFA2025
	monthlyRupees := int64(0)
	annualRupees := s.annualPreFA2025
	if fy.Year >= 2025 {
		singleRupees = s.singleFA2025
		monthlyRupees = s.monthlyFA2025
		annualRupees = s.annualFA2025
	}

	code := s.legacyStatutoryCode
	if fy.Year >= 2026 {
		code = s.ita2025Code
	}

	return TDSThresholdRule{
		SinglePaymentLimit:    NewMoneyFromRupees(singleRupees),
		MonthlyAggregateLimit: NewMoneyFromRupees(monthlyRupees),
		AnnualAggregateLimit:  NewMoneyFromRupees(annualRupees),
		StatutoryCode:         code,
	}
}

var tdsSectionSpecs = map[TDSSection]tdsSectionSpec{
	TDSSection194CIndividual: {
		rateBps:             100,
		noPANRateBps:        Section206AARateBps,
		singlePreFA2025:     30000,
		annualPreFA2025:     100000,
		singleFA2025:        30000,
		annualFA2025:        100000,
		legacyStatutoryCode: "194C",
		ita2025Code:         "393(1)-1023",
	},
	TDSSection194COther: {
		rateBps:             200,
		noPANRateBps:        Section206AARateBps,
		singlePreFA2025:     30000,
		annualPreFA2025:     100000,
		singleFA2025:        30000,
		annualFA2025:        100000,
		legacyStatutoryCode: "194C",
		ita2025Code:         "393(1)-1024",
	},
	TDSSection194JTechnical: {
		rateBps:             200,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     30000,
		annualFA2025:        50000,
		legacyStatutoryCode: "194J(a)",
		ita2025Code:         "393(1)-1026",
	},
	TDSSection194JProfessional: {
		rateBps:             1000,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     30000,
		annualFA2025:        50000,
		legacyStatutoryCode: "194J(b)",
		ita2025Code:         "393(1)-1027",
	},
	TDSSection194HCommission: {
		rateBps:             200,
		preFA2024RateBps:    500,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     15000,
		annualFA2025:        20000,
		legacyStatutoryCode: "194H",
		ita2025Code:         "393(1)-1006",
	},
	TDSSection194IPlant: {
		rateBps:             200,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     240000,
		singleFA2025:        50000,
		monthlyFA2025:       50000,
		annualFA2025:        0,
		legacyStatutoryCode: "194I(a)",
		ita2025Code:         "393(1)-1008",
	},
	TDSSection194ILandBuilding: {
		rateBps:             1000,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     240000,
		singleFA2025:        50000,
		monthlyFA2025:       50000,
		annualFA2025:        0,
		legacyStatutoryCode: "194I(b)",
		ita2025Code:         "393(1)-1009",
	},
	TDSSection194RBenefit: {
		rateBps:             1000,
		noPANRateBps:        Section206AARateBps,
		annualPreFA2025:     20000,
		annualFA2025:        20000,
		legacyStatutoryCode: "194R",
		ita2025Code:         "393(1)-1033",
	},
	TDSSection194QPurchase: {
		rateBps:             10,
		noPANRateBps:        Section206AA194OQRateBps,
		annualPreFA2025:     5000000,
		annualFA2025:        5000000,
		legacyStatutoryCode: "194Q",
		ita2025Code:         "393(1)-1031",
	},
	TDSSection194OECommerce: {
		rateBps:             10,
		preFA2024RateBps:    100,
		noPANRateBps:        Section206AA194OQRateBps,
		annualPreFA2025:     500000,
		annualFA2025:        500000,
		legacyStatutoryCode: "194O",
		ita2025Code:         "393(1)-1035",
	},
}

func lookupTDSSectionSpec(section TDSSection) (tdsSectionSpec, bool) {
	spec, ok := tdsSectionSpecs[section]
	return spec, ok
}

const bpsDenominator int64 = 10000

// mulDivHalfUp computes round_half_up(amount * num / denom) in exact signed int64
// arithmetic without overflowing for any amount in [0, math.MaxInt64], 0 <= num <= denom,
// and denom > 0 where (denom-1)*num + denom/2 <= math.MaxInt64.
func mulDivHalfUp(amount, num, denom int64) int64 {
	q := amount / denom
	r := amount % denom
	return q*num + (r*num+denom/2)/denom
}

// mulDivBpsHalfUp computes round_half_up(amount * rateBps / 10000) in exact signed int64
// arithmetic without overflowing for any amount in [0, math.MaxInt64] and rateBps in [0, 10000].
func mulDivBpsHalfUp(amount, rateBps int64) int64 {
	return mulDivHalfUp(amount, rateBps, bpsDenominator)
}

// CalculateBaseTDS computes the deterministic TDS deduction in exact integer paise
// from a GST-exclusive base Money amount and an explicit rate in basis points (100 bps = 1.00%),
// without requiring a deductee PAN or statutory section lookup.
//
// Pair with TDSRateBps(section) for statutory base-rate estimation without Section 206AA
// escalation, or pass a custom rate for Section 197 lower-deduction certificates.
// Uses overflow-safe round-half-up arithmetic across the full [0, math.MaxInt64] paise range
// with zero heap allocations.
func CalculateBaseTDS(base Money, rateBps int64) (Money, error) {
	if base.Paise() < 0 {
		return Money{}, ErrNegativeTDSAmount
	}
	if rateBps < 0 || rateBps > bpsDenominator {
		return Money{}, ErrInvalidTDSRate
	}
	return NewMoney(mulDivBpsHalfUp(base.Paise(), rateBps)), nil
}

// TDSRateBps returns the statutory base TDS rate in basis points (100 bps = 1.00%) for a TDSSection.
// Rates reflect the current statutory schedule (including Finance (No. 2) Act, 2024 reductions for
// Section 194H to 2.00% and Section 194O to 0.10% effective 1 October 2024).
func TDSRateBps(section TDSSection) (int64, error) {
	spec, ok := lookupTDSSectionSpec(section)
	if !ok {
		return 0, ErrUnsupportedTDSSection
	}
	return spec.rateBps, nil
}

// TDSThreshold returns the statutory single-payment (or monthly) and annual aggregate TDS exemption limits
// along with the governing statutory code for a TDSSection in the given Indian FinancialYear.
//
// Statutory schedules supported:
//   - FY 2024-25 and earlier (fy.Year < 2025): Income Tax Act, 1961 exemption thresholds
//     (e.g., 194J ₹30,000, 194H ₹15,000, 194I ₹2,40,000/FY).
//   - FY 2025-26 (fy.Year == 2025, Finance Act 2025): Updated thresholds for 194J (₹50,000/FY),
//     194H (₹20,000/FY), and 194I (₹50,000 per month or part of a month; no annual aggregate limit).
//   - FY 2026-27 onward (fy.Year >= 2026, Income Tax Act 2025): Unified Section 393(1) table
//     with statutory 4-digit Challan ITNS 281N / TRACES payment codes (e.g., 393(1)-1023 for 194C
//     Individual/HUF and 393(1)-1024 for 194C Others under Table Sl. No. 6(i) — distinct from 1021,
//     which is Section 194A interest; 393(1)-1027 for 194J professional fees; 393(1)-1033 for 194R
//     business benefits/perquisites).
//
// Note for Section 194O: the returned ₹5,00,000 AnnualAggregateLimit applies only to resident
// Individual and HUF e-commerce participants who have furnished a valid PAN (Section 194O(2) /
// Income Tax Act 2025 Section 393(1) Table Sl. No. 8(v)); Companies, Firms, and other entities
// have a ₹0 threshold (enforced automatically in CalculateTDSWithThreshold).
func TDSThreshold(section TDSSection, fy FinancialYear) (TDSThresholdRule, error) {
	if fy.Year <= 0 {
		return TDSThresholdRule{}, ErrInvalidFinancialYear
	}
	spec, ok := lookupTDSSectionSpec(section)
	if !ok {
		return TDSThresholdRule{}, ErrUnsupportedTDSSection
	}
	return spec.thresholdRule(fy), nil
}

// CalculateTDS computes the statutory Tax Deducted at Source (TDS) and net payable amount in exact integer paise.
// If deducteePAN is missing or fails ValidatePAN, Section 206AA / Income Tax Act 2025 Section 397(2) higher
// withholding is applied: 5.00% (Section206AA194OQRateBps) for Sections 194O and 194Q per the second proviso
// to Section 206AA(1), and 20.00% (Section206AARateBps) for all other supported sections.
//
// Per CBDT Circulars 23/2017 and 12/2022 (Q5 for Section 194R), pass GST-exclusive taxable values as gross.
func CalculateTDS(gross Money, section TDSSection, deducteePAN string) (TDSBreakdown, error) {
	if gross.Paise() < 0 {
		return TDSBreakdown{}, ErrNegativeTDSAmount
	}

	spec, ok := lookupTDSSectionSpec(section)
	if !ok {
		return TDSBreakdown{}, ErrUnsupportedTDSSection
	}

	effectiveRate := spec.rateBps
	section206AA := false
	if ValidatePAN(deducteePAN) != nil {
		effectiveRate = spec.noPANRateBps
		section206AA = true
	}

	tdsPaise := mulDivBpsHalfUp(gross.Paise(), effectiveRate)
	netPaise := gross.Paise() - tdsPaise

	return TDSBreakdown{
		GrossAmount:         gross,
		Section:             section,
		BaseRateBps:         spec.rateBps,
		EffectiveRateBps:    effectiveRate,
		Section206AAApplied: section206AA,
		TDSAmount:           NewMoney(tdsPaise),
		NetPayable:          NewMoney(netPaise),
	}, nil
}

func resolveEffectiveRule(section TDSSection, spec tdsSectionSpec, deducteePAN string, fy FinancialYear) TDSThresholdRule {
	rule := spec.thresholdRule(fy)
	if section == TDSSection194OECommerce {
		entity, err := EntityType(deducteePAN)
		if err != nil || (entity != EntityTypeIndividual && entity != EntityTypeHUF) {
			rule.AnnualAggregateLimit = NewMoney(0)
		}
	}
	return rule
}

func resolveThresholdTaxableBase(
	section TDSSection,
	grossPaise, priorFYPaise, cumulativeFYPaise, annualLimitPaise int64,
	annualExceeded bool,
	priorMonthPaise, cumulativeMonthPaise, monthlyLimitPaise int64,
	monthlyExceeded bool,
) int64 {
	switch {
	case section == TDSSection194QPurchase:
		return min(cumulativeFYPaise-annualLimitPaise, grossPaise)
	case monthlyExceeded && priorMonthPaise <= monthlyLimitPaise:
		return cumulativeMonthPaise
	case annualExceeded && priorFYPaise <= annualLimitPaise:
		return cumulativeFYPaise
	default:
		return grossPaise
	}
}

// CalculateTDSWithAggregates computes statutory Tax Deducted at Source (TDS) in exact integer paise
// after evaluating single-payment, monthly aggregate (Section 194I w.e.f. FY 2025-26), and annual
// aggregate exemption thresholds for the specified Indian FinancialYear.
//
// Behavior by statutory rule:
//   - Input hygiene: Pass GST-exclusive taxable values as Gross, PriorFYTotal, and PriorMonthTotal
//     (per CBDT Circulars 23/2017 and 12/2022 Q5 for Section 194R). Returns ErrNegativeTDSAmount for
//     any negative amount, ErrInvalidFinancialYear for FinancialYear.Year <= 0, ErrUnsupportedTDSSection
//     for unrecognized sections, and ErrTDSAmountOverflow if PriorFYTotal + Gross or
//     PriorMonthTotal + Gross overflows int64 paise.
//   - Zero gross payment: When Gross is 0, no deduction is triggered regardless of PriorFYTotal or
//     PriorMonthTotal (ThresholdExceeded is false, Section206AAApplied is false, EffectiveRateBps is 0,
//     TDSAmount is 0).
//   - Historical rates (Finance (No. 2) Act, 2024 effective 1 October 2024): For FinancialYear.Year <= 2023
//     (FY 2023-24 and earlier), Section 194H applies 5.00% (500 bps) and Section 194O applies
//     1.00% (100 bps). From FY 2024-25 onward (FinancialYear.Year >= 2024), the reduced 2.00% / 0.10% rates
//     apply; for pre-1-Oct-2024 H1 FY 2024-25 transactions, pass explicit rates to CalculateBaseTDS.
//   - Below threshold: ThresholdExceeded is false, TaxableBase and TDSAmount are zero,
//     EffectiveRateBps is 0, Section206AAApplied is false, and NetPayable equals Gross.
//   - Section 194Q (purchase of goods): TDS is computed strictly on the excess above ₹50,00,000
//     (min(PriorFYTotal+Gross-AnnualLimit, Gross)).
//   - Section 194I (rent) from FY 2025-26 onward: Finance Act 2025 / Income-tax Act 2025 Section 393(1)
//     replaced the ₹2,40,000 annual threshold with ₹50,000 per month or part of a month
//     (MonthlyAggregateLimit = ₹50,000, SinglePaymentLimit = ₹50,000 for backward compatibility,
//     AnnualAggregateLimit = ₹0). When PriorMonthTotal + Gross <= ₹50,000, no TDS applies. On the
//     payment that crosses ₹50,000 in a calendar month (PriorMonthTotal <= ₹50,000 and
//     PriorMonthTotal + Gross > ₹50,000), TaxableBase equals the full month aggregate
//     (PriorMonthTotal + Gross) to apply statutory monthly catch-up withholding. On subsequent
//     payments in the same month after the ₹50,000 threshold was already exceeded
//     (PriorMonthTotal > ₹50,000), TaxableBase equals Gross only. No annual catch-up applies.
//   - Section 194O (e-commerce): Per Section 194O(2) / Income Tax Act 2025 Section 393(1) Sl. No. 8(v),
//     the ₹5,00,000 annual exemption applies only when DeducteePAN is a valid Individual ('P') or HUF ('H')
//     PAN. For Companies, Firms, other entity types, or missing/invalid PAN, AnnualLimit is ₹0 and TDS
//     applies to every positive Gross amount from Rupee 1.
//   - Annual aggregate catch-up sections (194C, 194J, 194H, 194I pre-FY2025-26, 194R, 194O Individual/HUF):
//     On crossing AnnualAggregateLimit (PriorFYTotal <= AnnualAggregateLimit and
//     PriorFYTotal+Gross > AnnualAggregateLimit), TaxableBase equals the full cumulative FY
//     amount (PriorFYTotal + Gross) to apply statutory catch-up withholding. For Section 194C,
//     if earlier single payments exceeding ₹30,000 already had TDS deducted, subtract prior
//     deducted TDS when settling the catch-up debit. When AnnualAggregateLimit was already exceeded
//     earlier in the FY, or when only SinglePaymentLimit is exceeded without crossing
//     AnnualAggregateLimit, TaxableBase equals Gross.
//   - Section 206AA / Income Tax Act 2025 Section 397(2): When ThresholdExceeded is true and
//     DeducteePAN is missing or fails ValidatePAN, withholding escalates to Section206AA194OQRateBps
//     (5.00% = 500 bps) for Sections 194O and 194Q, and Section206AARateBps (20.00% = 2000 bps)
//     for all other sections.
//
// NetPayable always equals Gross - TDSAmount (preserving NetPayable + TDSAmount == GrossAmount).
// When a catch-up deduction on crossing a monthly or annual threshold exceeds Gross (or for in-kind
// Section 194R benefits), NetPayable is negative, representing the statutory TDS shortfall
// recoverable from the deductee.
func CalculateTDSWithAggregates(in TDSThresholdInput) (TDSThresholdBreakdown, error) {
	if in.Gross.Paise() < 0 || in.PriorFYTotal.Paise() < 0 || in.PriorMonthTotal.Paise() < 0 {
		return TDSThresholdBreakdown{}, ErrNegativeTDSAmount
	}
	if in.FinancialYear.Year <= 0 {
		return TDSThresholdBreakdown{}, ErrInvalidFinancialYear
	}

	spec, ok := lookupTDSSectionSpec(in.Section)
	if !ok {
		return TDSThresholdBreakdown{}, ErrUnsupportedTDSSection
	}

	grossPaise := in.Gross.Paise()
	priorFYPaise := in.PriorFYTotal.Paise()
	priorMonthPaise := in.PriorMonthTotal.Paise()
	if priorFYPaise > math.MaxInt64-grossPaise || priorMonthPaise > math.MaxInt64-grossPaise {
		return TDSThresholdBreakdown{}, ErrTDSAmountOverflow
	}
	cumulativeFYPaise := priorFYPaise + grossPaise
	cumulativeMonthPaise := priorMonthPaise + grossPaise

	rule := resolveEffectiveRule(in.Section, spec, in.DeducteePAN, in.FinancialYear)
	singleLimitPaise := rule.SinglePaymentLimit.Paise()
	monthlyLimitPaise := rule.MonthlyAggregateLimit.Paise()
	annualLimitPaise := rule.AnnualAggregateLimit.Paise()

	singleExceeded := singleLimitPaise > 0 && grossPaise > singleLimitPaise
	monthlyExceeded := grossPaise > 0 && monthlyLimitPaise > 0 && cumulativeMonthPaise > monthlyLimitPaise
	annualExceeded := grossPaise > 0 && annualLimitPaise > 0 && cumulativeFYPaise > annualLimitPaise
	noLimitTriggered := grossPaise > 0 && singleLimitPaise == 0 && monthlyLimitPaise == 0 && annualLimitPaise == 0

	baseRate := spec.baseRateBps(in.FinancialYear)
	breakdown := TDSThresholdBreakdown{
		GrossAmount:             in.Gross,
		PriorFYTotal:            in.PriorFYTotal,
		PriorMonthTotal:         in.PriorMonthTotal,
		CumulativeAmount:        NewMoney(cumulativeFYPaise),
		MonthlyCumulativeAmount: NewMoney(cumulativeMonthPaise),
		SingleLimit:             rule.SinglePaymentLimit,
		MonthlyLimit:            rule.MonthlyAggregateLimit,
		AnnualLimit:             rule.AnnualAggregateLimit,
		Section:                 in.Section,
		StatutoryCode:           rule.StatutoryCode,
		FinancialYear:           in.FinancialYear,
		BaseRateBps:             baseRate,
		NetPayable:              in.Gross,
	}

	if !singleExceeded && !monthlyExceeded && !annualExceeded && !noLimitTriggered {
		return breakdown, nil
	}

	effectiveRate := baseRate
	section206AA := false
	if ValidatePAN(in.DeducteePAN) != nil {
		effectiveRate = spec.noPANRateBps
		section206AA = true
	}

	taxableBasePaise := resolveThresholdTaxableBase(
		in.Section, grossPaise,
		priorFYPaise, cumulativeFYPaise, annualLimitPaise, annualExceeded,
		priorMonthPaise, cumulativeMonthPaise, monthlyLimitPaise, monthlyExceeded,
	)
	tdsPaise := mulDivBpsHalfUp(taxableBasePaise, effectiveRate)

	breakdown.TaxableBase = NewMoney(taxableBasePaise)
	breakdown.EffectiveRateBps = effectiveRate
	breakdown.Section206AAApplied = section206AA
	breakdown.ThresholdExceeded = true
	breakdown.TDSAmount = NewMoney(tdsPaise)
	breakdown.NetPayable = NewMoney(grossPaise - tdsPaise)

	return breakdown, nil
}

// CalculateTDSWithThreshold computes statutory Tax Deducted at Source (TDS) in exact integer paise
// after evaluating single-payment (or monthly) and annual aggregate exemption thresholds for the
// specified Indian FinancialYear.
//
// It delegates to CalculateTDSWithAggregates with a zero PriorMonthTotal. For split Section 194I
// rent payments in the same calendar month from FY 2025-26 onward, use CalculateTDSWithAggregates
// with PriorMonthTotal populated so split payments crossing ₹50,000/month trigger statutory monthly
// catch-up withholding while preserving NetPayable = Gross - TDSAmount.
func CalculateTDSWithThreshold(gross, priorFYTotal Money, section TDSSection, deducteePAN string, fy FinancialYear) (TDSThresholdBreakdown, error) {
	return CalculateTDSWithAggregates(TDSThresholdInput{
		Gross:         gross,
		PriorFYTotal:  priorFYTotal,
		Section:       section,
		DeducteePAN:   deducteePAN,
		FinancialYear: fy,
	})
}
