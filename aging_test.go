package fintechin

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestCategorizeAging(t *testing.T) {
	asOf := time.Date(2025, time.June, 30, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		dueDate time.Time
		want    AgingBucket
	}{
		{
			name:    "Due in future (not yet overdue)",
			dueDate: asOf.AddDate(0, 0, 10),
			want:    Bucket0To30,
		},
		{
			name:    "Due today (0 days)",
			dueDate: asOf,
			want:    Bucket0To30,
		},
		{
			name:    "Overdue 15 days",
			dueDate: asOf.AddDate(0, 0, -15),
			want:    Bucket0To30,
		},
		{
			name:    "Overdue 30 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -30),
			want:    Bucket0To30,
		},
		{
			name:    "Overdue 31 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -31),
			want:    Bucket31To60,
		},
		{
			name:    "Overdue 60 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -60),
			want:    Bucket31To60,
		},
		{
			name:    "Overdue 61 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -61),
			want:    Bucket61To90,
		},
		{
			name:    "Overdue 90 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -90),
			want:    Bucket61To90,
		},
		{
			name:    "Overdue 91 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -91),
			want:    Bucket91To180,
		},
		{
			name:    "Overdue 180 days (boundary)",
			dueDate: asOf.AddDate(0, 0, -180),
			want:    Bucket91To180,
		},
		{
			name:    "Overdue 181 days (>180)",
			dueDate: asOf.AddDate(0, 0, -181),
			want:    BucketAbove180,
		},
		{
			name:    "Overdue 365 days (>180)",
			dueDate: asOf.AddDate(0, 0, -365),
			want:    BucketAbove180,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CategorizeAging(tt.dueDate, asOf)
			if got != tt.want {
				t.Errorf("CategorizeAging() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAgingReport(t *testing.T) {
	asOf := time.Date(2025, time.March, 31, 0, 0, 0, 0, time.UTC)
	report := NewAgingReport(asOf)

	// Add an invoice to each bucket
	// 0-30: 10 days overdue, Rs 1,000 (100000 paise)
	report.AddInvoice("INV-001", asOf.AddDate(0, 0, -10), NewMoneyFromRupees(1000))
	// 31-60: 45 days overdue, Rs 2,000 (200000 paise)
	report.AddInvoice("INV-002", asOf.AddDate(0, 0, -45), NewMoneyFromRupees(2000))
	// 61-90: 75 days overdue, Rs 3,000 (300000 paise)
	report.AddInvoice("INV-003", asOf.AddDate(0, 0, -75), NewMoneyFromRupees(3000))
	// 91-180: 120 days overdue, Rs 4,000 (400000 paise)
	report.AddInvoice("INV-004", asOf.AddDate(0, 0, -120), NewMoneyFromRupees(4000))
	// >180: 200 days overdue, Rs 10,000 (1000000 paise)
	report.AddInvoice("INV-005", asOf.AddDate(0, 0, -200), NewMoneyFromRupees(10000))

	// Also add an invoice via Add (without invoice ID)
	report.Add(asOf.AddDate(0, 0, -5), NewMoneyFromRupees(500))

	// Total should be: 1000 + 2000 + 3000 + 4000 + 10000 + 500 = Rs 20,500
	expectedTotal := NewMoneyFromRupees(20500)
	if report.TotalAmount() != expectedTotal {
		t.Fatalf("TotalAmount() = %v, want %v", report.TotalAmount(), expectedTotal)
	}

	if report.Count() != 6 {
		t.Fatalf("Count() = %d, want 6", report.Count())
	}

	// Bucket checks
	if report.BucketAmount(Bucket0To30) != NewMoneyFromRupees(1500) {
		t.Errorf("Bucket0To30 = %v, want %v", report.BucketAmount(Bucket0To30), NewMoneyFromRupees(1500))
	}
	if report.BucketAmount(Bucket31To60) != NewMoneyFromRupees(2000) {
		t.Errorf("Bucket31To60 = %v, want %v", report.BucketAmount(Bucket31To60), NewMoneyFromRupees(2000))
	}
	if report.BucketAmount(Bucket61To90) != NewMoneyFromRupees(3000) {
		t.Errorf("Bucket61To90 = %v, want %v", report.BucketAmount(Bucket61To90), NewMoneyFromRupees(3000))
	}
	if report.BucketAmount(Bucket91To180) != NewMoneyFromRupees(4000) {
		t.Errorf("Bucket91To180 = %v, want %v", report.BucketAmount(Bucket91To180), NewMoneyFromRupees(4000))
	}
	if report.BucketAmount(BucketAbove180) != NewMoneyFromRupees(10000) {
		t.Errorf("BucketAbove180 = %v, want %v", report.BucketAmount(BucketAbove180), NewMoneyFromRupees(10000))
	}
	if report.BucketAmount(AgingBucket("unknown")) != NewMoney(0) {
		t.Errorf("BucketAmount(unknown) = %v, want 0", report.BucketAmount(AgingBucket("unknown")))
	}

	// Percentage checks
	// BucketAbove180: 10000 / 20500 * 100 = 48.78%
	pctAbove180 := report.Percentage(BucketAbove180)
	expectedPct := (10000.0 / 20500.0) * 100.0
	if math.Abs(pctAbove180-expectedPct) > 0.01 {
		t.Errorf("Percentage(BucketAbove180) = %f, want %f", pctAbove180, expectedPct)
	}

	// Empty report check
	emptyReport := NewAgingReport(asOf)
	if emptyReport.Percentage(Bucket0To30) != 0.0 {
		t.Errorf("expected 0 percentage on empty report")
	}

	// String and AllAgingBuckets
	if len(AllAgingBuckets) != 5 {
		t.Errorf("expected 5 buckets in AllAgingBuckets")
	}
	if Bucket0To30.String() != "0-30 days" {
		t.Errorf("Bucket0To30.String() = %q", Bucket0To30.String())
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

	// A zero amount is recorded and changes no sum.
	if err := r.AddInvoiceChecked("zero", asOf, Money{}); err != nil {
		t.Fatal(err)
	}
	if r.Bucket0To30 != NewMoney(100) || r.Total != NewMoney(500) || len(r.Items) != 6 {
		t.Fatalf("zero add: bucket = %v, total = %v, items = %d", r.Bucket0To30, r.Total, len(r.Items))
	}

	unchanged := func(t *testing.T, name string, rep *AgingReport, want AgingReport, items int) {
		t.Helper()
		if rep.Bucket0To30 != want.Bucket0To30 || rep.Bucket31To60 != want.Bucket31To60 ||
			rep.Total != want.Total || len(rep.Items) != items {
			t.Fatalf("%s: a failed add must leave the report unchanged, got %+v", name, rep)
		}
	}

	big := NewAgingReport(asOf)
	if err := big.AddInvoiceChecked("a", asOf, NewMoney(math.MaxInt64)); err != nil {
		t.Fatal(err)
	}
	before := *big
	if err := big.AddInvoiceChecked("b", asOf, NewMoney(1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("bucket overflow error = %v", err)
	}
	unchanged(t, "same-bucket overflow", big, before, 1)

	split := NewAgingReport(asOf)
	_ = split.AddInvoiceChecked("a", asOf, NewMoney(math.MaxInt64))
	before = *split
	if err := split.AddInvoiceChecked("b", asOf.AddDate(0, 0, -45), NewMoney(1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("total overflow error = %v", err)
	}
	unchanged(t, "split-bucket overflow", split, before, 1)

	under := NewAgingReport(asOf)
	if err := under.AddInvoiceChecked("a", asOf, NewMoney(math.MinInt64)); err != nil {
		t.Fatal(err)
	}
	before = *under
	if err := under.AddInvoiceChecked("b", asOf, NewMoney(-1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("same-bucket underflow error = %v", err)
	}
	unchanged(t, "same-bucket underflow", under, before, 1)

	underSplit := NewAgingReport(asOf)
	_ = underSplit.AddInvoiceChecked("a", asOf, NewMoney(math.MinInt64))
	before = *underSplit
	if err := underSplit.AddInvoiceChecked("b", asOf.AddDate(0, 0, -45), NewMoney(-1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("split-bucket underflow error = %v", err)
	}
	unchanged(t, "split-bucket underflow", underSplit, before, 1)

	// Opposite signs in other buckets keep the total in range while one bucket
	// would overflow; the bucket check alone must reject it.
	cross := NewAgingReport(asOf)
	_ = cross.AddInvoiceChecked("a", asOf, NewMoney(math.MaxInt64))
	_ = cross.AddInvoiceChecked("credit", asOf.AddDate(0, 0, -45), NewMoney(-10))
	before = *cross
	if before.Total != NewMoney(math.MaxInt64-10) {
		t.Fatalf("cross setup total = %v", before.Total)
	}
	if err := cross.AddInvoiceChecked("b", asOf, NewMoney(1)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("cross-sign bucket-only overflow error = %v", err)
	}
	unchanged(t, "cross-sign bucket-only overflow", cross, before, 2)
}
