package fintechin

import "math"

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
// PriorFYTotal is the aggregate amount credited or paid earlier in the same Indian financial year
// (including earlier payments in the current calendar month); it may be left zero when only
// evaluating Section 194I monthly rent from FY 2025-26 onward.
//
// For Section 194I from FY 2025-26 onward (Finance Act 2025 / Income-tax Act 2025 Section 393(1)
// Table Sl. No. 2(ii)), set PriorMonthTotal to the aggregate rent credited or paid to the same
// deductee earlier in the same calendar month under the same rate class. Note: statutorily, the
// ₹50,000/month exemption applies to combined rent across both Section 194I(a) (plant/machinery,
// 2%) and Section 194I(b) (land/building/furniture, 10%) paid to the same landlord, while each
// asset class is taxed at its own rate; when a single landlord receives both 2% and 10% rent in
// the same calendar month, check combined monthly rent against MonthlyAggregateLimit and compute
// each asset class's withholding separately at its own rate via CalculateTDS or CalculateBaseTDS.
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
//
// CumulativeAmount always equals PriorFYTotal + Gross and MonthlyCumulativeAmount always equals
// PriorMonthTotal + Gross. Callers requiring an accurate FY running total alongside monthly rent
// should populate both PriorFYTotal and PriorMonthTotal on TDSThresholdInput.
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
// have a ₹0 threshold (enforced automatically in CalculateTDSWithThreshold and
// CalculateTDSWithAggregates).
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

type tdsThresholdEval struct {
	section           TDSSection
	grossPaise        int64
	priorFYPaise      int64
	cumFYPaise        int64
	annualLimitPaise  int64
	annualExceeded    bool
	priorMonthPaise   int64
	cumMonthPaise     int64
	monthlyLimitPaise int64
	monthlyExceeded   bool
}

func (e tdsThresholdEval) taxableBasePaise() int64 {
	switch {
	case e.section == TDSSection194QPurchase:
		return min(e.cumFYPaise-e.annualLimitPaise, e.grossPaise)
	case e.monthlyExceeded && e.priorMonthPaise <= e.monthlyLimitPaise:
		return e.cumMonthPaise
	case e.annualExceeded && e.priorFYPaise <= e.annualLimitPaise:
		return e.cumFYPaise
	default:
		return e.grossPaise
	}
}

func validateTDSThresholdInput(in TDSThresholdInput) (spec tdsSectionSpec, cumFYPaise, cumMonthPaise int64, err error) {
	grossPaise := in.Gross.Paise()
	priorFYPaise := in.PriorFYTotal.Paise()
	priorMonthPaise := in.PriorMonthTotal.Paise()
	if grossPaise < 0 || priorFYPaise < 0 || priorMonthPaise < 0 {
		return tdsSectionSpec{}, 0, 0, ErrNegativeTDSAmount
	}
	if in.FinancialYear.Year <= 0 {
		return tdsSectionSpec{}, 0, 0, ErrInvalidFinancialYear
	}
	spec, ok := lookupTDSSectionSpec(in.Section)
	if !ok {
		return tdsSectionSpec{}, 0, 0, ErrUnsupportedTDSSection
	}
	if priorFYPaise > math.MaxInt64-grossPaise || priorMonthPaise > math.MaxInt64-grossPaise {
		return tdsSectionSpec{}, 0, 0, ErrTDSAmountOverflow
	}
	return spec, priorFYPaise + grossPaise, priorMonthPaise + grossPaise, nil
}

// CalculateTDSWithAggregates computes statutory Tax Deducted at Source (TDS) in exact integer paise
// after evaluating single-payment, monthly aggregate (Section 194I w.e.f. FY 2025-26), and annual
// aggregate exemption thresholds for the specified Indian FinancialYear with zero heap allocations
// (0 allocs/op).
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
//     Table Sl. No. 2(ii) replaced the ₹2,40,000 annual threshold with ₹50,000 per month or part of a
//     month (MonthlyAggregateLimit = ₹50,000, SinglePaymentLimit = ₹50,000 for backward compatibility,
//     AnnualAggregateLimit = ₹0). When PriorMonthTotal + Gross <= ₹50,000, no TDS applies. On the
//     payment that crosses ₹50,000 in a calendar month (PriorMonthTotal <= ₹50,000 and
//     PriorMonthTotal + Gross > ₹50,000), TaxableBase equals the full month aggregate
//     (PriorMonthTotal + Gross) to apply statutory monthly catch-up withholding. On subsequent
//     payments in the same month after the ₹50,000 threshold was already exceeded
//     (PriorMonthTotal > ₹50,000), TaxableBase equals Gross only. No annual catch-up applies.
//     If the same landlord receives both 194I(a) (2%) and 194I(b) (10%) rent in the same month, test
//     the combined rent against ₹50,000 and compute each asset class's TDS at its own rate via
//     CalculateTDS or CalculateBaseTDS so mixed-rate prior rent is not over- or under-withheld.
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
	spec, cumFYPaise, cumMonthPaise, err := validateTDSThresholdInput(in)
	if err != nil {
		return TDSThresholdBreakdown{}, err
	}

	grossPaise := in.Gross.Paise()
	rule := resolveEffectiveRule(in.Section, spec, in.DeducteePAN, in.FinancialYear)
	singleLimitPaise := rule.SinglePaymentLimit.Paise()
	monthlyLimitPaise := rule.MonthlyAggregateLimit.Paise()
	annualLimitPaise := rule.AnnualAggregateLimit.Paise()

	singleExceeded := singleLimitPaise > 0 && grossPaise > singleLimitPaise
	monthlyExceeded := grossPaise > 0 && monthlyLimitPaise > 0 && cumMonthPaise > monthlyLimitPaise
	annualExceeded := grossPaise > 0 && annualLimitPaise > 0 && cumFYPaise > annualLimitPaise
	noLimitTriggered := grossPaise > 0 && singleLimitPaise == 0 && monthlyLimitPaise == 0 && annualLimitPaise == 0

	baseRate := spec.baseRateBps(in.FinancialYear)
	breakdown := TDSThresholdBreakdown{
		GrossAmount:             in.Gross,
		PriorFYTotal:            in.PriorFYTotal,
		PriorMonthTotal:         in.PriorMonthTotal,
		CumulativeAmount:        NewMoney(cumFYPaise),
		MonthlyCumulativeAmount: NewMoney(cumMonthPaise),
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

	eval := tdsThresholdEval{
		section:           in.Section,
		grossPaise:        grossPaise,
		priorFYPaise:      in.PriorFYTotal.Paise(),
		cumFYPaise:        cumFYPaise,
		annualLimitPaise:  annualLimitPaise,
		annualExceeded:    annualExceeded,
		priorMonthPaise:   in.PriorMonthTotal.Paise(),
		cumMonthPaise:     cumMonthPaise,
		monthlyLimitPaise: monthlyLimitPaise,
		monthlyExceeded:   monthlyExceeded,
	}
	taxableBasePaise := eval.taxableBasePaise()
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
