package fintechin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// goldenFile mirrors the schema documented in docs/GOLDEN_VECTORS.md.
type goldenFile struct {
	SchemaVersion     int               `json:"schema_version"`
	Domain            string            `json:"domain"`
	TaxYear           string            `json:"tax_year"`
	TaxYearStart      string            `json:"tax_year_start"`
	TaxYearEnd        string            `json:"tax_year_end"`
	GoverningAct      string            `json:"governing_act"`
	Library           string            `json:"library"`
	LibraryMinVersion string            `json:"library_min_version"`
	AmountUnit        string            `json:"amount_unit"`
	AmountEncoding    string            `json:"amount_encoding"`
	RateUnit          string            `json:"rate_unit"`
	Levels            map[string]string `json:"verification_levels"`
	Note              string            `json:"note"`
	Vectors           []goldenVector    `json:"vectors"`
}

type goldenCitation struct {
	Act          string `json:"act"`
	Section      string `json:"section"`
	Rule         string `json:"rule"`
	Notification string `json:"notification"`
	Text         string `json:"text"`
}

type goldenVector struct {
	ID           string         `json:"id"`
	Function     string         `json:"function"`
	Description  string         `json:"description"`
	Citation     goldenCitation `json:"citation"`
	Verification string         `json:"verification"`
	Input        map[string]any `json:"input"`
	Expected     map[string]any `json:"expected"`
}

var goldenErrors = map[string]error{
	"ErrNegativeTaxableAmount":    ErrNegativeTaxableAmount,
	"ErrInvalidGSTRate":           ErrInvalidGSTRate,
	"ErrGSTAmountOverflow":        ErrGSTAmountOverflow,
	"ErrInvalidStateCode":         ErrInvalidStateCode,
	"ErrNegativeTDSAmount":        ErrNegativeTDSAmount,
	"ErrTDSAmountOverflow":        ErrTDSAmountOverflow,
	"ErrInvalidFinancialYear":     ErrInvalidFinancialYear,
	"ErrUnsupportedTDSSection":    ErrUnsupportedTDSSection,
	"ErrAmbiguousTDSSection":      ErrAmbiguousTDSSection,
	"ErrDeducteeKindRequired":     ErrDeducteeKindRequired,
	"ErrConflictingDeducteeKind":  ErrConflictingDeducteeKind,
	"ErrInvalidDate":              ErrInvalidDate,
	"ErrUnknownTDSPaymentSection": ErrUnknownTDSPaymentSection,
	"ErrUnknownDeducteeKind":      ErrUnknownDeducteeKind,
}

func gvPaise(t *testing.T, m map[string]any, key string) Money {
	t.Helper()
	s, ok := m[key].(string)
	if !ok {
		t.Fatalf("input %q must be a decimal string", key)
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || !n.IsInt64() {
		t.Fatalf("input %q = %q is not an int64", key, s)
	}
	return NewMoney(n.Int64())
}

func gvInt(t *testing.T, m map[string]any, key string) int64 {
	t.Helper()
	f, ok := m[key].(float64)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) || math.Trunc(f) != f || f < float64(math.MinInt64) || f > float64(1<<53) {
		t.Fatalf("input %q = %v must be an exact integer", key, m[key])
	}
	return int64(f)
}

func gvStr(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	s, ok := m[key].(string)
	if !ok {
		t.Fatalf("input %q must be a string", key)
	}
	return s
}

func gvOut(m Money) string { return fmt.Sprintf("%d", m.Paise()) }

// goldenActual executes the library function named by the vector and returns the actual
// result in the same JSON shape as Vector.Expected.
func goldenActual(t *testing.T, v goldenVector) map[string]any {
	t.Helper()
	in := v.Input
	var out map[string]any
	var err error
	switch v.Function {
	case "gst_amount":
		var g Money
		g, err = CalculateGSTAmount(gvPaise(t, in, "taxable_paise"), gvInt(t, in, "rate_bps"))
		out = map[string]any{"gst_paise": gvOut(g)}
	case "gst_inclusive":
		var taxable, gst Money
		taxable, gst, err = CalculateTaxableFromInclusive(gvPaise(t, in, "gross_paise"), gvInt(t, in, "rate_bps"))
		out = map[string]any{"taxable_paise": gvOut(taxable), "gst_paise": gvOut(gst)}
	case "gst_by_state":
		var b GSTBreakdown
		b, err = CalculateGSTByState(gvPaise(t, in, "taxable_paise"), gvInt(t, in, "rate_bps"), gvStr(t, in, "seller_state"), gvStr(t, in, "buyer_state"))
		out = map[string]any{
			"supply_type":         string(b.SupplyType),
			"cgst_paise":          gvOut(b.CGST),
			"sgst_paise":          gvOut(b.SGST),
			"igst_paise":          gvOut(b.IGST),
			"total_tax_paise":     gvOut(b.TotalTax),
			"total_invoice_paise": gvOut(b.TotalInvoiceAmount),
		}
	case "round_to_nearest_rupee":
		out = map[string]any{"paise": gvOut(RoundToNearestRupee(gvPaise(t, in, "paise")))}
	case "tds_threshold":
		var b TDSThresholdBreakdown
		b, err = CalculateTDSWithThreshold(gvPaise(t, in, "gross_paise"), gvPaise(t, in, "prior_fy_total_paise"), TDSSection(gvStr(t, in, "section")), gvStr(t, in, "pan"), FinancialYear{Year: int(gvInt(t, in, "fy_start_year"))})
		out = map[string]any{
			"threshold_exceeded":      b.ThresholdExceeded,
			"cumulative_amount_paise": gvOut(b.CumulativeAmount),
			"single_limit_paise":      gvOut(b.SingleLimit),
			"monthly_limit_paise":     gvOut(b.MonthlyLimit),
			"annual_limit_paise":      gvOut(b.AnnualLimit),
			"taxable_base_paise":      gvOut(b.TaxableBase),
			"base_rate_bps":           b.BaseRateBps,
			"effective_rate_bps":      b.EffectiveRateBps,
			"section_206aa_applied":   b.Section206AAApplied,
			"tds_paise":               gvOut(b.TDSAmount),
			"net_payable_paise":       gvOut(b.NetPayable),
			"statutory_code":          b.StatutoryCode,
		}
	case "tds_aggregates":
		var b TDSThresholdBreakdown
		b, err = CalculateTDSWithAggregates(TDSThresholdInput{
			Gross:           gvPaise(t, in, "gross_paise"),
			PriorFYTotal:    gvPaise(t, in, "prior_fy_total_paise"),
			PriorMonthTotal: gvPaise(t, in, "prior_month_total_paise"),
			Section:         TDSSection(gvStr(t, in, "section")),
			DeducteePAN:     gvStr(t, in, "pan"),
			FinancialYear:   FinancialYear{Year: int(gvInt(t, in, "fy_start_year"))},
		})
		out = map[string]any{
			"threshold_exceeded":              b.ThresholdExceeded,
			"cumulative_amount_paise":         gvOut(b.CumulativeAmount),
			"monthly_cumulative_amount_paise": gvOut(b.MonthlyCumulativeAmount),
			"single_limit_paise":              gvOut(b.SingleLimit),
			"monthly_limit_paise":             gvOut(b.MonthlyLimit),
			"annual_limit_paise":              gvOut(b.AnnualLimit),
			"taxable_base_paise":              gvOut(b.TaxableBase),
			"base_rate_bps":                   b.BaseRateBps,
			"effective_rate_bps":              b.EffectiveRateBps,
			"section_206aa_applied":           b.Section206AAApplied,
			"tds_paise":                       gvOut(b.TDSAmount),
			"net_payable_paise":               gvOut(b.NetPayable),
			"statutory_code":                  b.StatutoryCode,
		}
	case "tds_payment_code":
		asOf, perr := time.Parse("2006-01-02", gvStr(t, in, "as_of"))
		if perr != nil {
			t.Fatalf("bad as_of: %v", perr)
		}
		var r TDSPaymentCodeResult
		r, err = TDSPaymentCode(gvStr(t, in, "section"), DeducteeKind(gvStr(t, in, "deductee_kind")), asOf)
		out = map[string]any{
			"section":       r.Section,
			"deductee_kind": string(r.DeducteeKind),
			"act":           string(r.Act),
			"payment_code":  r.PaymentCode,
			"challan_code":  r.ChallanCode,
			"citation":      r.Citation,
		}
	default:
		t.Fatalf("unknown golden function %q", v.Function)
	}
	if err != nil {
		name := ""
		for n, e := range goldenErrors {
			if errors.Is(err, e) {
				name = n
				break
			}
		}
		if name == "" {
			t.Fatalf("unmapped error %v", err)
		}
		return map[string]any{"error": name}
	}
	// Normalize through JSON so numeric types match the decoded fixture (float64).
	raw, merr := json.Marshal(out)
	if merr != nil {
		t.Fatalf("marshal actual: %v", merr)
	}
	var norm map[string]any
	if jerr := json.Unmarshal(raw, &norm); jerr != nil {
		t.Fatalf("normalize: %v", jerr)
	}
	return norm
}

var goldenTaxYear = regexp.MustCompile(`^FY\d{4}-\d{2}$`)

func validateGoldenHeader(t *testing.T, f string, gf goldenFile) {
	t.Helper()
	start, serr := time.Parse("2006-01-02", gf.TaxYearStart)
	end, eerr := time.Parse("2006-01-02", gf.TaxYearEnd)
	validAct := gf.GoverningAct == "CGST_ACT_2017" || gf.GoverningAct == "ITA_1961" || gf.GoverningAct == "ITA_2025"
	validDomain := gf.Domain == "gst" || gf.Domain == "tds"
	if gf.SchemaVersion != 1 || !validDomain || !goldenTaxYear.MatchString(gf.TaxYear) ||
		serr != nil || eerr != nil || !start.Before(end) || !validAct ||
		gf.Library != "github.com/abeta-dev/go-fintech-india" || !strings.HasPrefix(gf.LibraryMinVersion, "v") ||
		gf.AmountUnit != "paise" || gf.AmountEncoding == "" || gf.RateUnit == "" ||
		len(gf.Levels) == 0 || len(gf.Vectors) == 0 {
		t.Fatalf("%s: invalid header (schema=%d domain=%q tax_year=%q start=%q end=%q act=%q lib=%q min_ver=%q unit=%q enc=%q rate=%q levels=%d vectors=%d)",
			f, gf.SchemaVersion, gf.Domain, gf.TaxYear, gf.TaxYearStart, gf.TaxYearEnd, gf.GoverningAct,
			gf.Library, gf.LibraryMinVersion, gf.AmountUnit, gf.AmountEncoding, gf.RateUnit, len(gf.Levels), len(gf.Vectors))
	}
}

func TestGoldenVectors(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "golden_*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no golden fixtures found: %v", err)
	}
	seen := map[string]bool{}
	functions := map[string]bool{}
	for _, f := range files {
		raw, rerr := os.ReadFile(f)
		if rerr != nil {
			t.Fatal(rerr)
		}
		var gf goldenFile
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if jerr := dec.Decode(&gf); jerr != nil {
			t.Fatalf("%s: decode failed: %v", f, jerr)
		}
		validateGoldenHeader(t, f, gf)

		for _, v := range gf.Vectors {
			t.Run(v.ID, func(t *testing.T) {
				if v.ID == "" || seen[v.ID] {
					t.Fatalf("missing or duplicate id %q", v.ID)
				}
				seen[v.ID] = true
				functions[v.Function] = true
				if v.Description == "" {
					t.Fatalf("vector %q has empty description", v.ID)
				}
				if _, ok := gf.Levels[v.Verification]; !ok {
					t.Fatalf("verification %q is not declared in verification_levels", v.Verification)
				}
				c := v.Citation
				if c.Act == "" || c.Text == "" || (c.Section == "" && c.Rule == "" && c.Notification == "") {
					t.Fatalf("incomplete statutory citation: %+v", c)
				}
				if strings.HasPrefix(c.Text, "Statutory basis for:") {
					t.Fatalf("placeholder citation text forbidden: %q", c.Text)
				}
				// Ensure every valid-PAN fixture uses a valid ITD entity PAN ([ABCFGHLJPT] at position 4).
				if (v.Function == "tds_threshold" || v.Function == "tds_aggregates") && v.Expected["section_206aa_applied"] == false {
					if pan, ok := v.Input["pan"].(string); ok && pan != "" {
						if _, perr := EntityType(pan); perr != nil {
							t.Fatalf("fixture %q valid-PAN input %q must pass EntityType: %v", v.ID, pan, perr)
						}
					}
				}
				got := goldenActual(t, v)
				if !reflect.DeepEqual(got, v.Expected) {
					t.Fatalf("%s (%s)\n got  %v\n want %v", v.ID, v.Description, got, v.Expected)
				}
			})
		}
	}
	for _, fn := range []string{"gst_amount", "gst_inclusive", "gst_by_state", "round_to_nearest_rupee", "tds_threshold", "tds_aggregates", "tds_payment_code"} {
		if !functions[fn] {
			t.Errorf("no golden vector exercises %s", fn)
		}
	}
}
