package fintechin

import (
	"errors"
	"strings"
	"time"
)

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
