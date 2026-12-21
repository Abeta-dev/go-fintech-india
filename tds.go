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
// Only bare Section 194C distinguishes by kind (Individual/HUF vs all other persons); pre-qualified
// aliases ("194C_IND", "194C_OTH") pin their respective kind, and every other supported section is
// kind-independent and accepts any valid DeducteeKind (including DeducteeKindUnspecified).
type DeducteeKind string

const (
	// DeducteeKindUnspecified is the zero value; it is rejected for sections whose code depends on the deductee (bare Section 194C).
	DeducteeKindUnspecified DeducteeKind = ""
	// DeducteeKindIndividualHUF denotes an Individual or Hindu Undivided Family deductee.
	DeducteeKindIndividualHUF DeducteeKind = "INDIVIDUAL_HUF"
	// DeducteeKindOther denotes any deductee other than an Individual or HUF (company, firm, LLP, AOP, trust, ...).
	DeducteeKindOther DeducteeKind = "OTHER"
)

func (k DeducteeKind) isValid() bool {
	return k == DeducteeKindUnspecified || k == DeducteeKindIndividualHUF || k == DeducteeKindOther
}

var (
	// ErrUnknownTDSPaymentSection indicates the section passed to TDSPaymentCode is not a supported TDS section.
	ErrUnknownTDSPaymentSection = errors.New("tds: unknown TDS section for payment code resolution")
	// ErrAmbiguousTDSSection indicates the section spans several payment codes (194A, 194I, 194J) and a
	// sub-clause such as "194A(BANK_SENIOR)" / "194A(BANK)" / "194A(OTHER)", "194I(a)" / "194I(b)", or
	// "194J(a)" / "194J(b)" / "194J(ba)" must be supplied.
	ErrAmbiguousTDSSection = errors.New("tds: ambiguous TDS section; supply a sub-clause (e.g. 194A(OTHER), 194I(b), 194J(b))")
	// ErrUnknownDeducteeKind indicates the DeducteeKind is not one of the declared constants.
	ErrUnknownDeducteeKind = errors.New("tds: unknown deductee kind")
	// ErrDeducteeKindRequired indicates the section's payment code depends on the deductee kind (bare Section 194C)
	// but DeducteeKindUnspecified was supplied.
	ErrDeducteeKindRequired = errors.New("tds: deductee kind is required for this section's payment code")
	// ErrConflictingDeducteeKind indicates a pre-qualified section alias (such as "194C_IND" or "194C_OTH")
	// was paired with a conflicting non-empty DeducteeKind.
	ErrConflictingDeducteeKind = errors.New("tds: deductee kind conflicts with pre-qualified section")
	// ErrInvalidDate indicates a required calendar date (asOf) is missing (zero time.Time).
	ErrInvalidDate = errors.New("tds: date is required")
)

// TDSPaymentCodeResult is the resolved TDS payment code and statutory citation for a section, deductee
// kind, and as-of calendar date. Under the Income-tax Act, 2025 (as-of on or after 1 April 2026) PaymentCode
// is the full Section 393(1) code (e.g. "393(1)-1023") and ChallanCode its 4-digit Challan ITNS 281N / TRACES
// suffix (e.g. "1023"). Under the Income-tax Act, 1961 (pre-1 April 2026), Challan ITNS 281 identifies
// deductions by the section label itself, so PaymentCode and ChallanCode are empty strings.
type TDSPaymentCodeResult struct {
	Section      string
	DeducteeKind DeducteeKind
	Act          TaxActVersion
	PaymentCode  string
	ChallanCode  string
	Citation     string
}

type paymentCodeSpec struct {
	paymentCode  string
	challanCode  string
	citation2025 string
}

type paymentCodeRoute struct {
	canonical    string
	citation1961 string
	taxRef       TaxRefKey
	direct       paymentCodeSpec
	ind          paymentCodeSpec
	directSec    TDSSection
	indSec       TDSSection
	impliedKind  DeducteeKind
	ambiguous    bool
	byKind       bool
}

type paymentCodeDef struct {
	aliases     []string
	canonical   string
	taxRef      TaxRefKey
	directSec   TDSSection
	indSec      TDSSection
	directCode  string
	impliedKind DeducteeKind
	ambiguous   bool
	byKind      bool
}

func newPaymentCodeSpec(canonical, code string) paymentCodeSpec {
	_, challan, _ := strings.Cut(code, "-")
	return paymentCodeSpec{
		paymentCode:  code,
		challanCode:  challan,
		citation2025: "Section 393(1) (" + canonical + " of the 1961 Act), Income-tax Act, 2025, payment code " + code,
	}
}

func buildPaymentCodeRoutes() map[string]paymentCodeRoute {
	defs := []paymentCodeDef{
		{aliases: []string{"194A"}, canonical: "194A", taxRef: TaxRefTDS194A, ambiguous: true},
		{aliases: []string{"194A(BANK_SENIOR)", "194A_BANK_SENIOR"}, canonical: "194A(BANK_SENIOR)", taxRef: TaxRefTDS194A, directCode: "393(1)-1020"},
		{aliases: []string{"194A(BANK)", "194A_BANK"}, canonical: "194A(BANK)", taxRef: TaxRefTDS194A, directCode: "393(1)-1021"},
		{aliases: []string{"194A(OTHER)", "194A_OTHER"}, canonical: "194A(OTHER)", taxRef: TaxRefTDS194A, directCode: "393(1)-1022"},
		{aliases: []string{"194C"}, canonical: "194C", taxRef: TaxRefTDS194C, indSec: TDSSection194CIndividual, directSec: TDSSection194COther, byKind: true},
		{aliases: []string{"194C_IND"}, canonical: "194C", taxRef: TaxRefTDS194C, directSec: TDSSection194CIndividual, impliedKind: DeducteeKindIndividualHUF},
		{aliases: []string{"194C_OTH"}, canonical: "194C", taxRef: TaxRefTDS194C, directSec: TDSSection194COther, impliedKind: DeducteeKindOther},
		{aliases: []string{"194H"}, canonical: "194H", taxRef: TaxRefTDS194H, directSec: TDSSection194HCommission},
		{aliases: []string{"194I"}, canonical: "194I", taxRef: TaxRefTDS194I, ambiguous: true},
		{aliases: []string{"194I(A)", "194I_PLANT"}, canonical: "194I(a)", taxRef: TaxRefTDS194I, directSec: TDSSection194IPlant},
		{aliases: []string{"194I(B)", "194I_LAND"}, canonical: "194I(b)", taxRef: TaxRefTDS194I, directSec: TDSSection194ILandBuilding},
		{aliases: []string{"194J"}, canonical: "194J", taxRef: TaxRefTDS194J, ambiguous: true},
		{aliases: []string{"194J(A)", "194J_TECH"}, canonical: "194J(a)", taxRef: TaxRefTDS194J, directSec: TDSSection194JTechnical},
		{aliases: []string{"194J(B)", "194J_PROF"}, canonical: "194J(b)", taxRef: TaxRefTDS194J, directSec: TDSSection194JProfessional},
		{aliases: []string{"194J(BA)", "194J(DIRECTOR)", "194J_DIRECTOR"}, canonical: "194J(ba)", taxRef: TaxRefTDS194J, directCode: "393(1)-1028"},
		{aliases: []string{"194O"}, canonical: "194O", taxRef: TaxRefTDS194O, directSec: TDSSection194OECommerce},
		{aliases: []string{"194Q"}, canonical: "194Q", taxRef: TaxRefTDS194Q, directSec: TDSSection194QPurchase},
		{aliases: []string{"194R"}, canonical: "194R", taxRef: TaxRefTDS194R, directSec: TDSSection194RBenefit},
		{aliases: []string{"194R(INKIND)", "194R_INKIND"}, canonical: "194R(INKIND)", taxRef: TaxRefTDS194R, directCode: "393(1)-1034"},
	}

	routes := make(map[string]paymentCodeRoute, 32)
	for _, d := range defs {
		r := paymentCodeRoute{
			canonical:    d.canonical,
			citation1961: "Section " + d.canonical + ", Income-tax Act, 1961",
			taxRef:       d.taxRef,
			directSec:    d.directSec,
			indSec:       d.indSec,
			impliedKind:  d.impliedKind,
			ambiguous:    d.ambiguous,
			byKind:       d.byKind,
		}
		if !d.ambiguous {
			code := d.directCode
			if code == "" {
				code = tdsSectionSpecs[d.directSec].ita2025Code
			}
			r.direct = newPaymentCodeSpec(d.canonical, code)
			if d.byKind {
				r.ind = newPaymentCodeSpec(d.canonical, tdsSectionSpecs[d.indSec].ita2025Code)
			}
		}
		for _, alias := range d.aliases {
			routes[strings.ReplaceAll(alias, "_", "")] = r
		}
	}
	return routes
}

var paymentCodeRoutes = buildPaymentCodeRoutes()

func lookupPaymentCodeRoute(section string) (paymentCodeRoute, bool) {
	var buf [32]byte
	n := 0
	for i := 0; i < len(section); i++ {
		c := section[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v' || c == '-' || c == '_' {
			continue
		}
		if n >= len(buf) {
			return paymentCodeRoute{}, false
		}
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		buf[n] = c
		n++
	}
	route, ok := paymentCodeRoutes[string(buf[:n])]
	return route, ok
}

// DeducteeKindFromPAN derives the DeducteeKind from the 4th (entity) character of a valid PAN:
// Individual ('P') and HUF ('H') map to DeducteeKindIndividualHUF, every other valid ITD entity
// code ('A', 'B', 'C', 'F', 'G', 'J', 'L', 'T') maps to DeducteeKindOther.
// It returns the underlying PAN validation error (including ErrInvalidPANEntityType) for malformed
// or unrecognized-entity PANs with zero heap allocations.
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

// TDSPaymentCode resolves the TDS payment code and statutory citation for a section label,
// deductee kind, and as-of date with zero heap allocations (0 allocs/op).
//
// Input normalization is case-insensitive and ignores ASCII whitespace, '-', and '_', accepting
// statutory labels ("194C", "194A(BANK_SENIOR)", "194A(BANK-SENIOR)", "194A(BANK)", "194A(OTHER)",
// "194I(a)/(b)", "194J(a)/(b)/(ba)/(DIRECTOR)", "194H", "194O", "194Q", "194R", "194R(INKIND)")
// and TDSSection constants ("194C_IND", "194C_OTH", "194I_PLANT", "194I_LAND", "194J_TECH", "194J_PROF").
//
// Date semantics: asOf must be non-zero (zero time fails closed with ErrInvalidDate) and is evaluated
// in its own timezone via ActiveTaxAct(asOf); use TDSPaymentCodeIST for UTC server timestamps needing
// India's midnight 1 April 2026 boundary. On/after 1 April 2026 returns the Section 393(1) Challan
// ITNS 281N / TRACES payment code; earlier dates return ITA 1961 citations with empty numeric codes.
//
// Errors (use errors.Is): ErrInvalidDate, ErrUnknownTDSPaymentSection, ErrUnknownDeducteeKind,
// ErrAmbiguousTDSSection (bare 194A/194I/194J), ErrDeducteeKindRequired (bare 194C without kind),
// and ErrConflictingDeducteeKind (e.g. "194C_IND" with DeducteeKindOther).
func TDSPaymentCode(section string, kind DeducteeKind, asOf time.Time) (TDSPaymentCodeResult, error) {
	if asOf.IsZero() {
		return TDSPaymentCodeResult{}, ErrInvalidDate
	}
	route, ok := lookupPaymentCodeRoute(section)
	if !ok {
		return TDSPaymentCodeResult{}, ErrUnknownTDSPaymentSection
	}
	if !kind.isValid() {
		return TDSPaymentCodeResult{}, ErrUnknownDeducteeKind
	}
	if route.ambiguous {
		return TDSPaymentCodeResult{}, ErrAmbiguousTDSSection
	}
	if route.byKind && kind == DeducteeKindUnspecified {
		return TDSPaymentCodeResult{}, ErrDeducteeKindRequired
	}
	if route.impliedKind != DeducteeKindUnspecified {
		if kind != DeducteeKindUnspecified && kind != route.impliedKind {
			return TDSPaymentCodeResult{}, ErrConflictingDeducteeKind
		}
		kind = route.impliedKind
	}

	res := TDSPaymentCodeResult{
		Section:      route.canonical,
		DeducteeKind: kind,
		Act:          ActiveTaxAct(asOf),
	}
	if res.Act == TaxAct1961 {
		res.Citation = route.citation1961
		return res, nil
	}

	spec := route.direct
	if route.byKind && kind == DeducteeKindIndividualHUF {
		spec = route.ind
	}
	res.PaymentCode = spec.paymentCode
	res.ChallanCode = spec.challanCode
	res.Citation = spec.citation2025
	return res, nil
}

// TDSPaymentCodeIST resolves the TDS payment code and statutory citation after converting asOf
// to India Standard Time (IST, UTC+05:30), ensuring UTC timestamps align with India's midnight
// 1 April 2026 statutory commencement boundary with zero heap allocations (0 allocs/op).
func TDSPaymentCodeIST(section string, kind DeducteeKind, asOf time.Time) (TDSPaymentCodeResult, error) {
	return TDSPaymentCode(section, kind, asOf.In(istLocation))
}
