package fintechin

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// AppendINR appends the Indian Numbering Format of paise to dst and returns the extended buffer.
// Performs zero heap allocations when dst has sufficient capacity.
func AppendINR(dst []byte, paise int64) []byte {
	var buf [48]byte
	i := len(buf)

	var u uint64
	neg := paise < 0
	if neg {
		u = uint64(-paise)
	} else {
		u = uint64(paise)
	}

	paisePart := u % 100
	rupees := u / 100

	i--
	buf[i] = byte('0' + paisePart%10)
	i--
	buf[i] = byte('0' + paisePart/10)
	i--
	buf[i] = '.'

	if rupees == 0 {
		i--
		buf[i] = '0'
	} else {
		digitCount := 0
		groupLimit := 3
		for rupees > 0 {
			if digitCount == groupLimit {
				i--
				buf[i] = ','
				digitCount = 0
				groupLimit = 2
			}
			i--
			buf[i] = byte('0' + rupees%10)
			rupees /= 10
			digitCount++
		}
	}

	if neg {
		i--
		buf[i] = '-'
	}

	return append(dst, buf[i:]...)
}

// FormatINR formats integer paise into Indian Numbering Format (e.g. "12,34,567.89" or "-50,000.00").
// Optimized to perform only a single heap allocation for the returned string.
func FormatINR(paise int64) string {
	var buf [48]byte
	res := AppendINR(buf[:0], paise)
	return string(res)
}

// AppendINRSymbol appends the Indian Numbering Format with Rupee symbol ("₹") to dst.
// Performs zero heap allocations when dst has sufficient capacity.
func AppendINRSymbol(dst []byte, paise int64) []byte {
	var buf [48]byte
	i := len(buf)

	var u uint64
	neg := paise < 0
	if neg {
		u = uint64(-paise)
	} else {
		u = uint64(paise)
	}

	paisePart := u % 100
	rupees := u / 100

	i--
	buf[i] = byte('0' + paisePart%10)
	i--
	buf[i] = byte('0' + paisePart/10)
	i--
	buf[i] = '.'

	if rupees == 0 {
		i--
		buf[i] = '0'
	} else {
		digitCount := 0
		groupLimit := 3
		for rupees > 0 {
			if digitCount == groupLimit {
				i--
				buf[i] = ','
				digitCount = 0
				groupLimit = 2
			}
			i--
			buf[i] = byte('0' + rupees%10)
			rupees /= 10
			digitCount++
		}
	}

	// Prepend Rupee symbol "₹" (UTF-8: \u20b9, 3 bytes: 0xE2, 0x82, 0xB9)
	i -= 3
	copy(buf[i:i+3], "\u20b9")

	if neg {
		i--
		buf[i] = '-'
	}

	return append(dst, buf[i:]...)
}

// FormatINRSymbol formats integer paise with the Indian Rupee symbol (e.g. "₹12,34,567.89", "-₹50,000.00").
// Optimized to perform only a single heap allocation for the returned string.
func FormatINRSymbol(paise int64) string {
	var buf [48]byte
	res := AppendINRSymbol(buf[:0], paise)
	return string(res)
}

// ErrSubPaisa is returned by ParseINRExact for an amount with strictly more
// than two decimal digits, which cannot be represented in whole paise. Extra
// digits are rejected even when they are zeros ("1.000", "12.34000"), matching
// FlexPaise. Malformed or overflowing input returns its own parse or
// ErrMoneyOverflow error instead, never ErrSubPaisa.
var ErrSubPaisa = errors.New("fintechin: amount has more than two decimal places")

// ParseINRExact is ParseINR without rounding: an otherwise valid amount with
// more than two decimal digits (for example "1.005" or "1.000") returns
// ErrSubPaisa instead of being rounded to the nearest paisa. Use it where a
// silently rounded amount would be wrong, such as payment requests or ledger
// imports.
func ParseINRExact(s string) (Money, error) {
	return parseINR(s, true)
}

// ParseINR parses an Indian Rupee string representation into Money.
// Supports strings with or without currency symbols ("₹", "Rs.", "Rs", "INR"),
// commas, negative signs, and decimals (e.g. "₹12,34,567.89", "12,34,567.89", "1234567.89", "-₹50,000.00").
// Uses pure integer decimal parsing (zero float64 rounding errors) and guards against int64 paise overflow,
// returning an error that wraps ErrMoneyOverflow.
// More than two decimal places are rounded half away from zero on the third
// digit, and later digits are ignored ("1.005" is 101 paise, "-1.005" is -101);
// use ParseINRExact to reject them.
func ParseINR(s string) (Money, error) {
	return parseINR(s, false)
}

// parseINR backs ParseINR and ParseINRExact. It strips currency and signs
// once and validates syntax, digits and overflow before the exact check, so
// ErrSubPaisa is returned only for an otherwise valid amount.
func parseINR(s string, exact bool) (Money, error) {
	cleaned, isNegative, err := stripCurrencyAndSigns(s)
	if err != nil {
		return Money{}, err
	}

	// Split integer rupees and fractional paise before removing grouping commas
	// so commas are never accepted inside the fractional paise digits.
	parts := strings.Split(cleaned, ".")
	if len(parts) > 2 {
		return Money{}, fmt.Errorf("fintechin: multiple decimal points in %q", s)
	}
	rupeePart := strings.ReplaceAll(parts[0], ",", "")
	if rupeePart == "" && (len(parts) < 2 || parts[1] == "") {
		return Money{}, fmt.Errorf("fintechin: invalid amount string: %q", s)
	}

	var rupees int64
	if rupeePart != "" {
		for i := 0; i < len(rupeePart); i++ {
			if rupeePart[i] < '0' || rupeePart[i] > '9' {
				return Money{}, fmt.Errorf("fintechin: invalid character in amount %q", s)
			}
		}
		r, err := strconv.ParseInt(rupeePart, 10, 64)
		if err != nil {
			// rupeePart is all ASCII digits, so the only possible error is ErrRange.
			return Money{}, fmt.Errorf("fintechin: overflow or invalid rupees in %q: %w: %w", s, ErrMoneyOverflow, err)
		}
		rupees = r
	}

	var paise int64
	subPaisa, excess := false, false
	if len(parts) == 2 && parts[1] != "" {
		frac := parts[1]
		p, err := parsePaiseFraction(frac, s)
		if err != nil {
			return Money{}, err
		}
		paise = p
		if exact && len(frac) > 2 {
			// Check overflow on the truncated paise; digits past the second
			// only matter when the truncated value already sits on the boundary.
			subPaisa = true
			paise = int64(frac[0]-'0')*10 + int64(frac[1]-'0')
			excess = strings.TrimRight(frac[2:], "0") != ""
		}
	}

	m, err := combineRupeesAndPaise(rupees, paise, isNegative, s)
	if err != nil {
		return Money{}, err
	}
	if subPaisa {
		if excess && (m.paise == math.MaxInt64 || m.paise == math.MinInt64) {
			return Money{}, fmt.Errorf("fintechin: amount overflows int64 paise in %q: %w", s, ErrMoneyOverflow)
		}
		return Money{}, fmt.Errorf("%w: %q", ErrSubPaisa, s)
	}
	return m, nil
}

func combineRupeesAndPaise(rupees, paise int64, isNegative bool, raw string) (Money, error) {
	const (
		maxRupees int64 = math.MaxInt64 / 100 // 92233720368547758
		maxRemPos int64 = math.MaxInt64 % 100 // 7
		maxRemNeg int64 = 8                   // -(math.MinInt64 % 100)
	)
	if isNegative {
		if rupees > maxRupees || (rupees == maxRupees && paise > maxRemNeg) {
			return Money{}, fmt.Errorf("fintechin: amount overflows int64 paise in %q: %w", raw, ErrMoneyOverflow)
		}
		if rupees == maxRupees && paise == maxRemNeg {
			return NewMoney(math.MinInt64), nil
		}
		return NewMoney(-(rupees*100 + paise)), nil
	}
	if rupees > maxRupees || (rupees == maxRupees && paise > maxRemPos) {
		return Money{}, fmt.Errorf("fintechin: amount overflows int64 paise in %q: %w", raw, ErrMoneyOverflow)
	}
	return NewMoney(rupees*100 + paise), nil
}

func stripCurrencyAndSigns(raw string) (cleaned string, isNeg bool, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", false, errors.New("fintechin: empty amount string")
	}

	hasSign := false
	// Check for accounting parentheses e.g. "(1,234.50)".
	// Parentheses already specify a negative sign, so reject any inner '+' or '-'.
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		isNeg = true
		hasSign = true
		s = strings.TrimSpace(s[1 : len(s)-1])
	}

	cleaned = s
	hasCurrency := false
	for {
		trimmed := strings.TrimSpace(cleaned)
		if strings.HasPrefix(trimmed, "-") {
			if hasSign {
				return "", false, fmt.Errorf("fintechin: multiple signs in %q", raw)
			}
			hasSign = true
			isNeg = true
			cleaned = trimmed[1:]
			continue
		}
		if strings.HasPrefix(trimmed, "+") {
			if hasSign {
				return "", false, fmt.Errorf("fintechin: multiple signs in %q", raw)
			}
			hasSign = true
			cleaned = trimmed[1:]
			continue
		}
		if strings.HasPrefix(trimmed, "₹") {
			if hasCurrency {
				return "", false, fmt.Errorf("fintechin: duplicate currency symbol in %q", raw)
			}
			hasCurrency = true
			cleaned = trimmed[len("₹"):]
			continue
		}
		upper := strings.ToUpper(trimmed)
		if strings.HasPrefix(upper, "RS.") {
			if hasCurrency {
				return "", false, fmt.Errorf("fintechin: duplicate currency symbol in %q", raw)
			}
			hasCurrency = true
			cleaned = trimmed[3:]
			continue
		}
		if strings.HasPrefix(upper, "RS") {
			if hasCurrency {
				return "", false, fmt.Errorf("fintechin: duplicate currency symbol in %q", raw)
			}
			hasCurrency = true
			cleaned = trimmed[2:]
			continue
		}
		if strings.HasPrefix(upper, "INR") {
			if hasCurrency {
				return "", false, fmt.Errorf("fintechin: duplicate currency symbol in %q", raw)
			}
			hasCurrency = true
			cleaned = trimmed[3:]
			continue
		}
		break
	}

	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "", false, fmt.Errorf("fintechin: invalid amount string: %q", raw)
	}
	return cleaned, isNeg, nil
}

func parsePaiseFraction(paiseStr string, raw string) (int64, error) {
	for i := 0; i < len(paiseStr); i++ {
		if paiseStr[i] < '0' || paiseStr[i] > '9' {
			return 0, fmt.Errorf("fintechin: invalid character in paise %q", raw)
		}
	}
	switch len(paiseStr) {
	case 1:
		return int64(paiseStr[0]-'0') * 10, nil
	case 2:
		return int64(paiseStr[0]-'0')*10 + int64(paiseStr[1]-'0'), nil
	default:
		// Pure integer rounding (half away from zero, since the sign is applied later) on the 3rd fractional digit (zero IEEE-754 float rounding error).
		p := int64(paiseStr[0]-'0')*10 + int64(paiseStr[1]-'0')
		if paiseStr[2] >= '5' {
			p++
		}
		return p, nil
	}
}
