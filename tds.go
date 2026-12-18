package fintechin

import (
	"errors"
	"math"
	"strings"
	"time"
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
	// ErrNegativeTDSAmount indicates a payment or prior financial year total amount in paise is negative.
	ErrNegativeTDSAmount = errors.New("tds: gross payment amount cannot be negative")
	// ErrTDSAmountOverflow indicates that summing prior financial year total and gross payment overflows int64 paise.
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

// TDSThresholdBreakdown holds the deterministic integer-paise TDS calculation result
// evaluated against statutory single-payment, monthly aggregate, and annual aggregate
// exemption thresholds for a specific Indian FinancialYear.
type TDSThresholdBreakdown struct {
	GrossAmount         Money
	PriorFYTotal        Money
	CumulativeAmount    Money
	TaxableBase         Money
	SingleLimit         Money
	MonthlyLimit        Money
	AnnualLimit         Money
	Section             TDSSection
	StatutoryCode       string
	FinancialYear       FinancialYear
	BaseRateBps         int64
	EffectiveRateBps    int64
	Section206AAApplied bool
	ThresholdExceeded   bool
	TDSAmount           Money
	NetPayable          Money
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

func resolveThresholdTaxableBase(section TDSSection, grossPaise, priorPaise, cumulativePaise, annualLimitPaise int64, annualExceeded bool) int64 {
	switch {
	case section == TDSSection194QPurchase:
		return min(cumulativePaise-annualLimitPaise, grossPaise)
	case annualExceeded && priorPaise <= annualLimitPaise:
		return cumulativePaise
	default:
		return grossPaise
	}
}

// CalculateTDSWithThreshold computes statutory Tax Deducted at Source (TDS) in exact integer paise
// after evaluating single-payment (or monthly) and annual aggregate exemption thresholds for the
// specified Indian FinancialYear.
//
// Behavior by statutory rule:
//   - Input hygiene: Pass GST-exclusive taxable values as gross and priorFYTotal (per CBDT Circular
//     23/2017 and CBDT Circular 12/2022 Q5 for Section 194R). Returns ErrNegativeTDSAmount for
//     negative amounts, ErrInvalidFinancialYear for fy.Year <= 0, ErrUnsupportedTDSSection for
//     unrecognized sections, and ErrTDSAmountOverflow if priorFYTotal + gross overflows int64 paise.
//   - Zero gross payment: When gross is 0, no deduction is triggered regardless of priorFYTotal
//     (ThresholdExceeded is false, Section206AAApplied is false, EffectiveRateBps is 0, TDSAmount is 0).
//   - Historical rates (Finance (No. 2) Act, 2024 effective 1 October 2024): For fy.Year <= 2023
//     (FY 2023-24 and earlier), Section 194H applies 5.00% (500 bps) and Section 194O applies
//     1.00% (100 bps). From FY 2024-25 onward (fy.Year >= 2024), the reduced 2.00% / 0.10% rates
//     apply; for pre-1-Oct-2024 H1 FY 2024-25 transactions, pass explicit rates to CalculateBaseTDS.
//   - Below threshold: ThresholdExceeded is false, TaxableBase and TDSAmount are zero,
//     EffectiveRateBps is 0, Section206AAApplied is false, and NetPayable equals gross.
//   - Section 194Q (purchase of goods): TDS is computed strictly on the excess above ₹50,00,000
//     (min(priorFYTotal+gross-AnnualLimit, gross)).
//   - Section 194I (rent) from FY 2025-26 onward: Finance Act 2025 replaced the ₹2,40,000 annual
//     threshold with ₹50,000 per month or part of a month (MonthlyAggregateLimit = ₹50,000,
//     SinglePaymentLimit = ₹50,000 for backward compatibility, AnnualAggregateLimit = ₹0).
//     Pass the month's aggregate rent as gross; no annual catch-up applies.
//   - Section 194O (e-commerce): Per Section 194O(2) / Income Tax Act 2025 Section 393(1) Sl. No. 8(v),
//     the ₹5,00,000 annual exemption applies only when deducteePAN is a valid Individual ('P') or HUF ('H')
//     PAN. For Companies, Firms, other entity types, or missing/invalid PAN, AnnualLimit is ₹0 and TDS
//     applies to every positive gross amount from Rupee 1.
//   - Aggregate catch-up sections (194C, 194J, 194H, 194I pre-FY2025-26, 194R, 194O Individual/HUF):
//   - On crossing AnnualAggregateLimit (priorFYTotal <= AnnualAggregateLimit and
//     priorFYTotal+gross > AnnualAggregateLimit), TaxableBase equals the full cumulative FY
//     amount (priorFYTotal + gross) to apply statutory catch-up withholding. For Section 194C,
//     if earlier single payments exceeding ₹30,000 already had TDS deducted, subtract prior
//     deducted TDS when settling the catch-up debit.
//   - When AnnualAggregateLimit was already exceeded earlier in the FY, or when only
//     SinglePaymentLimit is exceeded without crossing AnnualAggregateLimit, TaxableBase
//     equals gross.
//   - Section 206AA / Income Tax Act 2025 Section 397(2): When ThresholdExceeded is true and
//     deducteePAN is missing or fails ValidatePAN, withholding escalates to Section206AA194OQRateBps
//     (5.00% = 500 bps) for Sections 194O and 194Q, and Section206AARateBps (20.00% = 2000 bps)
//     for all other sections.
//
// NetPayable always equals gross - TDSAmount (preserving NetPayable + TDSAmount == GrossAmount).
// When a catch-up deduction on crossing an annual threshold exceeds gross (or for in-kind Section 194R
// benefits), NetPayable is negative, representing the statutory TDS shortfall recoverable from the deductee.
func CalculateTDSWithThreshold(gross, priorFYTotal Money, section TDSSection, deducteePAN string, fy FinancialYear) (TDSThresholdBreakdown, error) {
	if gross.Paise() < 0 || priorFYTotal.Paise() < 0 {
		return TDSThresholdBreakdown{}, ErrNegativeTDSAmount
	}
	if fy.Year <= 0 {
		return TDSThresholdBreakdown{}, ErrInvalidFinancialYear
	}

	spec, ok := lookupTDSSectionSpec(section)
	if !ok {
		return TDSThresholdBreakdown{}, ErrUnsupportedTDSSection
	}

	grossPaise := gross.Paise()
	priorPaise := priorFYTotal.Paise()
	if priorPaise > math.MaxInt64-grossPaise {
		return TDSThresholdBreakdown{}, ErrTDSAmountOverflow
	}
	cumulativePaise := priorPaise + grossPaise

	rule := spec.thresholdRule(fy)
	if section == TDSSection194OECommerce {
		entity, err := EntityType(deducteePAN)
		if err != nil || (entity != EntityTypeIndividual && entity != EntityTypeHUF) {
			rule.AnnualAggregateLimit = NewMoney(0)
		}
	}

	periodLimitPaise := max(rule.SinglePaymentLimit.Paise(), rule.MonthlyAggregateLimit.Paise())
	annualLimitPaise := rule.AnnualAggregateLimit.Paise()

	periodExceeded := periodLimitPaise > 0 && grossPaise > periodLimitPaise
	annualExceeded := grossPaise > 0 && annualLimitPaise > 0 && cumulativePaise > annualLimitPaise
	noLimitTriggered := grossPaise > 0 && periodLimitPaise == 0 && annualLimitPaise == 0

	baseRate := spec.baseRateBps(fy)
	breakdown := TDSThresholdBreakdown{
		GrossAmount:      gross,
		PriorFYTotal:     priorFYTotal,
		CumulativeAmount: NewMoney(cumulativePaise),
		SingleLimit:      rule.SinglePaymentLimit,
		MonthlyLimit:     rule.MonthlyAggregateLimit,
		AnnualLimit:      rule.AnnualAggregateLimit,
		Section:          section,
		StatutoryCode:    rule.StatutoryCode,
		FinancialYear:    fy,
		BaseRateBps:      baseRate,
		NetPayable:       gross,
	}

	if !periodExceeded && !annualExceeded && !noLimitTriggered {
		return breakdown, nil
	}

	effectiveRate := baseRate
	section206AA := false
	if ValidatePAN(deducteePAN) != nil {
		effectiveRate = spec.noPANRateBps
		section206AA = true
	}

	taxableBasePaise := resolveThresholdTaxableBase(section, grossPaise, priorPaise, cumulativePaise, annualLimitPaise, annualExceeded)
	tdsPaise := mulDivBpsHalfUp(taxableBasePaise, effectiveRate)

	breakdown.TaxableBase = NewMoney(taxableBasePaise)
	breakdown.EffectiveRateBps = effectiveRate
	breakdown.Section206AAApplied = section206AA
	breakdown.ThresholdExceeded = true
	breakdown.TDSAmount = NewMoney(tdsPaise)
	breakdown.NetPayable = NewMoney(grossPaise - tdsPaise)

	return breakdown, nil
}

// DeducteeKind classifies the deductee for the purpose of selecting a TDS payment code.
// Only Section 194C distinguishes by kind (Individual/HUF vs all other persons); every other
// supported section is kind-independent and accepts any valid DeducteeKind (including the zero value).
type DeducteeKind string

const (
	// DeducteeKindUnspecified is the zero value; it is rejected for sections whose code depends on the deductee (Section 194C).
	DeducteeKindUnspecified DeducteeKind = ""
	// DeducteeKindIndividualHUF denotes an Individual or Hindu Undivided Family deductee.
	DeducteeKindIndividualHUF DeducteeKind = "INDIVIDUAL_HUF"
	// DeducteeKindOther denotes any deductee other than an Individual or HUF (company, firm, LLP, AOP, trust, ...).
	DeducteeKindOther DeducteeKind = "OTHER"
)

var (
	// ErrUnknownTDSPaymentSection indicates the section passed to TDSPaymentCode is not a supported TDS section.
	ErrUnknownTDSPaymentSection = errors.New("tds: unknown TDS section for payment code resolution")
	// ErrAmbiguousTDSSection indicates the section spans several payment codes (194J, 194I) and a
	// sub-clause such as "194J(a)" / "194J(b)" / "194I(a)" / "194I(b)" must be supplied.
	ErrAmbiguousTDSSection = errors.New("tds: ambiguous TDS section; supply the sub-clause, e.g. 194J(a) or 194J(b)")
	// ErrUnknownDeducteeKind indicates the DeducteeKind is not one of the declared constants.
	ErrUnknownDeducteeKind = errors.New("tds: unknown deductee kind")
	// ErrDeducteeKindRequired indicates the section's payment code depends on the deductee kind (Section 194C)
	// but DeducteeKindUnspecified was supplied.
	ErrDeducteeKindRequired = errors.New("tds: deductee kind is required for this section's payment code")
)

// TDSPaymentCodeResult is the resolved TDS payment code and statutory citation for a section, deductee
// kind and as-of date. Under the Income-tax Act, 2025 (as-of on or after 1 April 2026) PaymentCode is the
// full Section 393(1) code (e.g. "393(1)-1023") and ChallanCode its 4-digit Challan ITNS 281N / TRACES
// suffix (e.g. "1023"). Under the Income-tax Act, 1961 there is no numeric payment code: both are empty and
// the section label is the identifier.
type TDSPaymentCodeResult struct {
	Section      string
	DeducteeKind DeducteeKind
	Act          TaxActVersion
	PaymentCode  string
	ChallanCode  string
	Citation     string
}

type paymentCodeRoute struct {
	legacy    string
	ind       TDSSection
	other     TDSSection
	code194A  string
	taxRef    TaxRefKey
	ambiguous bool
	byKind    bool
}

const section194AInterestCode = "393(1)-1021"

var paymentCodeRoutes = map[string]paymentCodeRoute{
	"194A":    {legacy: "194A", code194A: section194AInterestCode},
	"194C":    {legacy: "194C", ind: TDSSection194CIndividual, other: TDSSection194COther, taxRef: TaxRefTDS194C, byKind: true},
	"194H":    {legacy: "194H", ind: TDSSection194HCommission, other: TDSSection194HCommission, taxRef: TaxRefTDS194H},
	"194I":    {legacy: "194I", taxRef: TaxRefTDS194I, ambiguous: true},
	"194I(A)": {legacy: "194I(a)", ind: TDSSection194IPlant, other: TDSSection194IPlant, taxRef: TaxRefTDS194I},
	"194I(B)": {legacy: "194I(b)", ind: TDSSection194ILandBuilding, other: TDSSection194ILandBuilding, taxRef: TaxRefTDS194I},
	"194J":    {legacy: "194J", taxRef: TaxRefTDS194J, ambiguous: true},
	"194J(A)": {legacy: "194J(a)", ind: TDSSection194JTechnical, other: TDSSection194JTechnical, taxRef: TaxRefTDS194J},
	"194J(B)": {legacy: "194J(b)", ind: TDSSection194JProfessional, other: TDSSection194JProfessional, taxRef: TaxRefTDS194J},
	"194O":    {legacy: "194O", ind: TDSSection194OECommerce, other: TDSSection194OECommerce, taxRef: TaxRefTDS194O},
	"194Q":    {legacy: "194Q", ind: TDSSection194QPurchase, other: TDSSection194QPurchase, taxRef: TaxRefTDS194Q},
	"194R":    {legacy: "194R", ind: TDSSection194RBenefit, other: TDSSection194RBenefit, taxRef: TaxRefTDS194R},
}

// DeducteeKindFromPAN derives the DeducteeKind from the 4th (entity) character of a valid PAN:
// Individual ('P') and HUF ('H') map to DeducteeKindIndividualHUF, every other entity to DeducteeKindOther.
// It returns the underlying PAN validation error for malformed PANs.
func DeducteeKindFromPAN(pan string) (DeducteeKind, error) {
	entity, err := EntityType(pan)
	if err != nil {
		return DeducteeKindUnspecified, err
	}
	if entity == EntityTypeIndividual || entity == EntityTypeHUF {
		return DeducteeKindIndividualHUF, nil
	}
	return DeducteeKindOther, nil
}

// TDSPaymentCode resolves the TDS payment code and statutory citation for a TDS section (e.g. "194C",
// "194J(b)", "194R", "194A"; case-insensitive, whitespace ignored), the deductee kind and the as-of date,
// so consumers never hand-code "393(1)-xxxx" values. On or after 1 April 2026 (ActiveTaxAct == TaxAct2025)
// it returns the Section 393(1) payment code (194C Individual/HUF 393(1)-1023, Others 393(1)-1024,
// 194A interest 393(1)-1021, ...). Before that date it returns TaxAct1961 with empty code fields and a
// Section label citation.
//
// Errors (use errors.Is): ErrUnknownTDSPaymentSection, ErrUnknownDeducteeKind, ErrAmbiguousTDSSection
// (bare "194J" or "194I"), ErrDeducteeKindRequired (194C with DeducteeKindUnspecified). It never panics.
func TDSPaymentCode(section string, kind DeducteeKind, asOf time.Time) (TDSPaymentCodeResult, error) {
	route, ok := paymentCodeRoutes[normalizeTDSSectionLabel(section)]
	if !ok {
		return TDSPaymentCodeResult{}, ErrUnknownTDSPaymentSection
	}
	if kind != DeducteeKindUnspecified && kind != DeducteeKindIndividualHUF && kind != DeducteeKindOther {
		return TDSPaymentCodeResult{}, ErrUnknownDeducteeKind
	}
	if route.ambiguous {
		return TDSPaymentCodeResult{}, ErrAmbiguousTDSSection
	}
	if route.byKind && kind == DeducteeKindUnspecified {
		return TDSPaymentCodeResult{}, ErrDeducteeKindRequired
	}

	res := TDSPaymentCodeResult{Section: route.legacy, DeducteeKind: kind, Act: ActiveTaxAct(asOf)}
	if res.Act == TaxAct1961 {
		res.Citation = "Section " + route.legacy + ", Income-tax Act, 1961"
		return res, nil
	}

	code := route.code194A
	if code == "" {
		spec := tdsSectionSpecs[route.other]
		if kind == DeducteeKindIndividualHUF {
			spec = tdsSectionSpecs[route.ind]
		}
		code = spec.ita2025Code
	}
	res.PaymentCode = code
	res.ChallanCode = code[strings.IndexByte(code, '-')+1:]

	label := "Section 393 (" + route.legacy + " of the 1961 Act)"
	if ref, err := ResolveTaxReference(route.taxRef, asOf); err == nil {
		label = ref.DualLabel
	}
	res.Citation = label + ", Income-tax Act, 2025, payment code " + code
	return res, nil
}

func normalizeTDSSectionLabel(section string) string {
	return strings.ToUpper(strings.Join(strings.Fields(section), ""))
}
