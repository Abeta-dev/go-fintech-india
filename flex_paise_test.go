// SPDX-License-Identifier: MIT

package fintechin

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
)

func TestFlexPaiseHelpersAndMarshal(t *testing.T) {
	m := NewMoney(49995)
	fp := NewFlexPaise(m)

	if fp.Money() != m {
		t.Fatalf("Money() = %v, want %v", fp.Money(), m)
	}
	if fp.Int64() != 49995 {
		t.Fatalf("Int64() = %d, want 49995", fp.Int64())
	}
	if fp.Paise() != 49995 {
		t.Fatalf("Paise() = %d, want 49995", fp.Paise())
	}
	if fp.String() != "499.95" {
		t.Fatalf("String() = %q, want %q", fp.String(), "499.95")
	}

	cases := []struct {
		paise    int64
		wantJSON string
		wantStr  string
	}{
		{0, `"0.00"`, "0.00"},
		{5, `"0.05"`, "0.05"},
		{49995, `"499.95"`, "499.95"},
		{-1250, `"-12.50"`, "-12.50"},
		{math.MaxInt64, `"92233720368547758.07"`, "92233720368547758.07"},
		{math.MinInt64, `"-92233720368547758.08"`, "-92233720368547758.08"},
	}

	for _, tc := range cases {
		f := FlexPaise(tc.paise)
		if got := f.String(); got != tc.wantStr {
			t.Errorf("FlexPaise(%d).String() = %q, want %q", tc.paise, got, tc.wantStr)
		}
		raw, err := json.Marshal(f)
		if err != nil {
			t.Fatalf("json.Marshal(FlexPaise(%d)) failed: %v", tc.paise, err)
		}
		if string(raw) != tc.wantJSON {
			t.Errorf("json.Marshal(FlexPaise(%d)) = %s, want %s", tc.paise, raw, tc.wantJSON)
		}

		// Round-trip into FlexPaise and Money losslessly.
		var decoded FlexPaise
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("json.Unmarshal(%s) into FlexPaise failed: %v", raw, err)
		}
		if decoded != f {
			t.Errorf("round-trip FlexPaise = %d, want %d", decoded, f)
		}

		var decodedMoney Money
		if err := json.Unmarshal(raw, &decodedMoney); err != nil {
			t.Fatalf("json.Unmarshal(%s) into Money failed: %v", raw, err)
		}
		if decodedMoney.Paise() != tc.paise {
			t.Errorf("round-trip Money = %d, want %d", decodedMoney.Paise(), tc.paise)
		}
	}
}

func TestFlexPaiseUnmarshalJSON(t *testing.T) {
	validTests := []struct {
		name string
		raw  string
		want int64
	}{
		{"JSON number decimal", `499.95`, 49995},
		{"JSON number integer rupees", `500`, 50000},
		{"JSON number zero", `0`, 0},
		{"JSON number zero decimal", `0.00`, 0},
		{"JSON number negative zero", `-0`, 0},
		{"JSON number single fraction digit", `12.5`, 1250},
		{"JSON number sub-rupee", `0.05`, 5},
		{"JSON number negative decimal", `-499.95`, -49995},
		{"JSON number negative integer", `-500`, -50000},
		{"JSON number exact MaxInt64 paise", `92233720368547758.07`, math.MaxInt64},
		{"JSON number exact MinInt64 paise", `-92233720368547758.08`, math.MinInt64},
		{"JSON number exact MinInt64+1 paise", `-92233720368547758.07`, math.MinInt64 + 1},
		{"JSON string decimal", `"499.95"`, 49995},
		{"JSON string integer rupees", `"500"`, 50000},
		{"JSON string single fraction digit", `"12.5"`, 1250},
		{"JSON string zero", `"0"`, 0},
		{"JSON string negative zero", `"-0.00"`, 0},
		{"JSON string negative", `"-499.95"`, -49995},
		{"JSON string with whitespace", `"  499.95  "`, 49995},
		{"JSON string leading zeros", `"00500.05"`, 50005},
		{"JSON string escaped unicode digits", `"\u003499.95"`, 49995},
		{"JSON string escaped whitespace", `"\t 12.50 \n"`, 1250},
		{"JSON number padded with RFC 8259 whitespace", " \t\n\r499.95\r\n\t ", 49995},
		{"JSON string exact MaxInt64 paise", `"92233720368547758.07"`, math.MaxInt64},
		{"JSON string exact MinInt64 paise", `"-92233720368547758.08"`, math.MinInt64},
		{"JSON classic float drift 19.99", `19.99`, 1999},
		{"JSON classic float drift 0.29", `0.29`, 29},
		{"JSON classic float drift 9999999999999.99", `9999999999999.99`, 999999999999999},
	}

	for _, tt := range validTests {
		t.Run(tt.name, func(t *testing.T) {
			var got FlexPaise
			if err := json.Unmarshal([]byte(tt.raw), &got); err != nil {
				t.Fatalf("json.Unmarshal(%s) unexpected error: %v", tt.raw, err)
			}
			if got.Int64() != tt.want {
				t.Errorf("json.Unmarshal(%s) = %d, want %d", tt.raw, got.Int64(), tt.want)
			}
		})
	}

	invalidTests := []struct {
		name string
		raw  string
	}{
		{"empty bytes", ``},
		{"whitespace bytes", `   `},
		{"null literal", `null`},
		{"empty string", `""`},
		{"whitespace string", `"   "`},
		{"boolean true", `true`},
		{"boolean false", `false`},
		{"empty object", `{}`},
		{"empty array", `[]`},
		{"malformed quoted string", `"unterminated`},
		{"single quote byte", `"`},
		{"embedded unescaped double quote", `"499"95"`},
		{"unescaped control tab inside string", "\"499\t95\""},
		{"malformed json escape sequence", `"\x34"`},
		{"unquoted leading zero 00", `00`},
		{"unquoted leading zero 01", `01`},
		{"unquoted leading zero decimal", `00500.05`},
		{"unquoted negative leading zero -00", `-00`},
		{"unquoted negative leading zero -01", `-01`},
		{"non-JSON unicode NBSP prefix unquoted", "\u00a0499.95"},
		{"non-JSON unicode NBSP suffix unquoted", "499.95\u00a0"},
		{"non-JSON unicode NBSP prefix quoted", "\u00a0\"499.95\""},
		{"non-JSON vertical tab prefix", "\v499.95"},
		{"non-JSON form feed prefix", "\f499.95"},
		{"bare minus string", `"-"`},
		{"double minus string", `"--1"`},
		{"trailing garbage integer", `"500abc"`},
		{"trailing garbage decimal", `"499.95xyz"`},
		{"unicode devanagari digits", `"४९९.९५"`},
		{"unicode arabic-indic digits", `"٤٩٩.٩٥"`},
		{"unicode fractional digit", `"12.५"`},
		{"leading plus string", `"+499.95"`},
		{"non-numeric string", `"abc"`},
		{"NaN string", `"NaN"`},
		{"Inf string", `"Inf"`},
		{"-Inf string", `"-Inf"`},
		{"raw NaN", `NaN`},
		{"scientific notation number", `1e2`},
		{"scientific notation string", `"4.9995e2"`},
		{"scientific notation uppercase", `"1E5"`},
		{"three fractional digits number", `12.345`},
		{"three fractional digits string", `"12.340"`},
		{"trailing dot", `"12."`},
		{"leading dot", `".50"`},
		{"negative leading dot", `"-.50"`},
		{"invalid char in fraction", `"12.3a"`},
		{"multiple dots", `"12.3.4"`},
		{"grouping comma", `"1,000.00"`},
		{"currency symbol", `"₹500.00"`},
		{"positive paise overflow +1", `92233720368547758.08`},
		{"negative paise overflow -1", `-92233720368547758.09`},
		{"rupee overflow on last digit", `92233720368547759`},
		{"rupee overflow extra digit", `922337203685477580`},
		{"negative rupee overflow", `-92233720368547759`},
		{"string positive overflow", `"92233720368547758.08"`},
		{"string negative overflow", `"-92233720368547758.09"`},
	}

	for _, tt := range invalidTests {
		t.Run(tt.name, func(t *testing.T) {
			got := FlexPaise(12345)
			err := got.UnmarshalJSON([]byte(tt.raw))
			if !errors.Is(err, ErrInvalidFlexPaise) {
				t.Errorf("UnmarshalJSON(%s) error = %v, want ErrInvalidFlexPaise", tt.raw, err)
			}
			// Must remain untouched on failure.
			if got != FlexPaise(12345) {
				t.Errorf("UnmarshalJSON(%s) mutated receiver to %d on error", tt.raw, got)
			}
		})
	}
}

func TestFlexPaiseOptionalPointerNull(t *testing.T) {
	type payload struct {
		Amount *FlexPaise `json:"amount"`
	}
	var p payload
	if err := json.Unmarshal([]byte(`{"amount":null}`), &p); err != nil {
		t.Fatalf("unexpected error for nullable *FlexPaise: %v", err)
	}
	if p.Amount != nil {
		t.Fatalf("expected nil pointer for JSON null, got %v", *p.Amount)
	}
}

func TestFlexPaiseUnmarshalJSONZeroAllocs(t *testing.T) {
	cases := []struct {
		name string
		raw  []byte
		want int64
	}{
		{"Number", []byte(`499.95`), 49995},
		{"String", []byte(`"499.95"`), 49995},
		{"StringWithSpaces", []byte(`"  499.95  "`), 49995},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var f FlexPaise
			allocs := testing.AllocsPerRun(100, func() {
				if err := f.UnmarshalJSON(tc.raw); err != nil {
					t.Fatalf("UnmarshalJSON(%s) failed: %v", tc.raw, err)
				}
			})
			if f.Int64() != tc.want {
				t.Fatalf("got %d, want %d", f.Int64(), tc.want)
			}
			if allocs != 0 {
				t.Errorf("UnmarshalJSON(%s) allocated %.1f allocs/op, want 0", tc.raw, allocs)
			}
		})
	}
}

func BenchmarkFlexPaiseUnmarshalJSON(b *testing.B) {
	rawNum := []byte(`499.95`)
	rawStr := []byte(`"499.95"`)
	rawEsc := []byte(`"\u003499.95"`)

	b.Run("Number", func(b *testing.B) {
		b.ReportAllocs()
		var f FlexPaise
		for i := 0; i < b.N; i++ {
			_ = f.UnmarshalJSON(rawNum)
		}
	})
	b.Run("String", func(b *testing.B) {
		b.ReportAllocs()
		var f FlexPaise
		for i := 0; i < b.N; i++ {
			_ = f.UnmarshalJSON(rawStr)
		}
	})
	b.Run("StringEscaped", func(b *testing.B) {
		b.ReportAllocs()
		var f FlexPaise
		for i := 0; i < b.N; i++ {
			_ = f.UnmarshalJSON(rawEsc)
		}
	})
}
