package fintechin

import (
	"errors"
	"math"
	"math/big"
	"testing"
)

func bigRoundHalfUpDiv(num, mult, denom int64) int64 {
	n := new(big.Int).Mul(big.NewInt(num), big.NewInt(mult))
	n.Add(n, big.NewInt(denom/2))
	n.Div(n, big.NewInt(denom))
	return n.Int64()
}

func TestIsValidGSTStateCode(t *testing.T) {
	validCodes := []string{
		"01", "02", "03", "04", "05", "06", "07", "08", "09", "10",
		"11", "12", "13", "14", "15", "16", "17", "18", "19", "20",
		"21", "22", "23", "24", "25", "26", "27", "28", "29", "30",
		"31", "32", "33", "34", "35", "36", "37", "38", "97", "99",
	}
	for _, code := range validCodes {
		if !IsValidGSTStateCode(code) {
			t.Errorf("expected IsValidGSTStateCode(%q) = true", code)
		}
	}

	invalidCodes := []string{"", "0", "00", "39", "45", "96", "98", "100", "KA"}
	for _, code := range invalidCodes {
		if IsValidGSTStateCode(code) {
			t.Errorf("expected IsValidGSTStateCode(%q) = false", code)
		}
	}
}

func TestCalculateGSTByState(t *testing.T) {
	// 1. Intra-State even split (₹1,000.00 @ 18% in Karnataka "29" -> "29")
	intra, err := CalculateGSTByState(NewMoneyFromRupees(1000), GSTSlab18, "29", "29")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if intra.SupplyType != SupplyIntraState {
		t.Errorf("SupplyType = %q, want %q", intra.SupplyType, SupplyIntraState)
	}
	if intra.CGST.Paise() != 9000 || intra.SGST.Paise() != 9000 || intra.IGST.Paise() != 0 {
		t.Errorf("got CGST=%d SGST=%d IGST=%d, want 9000/9000/0", intra.CGST.Paise(), intra.SGST.Paise(), intra.IGST.Paise())
	}
	if intra.TotalTax.Paise() != 18000 || intra.TotalInvoiceAmount.Paise() != 118000 {
		t.Errorf("got TotalTax=%d TotalInvoiceAmount=%d, want 18000/118000", intra.TotalTax.Paise(), intra.TotalInvoiceAmount.Paise())
	}

	// 2. Intra-State heads are each computed at half the rate and rounded separately:
	// ₹100.06 @ 9% = 900.54 -> 901 paise each (previously 900 + 901 from splitting a 1801 total).
	oddIntra, err := CalculateGSTByState(NewMoney(10006), GSTSlab18, "27", "27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if oddIntra.CGST.Paise() != 901 || oddIntra.SGST.Paise() != 901 || oddIntra.TotalTax.Paise() != 1802 ||
		oddIntra.TotalInvoiceAmount.Paise() != 11808 {
		t.Errorf("per-head intra split: %+v, want CGST=SGST=901 TotalTax=1802", oddIntra)
	}
	// 5 paise @ 9% = 0.45 -> 0 per head, so no tax (rounding 18% once would have given 1 paisa).
	tinyIntra, err := CalculateGSTByState(NewMoney(5), GSTSlab18, "27", "27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tinyIntra.TotalTax.Paise() != 0 || tinyIntra.CGST != tinyIntra.SGST {
		t.Errorf("tiny intra split: %+v, want zero equal heads", tinyIntra)
	}

	// 3. Inter-State supply (₹1,000.00 @ 18% from Karnataka "29" to Maharashtra "27")
	inter, err := CalculateGSTByState(NewMoneyFromRupees(1000), GSTSlab18, "29", "27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inter.SupplyType != SupplyInterState {
		t.Errorf("SupplyType = %q, want %q", inter.SupplyType, SupplyInterState)
	}
	if inter.CGST.Paise() != 0 || inter.SGST.Paise() != 0 || inter.IGST.Paise() != 18000 {
		t.Errorf("got CGST=%d SGST=%d IGST=%d, want 0/0/18000", inter.CGST.Paise(), inter.SGST.Paise(), inter.IGST.Paise())
	}
	if inter.TotalTax.Paise() != 18000 || inter.TotalInvoiceAmount.Paise() != 118000 {
		t.Errorf("got TotalTax=%d TotalInvoiceAmount=%d, want 18000/118000", inter.TotalTax.Paise(), inter.TotalInvoiceAmount.Paise())
	}

	// 3b. Centre Jurisdiction ("99" -> "99") is always Inter-State (IGST), never CGST+SGST
	centre, err := CalculateGSTByState(NewMoneyFromRupees(1000), GSTSlab40, "99", "99")
	if err != nil {
		t.Fatalf("Centre Jurisdiction 99->99 unexpected error: %v", err)
	}
	if centre.SupplyType != SupplyInterState || centre.CGST.Paise() != 0 || centre.SGST.Paise() != 0 ||
		centre.IGST.Paise() != 40000 || centre.TotalTax.Paise() != 40000 || centre.TotalInvoiceAmount.Paise() != 140000 {
		t.Errorf("Centre Jurisdiction 99->99 must be IGST @ 40%%: %+v", centre)
	}

	// 4. All standard slabs (0%, 0.25%, 3%, 5%, 12%, 18%, 28%, 40%) and 0 taxable amount
	slabs := []int64{GSTSlab0, GSTSlab025, GSTSlab3, GSTSlab5, GSTSlab12, GSTSlab18, GSTSlab28, GSTSlab40}
	for _, slab := range slabs {
		res, err := CalculateGSTByState(NewMoney(0), slab, "07", "07")
		if err != nil {
			t.Fatalf("slab %d error: %v", slab, err)
		}
		if res.TotalTax.Paise() != 0 || res.TotalInvoiceAmount.Paise() != 0 {
			t.Errorf("zero taxable for slab %d produced non-zero tax", slab)
		}
	}

	// 6. Intra-state head*2 overflow guard at (math.MaxInt64, 10000 bps)
	if _, err := CalculateGSTByState(NewMoney(math.MaxInt64), 10000, "29", "29"); !errors.Is(err, ErrGSTAmountOverflow) {
		t.Errorf("expected ErrGSTAmountOverflow at MaxInt64 @ 100%% intra-state, got %v", err)
	}

	// 5. Overflow safety for large amounts near math.MaxInt64 / 100 (previously overflowed int64 * rateBps)
	largeTaxable := NewMoney(math.MaxInt64 / 100)
	for _, slab := range []int64{GSTSlab025, GSTSlab5, GSTSlab12, GSTSlab18, GSTSlab28, 10000} {
		wantTax := bigRoundHalfUpDiv(largeTaxable.Paise(), slab, 10000)
		wantHead := bigRoundHalfUpDiv(largeTaxable.Paise(), slab, 20000)

		intraLarge, err := CalculateGSTByState(largeTaxable, slab, "29", "29")
		if err != nil {
			t.Fatalf("large intra slab %d unexpected error: %v", slab, err)
		}
		if intraLarge.CGST.Paise() != wantHead || intraLarge.SGST.Paise() != wantHead || intraLarge.TotalTax.Paise() != 2*wantHead {
			t.Errorf("large intra slab %d heads=%d/%d TotalTax=%d, want %d each", slab,
				intraLarge.CGST.Paise(), intraLarge.SGST.Paise(), intraLarge.TotalTax.Paise(), wantHead)
		}
		if intraLarge.TotalInvoiceAmount.Paise() != largeTaxable.Paise()+2*wantHead {
			t.Errorf("large intra slab %d TotalInvoiceAmount=%d, want %d", slab, intraLarge.TotalInvoiceAmount.Paise(), largeTaxable.Paise()+2*wantHead)
		}

		interLarge, err := CalculateGSTByState(largeTaxable, slab, "29", "27")
		if err != nil {
			t.Fatalf("large inter slab %d unexpected error: %v", slab, err)
		}
		if interLarge.IGST.Paise() != wantTax || interLarge.TotalInvoiceAmount.Paise() != largeTaxable.Paise()+wantTax {
			t.Errorf("large inter slab %d mismatch: %+v", slab, interLarge)
		}
	}

	// 6. math.MaxInt64 at 0% succeeds; math.MaxInt64 at positive rate fails closed with ErrGSTAmountOverflow
	maxZero, err := CalculateGSTByState(NewMoney(math.MaxInt64), GSTSlab0, "29", "27")
	if err != nil {
		t.Fatalf("MaxInt64 @ 0%% unexpected error: %v", err)
	}
	if maxZero.TotalTax.Paise() != 0 || maxZero.TotalInvoiceAmount.Paise() != math.MaxInt64 {
		t.Errorf("MaxInt64 @ 0%% unexpected breakdown: %+v", maxZero)
	}
	if _, err := CalculateGSTByState(NewMoney(math.MaxInt64), GSTSlab18, "29", "29"); !errors.Is(err, ErrGSTAmountOverflow) {
		t.Errorf("MaxInt64 @ 18%% expected ErrGSTAmountOverflow, got %v", err)
	}
	if _, err := CalculateGSTByState(NewMoney(math.MaxInt64-10), GSTSlab18, "29", "27"); !errors.Is(err, ErrGSTAmountOverflow) {
		t.Errorf("MaxInt64-10 @ 18%% expected ErrGSTAmountOverflow, got %v", err)
	}

	// 7. Validation failures
	if _, err := CalculateGSTByState(NewMoney(-1), GSTSlab18, "29", "29"); !errors.Is(err, ErrNegativeTaxableAmount) {
		t.Errorf("negative taxable expected ErrNegativeTaxableAmount, got %v", err)
	}
	if _, err := CalculateGSTByState(NewMoney(100), -1, "29", "29"); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("negative rate expected ErrInvalidGSTRate, got %v", err)
	}
	if _, err := CalculateGSTByState(NewMoney(100), 10001, "29", "29"); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("rate > 10000 expected ErrInvalidGSTRate, got %v", err)
	}
	if _, err := CalculateGSTByState(NewMoney(100), GSTSlab18, "00", "29"); !errors.Is(err, ErrInvalidStateCode) {
		t.Errorf("invalid seller state expected ErrInvalidStateCode, got %v", err)
	}
	if _, err := CalculateGSTByState(NewMoney(100), GSTSlab18, "29", "98"); !errors.Is(err, ErrInvalidStateCode) {
		t.Errorf("invalid buyer state expected ErrInvalidStateCode, got %v", err)
	}
}

func TestCalculateGSTAmount(t *testing.T) {
	cases := []struct {
		name    string
		taxable Money
		rateBps int64
		want    int64
	}{
		{"zero amount @ 18%", NewMoney(0), GSTSlab18, 0},
		{"₹1,000 @ 0%", NewMoneyFromRupees(1000), GSTSlab0, 0},
		{"₹10,000 @ 0.25% (rough diamonds)", NewMoneyFromRupees(10000), GSTSlab025, 2500},
		{"₹10,000 @ 3% (gold/bullion/jewellery)", NewMoneyFromRupees(10000), GSTSlab3, 30000},
		{"₹1,000 @ 5%", NewMoneyFromRupees(1000), GSTSlab5, 5000},
		{"₹1,000 @ 12%", NewMoneyFromRupees(1000), GSTSlab12, 12000},
		{"₹1,000 @ 18%", NewMoneyFromRupees(1000), GSTSlab18, 18000},
		{"₹1,000 @ 28% (legacy)", NewMoneyFromRupees(1000), GSTSlab28, 28000},
		{"₹1,000 @ 40% (GST 2.0 luxury/demerit)", NewMoneyFromRupees(1000), GSTSlab40, 40000},
		{"half-up rounds up (50 paise @ 1%)", NewMoney(50), 100, 1},
		{"half-up rounds down (49 paise @ 1%)", NewMoney(49), 100, 0},
		{"5 paise @ 18% rounds to 1 paisa", NewMoney(5), GSTSlab18, 1},
		{"100% rate boundary (10000 bps)", NewMoneyFromRupees(250), 10000, 25000},
		{"large near MaxInt64/100 @ 18%", NewMoney(math.MaxInt64 / 100), GSTSlab18, bigRoundHalfUpDiv(math.MaxInt64/100, GSTSlab18, 10000)},
		{"large near MaxInt64/100 @ 28%", NewMoney(math.MaxInt64 / 100), GSTSlab28, bigRoundHalfUpDiv(math.MaxInt64/100, GSTSlab28, 10000)},
		{"MaxInt64 @ 18% overflow-safe", NewMoney(math.MaxInt64), GSTSlab18, bigRoundHalfUpDiv(math.MaxInt64, GSTSlab18, 10000)},
		{"MaxInt64 @ 100% exact", NewMoney(math.MaxInt64), 10000, math.MaxInt64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CalculateGSTAmount(tc.taxable, tc.rateBps)
			if err != nil {
				t.Fatalf("CalculateGSTAmount(%d, %d) unexpected error: %v", tc.taxable.Paise(), tc.rateBps, err)
			}
			if got.Paise() != tc.want {
				t.Errorf("CalculateGSTAmount(%d, %d) = %d, want %d", tc.taxable.Paise(), tc.rateBps, got.Paise(), tc.want)
			}
		})
	}

	if _, err := CalculateGSTAmount(NewMoney(-1), GSTSlab18); !errors.Is(err, ErrNegativeTaxableAmount) {
		t.Errorf("negative taxable expected ErrNegativeTaxableAmount, got %v", err)
	}
	if _, err := CalculateGSTAmount(NewMoney(100), -1); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("negative rate expected ErrInvalidGSTRate, got %v", err)
	}
	if _, err := CalculateGSTAmount(NewMoney(100), 10001); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("rate > 10000 expected ErrInvalidGSTRate, got %v", err)
	}
}

func TestCalculateTaxableFromInclusive(t *testing.T) {
	cases := []struct {
		name        string
		gross       Money
		rateBps     int64
		wantTaxable int64
		wantGST     int64
	}{
		{"zero gross @ 18%", NewMoney(0), GSTSlab18, 0, 0},
		{"₹1,000 @ 0%", NewMoneyFromRupees(1000), GSTSlab0, 100000, 0},
		{"₹100.25 @ 0.25% exact", NewMoney(10025), GSTSlab025, 10000, 25},
		{"₹103 @ 3% exact", NewMoneyFromRupees(103), GSTSlab3, 10000, 300},
		{"₹105 @ 5% exact", NewMoneyFromRupees(105), GSTSlab5, 10000, 500},
		{"₹112 @ 12% exact", NewMoneyFromRupees(112), GSTSlab12, 10000, 1200},
		{"₹118 @ 18% exact", NewMoneyFromRupees(118), GSTSlab18, 10000, 1800},
		{"₹128 @ 28% exact (legacy)", NewMoneyFromRupees(128), GSTSlab28, 10000, 2800},
		{"₹140 @ 40% exact (GST 2.0)", NewMoneyFromRupees(140), GSTSlab40, 10000, 4000},
		{"₹100 @ 18% CGST Rule 35", NewMoneyFromRupees(100), GSTSlab18, 8475, 1525},
		{"1 paisa @ 100% exact half-up", NewMoney(1), 10000, 0, 1},
		{"odd denominator 1 bps below half", NewMoney(5000), 1, 5000, 0},
		{"odd denominator 1 bps above half", NewMoney(5001), 1, 5000, 1},
		{
			name:        "large near MaxInt64/100 @ 18%",
			gross:       NewMoney(math.MaxInt64 / 100),
			rateBps:     GSTSlab18,
			wantTaxable: (math.MaxInt64 / 100) - bigRoundHalfUpDiv(math.MaxInt64/100, GSTSlab18, 10000+GSTSlab18),
			wantGST:     bigRoundHalfUpDiv(math.MaxInt64/100, GSTSlab18, 10000+GSTSlab18),
		},
		{
			name:        "MaxInt64 @ 18% overflow-safe",
			gross:       NewMoney(math.MaxInt64),
			rateBps:     GSTSlab18,
			wantTaxable: math.MaxInt64 - bigRoundHalfUpDiv(math.MaxInt64, GSTSlab18, 10000+GSTSlab18),
			wantGST:     bigRoundHalfUpDiv(math.MaxInt64, GSTSlab18, 10000+GSTSlab18),
		},
		{
			name:        "MaxInt64 @ 100% overflow-safe",
			gross:       NewMoney(math.MaxInt64),
			rateBps:     10000,
			wantTaxable: math.MaxInt64 - bigRoundHalfUpDiv(math.MaxInt64, 10000, 20000),
			wantGST:     bigRoundHalfUpDiv(math.MaxInt64, 10000, 20000),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			taxable, gst, err := CalculateTaxableFromInclusive(tc.gross, tc.rateBps)
			if err != nil {
				t.Fatalf("CalculateTaxableFromInclusive(%d, %d) unexpected error: %v", tc.gross.Paise(), tc.rateBps, err)
			}
			if taxable.Paise() != tc.wantTaxable || gst.Paise() != tc.wantGST {
				t.Errorf("got taxable=%d gst=%d, want %d/%d", taxable.Paise(), gst.Paise(), tc.wantTaxable, tc.wantGST)
			}
			if taxable.Add(gst) != tc.gross {
				t.Errorf("conservation violated: taxable(%d) + gst(%d) != gross(%d)", taxable.Paise(), gst.Paise(), tc.gross.Paise())
			}
		})
	}

	if _, _, err := CalculateTaxableFromInclusive(NewMoney(-1), GSTSlab18); !errors.Is(err, ErrNegativeTaxableAmount) {
		t.Errorf("negative gross expected ErrNegativeTaxableAmount, got %v", err)
	}
	if _, _, err := CalculateTaxableFromInclusive(NewMoney(100), -1); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("negative rate expected ErrInvalidGSTRate, got %v", err)
	}
	if _, _, err := CalculateTaxableFromInclusive(NewMoney(100), 10001); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("rate > 10000 expected ErrInvalidGSTRate, got %v", err)
	}
}

func TestCalculateGST(t *testing.T) {
	kaGSTIN := "29AACCG0527D1Z0"
	mhGSTIN := "27AACCG0527D1Z4"

	// Intra-State via full GSTINs
	intra, err := CalculateGST(NewMoneyFromRupees(2500), GSTSlab18, kaGSTIN, kaGSTIN)
	if err != nil {
		t.Fatalf("CalculateGST intra error: %v", err)
	}
	if intra.SupplyType != SupplyIntraState || intra.CGST.Paise() != 22500 || intra.SGST.Paise() != 22500 {
		t.Errorf("unexpected intra breakdown: %+v", intra)
	}

	// Inter-State via full GSTINs
	inter, err := CalculateGST(NewMoneyFromRupees(2500), GSTSlab18, kaGSTIN, mhGSTIN)
	if err != nil {
		t.Fatalf("CalculateGST inter error: %v", err)
	}
	if inter.SupplyType != SupplyInterState || inter.IGST.Paise() != 45000 {
		t.Errorf("unexpected inter breakdown: %+v", inter)
	}

	// Invalid seller GSTIN
	if _, err := CalculateGST(NewMoneyFromRupees(100), GSTSlab18, "INVALID", mhGSTIN); err != ErrInvalidGSTINLength {
		t.Errorf("expected ErrInvalidGSTINLength for seller, got %v", err)
	}

	// Invalid buyer GSTIN
	if _, err := CalculateGST(NewMoneyFromRupees(100), GSTSlab18, kaGSTIN, "27AACCG0527D1Z0"); err != ErrInvalidGSTINChecksum {
		t.Errorf("expected ErrInvalidGSTINChecksum for buyer, got %v", err)
	}
}

func TestCalculateGSTFromInclusiveByState(t *testing.T) {
	// 1. Intra-state even tax split (₹1,180.00 inclusive @ 18% in Karnataka "29" -> "29")
	intra, err := CalculateGSTFromInclusiveByState(NewMoneyFromRupees(1180), GSTSlab18, "29", "29")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if intra.SupplyType != SupplyIntraState || intra.TaxableAmount.Paise() != 100000 ||
		intra.CGST.Paise() != 9000 || intra.SGST.Paise() != 9000 || intra.IGST.Paise() != 0 ||
		intra.TotalTax.Paise() != 18000 || intra.TotalInvoiceAmount.Paise() != 118000 {
		t.Errorf("unexpected intra inclusive breakdown: %+v", intra)
	}

	// 2. Intra-state per-head CGST/SGST extraction with zero ±1 paisa drift:
	// ₹100.00 inclusive @ 18% -> Taxable=8475, TotalTax=1525 (odd) -> CGST=762, SGST=763, 8475+762+763==10000
	oddIntra, err := CalculateGSTFromInclusiveByState(NewMoneyFromRupees(100), GSTSlab18, "27", "27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Each head is extracted at 9% and rounded separately: 10000 * 900 / 23600 = 762.7 -> 763,
	// so the taxable value is 84.74 (and 84.74 @ 9% = 7.6266 -> 7.63, matching each head).
	if oddIntra.TaxableAmount.Paise() != 8474 || oddIntra.TotalTax.Paise() != 1526 ||
		oddIntra.CGST.Paise() != 763 || oddIntra.SGST.Paise() != 763 || oddIntra.IGST.Paise() != 0 ||
		oddIntra.TotalInvoiceAmount.Paise() != 10000 {
		t.Errorf("per-head intra inclusive split mismatch: %+v", oddIntra)
	}
	if oddIntra.TaxableAmount.Add(oddIntra.CGST).Add(oddIntra.SGST) != NewMoneyFromRupees(100) {
		t.Errorf("conservation violated: Taxable + CGST + SGST != gross")
	}

	// 3. Inter-state inclusive split (₹100.00 @ 18% from "29" to "27")
	inter, err := CalculateGSTFromInclusiveByState(NewMoneyFromRupees(100), GSTSlab18, "29", "27")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inter.SupplyType != SupplyInterState || inter.TaxableAmount.Paise() != 8475 ||
		inter.CGST.Paise() != 0 || inter.SGST.Paise() != 0 || inter.IGST.Paise() != 1525 ||
		inter.TotalTax.Paise() != 1525 || inter.TotalInvoiceAmount.Paise() != 10000 {
		t.Errorf("unexpected inter inclusive breakdown: %+v", inter)
	}

	// 3b. Centre Jurisdiction ("99" -> "99") inclusive supply is Inter-State (IGST)
	centreInc, err := CalculateGSTFromInclusiveByState(NewMoneyFromRupees(140), GSTSlab40, "99", "99")
	if err != nil {
		t.Fatalf("Centre Jurisdiction inclusive unexpected error: %v", err)
	}
	if centreInc.SupplyType != SupplyInterState || centreInc.TaxableAmount.Paise() != 10000 ||
		centreInc.CGST.Paise() != 0 || centreInc.SGST.Paise() != 0 || centreInc.IGST.Paise() != 4000 ||
		centreInc.TotalInvoiceAmount.Paise() != 14000 {
		t.Errorf("Centre Jurisdiction inclusive 99->99 mismatch: %+v", centreInc)
	}

	// 4. All 8 statutory slabs + MaxInt64 overflow safety & exact conservation
	slabs := []int64{GSTSlab0, GSTSlab025, GSTSlab3, GSTSlab5, GSTSlab12, GSTSlab18, GSTSlab28, GSTSlab40, 10000}
	for _, slab := range slabs {
		for _, gross := range []Money{NewMoney(0), NewMoney(1), NewMoney(99999), NewMoney(math.MaxInt64)} {
			wantTax := bigRoundHalfUpDiv(gross.Paise(), slab, 10000+slab)
			wantTaxable := gross.Paise() - wantTax
			wantHead := bigRoundHalfUpDiv(gross.Paise(), slab, 2*(10000+slab))

			brIntra, err := CalculateGSTFromInclusiveByState(gross, slab, "29", "29")
			if err != nil {
				t.Fatalf("intra gross=%d slab=%d unexpected error: %v", gross.Paise(), slab, err)
			}
			if brIntra.TaxableAmount.Paise() != gross.Paise()-2*wantHead || brIntra.TotalTax.Paise() != 2*wantHead ||
				brIntra.CGST.Paise() != wantHead || brIntra.SGST.Paise() != wantHead ||
				brIntra.TaxableAmount.Add(brIntra.CGST).Add(brIntra.SGST) != gross ||
				brIntra.TotalInvoiceAmount != gross {
				t.Errorf("intra gross=%d slab=%d mismatch: %+v", gross.Paise(), slab, brIntra)
			}

			brInter, err := CalculateGSTFromInclusiveByState(gross, slab, "29", "27")
			if err != nil {
				t.Fatalf("inter gross=%d slab=%d unexpected error: %v", gross.Paise(), slab, err)
			}
			if brInter.TaxableAmount.Paise() != wantTaxable || brInter.IGST.Paise() != wantTax ||
				brInter.TaxableAmount.Add(brInter.IGST) != gross || brInter.TotalInvoiceAmount != gross {
				t.Errorf("inter gross=%d slab=%d mismatch: %+v", gross.Paise(), slab, brInter)
			}
		}
	}

	// 5. Validation error paths
	if _, err := CalculateGSTFromInclusiveByState(NewMoney(-1), GSTSlab18, "29", "29"); !errors.Is(err, ErrNegativeTaxableAmount) {
		t.Errorf("negative gross expected ErrNegativeTaxableAmount, got %v", err)
	}
	if _, err := CalculateGSTFromInclusiveByState(NewMoney(100), -1, "29", "29"); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("negative rate expected ErrInvalidGSTRate, got %v", err)
	}
	if _, err := CalculateGSTFromInclusiveByState(NewMoney(100), 10001, "29", "29"); !errors.Is(err, ErrInvalidGSTRate) {
		t.Errorf("rate > 10000 expected ErrInvalidGSTRate, got %v", err)
	}
	if _, err := CalculateGSTFromInclusiveByState(NewMoney(100), GSTSlab18, "00", "29"); !errors.Is(err, ErrInvalidStateCode) {
		t.Errorf("invalid seller state expected ErrInvalidStateCode, got %v", err)
	}
	if _, err := CalculateGSTFromInclusiveByState(NewMoney(100), GSTSlab18, "29", "98"); !errors.Is(err, ErrInvalidStateCode) {
		t.Errorf("invalid buyer state expected ErrInvalidStateCode, got %v", err)
	}
}

func TestCalculateGSTFromInclusive(t *testing.T) {
	kaGSTIN := "29AACCG0527D1Z0"
	mhGSTIN := "27AACCG0527D1Z4"

	// Intra-state via full GSTINs with per-head CGST/SGST rounding
	intra, err := CalculateGSTFromInclusive(NewMoneyFromRupees(100), GSTSlab18, kaGSTIN, kaGSTIN)
	if err != nil {
		t.Fatalf("CalculateGSTFromInclusive intra error: %v", err)
	}
	if intra.SupplyType != SupplyIntraState || intra.TaxableAmount.Paise() != 8474 ||
		intra.CGST.Paise() != 763 || intra.SGST.Paise() != 763 || intra.TotalInvoiceAmount.Paise() != 10000 {
		t.Errorf("unexpected intra inclusive breakdown: %+v", intra)
	}

	// Inter-state via full GSTINs using GSTSlab3 (gold/bullion 3%)
	inter, err := CalculateGSTFromInclusive(NewMoneyFromRupees(10300), GSTSlab3, kaGSTIN, mhGSTIN)
	if err != nil {
		t.Fatalf("CalculateGSTFromInclusive inter error: %v", err)
	}
	if inter.SupplyType != SupplyInterState || inter.TaxableAmount.Paise() != 1000000 ||
		inter.IGST.Paise() != 30000 || inter.TotalInvoiceAmount.Paise() != 1030000 {
		t.Errorf("unexpected inter inclusive breakdown: %+v", inter)
	}

	// Invalid seller / buyer GSTINs
	if _, err := CalculateGSTFromInclusive(NewMoneyFromRupees(100), GSTSlab18, "INVALID", mhGSTIN); !errors.Is(err, ErrInvalidGSTINLength) {
		t.Errorf("expected ErrInvalidGSTINLength for seller, got %v", err)
	}
	if _, err := CalculateGSTFromInclusive(NewMoneyFromRupees(100), GSTSlab18, kaGSTIN, "27AACCG0527D1Z0"); !errors.Is(err, ErrInvalidGSTINChecksum) {
		t.Errorf("expected ErrInvalidGSTINChecksum for buyer, got %v", err)
	}
}

func TestRoundToNearestRupee(t *testing.T) {
	cases := []struct {
		in   int64
		want int64
	}{
		{0, 0},
		{1, 0},
		{49, 0},
		{50, 100},
		{51, 100},
		{100, 100},
		{149, 100},
		{150, 200},
		{-1, 0},
		{-49, 0},
		{-50, -100},
		{-51, -100},
		{-149, -100},
		{-150, -200},
		{math.MaxInt64, 9223372036854775800},
		{math.MaxInt64 - 8, 9223372036854775800},
		{math.MinInt64, -9223372036854775800},
		{math.MinInt64 + 9, -9223372036854775800},
	}

	for _, tc := range cases {
		got := RoundToNearestRupee(NewMoney(tc.in))
		if got.Paise() != tc.want {
			t.Errorf("RoundToNearestRupee(%d) = %d, want %d", tc.in, got.Paise(), tc.want)
		}
	}
}

func BenchmarkCalculateGST(b *testing.B) {
	taxable := NewMoneyFromRupees(125000)
	seller := "29AACCG0527D1Z0"
	buyer := "27AACCG0527D1Z4"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateGST(taxable, GSTSlab18, seller, buyer); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateGSTAmount(b *testing.B) {
	taxable := NewMoney(math.MaxInt64 / 100)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateGSTAmount(taxable, GSTSlab18); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateTaxableFromInclusive(b *testing.B) {
	gross := NewMoneyFromRupees(118000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, err := CalculateTaxableFromInclusive(gross, GSTSlab18); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateGSTFromInclusiveByState(b *testing.B) {
	gross := NewMoneyFromRupees(118000)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateGSTFromInclusiveByState(gross, GSTSlab18, "29", "29"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCalculateGSTFromInclusive(b *testing.B) {
	gross := NewMoneyFromRupees(118000)
	seller := "29AACCG0527D1Z0"
	buyer := "27AACCG0527D1Z4"
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CalculateGSTFromInclusive(gross, GSTSlab18, seller, buyer); err != nil {
			b.Fatal(err)
		}
	}
}
