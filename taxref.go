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

var (
	istLocation          = time.FixedZone("IST", 5*3600+30*60)
	ita1961EffectiveDate = time.Date(ita1961EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)
	ita2025EffectiveDate = time.Date(ita2025EffectiveYear, itaEffectiveMonth, itaEffectiveDay, 0, 0, 0, 0, time.UTC)
)

// IncomeTaxAct2025EffectiveDate is the statutory commencement date (1 April 2026 UTC, FY 2026-27)
// of the Income-tax Act, 2025 and the Income-tax Rules, 2026.
var IncomeTaxAct2025EffectiveDate = ita2025EffectiveDate

// TaxRefKey uniquely identifies a statutory direct-tax section or compliance form
// mapped between the Income-tax Act, 1961 and the Income-tax Act, 2025.
type TaxRefKey string

const (
	// TaxRefTDS192 maps TDS on salaries (Section 192 -> Section 392).
	TaxRefTDS192 TaxRefKey = "TDS_192"
	// TaxRefTDS194A maps TDS on interest other than interest on securities (Section 194A -> Section 393;
	// Table Sl. No. 5(ii) Challan ITNS 281N / TRACES payment codes 1020 for Senior Citizen bank/post-office
	// interest and 1021 for Non-Senior Citizen bank/post-office interest; Table Sl. No. 5(iii) code 1022 for
	// interest paid by non-bank/corporate/NBFC payers).
	TaxRefTDS194A TaxRefKey = "TDS_194A"
	// TaxRefTDS194C maps TDS on payments to contractors (Section 194C -> Section 393; Table Sl. No. 6(i),
	// Challan ITNS 281N / TRACES payment codes 1023 for Individual/HUF and 1024 for Others via TDSThreshold,
	// distinct from code 1021 which is Section 194A interest).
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
	TaxRefTDS194A,
	TaxRefTDS194C,
	TaxRefTDS194H,
	TaxRefTDS194I,
	TaxRefTDS194J,
	TaxRefTDS194O,
	TaxRefTDS194Q,
	TaxRefTDS194R,
}

var taxRefSpecs = map[TaxRefKey]taxRefSpec{
	TaxRefTDS192: {
		section1961: "192", section2025: "392", form1961: "Form 24Q", form2025: "Form 138",
		label1961: "Section 192", label2025: "Section 392", dual2025: "Section 392 (192 of the 1961 Act)",
		description: "Tax deduction at source on salaries",
	},
	TaxRefTDS194A: {
		section1961: "194A", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194A", label2025: "Section 393", dual2025: "Section 393 (194A of the 1961 Act)",
		description: "TDS on interest other than interest on securities",
	},
	TaxRefTDS194C: {
		section1961: "194C", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194C", label2025: "Section 393", dual2025: "Section 393 (194C of the 1961 Act)",
		description: "TDS on payments to contractors and sub-contractors",
	},
	TaxRefTDS194H: {
		section1961: "194H", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194H", label2025: "Section 393", dual2025: "Section 393 (194H of the 1961 Act)",
		description: "TDS on commission or brokerage",
	},
	TaxRefTDS194I: {
		section1961: "194I", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194I", label2025: "Section 393", dual2025: "Section 393 (194I of the 1961 Act)",
		description: "TDS on rent",
	},
	TaxRefTDS194J: {
		section1961: "194J", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194J", label2025: "Section 393", dual2025: "Section 393 (194J of the 1961 Act)",
		description: "TDS on fees for professional or technical services",
	},
	TaxRefTDS194O: {
		section1961: "194O", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194O", label2025: "Section 393", dual2025: "Section 393 (194O of the 1961 Act)",
		description: "TDS on e-commerce operator payments to participants",
	},
	TaxRefTDS194Q: {
		section1961: "194Q", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194Q", label2025: "Section 393", dual2025: "Section 393 (194Q of the 1961 Act)",
		description: "TDS on purchase of goods",
	},
	TaxRefTDS194R: {
		section1961: "194R", section2025: "393", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Section 194R", label2025: "Section 393", dual2025: "Section 393 (194R of the 1961 Act)",
		description: "TDS on benefit or perquisite arising from business or profession",
	},
	TaxRefSection80G: {
		section1961: "80G", section2025: "133", form1961: "Form 10BE", form2025: "Form 114",
		label1961: "Section 80G", label2025: "Section 133", dual2025: "Section 133 (80G of the 1961 Act)",
		description: "Deduction in respect of donations to eligible funds and charitable institutions",
	},
	TaxRefSection11: {
		section1961: "11", section2025: "334", form1961: "Form 10B", form2025: "Form 112",
		label1961: "Section 11", label2025: "Section 334", dual2025: "Section 334 (11 of the 1961 Act)",
		description: "Exemption of income from property held for charitable or religious purposes",
	},
	TaxRefSection12AB: {
		section1961: "12AB", section2025: "332", form1961: "Form 10A/10AB", form2025: "Form 104/105",
		label1961: "Section 12AB", label2025: "Section 332", dual2025: "Section 332 (12AB of the 1961 Act)",
		description: "Registration of charitable trusts and registered non-profit organizations",
	},
	TaxRefForm24Q: {
		section1961: "192", section2025: "392", form1961: "Form 24Q", form2025: "Form 138",
		label1961: "Form 24Q", label2025: "Form 138", dual2025: "Form 138 (Form 24Q)",
		description: "Quarterly statement of tax deducted at source on salaries",
	},
	TaxRefForm26Q: {
		section1961: "200(3)", section2025: "397(3)", form1961: "Form 26Q", form2025: "Form 140",
		label1961: "Form 26Q", label2025: "Form 140", dual2025: "Form 140 (Form 26Q)",
		description: "Quarterly statement of tax deducted at source on non-salary payments",
	},
	TaxRefForm10BD: {
		section1961: "80G(5)(viii)", section2025: "354", form1961: "Form 10BD", form2025: "Form 113",
		label1961: "Form 10BD", label2025: "Form 113", dual2025: "Form 113 (Form 10BD)",
		description: "Annual statement of donations received by eligible donee institutions",
	},
	TaxRefForm10BE: {
		section1961: "80G(5)(ix)", section2025: "354", form1961: "Form 10BE", form2025: "Form 114",
		label1961: "Form 10BE", label2025: "Form 114", dual2025: "Form 114 (Form 10BE)",
		description: "Certificate of donation issued to donors for claiming tax deduction",
	},
}

func lookupTaxRefSpec(key TaxRefKey) (taxRefSpec, bool) {
	spec, ok := taxRefSpecs[key]
	return spec, ok
}

func utcDateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// ActiveTaxAct returns TaxAct2025 when the calendar date of asOf (in its timezone, e.g. IST or UTC)
// is on or after 1 April 2026 (FY 2026-27 onwards), and TaxAct1961 for all earlier dates.
// For UTC server timestamps that must be evaluated against India's midnight IST boundary,
// use ActiveTaxActIST.
func ActiveTaxAct(asOf time.Time) TaxActVersion {
	if !utcDateOnly(asOf).Before(ita2025EffectiveDate) {
		return TaxAct2025
	}
	return TaxAct1961
}

// ActiveTaxActIST converts asOf to India Standard Time (IST, UTC+05:30) and returns TaxAct2025
// when the IST calendar date is on or after 1 April 2026 (i.e. 2026-03-31 18:30:00 UTC onwards),
// and TaxAct1961 for all earlier instants. Zero heap allocations.
func ActiveTaxActIST(asOf time.Time) TaxActVersion {
	return ActiveTaxAct(asOf.In(istLocation))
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
	effectiveFrom := ita1961EffectiveDate
	activeLabel := spec.label1961
	dualLabel := spec.label1961

	if act == TaxAct2025 {
		effectiveFrom = ita2025EffectiveDate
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
