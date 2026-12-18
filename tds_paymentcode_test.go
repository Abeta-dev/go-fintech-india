package fintechin

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestTDSPaymentCode(t *testing.T) {
	after := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	before := after.AddDate(0, 0, -1)
	cases := []struct {
		section string
		kind    DeducteeKind
		code    string
	}{
		{"194C", DeducteeKindIndividualHUF, "393(1)-1023"},
		{"194c", DeducteeKindOther, "393(1)-1024"},
		{" 194 A ", DeducteeKindUnspecified, "393(1)-1021"},
		{"194J(a)", DeducteeKindOther, "393(1)-1026"},
		{"194J(B)", DeducteeKindIndividualHUF, "393(1)-1027"},
		{"194R", DeducteeKindUnspecified, "393(1)-1033"},
	}
	for _, tc := range cases {
		got, err := TDSPaymentCode(tc.section, tc.kind, after)
		if err != nil || got.PaymentCode != tc.code || got.Act != TaxAct2025 || got.ChallanCode != tc.code[len("393(1)-"):] || got.Citation == "" {
			t.Errorf("TDSPaymentCode(%q,%q) = %+v, %v; want %s", tc.section, tc.kind, got, err, tc.code)
		}
		old, err := TDSPaymentCode(tc.section, tc.kind, before)
		if err != nil || old.Act != TaxAct1961 || old.PaymentCode != "" || old.ChallanCode != "" || old.Citation == "" {
			t.Errorf("1961 TDSPaymentCode(%q) = %+v, %v", tc.section, old, err)
		}
	}
	if z, err := TDSPaymentCode("194C", DeducteeKindOther, time.Time{}); err != nil || z.Act != TaxAct1961 {
		t.Errorf("zero time must resolve to the 1961 Act, got %+v %v", z, err)
	}

	errCases := []struct {
		section string
		kind    DeducteeKind
		want    error
	}{
		{"", DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{"195", DeducteeKindOther, ErrUnknownTDSPaymentSection},
		{"194C", DeducteeKind("PVT"), ErrUnknownDeducteeKind},
		{"194J", DeducteeKindOther, ErrAmbiguousTDSSection},
		{"194I", DeducteeKindOther, ErrAmbiguousTDSSection},
		{"194C", DeducteeKindUnspecified, ErrDeducteeKindRequired},
	}
	for _, tc := range errCases {
		if _, err := TDSPaymentCode(tc.section, tc.kind, after); !errors.Is(err, tc.want) {
			t.Errorf("TDSPaymentCode(%q,%q) err = %v, want %v", tc.section, tc.kind, err, tc.want)
		}
	}
}

func TestTDSPaymentCodeMatchesThresholdCodes(t *testing.T) {
	fy := FinancialYear{Year: 2026}
	asOf := fy.StartDate()
	for _, route := range paymentCodeRoutes {
		if route.ambiguous || route.code194A != "" {
			continue
		}
		for _, kind := range []DeducteeKind{DeducteeKindIndividualHUF, DeducteeKindOther} {
			res, err := TDSPaymentCode(route.legacy, kind, asOf)
			if err != nil {
				t.Fatal(err)
			}
			sec := route.other
			if kind == DeducteeKindIndividualHUF {
				sec = route.ind
			}
			rule, err := TDSThreshold(sec, fy)
			if err != nil || rule.StatutoryCode != res.PaymentCode {
				t.Errorf("%s/%s: TDSPaymentCode %q != TDSThreshold %q (%v)", route.legacy, kind, res.PaymentCode, rule.StatutoryCode, err)
			}
		}
	}
}

func TestDeducteeKindFromPAN(t *testing.T) {
	for pan, want := range map[string]DeducteeKind{"ABCPE1234F": DeducteeKindIndividualHUF, "ABCHE1234F": DeducteeKindIndividualHUF, "ABCCE1234F": DeducteeKindOther} {
		if got, err := DeducteeKindFromPAN(pan); err != nil || got != want {
			t.Errorf("DeducteeKindFromPAN(%q) = %q, %v; want %q", pan, got, err, want)
		}
	}
	if got, err := DeducteeKindFromPAN("bad"); err == nil || got != DeducteeKindUnspecified {
		t.Errorf("expected error for invalid PAN, got %q, %v", got, err)
	}
}

func ExampleTDSPaymentCode() {
	res, _ := TDSPaymentCode("194C", DeducteeKindIndividualHUF, time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC))
	fmt.Println(res.PaymentCode, res.ChallanCode)
	// Output: 393(1)-1023 1023
}
