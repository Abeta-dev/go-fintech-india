package fintechin

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTDSPaymentCode(t *testing.T) {
	after := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	before := after.AddDate(0, 0, -1)
	ist := time.FixedZone("IST", 5*3600+30*60)
	afterIST := time.Date(2026, time.April, 1, 0, 30, 0, 0, ist)
	beforeIST := time.Date(2026, time.March, 31, 23, 59, 59, 0, ist)

	cases := []struct {
		section      string
		kind         DeducteeKind
		wantSection  string
		wantKind     DeducteeKind
		wantCode     string
		wantChallan  string
		wantSubInCit string
	}{
		{"194C", DeducteeKindIndividualHUF, "194C", DeducteeKindIndividualHUF, "393(1)-1023", "1023", "194C of the 1961 Act"},
		{"194c", DeducteeKindOther, "194C", DeducteeKindOther, "393(1)-1024", "1024", "194C of the 1961 Act"},
		{"194-C", DeducteeKindIndividualHUF, "194C", DeducteeKindIndividualHUF, "393(1)-1023", "1023", "194C of the 1961 Act"},
		{string(TDSSection194CIndividual), DeducteeKindUnspecified, "194C", DeducteeKindIndividualHUF, "393(1)-1023", "1023", "194C of the 1961 Act"},
		{string(TDSSection194CIndividual), DeducteeKindIndividualHUF, "194C", DeducteeKindIndividualHUF, "393(1)-1023", "1023", "194C of the 1961 Act"},
		{string(TDSSection194COther), DeducteeKindUnspecified, "194C", DeducteeKindOther, "393(1)-1024", "1024", "194C of the 1961 Act"},
		{string(TDSSection194COther), DeducteeKindOther, "194C", DeducteeKindOther, "393(1)-1024", "1024", "194C of the 1961 Act"},
		{"194A(BANK_SENIOR)", DeducteeKindUnspecified, "194A(BANK_SENIOR)", DeducteeKindUnspecified, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194A(BANK-SENIOR)", DeducteeKindUnspecified, "194A(BANK_SENIOR)", DeducteeKindUnspecified, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194-A(BANK-SENIOR)", DeducteeKindUnspecified, "194A(BANK_SENIOR)", DeducteeKindUnspecified, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194A(BANK SENIOR)", DeducteeKindUnspecified, "194A(BANK_SENIOR)", DeducteeKindUnspecified, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194A-BANK-SENIOR", DeducteeKindUnspecified, "194A(BANK_SENIOR)", DeducteeKindUnspecified, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194A_BANK_SENIOR", DeducteeKindIndividualHUF, "194A(BANK_SENIOR)", DeducteeKindIndividualHUF, "393(1)-1020", "1020", "194A(BANK_SENIOR) of the 1961 Act"},
		{"194A(BANK)", DeducteeKindUnspecified, "194A(BANK)", DeducteeKindUnspecified, "393(1)-1021", "1021", "194A(BANK) of the 1961 Act"},
		{"194A_BANK", DeducteeKindOther, "194A(BANK)", DeducteeKindOther, "393(1)-1021", "1021", "194A(BANK) of the 1961 Act"},
		{"194A(OTHER)", DeducteeKindUnspecified, "194A(OTHER)", DeducteeKindUnspecified, "393(1)-1022", "1022", "194A(OTHER) of the 1961 Act"},
		{" 194-A (OTHER) ", DeducteeKindOther, "194A(OTHER)", DeducteeKindOther, "393(1)-1022", "1022", "194A(OTHER) of the 1961 Act"},
		{"194A_OTHER", DeducteeKindUnspecified, "194A(OTHER)", DeducteeKindUnspecified, "393(1)-1022", "1022", "194A(OTHER) of the 1961 Act"},
		{"194H", DeducteeKindUnspecified, "194H", DeducteeKindUnspecified, "393(1)-1006", "1006", "194H of the 1961 Act"},
		{"194-I(a)", DeducteeKindUnspecified, "194I(a)", DeducteeKindUnspecified, "393(1)-1008", "1008", "194I(a) of the 1961 Act"},
		{string(TDSSection194IPlant), DeducteeKindUnspecified, "194I(a)", DeducteeKindUnspecified, "393(1)-1008", "1008", "194I(a) of the 1961 Act"},
		{"194I(b)", DeducteeKindOther, "194I(b)", DeducteeKindOther, "393(1)-1009", "1009", "194I(b) of the 1961 Act"},
		{string(TDSSection194ILandBuilding), DeducteeKindUnspecified, "194I(b)", DeducteeKindUnspecified, "393(1)-1009", "1009", "194I(b) of the 1961 Act"},
		{"194J(a)", DeducteeKindOther, "194J(a)", DeducteeKindOther, "393(1)-1026", "1026", "194J(a) of the 1961 Act"},
		{string(TDSSection194JTechnical), DeducteeKindUnspecified, "194J(a)", DeducteeKindUnspecified, "393(1)-1026", "1026", "194J(a) of the 1961 Act"},
		{"194-J(B)", DeducteeKindIndividualHUF, "194J(b)", DeducteeKindIndividualHUF, "393(1)-1027", "1027", "194J(b) of the 1961 Act"},
		{string(TDSSection194JProfessional), DeducteeKindUnspecified, "194J(b)", DeducteeKindUnspecified, "393(1)-1027", "1027", "194J(b) of the 1961 Act"},
		{"194J(ba)", DeducteeKindUnspecified, "194J(ba)", DeducteeKindUnspecified, "393(1)-1028", "1028", "194J(ba) of the 1961 Act"},
		{"194J(DIRECTOR)", DeducteeKindIndividualHUF, "194J(ba)", DeducteeKindIndividualHUF, "393(1)-1028", "1028", "194J(ba) of the 1961 Act"},
		{"194J_DIRECTOR", DeducteeKindUnspecified, "194J(ba)", DeducteeKindUnspecified, "393(1)-1028", "1028", "194J(ba) of the 1961 Act"},
		{"194-O", DeducteeKindUnspecified, "194O", DeducteeKindUnspecified, "393(1)-1035", "1035", "194O of the 1961 Act"},
		{"194Q", DeducteeKindUnspecified, "194Q", DeducteeKindUnspecified, "393(1)-1031", "1031", "194Q of the 1961 Act"},
		{"194R", DeducteeKindUnspecified, "194R", DeducteeKindUnspecified, "393(1)-1033", "1033", "194R of the 1961 Act"},
		{"194R(INKIND)", DeducteeKindUnspecified, "194R(INKIND)", DeducteeKindUnspecified, "393(1)-1034", "1034", "194R(INKIND) of the 1961 Act"},
		{"194R_INKIND", DeducteeKindOther, "194R(INKIND)", DeducteeKindOther, "393(1)-1034", "1034", "194R(INKIND) of the 1961 Act"},
		{"194R(IN-KIND)", DeducteeKindUnspecified, "194R(INKIND)", DeducteeKindUnspecified, "393(1)-1034", "1034", "194R(INKIND) of the 1961 Act"},
	}

	for _, tc := range cases {
		for _, asOf := range []time.Time{after, afterIST} {
			got, err := TDSPaymentCode(tc.section, tc.kind, asOf)
			if err != nil {
				t.Fatalf("TDSPaymentCode(%q, %q, %v) unexpected error: %v", tc.section, tc.kind, asOf, err)
			}
			if got.Section != tc.wantSection || got.DeducteeKind != tc.wantKind || got.Act != TaxAct2025 ||
				got.PaymentCode != tc.wantCode || got.ChallanCode != tc.wantChallan {
				t.Errorf("TDSPaymentCode(%q, %q, %v) = %+v, want section=%q kind=%q code=%q challan=%q",
					tc.section, tc.kind, asOf, got, tc.wantSection, tc.wantKind, tc.wantCode, tc.wantChallan)
			}
			if !strings.Contains(got.Citation, "Section 393(1)") || !strings.Contains(got.Citation, tc.wantSubInCit) || !strings.Contains(got.Citation, tc.wantCode) {
				t.Errorf("TDSPaymentCode(%q) 2025 citation = %q; must preserve sub-clause %q and code %q",
					tc.section, got.Citation, tc.wantSubInCit, tc.wantCode)
			}
		}

		for _, asOf := range []time.Time{before, beforeIST} {
			old, err := TDSPaymentCode(tc.section, tc.kind, asOf)
			if err != nil {
				t.Fatalf("1961 TDSPaymentCode(%q, %q, %v) unexpected error: %v", tc.section, tc.kind, asOf, err)
			}
			if old.Section != tc.wantSection || old.DeducteeKind != tc.wantKind || old.Act != TaxAct1961 ||
				old.PaymentCode != "" || old.ChallanCode != "" || !strings.Contains(old.Citation, tc.wantSection) {
				t.Errorf("1961 TDSPaymentCode(%q, %q, %v) = %+v", tc.section, tc.kind, asOf, old)
			}
		}
	}

	// Zero asOf must fail closed with ErrInvalidDate.
	if _, err := TDSPaymentCode("194C", DeducteeKindOther, time.Time{}); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("TDSPaymentCode with zero time err = %v, want ErrInvalidDate", err)
	}
	if _, err := TDSPaymentCodeIST("194C", DeducteeKindOther, time.Time{}); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("TDSPaymentCodeIST with zero time err = %v, want ErrInvalidDate", err)
	}

	// IST boundary: 2026-03-31 18:29:59 UTC (23:59:59 IST) -> ITA 1961; 2026-03-31 18:30:00 UTC (00:00:00 Apr 1 IST) -> ITA 2025.
	// Verify cutoff independence across arbitrary input timezones (UTC, UTC-07:00 PDT, UTC+09:00 JST).
	pdt := time.FixedZone("PDT", -7*3600)
	jst := time.FixedZone("JST", 9*3600)
	for _, preTs := range []time.Time{
		time.Date(2026, time.March, 31, 18, 29, 59, 0, time.UTC),
		time.Date(2026, time.March, 31, 11, 29, 59, 0, pdt),
		time.Date(2026, time.April, 1, 3, 29, 59, 0, jst),
	} {
		preIST, err := TDSPaymentCodeIST("194C", DeducteeKindIndividualHUF, preTs)
		if err != nil || preIST.Act != TaxAct1961 || preIST.PaymentCode != "" {
			t.Errorf("TDSPaymentCodeIST(%v) = %+v, %v; want TaxAct1961", preTs, preIST, err)
		}
	}
	for _, postTs := range []time.Time{
		time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC),
		time.Date(2026, time.March, 31, 11, 30, 0, 0, pdt),
		time.Date(2026, time.April, 1, 3, 30, 0, 0, jst),
	} {
		postIST, err := TDSPaymentCodeIST("194C", DeducteeKindIndividualHUF, postTs)
		if err != nil || postIST.Act != TaxAct2025 || postIST.PaymentCode != "393(1)-1023" {
			t.Errorf("TDSPaymentCodeIST(%v) = %+v, %v; want TaxAct2025 393(1)-1023", postTs, postIST, err)
		}
	}

	errCases := []struct {
		section string
		kind    DeducteeKind
		want    error
	}{
		{"", DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{"   \t\n\r\f\v---___  ", DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{"195", DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{strings.Repeat("194C", 16), DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{"194C", DeducteeKind("PVT"), ErrUnknownDeducteeKind},
		{"194R", DeducteeKind("BOGUS"), ErrUnknownDeducteeKind},
		{"194C_IND", DeducteeKind("BOGUS"), ErrUnknownDeducteeKind},
		{"194A", DeducteeKindUnspecified, ErrAmbiguousTDSSection},
		{" 194-A ", DeducteeKindOther, ErrAmbiguousTDSSection},
		{"194I", DeducteeKindOther, ErrAmbiguousTDSSection},
		{"194J", DeducteeKindOther, ErrAmbiguousTDSSection},
		{"194C", DeducteeKindUnspecified, ErrDeducteeKindRequired},
		{string(TDSSection194CIndividual), DeducteeKindOther, ErrConflictingDeducteeKind},
		{string(TDSSection194COther), DeducteeKindIndividualHUF, ErrConflictingDeducteeKind},
		{"194C-IND", DeducteeKindOther, ErrConflictingDeducteeKind},
		{"194C-OTH", DeducteeKindIndividualHUF, ErrConflictingDeducteeKind},
	}
	for _, tc := range errCases {
		for _, asOf := range []time.Time{before, after} {
			if _, err := TDSPaymentCode(tc.section, tc.kind, asOf); !errors.Is(err, tc.want) {
				t.Errorf("TDSPaymentCode(%q, %q, %v) err = %v, want %v", tc.section, tc.kind, asOf, err, tc.want)
			}
		}
	}
}

func TestPaymentCodeRegistryInvariants(t *testing.T) {
	fy := FinancialYear{Year: 2026}
	asOf := fy.StartDate()

	checkSpec := func(label string, canonical string, spec paymentCodeSpec) {
		t.Helper()
		prefix, challan, ok := strings.Cut(spec.paymentCode, "-")
		if !ok || prefix != "393(1)" || len(challan) != 4 {
			t.Fatalf("%s: malformed paymentCode %q", label, spec.paymentCode)
		}
		for i := 0; i < len(challan); i++ {
			if challan[i] < '0' || challan[i] > '9' {
				t.Fatalf("%s: challan %q is not 4 ASCII digits", label, challan)
			}
		}
		if spec.challanCode != challan {
			t.Fatalf("%s: challanCode %q != cut %q", label, spec.challanCode, challan)
		}
		if !strings.Contains(spec.citation2025, canonical) || !strings.Contains(spec.citation2025, spec.paymentCode) {
			t.Fatalf("%s: citation2025 %q missing canonical %q or code %q", label, spec.citation2025, canonical, spec.paymentCode)
		}
	}

	for key, route := range paymentCodeRoutes {
		if route.canonical == "" {
			t.Fatalf("route %q has empty canonical label", key)
		}
		if _, err := ResolveTaxReference(route.taxRef, asOf); err != nil {
			t.Errorf("route %q taxRef %q failed ResolveTaxReference: %v", key, route.taxRef, err)
		}
		if !strings.Contains(route.citation1961, route.canonical) || !strings.Contains(route.citation1961, "Income-tax Act, 1961") {
			t.Errorf("route %q citation1961 = %q malformed", key, route.citation1961)
		}
		if route.ambiguous {
			continue
		}
		checkSpec(key+".direct", route.canonical, route.direct)
		if route.directSec != "" {
			rule, err := TDSThreshold(route.directSec, fy)
			if err != nil || rule.StatutoryCode != route.direct.paymentCode {
				t.Errorf("%s: direct code %q != TDSThreshold(%q) %q (%v)", key, route.direct.paymentCode, route.directSec, rule.StatutoryCode, err)
			}
		}
		if route.byKind {
			checkSpec(key+".ind", route.canonical, route.ind)
			if route.ind.paymentCode == route.direct.paymentCode {
				t.Errorf("%s: byKind route has identical ind and direct codes %q", key, route.ind.paymentCode)
			}
			rule, err := TDSThreshold(route.indSec, fy)
			if err != nil || rule.StatutoryCode != route.ind.paymentCode {
				t.Errorf("%s: ind code %q != TDSThreshold(%q) %q (%v)", key, route.ind.paymentCode, route.indSec, rule.StatutoryCode, err)
			}
		}
	}

	// Verify every TDSSection constant in tdsSectionSpecs is accepted directly by TDSPaymentCode.
	for sec := range tdsSectionSpecs {
		rule, err := TDSThreshold(sec, fy)
		if err != nil {
			t.Fatalf("TDSThreshold(%q) err: %v", sec, err)
		}
		res, err := TDSPaymentCode(string(sec), DeducteeKindUnspecified, asOf)
		if err != nil {
			t.Errorf("TDSPaymentCode(%q) returned error %v; expected library TDSSection alias support", sec, err)
			continue
		}
		if res.PaymentCode != rule.StatutoryCode {
			t.Errorf("TDSPaymentCode(%q) = %q != TDSThreshold %q", sec, res.PaymentCode, rule.StatutoryCode)
		}
	}
}

func TestDeducteeKindFromPAN(t *testing.T) {
	validCases := map[string]DeducteeKind{
		"ABCPE1234F": DeducteeKindIndividualHUF, // P - Individual
		"ABCHE1234F": DeducteeKindIndividualHUF, // H - HUF
		"ABCCE1234F": DeducteeKindOther,         // C - Company
		"ABCFE1234F": DeducteeKindOther,         // F - Firm/LLP
		"ABCAE1234F": DeducteeKindOther,         // A - AOP
		"ABCTE1234F": DeducteeKindOther,         // T - Trust
		"ABCBE1234F": DeducteeKindOther,         // B - BOI
		"ABCLE1234F": DeducteeKindOther,         // L - Local Authority
		"ABCJE1234F": DeducteeKindOther,         // J - Artificial Juridical Person
		"ABCGE1234F": DeducteeKindOther,         // G - Government Agency
	}
	for pan, want := range validCases {
		got, err := DeducteeKindFromPAN(pan)
		if err != nil || got != want {
			t.Errorf("DeducteeKindFromPAN(%q) = %q, %v; want %q, nil", pan, got, err, want)
		}
	}

	errCases := []struct {
		pan  string
		want error
	}{
		{"bad", ErrInvalidPANLength},
		{"", ErrInvalidPANLength},
		{"abcpe1234f", ErrInvalidPANFormat},
		{"ABCDE1234F", ErrInvalidPANEntityType},
		{"ABCZA1234F", ErrInvalidPANEntityType},
	}
	for _, tc := range errCases {
		got, err := DeducteeKindFromPAN(tc.pan)
		if !errors.Is(err, tc.want) || got != DeducteeKindUnspecified {
			t.Errorf("DeducteeKindFromPAN(%q) = %q, %v; want %q, %v", tc.pan, got, err, DeducteeKindUnspecified, tc.want)
		}
	}
}

func TestTDSPaymentCodeZeroAllocs(t *testing.T) {
	after := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	longBad := strings.Repeat("A", 100)

	checks := []struct {
		name string
		fn   func()
	}{
		{"ITA2025_194C", func() { _, _ = TDSPaymentCode("194C", DeducteeKindIndividualHUF, after) }},
		{"ITA2025_194C_IST", func() { _, _ = TDSPaymentCodeIST("194C", DeducteeKindIndividualHUF, after) }},
		{"ITA2025_Normalized_194A_BankSenior_Hyphen", func() { _, _ = TDSPaymentCode("194A(BANK-SENIOR)", DeducteeKindUnspecified, after) }},
		{"ITA2025_Normalized_194A_Other", func() { _, _ = TDSPaymentCode(" 194-A (OTHER) ", DeducteeKindUnspecified, after) }},
		{"ITA2025_Alias_194J_PROF", func() { _, _ = TDSPaymentCode("194J_PROF", DeducteeKindUnspecified, after) }},
		{"ITA1961_194C", func() { _, _ = TDSPaymentCode("194C", DeducteeKindOther, before) }},
		{"ITA1961_194Ia", func() { _, _ = TDSPaymentCode("194-I(a)", DeducteeKindUnspecified, before) }},
		{"ErrAmbiguous_194A", func() { _, _ = TDSPaymentCode("194A", DeducteeKindUnspecified, after) }},
		{"ErrConflicting_194C_IND", func() { _, _ = TDSPaymentCode("194C_IND", DeducteeKindOther, after) }},
		{"ErrInvalidDate", func() { _, _ = TDSPaymentCode("194C", DeducteeKindOther, time.Time{}) }},
		{"ErrUnknownSection", func() { _, _ = TDSPaymentCode("195", DeducteeKindOther, after) }},
		{"ErrUnknownSection_Long", func() { _, _ = TDSPaymentCode(longBad, DeducteeKindOther, after) }},
		{"ErrUnknownKind", func() { _, _ = TDSPaymentCode("194R", DeducteeKind("BOGUS"), after) }},
		{"DeducteeKindFromPAN_Valid", func() { _, _ = DeducteeKindFromPAN("ABCPE1234F") }},
		{"DeducteeKindFromPAN_Invalid", func() { _, _ = DeducteeKindFromPAN("ABCDE1234F") }},
	}

	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(1000, c.fn)
			if allocs != 0 {
				t.Errorf("%s allocated %.2f allocs/op, want 0", c.name, allocs)
			}
		})
	}
}

func BenchmarkTDSPaymentCode(b *testing.B) {
	after := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	before := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)

	b.Run("ITA2025", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = TDSPaymentCode("194C", DeducteeKindIndividualHUF, after)
		}
	})
	b.Run("ITA2025Normalized", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = TDSPaymentCode(" 194-A (OTHER) ", DeducteeKindUnspecified, after)
		}
	})
	b.Run("ITA1961", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = TDSPaymentCode("194C", DeducteeKindOther, before)
		}
	})
	b.Run("Error", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_, _ = TDSPaymentCode("194A", DeducteeKindUnspecified, after)
		}
	})
}

func BenchmarkDeducteeKindFromPAN(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_, _ = DeducteeKindFromPAN("ABCPE1234F")
	}
}
