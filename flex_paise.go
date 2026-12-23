// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
)

// ErrInvalidFlexPaise indicates that a JSON token cannot be parsed as an exact
// decimal Indian Rupee amount within signed int64 paise bounds.
var ErrInvalidFlexPaise = errors.New("fintechin: invalid rupee amount for FlexPaise")

// FlexPaise represents a monetary amount stored as exact signed int64 paise
// (1 INR = 100 paise) whose JSON unmarshaler accepts Indian Rupee values
// encoded as either JSON numbers (e.g. 499.95, 500, 0, -12.5) or JSON strings
// (e.g. "499.95", "500", "12.5", "-12.50") without any float64 intermediate
// arithmetic.
//
// Unlike Money.UnmarshalJSON—which treats raw JSON integers as raw paise—FlexPaise
// always interprets both unquoted JSON numbers and quoted JSON strings as rupees,
// matching payment gateway payloads (such as Cashfree) that express amounts in rupees
// as either numeric or string tokens.
//
// FlexPaise fails closed with ErrInvalidFlexPaise on null, empty values, non-finite
// tokens (NaN/Inf), scientific notation (e/E), more than 2 fractional decimal digits,
// currency symbols or grouping commas, and values overflowing [math.MinInt64, math.MaxInt64]
// paise. For optional JSON fields that may be null, use *FlexPaise.
type FlexPaise int64

// NewFlexPaise converts a Money value into a FlexPaise holding the exact same integer paise.
func NewFlexPaise(m Money) FlexPaise {
	return FlexPaise(m.Paise())
}

// Money returns the FlexPaise amount as a Money value with identical integer paise.
func (f FlexPaise) Money() Money {
	return NewMoney(int64(f))
}

// Int64 returns the underlying signed integer paise count.
func (f FlexPaise) Int64() int64 {
	return int64(f)
}

// Paise returns the underlying signed integer paise count, matching Money.Paise.
func (f FlexPaise) Paise() int64 {
	return int64(f)
}

// String formats f as an exact two-decimal rupee string (e.g. "499.95", "-92233720368547758.08").
func (f FlexPaise) String() string {
	var buf [32]byte
	return string(appendDecimalRupees(buf[:0], int64(f)))
}

// MarshalJSON implements json.Marshaler, emitting the deterministic exact two-decimal
// rupee JSON string (e.g. "499.95", "0.00", "-12.50") so downstream JSON consumers
// never suffer IEEE-754 floating-point precision loss across the full int64 paise range.
func (f FlexPaise) MarshalJSON() ([]byte, error) {
	var buf [32]byte
	b := append(buf[:0], '"')
	b = appendDecimalRupees(b, int64(f))
	b = append(b, '"')
	res := make([]byte, len(b))
	copy(res, b)
	return res, nil
}

// isJSONSpace reports whether c is one of the four RFC 8259 §2 insignificant
// JSON whitespace characters (space, tab, LF, CR).
func isJSONSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// trimJSONSpace trims strictly RFC 8259 §2 JSON whitespace from both ends of b,
// leaving non-JSON Unicode whitespace (such as U+00A0) intact so callers fail closed.
func trimJSONSpace(b []byte) []byte {
	start := 0
	for start < len(b) && isJSONSpace(b[start]) {
		start++
	}
	end := len(b)
	for end > start && isJSONSpace(b[end-1]) {
		end--
	}
	return b[start:end]
}

// UnmarshalJSON implements json.Unmarshaler, parsing either an unquoted RFC 8259 JSON
// decimal rupee number or a quoted JSON decimal rupee string into exact signed int64 paise
// with zero float64 intermediate arithmetic and 0 heap allocations on both numeric and
// unescaped quoted string hot paths.
func (f *FlexPaise) UnmarshalJSON(data []byte) error {
	trimmed := trimJSONSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("%w: empty or null token", ErrInvalidFlexPaise)
	}

	var (
		paise int64
		err   error
	)
	if trimmed[0] == '"' {
		if len(trimmed) < 2 || trimmed[len(trimmed)-1] != '"' {
			return fmt.Errorf("%w: malformed JSON string", ErrInvalidFlexPaise)
		}
		inner := trimmed[1 : len(trimmed)-1]
		hasEscape := false
		for i := 0; i < len(inner); i++ {
			c := inner[i]
			if c == '\\' {
				hasEscape = true
				break
			}
			if c == '"' || c < 0x20 {
				return fmt.Errorf("%w: malformed JSON string", ErrInvalidFlexPaise)
			}
		}
		if hasEscape {
			var s string
			if err := json.Unmarshal(trimmed, &s); err != nil {
				return fmt.Errorf("%w: malformed JSON string: %w", ErrInvalidFlexPaise, err)
			}
			paise, err = parseExactDecimalRupeesBytes(trimJSONSpace([]byte(s)), true)
		} else {
			paise, err = parseExactDecimalRupeesBytes(trimJSONSpace(inner), true)
		}
	} else {
		paise, err = parseExactDecimalRupeesBytes(trimmed, false)
	}
	if err != nil {
		return err
	}
	*f = FlexPaise(paise)
	return nil
}

// appendDecimalRupees appends paise formatted as exact 2-decimal rupees (e.g. "499.95"
// or "-92233720368547758.08") to dst using unsigned magnitude conversion.
func appendDecimalRupees(dst []byte, paise int64) []byte {
	var u uint64
	if paise < 0 {
		dst = append(dst, '-')
		u = uint64(-paise)
	} else {
		u = uint64(paise)
	}
	dst = strconv.AppendUint(dst, u/100, 10)
	rem := u % 100
	dst = append(dst, '.', byte('0'+rem/10), byte('0'+rem%10))
	return dst
}

func parseFractionalPaiseBytes(frac []byte) (int64, error) {
	if len(frac) == 0 || len(frac) > 2 {
		return 0, fmt.Errorf("%w: fractional part must contain 1 or 2 digits", ErrInvalidFlexPaise)
	}
	for i := 0; i < len(frac); i++ {
		if frac[i] < '0' || frac[i] > '9' {
			return 0, fmt.Errorf("%w: invalid fractional character %q", ErrInvalidFlexPaise, frac[i])
		}
	}
	if len(frac) == 1 {
		return int64(frac[0]-'0') * 10, nil
	}
	return int64(frac[0]-'0')*10 + int64(frac[1]-'0'), nil
}

// parseExactDecimalRupeesBytes converts a strict canonical decimal rupee byte slice
// matching ^-?[0-9]+(\.[0-9]{1,2})?$ into exact signed int64 paise without float64
// intermediate arithmetic, signed integer overflow, or heap allocations. When
// allowLeadingZeros is false (unquoted JSON numbers), RFC 8259 §6 leading zeros
// (e.g. 00, 01, 00500.05, -01) are rejected fail-closed.
func parseExactDecimalRupeesBytes(b []byte, allowLeadingZeros bool) (int64, error) {
	if len(b) == 0 {
		return 0, fmt.Errorf("%w: empty rupee value", ErrInvalidFlexPaise)
	}

	neg := false
	if b[0] == '-' {
		neg = true
		b = b[1:]
		if len(b) == 0 {
			return 0, fmt.Errorf("%w: missing digits after sign", ErrInvalidFlexPaise)
		}
	}

	if !allowLeadingZeros && len(b) > 1 && b[0] == '0' && b[1] != '.' {
		return 0, fmt.Errorf("%w: leading zeros are not permitted in JSON numbers", ErrInvalidFlexPaise)
	}

	const (
		maxFlexRupees      int64 = math.MaxInt64 / 100 // 92233720368547758
		maxFlexRupeesDiv10 int64 = maxFlexRupees / 10  // 9223372036854775
		maxFlexRupeesMod10 int64 = maxFlexRupees % 10  // 8
		maxFlexPosRem      int64 = math.MaxInt64 % 100 // 7
		maxFlexNegRem      int64 = 8                   // -(math.MinInt64 % 100)
	)

	var rupees int64
	intDigits := 0
	dotIdx := -1

	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == '.' {
			dotIdx = i
			break
		}
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("%w: invalid character %q", ErrInvalidFlexPaise, c)
		}
		d := int64(c - '0')
		if rupees > maxFlexRupeesDiv10 || (rupees == maxFlexRupeesDiv10 && d > maxFlexRupeesMod10) {
			return 0, fmt.Errorf("%w: rupee amount overflows int64 paise", ErrInvalidFlexPaise)
		}
		rupees = rupees*10 + d
		intDigits++
	}

	if intDigits == 0 {
		return 0, fmt.Errorf("%w: missing integer rupee digits", ErrInvalidFlexPaise)
	}

	var paise int64
	if dotIdx >= 0 {
		var err error
		paise, err = parseFractionalPaiseBytes(b[dotIdx+1:])
		if err != nil {
			return 0, err
		}
	}

	if neg {
		if rupees == maxFlexRupees && paise > maxFlexNegRem {
			return 0, fmt.Errorf("%w: negative amount overflows int64 paise", ErrInvalidFlexPaise)
		}
		if rupees == maxFlexRupees && paise == maxFlexNegRem {
			return math.MinInt64, nil
		}
		return -(rupees*100 + paise), nil
	}

	if rupees == maxFlexRupees && paise > maxFlexPosRem {
		return 0, fmt.Errorf("%w: positive amount overflows int64 paise", ErrInvalidFlexPaise)
	}
	return rupees*100 + paise, nil
}
