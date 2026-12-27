package fintechin

import (
	"errors"
	"math"
	"testing"
)

func TestMoneyCheckedArithmetic(t *testing.T) {
	t.Parallel()

	maxM, minM := NewMoney(math.MaxInt64), NewMoney(math.MinInt64)
	overflows := []struct {
		name string
		fn   func() (Money, error)
	}{
		{"max+1", func() (Money, error) { return maxM.AddChecked(NewMoney(1)) }},
		{"min+-1", func() (Money, error) { return minM.AddChecked(NewMoney(-1)) }},
		{"min-1", func() (Money, error) { return minM.SubChecked(NewMoney(1)) }},
		{"0-min", func() (Money, error) { return NewMoney(0).SubChecked(minM) }},
		{"max-(-1)", func() (Money, error) { return maxM.SubChecked(NewMoney(-1)) }},
		{"max*2", func() (Money, error) { return maxM.MulChecked(2) }},
		{"min*-1", func() (Money, error) { return minM.MulChecked(-1) }},
		{"-1*min", func() (Money, error) { return NewMoney(-1).MulChecked(math.MinInt64) }},
		{"large*large", func() (Money, error) { return NewMoney(1 << 40).MulChecked(1 << 30) }},
		{"rupees max", func() (Money, error) { return NewMoneyFromRupeesChecked(math.MaxInt64 / 50) }},
		{"rupees min", func() (Money, error) { return NewMoneyFromRupeesChecked(math.MinInt64 / 50) }},
	}
	for _, tc := range overflows {
		if _, err := tc.fn(); !errors.Is(err, ErrMoneyOverflow) {
			t.Errorf("%s: expected ErrMoneyOverflow, got %v", tc.name, err)
		}
	}

	// The unchecked forms still wrap, which is what the checked forms exist to catch.
	if got := maxM.Add(NewMoney(1)).Paise(); got != math.MinInt64 {
		t.Fatalf("Add should keep wrapping semantics, got %d", got)
	}
	if got := NewMoneyFromRupees(math.MaxInt64 / 50).Paise(); got >= 0 {
		t.Fatalf("NewMoneyFromRupees should keep wrapping semantics, got %d", got)
	}

	ok := []struct {
		name string
		fn   func() (Money, error)
		want int64
	}{
		{"add", func() (Money, error) { return NewMoney(150).AddChecked(NewMoney(-50)) }, 100},
		{"add to max", func() (Money, error) { return NewMoney(math.MaxInt64 - 1).AddChecked(NewMoney(1)) }, math.MaxInt64},
		{"sub", func() (Money, error) { return NewMoney(150).SubChecked(NewMoney(200)) }, -50},
		{"sub to min", func() (Money, error) { return NewMoney(math.MinInt64 + 1).SubChecked(NewMoney(1)) }, math.MinInt64},
		{"mul", func() (Money, error) { return NewMoney(-125).MulChecked(-4) }, 500},
		{"mul zero amount", func() (Money, error) { return NewMoney(0).MulChecked(math.MaxInt64) }, 0},
		{"mul zero factor", func() (Money, error) { return maxM.MulChecked(0) }, 0},
		{"mul min by one", func() (Money, error) { return minM.MulChecked(1) }, math.MinInt64},
		{"rupees", func() (Money, error) { return NewMoneyFromRupeesChecked(-1234) }, -123400},
		{"rupees edge", func() (Money, error) { return NewMoneyFromRupeesChecked(math.MaxInt64 / 100) }, (math.MaxInt64 / 100) * 100},
	}
	for _, tc := range ok {
		got, err := tc.fn()
		if err != nil || got.Paise() != tc.want {
			t.Errorf("%s: got %d, %v; want %d", tc.name, got.Paise(), err, tc.want)
		}
	}
}

func TestNewMoneyFromFloatRoundsTheDecimalValue(t *testing.T) {
	t.Parallel()

	cases := map[float64]int64{
		1.005:     101, // float64 nearest to 1.005 is 1.00499999999999989...
		-1.005:    -101,
		2.675:     268,
		0.015:     2,
		1.004:     100,
		123.456:   12346,
		-50.25:    -5025,
		0.1 + 0.2: 30, // 0.30000000000000004 rounds to 30 paise
		1e-100:    0,
		5e-324:    0,
	}
	for in, want := range cases {
		if got := NewMoneyFromFloat(in).Paise(); got != want {
			t.Errorf("NewMoneyFromFloat(%v) = %d, want %d", in, got, want)
		}
	}
	if got := NewMoneyFromFloat(-1e20).Paise(); got != math.MinInt64 {
		t.Fatalf("NewMoneyFromFloat(-1e20) = %d, want MinInt64", got)
	}
	if got := NewMoneyFromFloat(1e308).Paise(); got != math.MaxInt64 {
		t.Fatalf("NewMoneyFromFloat(1e308) = %d, want MaxInt64", got)
	}
	if got := NewMoneyFromFloat(9.25e16).Paise(); got != math.MaxInt64 {
		t.Fatalf("NewMoneyFromFloat(9.25e16) = %d, want MaxInt64", got)
	}
	if got := NewMoneyFromFloat(math.Inf(-1)).Paise(); got != math.MinInt64 {
		t.Fatalf("NewMoneyFromFloat(-Inf) = %d, want MinInt64", got)
	}

	var m Money
	if err := m.UnmarshalJSON([]byte(`1.005e0`)); err != nil || m.Paise() != 101 {
		t.Fatalf("UnmarshalJSON(1.005e0) = %d, %v; want 101", m.Paise(), err)
	}
	if err := m.UnmarshalJSON([]byte(`{"inr":9.25e16}`)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("UnmarshalJSON({inr:9.25e16}) = %v, want ErrMoneyOverflow", err)
	}
	if err := m.UnmarshalJSON([]byte(`{"inr":1e308}`)); !errors.Is(err, ErrMoneyOverflow) {
		t.Fatalf("UnmarshalJSON({inr:1e308}) = %v, want ErrMoneyOverflow", err)
	}
}
