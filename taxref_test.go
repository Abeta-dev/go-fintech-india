// SPDX-License-Identifier: MIT

package fintechin

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestActiveTaxAct(t *testing.T) {
	ist := time.FixedZone("IST", 5*3600+30*60)

	tests := []struct {
		name string
		asOf time.Time
		want TaxActVersion
	}{
		{"zero time", time.Time{}, TaxAct1961},
		{"historical FY 2024-25", time.Date(2024, time.July, 15, 10, 0, 0, 0, time.UTC), TaxAct1961},
		{"day before cutoff UTC", time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC), TaxAct1961},
		{"day before cutoff IST", time.Date(2026, time.March, 31, 23, 59, 59, 0, ist), TaxAct1961},
		{"exact cutoff UTC", IncomeTaxAct2025EffectiveDate, TaxAct2025},
		{"exact cutoff IST (19:00 prior day UTC)", time.Date(2026, time.April, 1, 0, 30, 0, 0, ist), TaxAct2025},
		{"post cutoff FY 2026-27", time.Date(2026, time.December, 16, 0, 0, 0, 0, time.UTC), TaxAct2025},
		{"future FY 2028-29", time.Date(2028, time.May, 1, 0, 0, 0, 0, time.UTC), TaxAct2025},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ActiveTaxAct(tt.asOf); got != tt.want {
				t.Errorf("ActiveTaxAct(%v) = %q, want %q", tt.asOf, got, tt.want)
			}
		})
	}

	pdt := time.FixedZone("PDT", -7*3600)
	jst := time.FixedZone("JST", 9*3600)
	istTests := []struct {
		name string
		asOf time.Time
		want TaxActVersion
	}{
		{"2026-03-31 18:29:59 UTC is 23:59:59 IST -> ITA 1961", time.Date(2026, time.March, 31, 18, 29, 59, 0, time.UTC), TaxAct1961},
		{"2026-03-31 18:30:00 UTC is Apr 1 00:00:00 IST -> ITA 2025", time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC), TaxAct2025},
		{"2026-03-31 23:59:59 UTC is Apr 1 05:29:59 IST -> ITA 2025", time.Date(2026, time.March, 31, 23, 59, 59, 0, time.UTC), TaxAct2025},
		{"2026-03-31 23:59:59 IST -> ITA 1961", time.Date(2026, time.March, 31, 23, 59, 59, 0, ist), TaxAct1961},
		{"2026-04-01 00:00:00 IST -> ITA 2025", time.Date(2026, time.April, 1, 0, 0, 0, 0, ist), TaxAct2025},
		{"PDT 11:29:59 (23:59:59 IST) -> ITA 1961", time.Date(2026, time.March, 31, 11, 29, 59, 0, pdt), TaxAct1961},
		{"PDT 11:30:00 (00:00:00 Apr 1 IST) -> ITA 2025", time.Date(2026, time.March, 31, 11, 30, 0, 0, pdt), TaxAct2025},
		{"JST 03:29:59 Apr 1 (23:59:59 Mar 31 IST) -> ITA 1961", time.Date(2026, time.April, 1, 3, 29, 59, 0, jst), TaxAct1961},
		{"JST 03:30:00 Apr 1 (00:00:00 Apr 1 IST) -> ITA 2025", time.Date(2026, time.April, 1, 3, 30, 0, 0, jst), TaxAct2025},
	}
	for _, tt := range istTests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ActiveTaxActIST(tt.asOf); got != tt.want {
				t.Errorf("ActiveTaxActIST(%v) = %q, want %q", tt.asOf, got, tt.want)
			}
		})
	}
	if allocs := testing.AllocsPerRun(1000, func() {
		_ = ActiveTaxActIST(time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC))
	}); allocs != 0 {
		t.Errorf("ActiveTaxActIST allocated %.2f allocs/op, want 0", allocs)
	}
}

func TestResolveTaxReferenceAllKeys(t *testing.T) {
	preCutoff := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	postCutoff := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)
	eff1961 := time.Date(1962, time.April, 1, 0, 0, 0, 0, time.UTC)
	eff2025 := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	expected := map[TaxRefKey]struct {
		sec1961   string
		sec2025   string
		form1961  string
		form2025  string
		preLabel  string
		postLabel string
		postDual  string
	}{
		TaxRefTDS192:      {"192", "392", "Form 24Q", "Form 138", "Section 192", "Section 392", "Section 392 (192 of the 1961 Act)"},
		TaxRefTDS194A:     {"194A", "393", "Form 26Q", "Form 140", "Section 194A", "Section 393", "Section 393 (194A of the 1961 Act)"},
		TaxRefTDS194C:     {"194C", "393", "Form 26Q", "Form 140", "Section 194C", "Section 393", "Section 393 (194C of the 1961 Act)"},
		TaxRefTDS194H:     {"194H", "393", "Form 26Q", "Form 140", "Section 194H", "Section 393", "Section 393 (194H of the 1961 Act)"},
		TaxRefTDS194I:     {"194I", "393", "Form 26Q", "Form 140", "Section 194I", "Section 393", "Section 393 (194I of the 1961 Act)"},
		TaxRefTDS194J:     {"194J", "393", "Form 26Q", "Form 140", "Section 194J", "Section 393", "Section 393 (194J of the 1961 Act)"},
		TaxRefTDS194O:     {"194O", "393", "Form 26Q", "Form 140", "Section 194O", "Section 393", "Section 393 (194O of the 1961 Act)"},
		TaxRefTDS194Q:     {"194Q", "393", "Form 26Q", "Form 140", "Section 194Q", "Section 393", "Section 393 (194Q of the 1961 Act)"},
		TaxRefTDS194R:     {"194R", "393", "Form 26Q", "Form 140", "Section 194R", "Section 393", "Section 393 (194R of the 1961 Act)"},
		TaxRefSection80G:  {"80G", "133", "Form 10BE", "Form 114", "Section 80G", "Section 133", "Section 133 (80G of the 1961 Act)"},
		TaxRefSection11:   {"11", "334", "Form 10B", "Form 112", "Section 11", "Section 334", "Section 334 (11 of the 1961 Act)"},
		TaxRefSection12AB: {"12AB", "332", "Form 10A/10AB", "Form 104/105", "Section 12AB", "Section 332", "Section 332 (12AB of the 1961 Act)"},
		TaxRefForm24Q:     {"192", "392", "Form 24Q", "Form 138", "Form 24Q", "Form 138", "Form 138 (Form 24Q)"},
		TaxRefForm26Q:     {"200(3)", "397(3)", "Form 26Q", "Form 140", "Form 26Q", "Form 140", "Form 140 (Form 26Q)"},
		TaxRefForm10BD:    {"80G(5)(viii)", "354", "Form 10BD", "Form 113", "Form 10BD", "Form 113", "Form 113 (Form 10BD)"},
		TaxRefForm10BE:    {"80G(5)(ix)", "354", "Form 10BE", "Form 114", "Form 10BE", "Form 114", "Form 114 (Form 10BE)"},
	}

	keys := ListTaxReferences()
	if len(keys) != len(expected) {
		t.Fatalf("ListTaxReferences() len = %d, want %d", len(keys), len(expected))
	}

	for _, key := range keys {
		want, ok := expected[key]
		if !ok {
			t.Fatalf("unexpected key %q in ListTaxReferences()", key)
		}

		pre, err := ResolveTaxReference(key, preCutoff)
		if err != nil {
			t.Fatalf("ResolveTaxReference(%q, pre) unexpected error: %v", key, err)
		}
		if pre.Key != key || pre.Act != TaxAct1961 || !pre.EffectiveFrom.Equal(eff1961) {
			t.Errorf("pre[%q] metadata = %+v", key, pre)
		}
		if pre.Section1961 != want.sec1961 || pre.Section2025 != want.sec2025 ||
			pre.Form1961 != want.form1961 || pre.Form2025 != want.form2025 {
			t.Errorf("pre[%q] concordance = %+v", key, pre)
		}
		if pre.ActiveLabel != want.preLabel || pre.DualLabel != want.preLabel {
			t.Errorf("pre[%q] labels = (%q, %q), want (%q, %q)", key, pre.ActiveLabel, pre.DualLabel, want.preLabel, want.preLabel)
		}
		if pre.Description == "" {
			t.Errorf("pre[%q] has empty Description", key)
		}

		post, err := ResolveTaxReference(key, postCutoff)
		if err != nil {
			t.Fatalf("ResolveTaxReference(%q, post) unexpected error: %v", key, err)
		}
		if post.Key != key || post.Act != TaxAct2025 || !post.EffectiveFrom.Equal(eff2025) {
			t.Errorf("post[%q] metadata = %+v", key, post)
		}
		if post.ActiveLabel != want.postLabel || post.DualLabel != want.postDual {
			t.Errorf("post[%q] labels = (%q, %q), want (%q, %q)", key, post.ActiveLabel, post.DualLabel, want.postLabel, want.postDual)
		}
	}
}

func TestResolveTaxReferenceUnknownKey(t *testing.T) {
	for _, key := range []TaxRefKey{"", "UNKNOWN_SECTION", "TDS_999"} {
		_, err := ResolveTaxReference(key, IncomeTaxAct2025EffectiveDate)
		if !errors.Is(err, ErrUnknownTaxRefKey) {
			t.Errorf("ResolveTaxReference(%q) err = %v, want ErrUnknownTaxRefKey", key, err)
		}
	}
}

func TestListTaxReferencesDeterministicAndIsolated(t *testing.T) {
	first := ListTaxReferences()
	if !slices.IsSorted(first) {
		t.Fatalf("ListTaxReferences() not sorted: %v", first)
	}

	origZero := first[0]
	first[0] = "MUTATED"

	second := ListTaxReferences()
	if second[0] != origZero {
		t.Fatalf("mutating returned slice corrupted internal registry: got %q, want %q", second[0], origZero)
	}
}

func BenchmarkResolveTaxReference(b *testing.B) {
	asOf := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = ResolveTaxReference(TaxRefTDS194C, asOf)
	}
}
