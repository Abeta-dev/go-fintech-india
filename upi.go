package fintechin

import (
	"errors"
	"math"
	"net/url"
	"strconv"
	"strings"
)

var (
	// ErrInvalidUPIFormat indicates the UPI VPA does not have exactly one '@' character.
	ErrInvalidUPIFormat = errors.New("upi: virtual payment address must contain exactly one '@'")
	// ErrInvalidUPIUsername indicates the UPI username violates NPCI format guidelines.
	ErrInvalidUPIUsername = errors.New("upi: invalid username, must be 1-64 alphanumeric characters, dots, hyphens, or underscores (no consecutive/edge dots)")
	// ErrInvalidUPIHandle indicates the UPI PSP handle violates NPCI format guidelines.
	ErrInvalidUPIHandle = errors.New("upi: invalid handle, must be 2-64 alphanumeric characters")
	// ErrInvalidUPIScheme indicates the URI does not use upi://pay scheme.
	ErrInvalidUPIScheme = errors.New("upi: uri must have scheme 'upi' and authority 'pay'")
	// ErrInvalidUPIMissingPayee indicates mandatory 'pa' parameter is absent.
	ErrInvalidUPIMissingPayee = errors.New("upi: missing mandatory 'pa' (payee address) parameter")
	// ErrInvalidUPICRLF indicates input contains illegal CRLF characters.
	ErrInvalidUPICRLF = errors.New("upi: parameter contains illegal CRLF characters")
	// ErrInvalidUPIAmount indicates the payment amount string is invalid.
	ErrInvalidUPIAmount = errors.New("upi: invalid amount, must be positive decimal with up to 2 decimal places")
	// ErrInvalidUPIURL indicates the optional 'url' parameter is not a valid http:// or https:// URL.
	ErrInvalidUPIURL = errors.New("upi: invalid reference url, must use http or https scheme with a valid host")
)

// knownPSPHandles contains widely used Indian Payment Service Provider (PSP) UPI handles.
var knownPSPHandles = map[string]struct{}{
	"okaxis":      {},
	"okhdfcbank":  {},
	"oksbi":       {},
	"okicici":     {},
	"paytm":       {},
	"ybl":         {},
	"ibl":         {},
	"axl":         {},
	"apl":         {},
	"upi":         {},
	"fbl":         {},
	"idfcbank":    {},
	"postbank":    {},
	"aubank":      {},
	"rapl":        {},
	"icici":       {},
	"sbi":         {},
	"hdfcbank":    {},
	"kotak":       {},
	"indus":       {},
	"yesbank":     {},
	"rbl":         {},
	"barodampay":  {},
	"pnb":         {},
	"cnrb":        {},
	"unionbank":   {},
	"freecharge":  {},
	"airtel":      {},
	"waaxis":      {},
	"wahdfc":      {},
	"wasbi":       {},
	"waicici":     {},
	"gpay":        {},
	"amazonpay":   {},
	"pingpay":     {},
	"jupiteraxis": {},
	"naviaxis":    {},
	"sliceaxis":   {},
	"cred":        {},
	"timecosmos":  {},
}

// UPIParams encapsulates query parameters for generating and parsing UPI QR / Intent URIs.
type UPIParams struct {
	PayeeAddress string // pa: Payee VPA (mandatory)
	PayeeName    string // pn: Payee Name
	Amount       string // am: Amount (e.g. "150.00")
	Currency     string // cu: Currency code (defaults to "INR")
	Note         string // tn: Transaction note / description
	RefID        string // tr: Transaction reference ID (merchant ref)
	MerchantCode string // mc: Merchant Category Code (4 digits)
	URL          string // url: Transaction reference URL
}

// ValidateUPI validates a Virtual Payment Address (VPA) according to NPCI guidelines:
// - Format: username@handle
// - Exactly one '@'
// - Username: 1 to 64 chars [a-zA-Z0-9._-], no consecutive dots, cannot begin or end with dot
// - Handle: 2 to 64 alphanumeric chars [a-zA-Z0-9]
// Zero heap allocations.
func ValidateUPI(vpa string) error {
	atIdx := -1
	l := len(vpa)
	for i := 0; i < l; i++ {
		if vpa[i] == '@' {
			if atIdx != -1 {
				return ErrInvalidUPIFormat // Multiple '@' characters
			}
			atIdx = i
		}
	}

	if atIdx <= 0 || atIdx >= l-1 {
		return ErrInvalidUPIFormat
	}

	user := vpa[:atIdx]
	handle := vpa[atIdx+1:]

	// Validate username (1-64 chars)
	uLen := len(user)
	if uLen < 1 || uLen > 64 {
		return ErrInvalidUPIUsername
	}
	if user[0] == '.' || user[uLen-1] == '.' {
		return ErrInvalidUPIUsername
	}

	prevDot := false
	for i := 0; i < uLen; i++ {
		c := user[i]
		if c == '.' {
			if prevDot {
				return ErrInvalidUPIUsername // Consecutive dots
			}
			prevDot = true
			continue
		}
		prevDot = false
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			continue
		}
		return ErrInvalidUPIUsername
	}

	// Validate handle (2-64 chars)
	hLen := len(handle)
	if hLen < 2 || hLen > 64 {
		return ErrInvalidUPIHandle
	}
	for i := 0; i < hLen; i++ {
		c := handle[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			continue
		}
		return ErrInvalidUPIHandle
	}

	return nil
}

// IsValidUPI reports whether the given string is a valid UPI VPA.
func IsValidUPI(vpa string) bool {
	return ValidateUPI(vpa) == nil
}

// IsKnownPSPHandle reports whether the given handle is recognized among major Indian PSP bank handles.
func IsKnownPSPHandle(handle string) bool {
	lower := strings.ToLower(handle)
	_, ok := knownPSPHandles[lower]
	return ok
}

// isValidUPIAmount verifies that s strictly matches positive decimal format ^\d+(\.\d{1,2})?$
// and parses to a finite positive float64, rejecting NaN, ±Inf, scientific notation, underscores,
// hex floats, signs, whitespace, and amounts with more than 2 decimal places.
func isValidUPIAmount(s string) bool {
	dotIdx := -1
	hasNonZero := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '.' {
			if dotIdx != -1 || i == 0 || i == len(s)-1 {
				return false
			}
			dotIdx = i
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
		if c != '0' {
			hasNonZero = true
		}
	}
	if !hasNonZero {
		return false
	}
	if dotIdx != -1 && len(s)-dotIdx-1 > 2 {
		return false
	}
	amtVal, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(amtVal) || math.IsInf(amtVal, 0) || amtVal <= 0 {
		return false
	}
	return true
}

func hasUPICRLF(params UPIParams) bool {
	return strings.ContainsAny(params.PayeeAddress, "\r\n") ||
		strings.ContainsAny(params.PayeeName, "\r\n") ||
		strings.ContainsAny(params.Amount, "\r\n") ||
		strings.ContainsAny(params.Currency, "\r\n") ||
		strings.ContainsAny(params.Note, "\r\n") ||
		strings.ContainsAny(params.RefID, "\r\n") ||
		strings.ContainsAny(params.MerchantCode, "\r\n") ||
		strings.ContainsAny(params.URL, "\r\n")
}

func isValidUPIReferenceURL(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

// GenerateUPIURI constructs a compliant UPI Intent / QR URI ("upi://pay?...").
// Enforces:
// - Valid payee address (pa)
// - CRLF sanitization across all fields
// - Safe URL query escaping
// - Strict positive decimal amount format (^\d+(\.\d{1,2})?$, finite) if provided
// - Strict http:// or https:// reference URL scheme with a non-empty host if url is provided
// - Default currency "INR"
func GenerateUPIURI(params UPIParams) (string, error) {
	// CRLF injection check
	if hasUPICRLF(params) {
		return "", ErrInvalidUPICRLF
	}

	// Mandatory payee address
	if err := ValidateUPI(params.PayeeAddress); err != nil {
		return "", err
	}

	// Amount validation if present
	if params.Amount != "" && !isValidUPIAmount(params.Amount) {
		return "", ErrInvalidUPIAmount
	}

	// Reference URL scheme validation if present
	if params.URL != "" && !isValidUPIReferenceURL(params.URL) {
		return "", ErrInvalidUPIURL
	}

	curr := params.Currency
	if curr == "" {
		curr = "INR"
	}

	q := url.Values{}
	q.Set("pa", params.PayeeAddress)
	if params.PayeeName != "" {
		q.Set("pn", params.PayeeName)
	}
	if params.Amount != "" {
		q.Set("am", params.Amount)
	}
	q.Set("cu", curr)
	if params.Note != "" {
		q.Set("tn", params.Note)
	}
	if params.RefID != "" {
		q.Set("tr", params.RefID)
	}
	if params.MerchantCode != "" {
		q.Set("mc", params.MerchantCode)
	}
	if params.URL != "" {
		q.Set("url", params.URL)
	}

	return "upi://pay?" + q.Encode(), nil
}

// ParseUPIURI parses and validates a UPI Intent / QR URI ("upi://pay?...") into UPIParams.
// Rejects unexpected path segments (e.g. "upi://pay/evil?..."), embedded userinfo, malformed
// query encodings, percent-encoded CR/LF in any decoded parameter, invalid 'am' amounts,
// and non-http/https 'url' schemes (such as javascript: or data:).
func ParseUPIURI(uriStr string) (UPIParams, error) {
	u, err := url.Parse(uriStr)
	if err != nil {
		return UPIParams{}, err
	}

	if u.Scheme != "upi" || u.User != nil {
		return UPIParams{}, ErrInvalidUPIScheme
	}
	// Accept only "upi://pay?...", "upi://pay/?...", "upi:///pay?...", or "upi:///pay/?..."
	// and reject unexpected path segments such as "upi://pay/evil?...".
	validAuthority := (u.Host == "pay" && (u.Path == "" || u.Path == "/")) ||
		(u.Host == "" && (u.Path == "/pay" || u.Path == "/pay/"))
	if !validAuthority {
		return UPIParams{}, ErrInvalidUPIScheme
	}

	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return UPIParams{}, err
	}
	pa := q.Get("pa")
	if pa == "" {
		return UPIParams{}, ErrInvalidUPIMissingPayee
	}

	params := UPIParams{
		PayeeAddress: pa,
		PayeeName:    q.Get("pn"),
		Amount:       q.Get("am"),
		Currency:     q.Get("cu"),
		Note:         q.Get("tn"),
		RefID:        q.Get("tr"),
		MerchantCode: q.Get("mc"),
		URL:          q.Get("url"),
	}

	if hasUPICRLF(params) {
		return UPIParams{}, ErrInvalidUPICRLF
	}

	if err := ValidateUPI(params.PayeeAddress); err != nil {
		return UPIParams{}, err
	}

	if params.Amount != "" && !isValidUPIAmount(params.Amount) {
		return UPIParams{}, ErrInvalidUPIAmount
	}

	if params.URL != "" && !isValidUPIReferenceURL(params.URL) {
		return UPIParams{}, ErrInvalidUPIURL
	}

	if params.Currency == "" {
		params.Currency = "INR"
	}

	return params, nil
}
