// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"time"
)

// TaxActVersion identifies the governing Indian direct tax statute for a calendar date.
type TaxActVersion string

const (
	// TaxAct1961 denotes the Income-tax Act, 1961 (applicable prior to 1 April 2026).
	TaxAct1961 TaxActVersion = "ITA_1961"
	// TaxAct2025 denotes the Income-tax Act, 2025 (effective 1 April 2026, FY 2026-27 onwards).
	TaxAct2025 TaxActVersion = "ITA_2025"
)

const (
	ita1961EffectiveYear = 1962
	ita2025EffectiveYear = 2026
	itaEffectiveMonth    = time.April
	itaEffectiveDay      = 1
)

// IncomeTaxAct2025EffectiveDate is the statutory commencement date (1 April 2026 UTC, FY 2026-27)
// of the Income-tax Act, 2025 and the Income-tax Rules, 2026.
var IncomeTaxAct2025EffectiveDate = time.Date(ita2025EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)

// TaxRefKey uniquely identifies a statutory direct-tax section or compliance form
// mapped between the Income-tax Act, 1961 and the Income-tax Act, 2025.
type TaxRefKey string

const (
	// TaxRefTDS192 maps TDS on salaries (Section 192 -> Section 392).
	TaxRefTDS192 TaxRefKey = "TDS_192"
	// TaxRefTDS194C maps TDS on payments to contractors (Section 194C -> Section 393).
	TaxRefTDS194C TaxRefKey = "TDS_194C"
	// TaxRefTDS194H maps TDS on commission or brokerage (Section 194H -> Section 393).
	TaxRefTDS194H TaxRefKey = "TDS_194H"
	// TaxRefTDS194I maps TDS on rent (Section 194I -> Section 393).
	TaxRefTDS194I TaxRefKey = "TDS_194I"
	// TaxRefTDS194J maps TDS on fees for professional or technical services (Section 194J -> Section 393).
	TaxRefTDS194J TaxRefKey = "TDS_194J"
	// TaxRefTDS194O maps TDS on e-commerce operator payments (Section 194O -> Section 393).
	TaxRefTDS194O TaxRefKey = "TDS_194O"
	// TaxRefTDS194Q maps TDS on purchase of goods (Section 194Q -> Section 393).
	TaxRefTDS194Q TaxRefKey = "TDS_194Q"
	// TaxRefTDS194R maps TDS on business benefits or perquisites (Section 194R -> Section 393).
	TaxRefTDS194R TaxRefKey = "TDS_194R"
	// TaxRefSection80G maps donor deductions for eligible charitable donations (Section 80G -> Section 133).
	TaxRefSection80G TaxRefKey = "SECTION_80G"
	// TaxRefSection11 maps tax exemption for income applied by registered charitable trusts/NPOs (Section 11 -> Section 334).
	TaxRefSection11 TaxRefKey = "SECTION_11"
	// TaxRefSection12AB maps registration of charitable trusts and registered NPOs (Section 12AB -> Section 332).
	TaxRefSection12AB TaxRefKey = "SECTION_12AB"
	// TaxRefForm24Q maps quarterly salary TDS statement (Form 24Q -> Form 138).
	TaxRefForm24Q TaxRefKey = "FORM_24Q"
	// TaxRefForm26Q maps quarterly non-salary TDS statement (Form 26Q -> Form 140).
	TaxRefForm26Q TaxRefKey = "FORM_26Q"
	// TaxRefForm10BD maps annual statement of donations received by eligible donees (Form 10BD -> Form 113).
	TaxRefForm10BD TaxRefKey = "FORM_10BD"
	// TaxRefForm10BE maps certificate of donation issued to donors (Form 10BE -> Form 114).
	TaxRefForm10BE TaxRefKey = "FORM_10BE"
)

// TaxReference holds the resolved statutory section, compliance form, active display label,
// and dual concordance label for a TaxRefKey evaluated as of a specific calendar date.
type TaxReference struct {
	Key           TaxRefKey
	Act           TaxActVersion
	EffectiveFrom time.Time
	Section1961   string
	Section2025   string
	Form1961      string
	Form2025      string
	ActiveLabel   string
	DualLabel     string
	Description   string
}

// ErrUnknownTaxRefKey indicates the provided TaxRefKey is not present in the statutory concordance registry.
var ErrUnknownTaxRefKey = errors.New("taxref: unknown statutory tax reference key")

type taxRefSpec struct {
	section1961 string
	section2025 string
	form1961    string
	form2025    string
	label1961   string
	label2025   string
	dual2025    string
	description string
}

var orderedTaxRefKeys = [...]TaxRefKey{
	TaxRefForm10BD,
	TaxRefForm10BE,
	TaxRefForm24Q,
	TaxRefForm26Q,
	TaxRefSection11,
	TaxRefSection12AB,
	TaxRefSection80G,
	TaxRefTDS192,
	TaxRefTDS194C,
	TaxRefTDS194H,
	TaxRefTDS194I,
	TaxRefTDS194J,
	TaxRefTDS194O,
	TaxRefTDS194Q,
	TaxRefTDS194R,
}

func lookupTaxRefSpec(key TaxRefKey) (taxRefSpec, bool) {
	switch key {
	case TaxRefTDS192:
		return taxRefSpec{
			section1961: "192",
			section2025: "392",
			form1961:    "Form 24Q",
			form2025:    "Form 138",
			label1961:   "Section 192",
			label2025:   "Section 392",
			dual2025:    "Section 392 (192 of the 1961 Act)",
			description: "Tax deduction at source on salaries",
		}, true
	case TaxRefTDS194C:
		return taxRefSpec{
			section1961: "194C",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194C",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194C of the 1961 Act)",
			description: "TDS on payments to contractors and sub-contractors",
		}, true
	case TaxRefTDS194H:
		return taxRefSpec{
			section1961: "194H",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194H",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194H of the 1961 Act)",
			description: "TDS on commission or brokerage",
		}, true
	case TaxRefTDS194I:
		return taxRefSpec{
			section1961: "194I",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194I",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194I of the 1961 Act)",
			description: "TDS on rent",
		}, true
	case TaxRefTDS194J:
		return taxRefSpec{
			section1961: "194J",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194J",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194J of the 1961 Act)",
			description: "TDS on fees for professional or technical services",
		}, true
	case TaxRefTDS194O:
		return taxRefSpec{
			section1961: "194O",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194O",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194O of the 1961 Act)",
			description: "TDS on e-commerce operator payments to participants",
		}, true
	case TaxRefTDS194Q:
		return taxRefSpec{
			section1961: "194Q",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194Q",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194Q of the 1961 Act)",
			description: "TDS on purchase of goods",
		}, true
	case TaxRefTDS194R:
		return taxRefSpec{
			section1961: "194R",
			section2025: "393",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Section 194R",
			label2025:   "Section 393",
			dual2025:    "Section 393 (194R of the 1961 Act)",
			description: "TDS on benefit or perquisite arising from business or profession",
		}, true
	case TaxRefSection80G:
		return taxRefSpec{
			section1961: "80G",
			section2025: "133",
			form1961:    "Form 10BE",
			form2025:    "Form 114",
			label1961:   "Section 80G",
			label2025:   "Section 133",
			dual2025:    "Section 133 (80G of the 1961 Act)",
			description: "Deduction in respect of donations to eligible funds and charitable institutions",
		}, true
	case TaxRefSection11:
		return taxRefSpec{
			section1961: "11",
			section2025: "334",
			form1961:    "Form 10B",
			form2025:    "Form 112",
			label1961:   "Section 11",
			label2025:   "Section 334",
			dual2025:    "Section 334 (11 of the 1961 Act)",
			description: "Exemption of income from property held for charitable or religious purposes",
		}, true
	case TaxRefSection12AB:
		return taxRefSpec{
			section1961: "12AB",
			section2025: "332",
			form1961:    "Form 10A/10AB",
			form2025:    "Form 104/105",
			label1961:   "Section 12AB",
			label2025:   "Section 332",
			dual2025:    "Section 332 (12AB of the 1961 Act)",
			description: "Registration of charitable trusts and registered non-profit organizations",
		}, true
	case TaxRefForm24Q:
		return taxRefSpec{
			section1961: "192",
			section2025: "392",
			form1961:    "Form 24Q",
			form2025:    "Form 138",
			label1961:   "Form 24Q",
			label2025:   "Form 138",
			dual2025:    "Form 138 (Form 24Q)",
			description: "Quarterly statement of tax deducted at source on salaries",
		}, true
	case TaxRefForm26Q:
		return taxRefSpec{
			section1961: "200(3)",
			section2025: "397(3)",
			form1961:    "Form 26Q",
			form2025:    "Form 140",
			label1961:   "Form 26Q",
			label2025:   "Form 140",
			dual2025:    "Form 140 (Form 26Q)",
			description: "Quarterly statement of tax deducted at source on non-salary payments",
		}, true
	case TaxRefForm10BD:
		return taxRefSpec{
			section1961: "80G(5)(viii)",
			section2025: "354",
			form1961:    "Form 10BD",
			form2025:    "Form 113",
			label1961:   "Form 10BD",
			label2025:   "Form 113",
			dual2025:    "Form 113 (Form 10BD)",
			description: "Annual statement of donations received by eligible donee institutions",
		}, true
	case TaxRefForm10BE:
		return taxRefSpec{
			section1961: "80G(5)(ix)",
			section2025: "354",
			form1961:    "Form 10BE",
			form2025:    "Form 114",
			label1961:   "Form 10BE",
			label2025:   "Form 114",
			dual2025:    "Form 114 (Form 10BE)",
			description: "Certificate of donation issued to donors for claiming tax deduction",
		}, true
	default:
		return taxRefSpec{}, false
	}
}

// ActiveTaxAct returns TaxAct2025 when the calendar date of asOf (in its timezone, e.g. IST or UTC)
// is on or after 1 April 2026 (FY 2026-27 onwards), and TaxAct1961 for all earlier dates.
func ActiveTaxAct(asOf time.Time) TaxActVersion {
	normalized := time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
	cutoff := time.Date(ita2025EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)
	if !normalized.Before(cutoff) {
		return TaxAct2025
	}
	return TaxAct1961
}

// ResolveTaxReference resolves the statutory concordance entry for key as of the calendar date asOf
// with zero heap allocations. On or after 1 April 2026 (Income-tax Act, 2025 / Income-tax Rules, 2026),
// ActiveLabel reflects the new section or form (e.g. "Section 393", "Form 140") and DualLabel includes
// the 1961 Act cross-reference (e.g. "Section 393 (194C of the 1961 Act)", "Form 140 (Form 26Q)").
// Prior to 1 April 2026, both ActiveLabel and DualLabel return the 1961 Act section or form label.
func ResolveTaxReference(key TaxRefKey, asOf time.Time) (TaxReference, error) {
	spec, ok := lookupTaxRefSpec(key)
	if !ok {
		return TaxReference{}, ErrUnknownTaxRefKey
	}

	act := ActiveTaxAct(asOf)
	effectiveFrom := time.Date(ita1961EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)
	activeLabel := spec.label1961
	dualLabel := spec.label1961

	if act == TaxAct2025 {
		effectiveFrom = time.Date(ita2025EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)
		activeLabel = spec.label2025
		dualLabel = spec.dual2025
	}

	return TaxReference{
		Key:           key,
		Act:           act,
		EffectiveFrom: effectiveFrom,
		Section1961:   spec.section1961,
		Section2025:   spec.section2025,
		Form1961:      spec.form1961,
		Form2025:      spec.form2025,
		ActiveLabel:   activeLabel,
		DualLabel:     dualLabel,
		Description:   spec.description,
	}, nil
}

// ListTaxReferences returns all registered statutory TaxRefKey identifiers in deterministic sorted order.
func ListTaxReferences() []TaxRefKey {
	keys := make([]TaxRefKey, len(orderedTaxRefKeys))
	copy(keys, orderedTaxRefKeys[:])
	return keys
}
