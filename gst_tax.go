package fintechin

import (
	"errors"
	"math"
)

// SupplyType represents whether a GST supply is Intra-State (CGST + SGST) or Inter-State (IGST).
type SupplyType string

const (
	// SupplyIntraState indicates seller and buyer are in the same Indian State/UT (CGST + SGST).
	SupplyIntraState SupplyType = "INTRA_STATE"
	// SupplyInterState indicates seller and buyer are in different Indian States/UTs (IGST).
	SupplyInterState SupplyType = "INTER_STATE"
)

// Standard Indian GST tax rate slabs expressed in basis points (100 bps = 1.00%).
// Per the 56th GST Council ("GST 2.0", effective 22 September 2025), the rationalized slab
// structure centers on 0%, 5%, 18%, and 40% (luxury/demerit goods), alongside special
// bullion/gem slabs (0.25%, 3%). GSTSlab12 and GSTSlab28 are retained as pre-22-Sep-2025
// legacy slabs for historical invoicing, credit notes, and statutory reconciliation.
const (
	GSTSlab0   int64 = 0    // 0.00% exempt / nil-rated supplies
	GSTSlab025 int64 = 25   // 0.25% rough diamonds & precious stones
	GSTSlab3   int64 = 300  // 3.00% gold, silver, bullion & jewellery
	GSTSlab5   int64 = 500  // 5.00% essential goods & services
	GSTSlab12  int64 = 1200 // 12.00% pre-22-Sep-2025 legacy standard lower slab
	GSTSlab18  int64 = 1800 // 18.00% standard general slab
	GSTSlab28  int64 = 2800 // 28.00% pre-22-Sep-2025 legacy luxury / sin goods slab
	GSTSlab40  int64 = 4000 // 40.00% luxury / demerit slab (56th GST Council "GST 2.0", w.e.f. 22 Sep 2025)
)

const gstCentreJurisdictionCode = "99"

var (
	// ErrInvalidGSTRate indicates the GST rate in basis points is outside [0, 10000].
	ErrInvalidGSTRate = errors.New("gst: rate in basis points must be between 0 and 10000")
	// ErrNegativeTaxableAmount indicates the taxable or gross inclusive amount in paise is negative.
	ErrNegativeTaxableAmount = errors.New("gst: taxable amount cannot be negative")
	// ErrGSTAmountOverflow indicates that summing taxable amount and GST overflows int64 paise.
	ErrGSTAmountOverflow = errors.New("gst: total invoice amount overflows int64 paise")
)

// GSTBreakdown holds the deterministic integer-paise GST tax split (CGST + SGST or IGST)
// and total invoice amount for a supply.
type GSTBreakdown struct {
	TaxableAmount      Money
	RateBps            int64
	SellerStateCode    string
	BuyerStateCode     string
	SupplyType         SupplyType
	CGST               Money
	SGST               Money
	IGST               Money
	TotalTax           Money
	TotalInvoiceAmount Money
}

// IsValidGSTStateCode reports whether code is a recognized 2-digit Indian GST State or Union Territory code (01-38, 97, 99).
func IsValidGSTStateCode(code string) bool {
	_, ok := gstStateCodes[code]
	return ok
}

// CalculateGSTAmount computes the deterministic GST tax amount in exact integer paise
// from a GST-exclusive taxable Money amount and a tax rate in basis points (e.g. GSTSlab18 = 1800)
// without requiring seller/buyer GSTINs or state codes.
//
// Uses overflow-safe round-half-up arithmetic across the full [0, math.MaxInt64] paise range
// with zero heap allocations.
func CalculateGSTAmount(taxable Money, rateBps int64) (Money, error) {
	if taxable.Paise() < 0 {
		return Money{}, ErrNegativeTaxableAmount
	}
	if rateBps < 0 || rateBps > bpsDenominator {
		return Money{}, ErrInvalidGSTRate
	}
	return NewMoney(mulDivBpsHalfUp(taxable.Paise(), rateBps)), nil
}

// CalculateTaxableFromInclusive extracts the GST-exclusive taxable value and GST tax component
// from a GST-inclusive gross Money amount in exact integer paise per CGST Rule 35:
//
//	gst = round_half_up(gross * rateBps / (10000 + rateBps)), taxable = gross - gst.
//
// Uses overflow-safe quotient-remainder arithmetic across the full [0, math.MaxInt64] paise range,
// executes with zero heap allocations, and guarantees exact conservation (taxable + gst == gross).
func CalculateTaxableFromInclusive(gross Money, rateBps int64) (taxable Money, gst Money, err error) {
	if gross.Paise() < 0 {
		return Money{}, Money{}, ErrNegativeTaxableAmount
	}
	if rateBps < 0 || rateBps > bpsDenominator {
		return Money{}, Money{}, ErrInvalidGSTRate
	}

	grossPaise := gross.Paise()
	gstPaise := mulDivHalfUp(grossPaise, rateBps, bpsDenominator+rateBps)
	return NewMoney(grossPaise - gstPaise), NewMoney(gstPaise), nil
}

// RoundToNearestRupee rounds a Money amount to the nearest whole rupee (multiple of 100 paise)
// per Section 170 of the CGST Act, 2017: fractional parts of 50 paise or more round away from
// zero to the next whole rupee, while parts strictly below 50 paise are truncated toward zero.
// Overflow-safe across the full [math.MinInt64, math.MaxInt64] paise range with zero allocations.
func RoundToNearestRupee(m Money) Money {
	p := m.Paise()
	rupees := p / 100
	rem := p % 100
	if rem >= 50 {
		rupees++
	} else if rem <= -50 {
		rupees--
	}
	return NewMoney(rupees * 100)
}

// isIntraStateSupply reports whether a supply is taxed as CGST + SGST: same state, and not the
// Centre Jurisdiction code, which is always IGST.
func isIntraStateSupply(sellerStateCode, buyerStateCode string) bool {
	return sellerStateCode == buyerStateCode && sellerStateCode != gstCentreJurisdictionCode
}

func buildGSTBreakdown(taxable, totalTax, totalInvoice Money, rateBps int64, sellerStateCode, buyerStateCode string) GSTBreakdown {
	var (
		supplyType SupplyType
		cgstPaise  int64
		sgstPaise  int64
		igstPaise  int64
	)

	totalTaxPaise := totalTax.Paise()
	if isIntraStateSupply(sellerStateCode, buyerStateCode) {
		supplyType = SupplyIntraState
		cgstPaise = totalTaxPaise / 2
		sgstPaise = totalTaxPaise - cgstPaise
	} else {
		supplyType = SupplyInterState
		igstPaise = totalTaxPaise
	}

	return GSTBreakdown{
		TaxableAmount:      taxable,
		RateBps:            rateBps,
		SellerStateCode:    sellerStateCode,
		BuyerStateCode:     buyerStateCode,
		SupplyType:         supplyType,
		CGST:               NewMoney(cgstPaise),
		SGST:               NewMoney(sgstPaise),
		IGST:               NewMoney(igstPaise),
		TotalTax:           totalTax,
		TotalInvoiceAmount: totalInvoice,
	}
}

func validateGSTINPair(sellerGSTIN, buyerGSTIN string) error {
	if err := ValidateGSTIN(sellerGSTIN); err != nil {
		return err
	}
	return ValidateGSTIN(buyerGSTIN)
}

// CalculateGSTByState computes the GST tax breakdown (CGST + SGST for intra-state or IGST for inter-state)
// from a taxable Money amount, a tax rate in basis points (e.g. GSTSlab18 = 1800 for 18%),
// and 2-digit seller and buyer Indian GST state codes.
//
// Centre Jurisdiction ("99") supplies are always treated as inter-state (SupplyInterState / IGST),
// including when both sellerStateCode and buyerStateCode are "99".
//
// Uses overflow-safe round-half-up arithmetic (returning ErrGSTAmountOverflow if TaxableAmount + TotalTax
// would overflow int64 paise). In intra-state supplies CGST and SGST are each computed on the taxable
// value at half the rate and rounded separately, so the two heads are always equal and
// TotalTax == CGST + SGST (which can be one paisa more than rounding the full rate once).
func validateGSTInputs(amount Money, rateBps int64, sellerStateCode, buyerStateCode string) error {
	if amount.Paise() < 0 {
		return ErrNegativeTaxableAmount
	}
	if rateBps < 0 || rateBps > bpsDenominator {
		return ErrInvalidGSTRate
	}
	if !IsValidGSTStateCode(sellerStateCode) || !IsValidGSTStateCode(buyerStateCode) {
		return ErrInvalidStateCode
	}
	return nil
}

func CalculateGSTByState(taxable Money, rateBps int64, sellerStateCode, buyerStateCode string) (GSTBreakdown, error) {
	if err := validateGSTInputs(taxable, rateBps, sellerStateCode, buyerStateCode); err != nil {
		return GSTBreakdown{}, err
	}
	var totalTax Money
	if isIntraStateSupply(sellerStateCode, buyerStateCode) {
		head := mulDivHalfUp(taxable.Paise(), rateBps, 2*bpsDenominator)
		if head > math.MaxInt64/2 {
			return GSTBreakdown{}, ErrGSTAmountOverflow
		}
		totalTax = NewMoney(2 * head)
	} else {
		totalTax = NewMoney(mulDivBpsHalfUp(taxable.Paise(), rateBps))
	}
	if taxable.Paise() > math.MaxInt64-totalTax.Paise() {
		return GSTBreakdown{}, ErrGSTAmountOverflow
	}
	return buildGSTBreakdown(taxable, totalTax, NewMoney(taxable.Paise()+totalTax.Paise()), rateBps, sellerStateCode, buyerStateCode), nil
}

// CalculateGSTFromInclusiveByState computes the GST tax breakdown (CGST + SGST for intra-state
// or IGST for inter-state) from a GST-inclusive gross Money amount, a tax rate in basis points
// (e.g. GSTSlab18 = 1800 for 18%), and 2-digit seller and buyer Indian GST state codes.
//
// Centre Jurisdiction ("99") supplies are always treated as inter-state (SupplyInterState / IGST),
// including when both sellerStateCode and buyerStateCode are "99".
//
// Extracts the GST-exclusive taxable value and total GST per CGST Rule 35 via
// CalculateTaxableFromInclusive. In intra-state supplies each of CGST and SGST is extracted at half
// the rate and rounded separately (so the heads are equal) and the taxable value absorbs the
// difference, keeping TaxableAmount + TotalTax == TotalInvoiceAmount == gross across the full
// [0, math.MaxInt64] paise range with zero heap allocations.
func CalculateGSTFromInclusiveByState(gross Money, rateBps int64, sellerStateCode, buyerStateCode string) (GSTBreakdown, error) {
	if err := validateGSTInputs(gross, rateBps, sellerStateCode, buyerStateCode); err != nil {
		return GSTBreakdown{}, err
	}
	var totalTax Money
	if isIntraStateSupply(sellerStateCode, buyerStateCode) {
		head := mulDivHalfUp(gross.Paise(), rateBps, 2*(bpsDenominator+rateBps))
		totalTax = NewMoney(2 * head)
	} else {
		totalTax = NewMoney(mulDivHalfUp(gross.Paise(), rateBps, bpsDenominator+rateBps))
	}
	taxable := NewMoney(gross.Paise() - totalTax.Paise())
	return buildGSTBreakdown(taxable, totalTax, gross, rateBps, sellerStateCode, buyerStateCode), nil
}

// CalculateGST validates both sellerGSTIN and buyerGSTIN (including Mod-36 checksums)
// and computes the deterministic intra-state (CGST + SGST) or inter-state (IGST) tax breakdown
// from a GST-exclusive taxable Money amount.
func CalculateGST(taxable Money, rateBps int64, sellerGSTIN, buyerGSTIN string) (GSTBreakdown, error) {
	if err := validateGSTINPair(sellerGSTIN, buyerGSTIN); err != nil {
		return GSTBreakdown{}, err
	}
	return CalculateGSTByState(taxable, rateBps, StateCode(sellerGSTIN), StateCode(buyerGSTIN))
}

// CalculateGSTFromInclusive validates both sellerGSTIN and buyerGSTIN (including Mod-36 checksums)
// and computes the deterministic intra-state (CGST + SGST) or inter-state (IGST) tax breakdown
// from a GST-inclusive gross Money amount per CGST Rule 35 with zero ±1 paisa drift.
func CalculateGSTFromInclusive(gross Money, rateBps int64, sellerGSTIN, buyerGSTIN string) (GSTBreakdown, error) {
	if err := validateGSTINPair(sellerGSTIN, buyerGSTIN); err != nil {
		return GSTBreakdown{}, err
	}
	return CalculateGSTFromInclusiveByState(gross, rateBps, StateCode(sellerGSTIN), StateCode(buyerGSTIN))
}
