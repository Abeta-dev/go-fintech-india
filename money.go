package fintechin

import (
	"bytes"
	"cmp"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
)

// Money represents a monetary amount in Indian Rupees stored as integer paise.
// Exact integer arithmetic is guaranteed: 1 INR = 100 paise.
type Money struct {
	paise int64
}

// NewMoney creates a new Money value from raw integer paise.
func NewMoney(paise int64) Money {
	return Money{paise: paise}
}

// ErrMoneyOverflow is returned by the checked constructors and arithmetic helpers when the
// exact result does not fit in signed int64 paise.
var ErrMoneyOverflow = errors.New("fintechin: money amount overflows int64 paise")

// NewMoneyFromRupees creates a new Money value from whole rupees.
// Callers must pass rupees within [math.MinInt64/100, math.MaxInt64/100]
// (±92,233,720,368,547,758 INR); outside that range the result wraps. Use
// NewMoneyFromRupeesChecked for untrusted input.
func NewMoneyFromRupees(rupees int64) Money {
	return Money{paise: rupees * 100}
}

// NewMoneyFromRupeesChecked is NewMoneyFromRupees that returns ErrMoneyOverflow instead of
// wrapping when rupees * 100 does not fit in int64 paise.
func NewMoneyFromRupeesChecked(rupees int64) (Money, error) {
	return NewMoney(rupees).MulChecked(100)
}

// NewMoneyFromFloat creates a new Money value from a float amount in rupees,
// rounding to the nearest paisa (half away from zero) on the float's shortest decimal
// representation, so NewMoneyFromFloat(1.005) is 101 paise even though the binary
// float64 nearest to 1.005 is slightly below it.
// Non-finite NaN returns zero Money; values outside the signed int64 paise range
// saturate deterministically at math.MinInt64 or math.MaxInt64 instead of causing
// undefined float-to-int64 conversion behavior. For untrusted numeric inputs that
// must fail closed on non-finite or out-of-range values, prefer ParseINR or
// Money.UnmarshalJSON.
func NewMoneyFromFloat(amount float64) Money {
	if math.IsNaN(amount) {
		return Money{}
	}
	if m, err := moneyFromFloat(amount); err == nil {
		return m
	}
	if amount > 0 {
		return Money{paise: math.MaxInt64}
	}
	return Money{paise: math.MinInt64}
}

// moneyFromFloat converts a finite float64 rupee amount into exact int64 paise by rounding
// its shortest decimal representation (as printed by strconv) with ParseINR's integer
// half-up rule, failing closed on NaN, ±Inf, or any value outside int64 paise.
func moneyFromFloat(f float64) (Money, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Money{}, errors.New("fintechin: non-finite float cannot be converted to Money")
	}
	absF := math.Abs(f)
	if absF < 1e-4 {
		return Money{}, nil
	}
	// Signed int64 paise spans ~±9.223372e16 INR; reject extreme exponents before FormatFloat('f')
	// so inputs like 1e308 never allocate a 309-byte decimal string.
	if absF > 9.3e16 {
		return Money{}, fmt.Errorf("fintechin: float amount %g overflows int64 paise: %w", f, ErrMoneyOverflow)
	}
	var buf [64]byte
	formatted := strconv.AppendFloat(buf[:0], f, 'f', -1, 64)
	m, err := ParseINR(string(formatted))
	if err != nil {
		return Money{}, fmt.Errorf("fintechin: float amount %g overflows int64 paise: %w", f, ErrMoneyOverflow)
	}
	return m, nil
}

// parseJSONRupees parses a JSON numeric rupee token without silent float-to-int64 UB.
// Plain decimal tokens (without exponent) are parsed via exact integer decimal arithmetic
// in ParseINR; scientific-notation tokens fall back to overflow-checked moneyFromFloat.
func parseJSONRupees(raw []byte) (Money, error) {
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil {
		return Money{}, fmt.Errorf("fintechin: invalid Money float json: %w", err)
	}
	if !bytes.ContainsAny(raw, "eE") {
		return ParseINR(string(raw))
	}
	return moneyFromFloat(f)
}

// Paise returns the amount in paise.
func (m Money) Paise() int64 {
	return m.paise
}

// Rupees returns the whole rupees component (truncated toward zero).
func (m Money) Rupees() int64 {
	return m.paise / 100
}

// Float64 returns the monetary amount as float64 rupees.
func (m Money) Float64() float64 {
	return float64(m.paise) / 100.0
}

// IsZero reports whether the amount is zero.
func (m Money) IsZero() bool {
	return m.paise == 0
}

// IsPositive reports whether the amount is greater than zero.
func (m Money) IsPositive() bool {
	return m.paise > 0
}

// IsNegative reports whether the amount is less than zero.
func (m Money) IsNegative() bool {
	return m.paise < 0
}

// Abs returns the absolute value of Money.
// Because Money stores signed int64 paise in two's complement, Abs of math.MinInt64
// wraps to math.MinInt64 (exact positive magnitude 2^63 exceeds math.MaxInt64).
func (m Money) Abs() Money {
	if m.paise < 0 {
		return Money{paise: -m.paise}
	}
	return m
}

// Negate returns the negated Money value.
// Because Money stores signed int64 paise in two's complement, Negate of math.MinInt64
// wraps to math.MinInt64 (exact positive magnitude 2^63 exceeds math.MaxInt64).
func (m Money) Negate() Money {
	return Money{paise: -m.paise}
}

// Add returns m + other. The sum wraps if it leaves the int64 paise range
// (about ±92 quadrillion rupees); use AddChecked when either side is untrusted.
func (m Money) Add(other Money) Money {
	return Money{paise: m.paise + other.paise}
}

// Sub returns m - other. The difference wraps if it leaves the int64 paise range;
// use SubChecked when either side is untrusted.
func (m Money) Sub(other Money) Money {
	return Money{paise: m.paise - other.paise}
}

// Mul returns m * factor. The product wraps if it leaves the int64 paise range;
// use MulChecked when the factor or amount is untrusted.
func (m Money) Mul(factor int64) Money {
	return Money{paise: m.paise * factor}
}

// AddChecked returns m + other, or ErrMoneyOverflow if the exact sum does not fit in int64 paise.
func (m Money) AddChecked(other Money) (Money, error) {
	sum := m.paise + other.paise
	if (other.paise > 0 && sum < m.paise) || (other.paise < 0 && sum > m.paise) {
		return Money{}, ErrMoneyOverflow
	}
	return Money{paise: sum}, nil
}

// SubChecked returns m - other, or ErrMoneyOverflow if the exact difference does not fit in int64 paise.
func (m Money) SubChecked(other Money) (Money, error) {
	diff := m.paise - other.paise
	if (other.paise < 0 && diff < m.paise) || (other.paise > 0 && diff > m.paise) {
		return Money{}, ErrMoneyOverflow
	}
	return Money{paise: diff}, nil
}

// MulChecked returns m * factor, or ErrMoneyOverflow if the exact product does not fit in int64 paise.
func (m Money) MulChecked(factor int64) (Money, error) {
	if m.paise == 0 || factor == 0 {
		return Money{}, nil
	}
	if (m.paise == -1 && factor == math.MinInt64) || (factor == -1 && m.paise == math.MinInt64) {
		return Money{}, ErrMoneyOverflow
	}
	product := m.paise * factor
	if product/factor != m.paise {
		return Money{}, ErrMoneyOverflow
	}
	return Money{paise: product}, nil
}

// Split splits m into n parts as evenly as possible, distributing remainder
// paise to the earlier elements so that the sum of parts always equals m.
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, errors.New("fintechin: split count must be positive")
	}

	base := m.paise / int64(n)
	rem := m.paise % int64(n)

	parts := make([]Money, n)
	for i := 0; i < n; i++ {
		parts[i] = Money{paise: base}
	}

	if rem > 0 {
		for i := 0; i < int(rem); i++ {
			parts[i].paise++
		}
	} else if rem < 0 {
		for i := 0; i < int(-rem); i++ {
			parts[i].paise--
		}
	}

	return parts, nil
}

// mulDivModSigned computes (q, rem) such that a*b == q*denom + rem with 0 <= rem < denom
// in pure signed int64 arithmetic without intermediate overflow, for 0 <= a < denom and 0 <= b <= denom.
func mulDivModSigned(a, b, denom int64) (q, rem int64) {
	if a == 0 || b == 0 {
		return 0, 0
	}
	if a <= math.MaxInt64/b {
		prod := a * b
		return prod / denom, prod % denom
	}
	curQ, curR := int64(0), a
	for b > 0 {
		if b&1 != 0 {
			q += curQ
			if rem >= denom-curR {
				rem -= denom - curR
				q++
			} else {
				rem += curR
			}
		}
		b >>= 1
		if b > 0 {
			curQ <<= 1
			if curR >= denom-curR {
				curR -= denom - curR
				curQ++
			} else {
				curR += curR
			}
		}
	}
	return q, rem
}

// Allocate divides m across proportional weights (ratios) without any remainder loss.
// Remainder paise are distributed to elements with the largest fractional parts (Hare-Niemeyer method).
// Uses overflow-safe quotient-remainder arithmetic so allocation never overflows int64 across the full
// [math.MinInt64, math.MaxInt64] paise range and guards against ratio sum overflow.
func (m Money) Allocate(ratios ...int) ([]Money, error) {
	if len(ratios) == 0 {
		return nil, errors.New("fintechin: at least one ratio required")
	}

	var totalWeight int64
	for _, r := range ratios {
		if r < 0 {
			return nil, errors.New("fintechin: ratio cannot be negative")
		}
		ri := int64(r)
		if totalWeight > math.MaxInt64-ri {
			return nil, errors.New("fintechin: sum of ratios overflows int64")
		}
		totalWeight += ri
	}
	if totalWeight == 0 {
		return nil, errors.New("fintechin: sum of ratios must be greater than zero")
	}

	q0 := m.paise / totalWeight
	r0 := m.paise % totalWeight
	neg := m.paise < 0
	absR0 := r0
	if absR0 < 0 {
		absR0 = -absR0
	}

	n := len(ratios)
	results := make([]Money, n)
	var allocatedSum int64

	type remInfo struct {
		index int
		rem   int64
	}
	remainders := make([]remInfo, n)

	for i, r := range ratios {
		ri := int64(r)
		remQ, rem := mulDivModSigned(absR0, ri, totalWeight)
		base := q0 * ri
		if neg {
			base -= remQ
		} else {
			base += remQ
		}
		results[i] = Money{paise: base}
		allocatedSum += base
		remainders[i] = remInfo{index: i, rem: rem}
	}

	leftover := m.paise - allocatedSum
	if leftover != 0 {
		// Sort by remainder descending, preserving original order on ties.
		slices.SortStableFunc(remainders, func(a, b remInfo) int {
			return cmp.Compare(b.rem, a.rem)
		})

		step := int64(1)
		if leftover < 0 {
			step = -1
		}
		for i := 0; leftover != 0; i++ {
			results[remainders[i].index].paise += step
			leftover -= step
		}
	}

	return results, nil
}

// String returns formatted INR with two decimal places (e.g. "123.45" or "-123.45").
// Uses unsigned magnitude conversion so math.MinInt64 formats cleanly as "-92233720368547758.08".
func (m Money) String() string {
	sign := ""
	var u uint64
	if m.paise < 0 {
		sign = "-"
		u = uint64(-m.paise)
	} else {
		u = uint64(m.paise)
	}
	return fmt.Sprintf("%s%d.%02d", sign, u/100, u%100)
}

// Value implements database/sql/driver.Valuer, returning the integer paise.
func (m Money) Value() (driver.Value, error) {
	return m.paise, nil
}

// Scan implements database/sql.Scanner, supporting int64, int32, int (as raw integer paise,
// matching Value), float64 (as finite in-range rupees), and []byte / string (as decimal or
// formatted INR rupee amounts parsed via ParseINR).
func (m *Money) Scan(src any) error {
	if src == nil {
		m.paise = 0
		return nil
	}

	switch v := src.(type) {
	case int64:
		m.paise = v
		return nil
	case int32:
		m.paise = int64(v)
		return nil
	case int:
		m.paise = int64(v)
		return nil
	case float64:
		parsed, err := moneyFromFloat(v)
		if err != nil {
			return fmt.Errorf("fintechin: failed to scan Money from float64: %w", err)
		}
		*m = parsed
		return nil
	case []byte:
		parsed, err := ParseINR(string(v))
		if err != nil {
			return fmt.Errorf("fintechin: failed to scan Money from []byte: %w", err)
		}
		*m = parsed
		return nil
	case string:
		parsed, err := ParseINR(v)
		if err != nil {
			return fmt.Errorf("fintechin: failed to scan Money from string: %w", err)
		}
		*m = parsed
		return nil
	default:
		return fmt.Errorf("fintechin: cannot scan %T into Money", src)
	}
}

// MarshalJSON implements json.Marshaler, emitting {"paise":12345,"inr":"123.45"}.
func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Paise int64  `json:"paise"`
		INR   string `json:"inr"`
	}{
		Paise: m.paise,
		INR:   m.String(),
	})
}

// UnmarshalJSON implements json.Unmarshaler, supporting {"paise":...}, {"inr":...},
// raw integer paise, decimal rupees (containing '.'), or formatted INR strings.
// Numeric rupee tokens are parsed via exact decimal arithmetic (or overflow-checked
// conversion for scientific notation) and fail closed on int64 paise overflow.
func (m *Money) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || bytes.Equal(data, []byte("null")) {
		m.paise = 0
		return nil
	}

	// 1. JSON Object: {"paise": 12345, "inr": "123.45"}
	if data[0] == '{' {
		var obj struct {
			Paise *int64          `json:"paise"`
			INR   json.RawMessage `json:"inr"`
		}
		if err := json.Unmarshal(data, &obj); err != nil {
			return fmt.Errorf("fintechin: invalid Money json object: %w", err)
		}
		if obj.Paise != nil {
			m.paise = *obj.Paise
			return nil
		}
		if rawINR := bytes.TrimSpace(obj.INR); len(rawINR) > 0 {
			var inrStr string
			if err := json.Unmarshal(rawINR, &inrStr); err == nil && rawINR[0] == '"' {
				parsed, err := ParseINR(inrStr)
				if err != nil {
					return err
				}
				*m = parsed
				return nil
			}
			if rawINR[0] == '-' || (rawINR[0] >= '0' && rawINR[0] <= '9') {
				parsed, err := parseJSONRupees(rawINR)
				if err != nil {
					return err
				}
				*m = parsed
				return nil
			}
		}
		return errors.New("fintechin: money json object missing 'paise' and 'inr' fields")
	}

	// 2. JSON String: "123.45", "₹12,34,567.89", etc.
	if data[0] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return fmt.Errorf("fintechin: invalid Money json string: %w", err)
		}
		parsed, err := ParseINR(s)
		if err != nil {
			return err
		}
		*m = parsed
		return nil
	}

	// 3. Raw number: decimal rupees (contains '.') or integer paise
	if bytes.ContainsRune(data, '.') {
		parsed, err := parseJSONRupees(data)
		if err != nil {
			return err
		}
		*m = parsed
		return nil
	}

	var i int64
	if err := json.Unmarshal(data, &i); err != nil {
		return fmt.Errorf("fintechin: invalid Money int json: %w", err)
	}
	m.paise = i
	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (m Money) MarshalText() ([]byte, error) {
	return []byte(m.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (m *Money) UnmarshalText(text []byte) error {
	parsed, err := ParseINR(string(text))
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}
