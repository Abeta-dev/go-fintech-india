package fintechin

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestParseINRExact(t *testing.T) {
	for _, in := range []string{"₹1,234.50", "1234.5", "1234", "-₹50,000.00", "0.01"} {
		want, err := ParseINR(in)
		if err != nil {
			t.Fatalf("ParseINR(%q): %v", in, err)
		}
		got, err := ParseINRExact(in)
		if err != nil || got != want {
			t.Fatalf("ParseINRExact(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"1.005", "₹12,34,567.891", "-0.001"} {
		if _, err := ParseINRExact(in); !errors.Is(err, ErrSubPaisa) {
			t.Fatalf("ParseINRExact(%q) error = %v, want ErrSubPaisa", in, err)
		}
	}
	if _, err := ParseINRExact("abc"); err == nil || errors.Is(err, ErrSubPaisa) {
		t.Fatalf("ParseINRExact(abc) error = %v, want a parse error", err)
	}
	if _, err := ParseINRExact(""); err == nil {
		t.Fatal("ParseINRExact(\"\") should fail")
	}
}

func TestAgingReport_AddInvoiceChecked(t *testing.T) {
	asOf := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	r := NewAgingReport(asOf)
	cases := []struct {
		days int
		get  func() Money
	}{
		{10, func() Money { return r.Bucket0To30 }},
		{45, func() Money { return r.Bucket31To60 }},
		{75, func() Money { return r.Bucket61To90 }},
		{120, func() Money { return r.Bucket91To180 }},
		{400, func() Money { return r.BucketAbove180 }},
	}
	for _, c := range cases {
		if err := r.AddInvoiceChecked("inv", asOf.AddDate(0, 0, -c.days), NewMoney(100)); err != nil {
			t.Fatal(err)
		}
		if c.get() != NewMoney(100) {
			t.Fatalf("bucket for %d days = %v", c.days, c.get())
		}
	}
	if r.Total != NewMoney(500) || len(r.Items) != 5 {
		t.Fatalf("total = %v, items = %d", r.Total, len(r.Items))
	}

	big := NewAgingReport(asOf)
	if err := big.AddInvoiceChecked("a", asOf, NewMoney(math.MaxInt64)); err != nil {
		t.Fatal(err)
	}
	if err := big.AddInvoiceChecked("b", asOf, NewMoney(1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("bucket overflow error = %v", err)
	}
	if big.Bucket0To30 != NewMoney(math.MaxInt64) || len(big.Items) != 1 {
		t.Fatal("a failed add must leave the report unchanged")
	}

	split := NewAgingReport(asOf)
	_ = split.AddInvoiceChecked("a", asOf, NewMoney(math.MaxInt64))
	if err := split.AddInvoiceChecked("b", asOf.AddDate(0, 0, -45), NewMoney(1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("total overflow error = %v", err)
	}
	if !split.Bucket31To60.IsZero() || len(split.Items) != 1 {
		t.Fatal("a failed total add must leave the bucket unchanged")
	}
}
