// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// PaymentGatewayProvider identifies a supported Indian payment gateway.
type PaymentGatewayProvider string

const (
	// ProviderRazorpay identifies the Razorpay payment gateway.
	ProviderRazorpay PaymentGatewayProvider = "razorpay"
	// ProviderCashfree identifies the Cashfree Payments gateway.
	ProviderCashfree PaymentGatewayProvider = "cashfree"

	defaultGatewayTimeout          = 15 * time.Second
	defaultGatewayMaxResponseBytes = 1 << 20 // 1 MiB
	maxGatewayErrorBodyBytes       = 512
)

var (
	// ErrInvalidGatewayConfig indicates missing or malformed payment gateway adapter configuration.
	ErrInvalidGatewayConfig = errors.New("fintechin: invalid payment gateway configuration")
	// ErrInvalidGatewayRequest indicates an invalid order or payment-link request parameter.
	ErrInvalidGatewayRequest = errors.New("fintechin: invalid payment gateway request")
	// ErrGatewayProviderNotFound indicates that a payment gateway provider is not registered.
	ErrGatewayProviderNotFound = errors.New("fintechin: payment gateway provider not registered")
	// ErrGatewayAPI indicates an upstream HTTP error or invalid response from a payment gateway.
	ErrGatewayAPI = errors.New("fintechin: payment gateway API error")
	// ErrGatewayRedirectBlocked indicates an HTTP redirect was blocked by the default SSRF-safe HTTP client.
	ErrGatewayRedirectBlocked = errors.New("fintechin: payment gateway HTTP redirect blocked")
)

// GatewayAPIError describes a sanitized non-2xx HTTP error returned by an upstream payment gateway.
// Message is bounded to 512 bytes with control characters collapsed and credentials redacted.
type GatewayAPIError struct {
	Provider   PaymentGatewayProvider
	StatusCode int
	Message    string
}

// Error implements error.
func (e *GatewayAPIError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("fintechin: %s gateway API error (status %d)", e.Provider, e.StatusCode)
	}
	return fmt.Sprintf("fintechin: %s gateway API error (status %d): %s", e.Provider, e.StatusCode, e.Message)
}

// Unwrap returns ErrGatewayAPI so errors.Is(err, ErrGatewayAPI) matches.
func (e *GatewayAPIError) Unwrap() error {
	return ErrGatewayAPI
}

// GatewayCapabilities describes the feature flags supported by a PaymentGatewayAdapter.
type GatewayCapabilities struct {
	Orders          bool `json:"orders"`
	PaymentLinks    bool `json:"payment_links"`
	WebhookVerify   bool `json:"webhook_verify"`
	UPI             bool `json:"upi"`
	PartialPayments bool `json:"partial_payments"`
}

// GatewayCustomer carries payer contact metadata for an order or payment link.
type GatewayCustomer struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name,omitempty"`
	Email string `json:"email,omitempty"`
	Phone string `json:"phone,omitempty"`
}

// CreateOrderRequest carries normalized parameters for creating a payment gateway order.
// Amount is stored in exact integer paise via Money and must be strictly positive.
type CreateOrderRequest struct {
	Amount      Money             `json:"amount"`
	Currency    string            `json:"currency,omitempty"`
	ReferenceID string            `json:"reference_id"`
	Customer    GatewayCustomer   `json:"customer,omitzero"`
	ReturnURL   string            `json:"return_url,omitempty"`
	NotifyURL   string            `json:"notify_url,omitempty"`
	Description string            `json:"description,omitempty"`
	Notes       map[string]string `json:"notes,omitempty"`
}

// CreateOrderResponse holds normalized fields returned after creating a gateway order.
type CreateOrderResponse struct {
	Provider         PaymentGatewayProvider `json:"provider"`
	OrderID          string                 `json:"order_id"`
	ProviderOrderID  string                 `json:"provider_order_id,omitempty"`
	ReferenceID      string                 `json:"reference_id,omitempty"`
	Amount           Money                  `json:"amount"`
	Currency         string                 `json:"currency"`
	Status           string                 `json:"status"`
	PaymentSessionID string                 `json:"payment_session_id,omitempty"`
}

// CreatePaymentLinkRequest carries normalized parameters for creating a hosted payment link.
// Amount and MinPartialAmount are stored in exact integer paise via Money.
// Amount must be strictly positive; MinPartialAmount may only be set when PartialPayment is true
// and must be strictly less than Amount (required positive by Cashfree when PartialPayment is true).
type CreatePaymentLinkRequest struct {
	Amount           Money             `json:"amount"`
	Currency         string            `json:"currency,omitempty"`
	ReferenceID      string            `json:"reference_id"`
	Description      string            `json:"description"`
	Customer         GatewayCustomer   `json:"customer,omitzero"`
	CallbackURL      string            `json:"callback_url,omitempty"`
	NotifyURL        string            `json:"notify_url,omitempty"`
	ExpiresAt        time.Time         `json:"expires_at,omitzero"`
	NotifySMS        bool              `json:"notify_sms,omitempty"`
	NotifyEmail      bool              `json:"notify_email,omitempty"`
	PartialPayment   bool              `json:"partial_payment,omitempty"`
	MinPartialAmount Money             `json:"min_partial_amount,omitzero"`
	Notes            map[string]string `json:"notes,omitempty"`
}

// CreatePaymentLinkResponse holds normalized fields returned after creating a hosted payment link.
type CreatePaymentLinkResponse struct {
	Provider    PaymentGatewayProvider `json:"provider"`
	LinkID      string                 `json:"link_id"`
	ReferenceID string                 `json:"reference_id,omitempty"`
	ShortURL    string                 `json:"short_url"`
	Amount      Money                  `json:"amount"`
	Currency    string                 `json:"currency"`
	Status      string                 `json:"status"`
}

// GatewayWebhookEvent represents a cryptographically verified, normalized inbound gateway webhook event.
type GatewayWebhookEvent struct {
	Provider       PaymentGatewayProvider `json:"provider"`
	EventType      string                 `json:"event_type"`
	OrderID        string                 `json:"order_id,omitempty"`
	PaymentID      string                 `json:"payment_id,omitempty"`
	PaymentLinkID  string                 `json:"payment_link_id,omitempty"`
	ReferenceID    string                 `json:"reference_id,omitempty"`
	Amount         Money                  `json:"amount"`
	Currency       string                 `json:"currency,omitempty"`
	Status         string                 `json:"status,omitempty"`
	EventTimestamp time.Time              `json:"event_timestamp,omitzero"`
	RawPayload     json.RawMessage        `json:"raw_payload,omitempty"`
}

// PaymentGatewayAdapter defines an opt-in, pure-stdlib contract for Indian payment gateway operations.
// All outbound network calls accept a caller-supplied context.Context and honor client timeouts.
type PaymentGatewayAdapter interface {
	Provider() PaymentGatewayProvider
	Capabilities() GatewayCapabilities
	CreateOrder(ctx context.Context, req CreateOrderRequest) (*CreateOrderResponse, error)
	CreatePaymentLink(ctx context.Context, req CreatePaymentLinkRequest) (*CreatePaymentLinkResponse, error)
	VerifyWebhook(payload []byte, headers http.Header) (*GatewayWebhookEvent, error)
}

// GatewayRegistry provides concurrency-safe registration, lookup, removal, and deterministic listing
// of PaymentGatewayAdapter implementations keyed by PaymentGatewayProvider.
type GatewayRegistry struct {
	mu       sync.RWMutex
	adapters map[PaymentGatewayProvider]PaymentGatewayAdapter
}

// NewGatewayRegistry constructs an empty concurrency-safe GatewayRegistry.
func NewGatewayRegistry() *GatewayRegistry {
	return &GatewayRegistry{
		adapters: make(map[PaymentGatewayProvider]PaymentGatewayAdapter),
	}
}

// Register adds or replaces an adapter in the registry keyed by adapter.Provider().
// Fails closed with ErrInvalidGatewayConfig if adapter is nil or returns an empty provider.
func (r *GatewayRegistry) Register(adapter PaymentGatewayAdapter) error {
	if adapter == nil {
		return fmt.Errorf("%w: adapter is nil", ErrInvalidGatewayConfig)
	}
	provider := adapter.Provider()
	if strings.TrimSpace(string(provider)) == "" {
		return fmt.Errorf("%w: adapter provider is empty", ErrInvalidGatewayConfig)
	}
	r.mu.Lock()
	if r.adapters == nil {
		r.adapters = make(map[PaymentGatewayProvider]PaymentGatewayAdapter)
	}
	r.adapters[provider] = adapter
	r.mu.Unlock()
	return nil
}

// Get looks up a registered PaymentGatewayAdapter by provider.
// Returns ErrGatewayProviderNotFound if the provider is not registered.
func (r *GatewayRegistry) Get(provider PaymentGatewayProvider) (PaymentGatewayAdapter, error) {
	r.mu.RLock()
	adapter, ok := r.adapters[provider]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrGatewayProviderNotFound, provider)
	}
	return adapter, nil
}

// Unregister removes provider from the registry and reports whether an adapter was present.
func (r *GatewayRegistry) Unregister(provider PaymentGatewayProvider) bool {
	r.mu.Lock()
	_, ok := r.adapters[provider]
	if ok {
		delete(r.adapters, provider)
	}
	r.mu.Unlock()
	return ok
}

// Providers returns all registered PaymentGatewayProvider names in deterministic sorted order.
func (r *GatewayRegistry) Providers() []PaymentGatewayProvider {
	r.mu.RLock()
	out := make([]PaymentGatewayProvider, 0, len(r.adapters))
	for p := range r.adapters {
		out = append(out, p)
	}
	r.mu.RUnlock()
	slices.Sort(out)
	return out
}

// newDefaultGatewayHTTPClient returns an SSRF-safe *http.Client that enforces a timeout
// and blocks all HTTP redirects so credentials are never forwarded across redirect hops.
func newDefaultGatewayHTTPClient() *http.Client {
	return &http.Client{
		Timeout: defaultGatewayTimeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return ErrGatewayRedirectBlocked
		},
	}
}

// resolveGatewayHTTPClient returns an SSRF-safe *http.Client that blocks redirects
// unless the caller explicitly configured a custom CheckRedirect policy.
// Caller-supplied *http.Client structs are never mutated in place.
func resolveGatewayHTTPClient(custom *http.Client) *http.Client {
	if custom == nil {
		return newDefaultGatewayHTTPClient()
	}
	if custom.CheckRedirect != nil {
		return custom
	}
	cloned := *custom
	cloned.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return ErrGatewayRedirectBlocked
	}
	return &cloned
}

func normalizeOptionalWebhookSecret(raw string) (string, error) {
	if hasControlChar(raw) {
		return "", fmt.Errorf("%w: webhook_secret contains control characters", ErrInvalidGatewayConfig)
	}
	trimmed := strings.TrimSpace(raw)
	if raw != "" && trimmed == "" {
		return "", fmt.Errorf("%w: webhook_secret cannot be whitespace-only", ErrInvalidGatewayConfig)
	}
	return trimmed, nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.Zone() == "" && addr.Unmap().IsLoopback()
}

func hasDotDotPathSegment(p string) bool {
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// validateGatewayBaseURL normalizes and validates a gateway API base URL.
// HTTPS is required for all non-loopback hosts; plain HTTP is allowed strictly for
// loopback hosts (localhost, 127.0.0.1, ::1 without IPv6 zone) to support local
// httptest servers without risking plaintext credential leakage on production endpoints.
func validateGatewayBaseURL(raw, defaultURL string) (string, error) {
	if raw == "" {
		return defaultURL, nil
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] <= 0x20 || raw[i] == 0x7f || raw[i] == '\\' {
			return "", fmt.Errorf("%w: base URL contains control, whitespace, or backslash characters", ErrInvalidGatewayConfig)
		}
	}
	lower := strings.ToLower(raw)
	for _, forbidden := range []string{"%00", "%0d", "%0a", "%2e", "%2f", "%5c", "%25"} {
		if strings.Contains(lower, forbidden) {
			return "", fmt.Errorf("%w: base URL contains forbidden percent-encoded sequence", ErrInvalidGatewayConfig)
		}
	}
	if strings.ContainsAny(raw, "?#") {
		return "", fmt.Errorf("%w: base URL must not contain query or fragment", ErrInvalidGatewayConfig)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("%w: invalid base URL: %w", ErrInvalidGatewayConfig, err)
	}
	if u.Opaque != "" || u.Host == "" || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawFragment != "" {
		return "", fmt.Errorf("%w: malformed base URL", ErrInvalidGatewayConfig)
	}
	if portStr := u.Port(); portStr != "" {
		port, portErr := strconv.Atoi(portStr)
		if portErr != nil || port < 1 || port > 65535 {
			return "", fmt.Errorf("%w: base URL port out of range", ErrInvalidGatewayConfig)
		}
	}
	if hasDotDotPathSegment(u.Path) || hasDotDotPathSegment(u.RawPath) {
		return "", fmt.Errorf("%w: base URL path contains dot-segment traversal", ErrInvalidGatewayConfig)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && (scheme != "http" || !isLoopbackHost(u.Hostname())) {
		return "", fmt.Errorf("%w: base URL must use https (or loopback http)", ErrInvalidGatewayConfig)
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func validateOptionalGatewayURL(raw, field string) error {
	if raw == "" {
		return nil
	}
	if !isValidUPIReferenceURL(raw) {
		return fmt.Errorf("%w: %s must be a valid http(s) URL without userinfo, control chars, or invalid port", ErrInvalidGatewayRequest, field)
	}
	return nil
}

func normalizeGatewayCurrency(currency string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(currency))
	if c == "" {
		return "INR", nil
	}
	if len(c) != 3 {
		return "", fmt.Errorf("%w: currency must be a 3-letter ISO code", ErrInvalidGatewayRequest)
	}
	for i := 0; i < 3; i++ {
		if c[i] < 'A' || c[i] > 'Z' {
			return "", fmt.Errorf("%w: currency must contain ASCII letters only", ErrInvalidGatewayRequest)
		}
	}
	return c, nil
}

func validateOrderBaseRequest(req CreateOrderRequest) (currency string, err error) {
	if !req.Amount.IsPositive() {
		return "", fmt.Errorf("%w: order amount must be positive", ErrInvalidGatewayRequest)
	}
	if strings.TrimSpace(req.ReferenceID) == "" || hasControlChar(req.ReferenceID) {
		return "", fmt.Errorf("%w: reference_id must be non-empty without control characters", ErrInvalidGatewayRequest)
	}
	if hasControlChar(req.Description) {
		return "", fmt.Errorf("%w: description contains control characters", ErrInvalidGatewayRequest)
	}
	if err := validateOptionalGatewayURL(req.ReturnURL, "return_url"); err != nil {
		return "", err
	}
	if err := validateOptionalGatewayURL(req.NotifyURL, "notify_url"); err != nil {
		return "", err
	}
	return normalizeGatewayCurrency(req.Currency)
}

func validatePaymentLinkBaseRequest(req CreatePaymentLinkRequest) (currency string, err error) {
	if !req.Amount.IsPositive() {
		return "", fmt.Errorf("%w: payment link amount must be positive", ErrInvalidGatewayRequest)
	}
	if strings.TrimSpace(req.ReferenceID) == "" || hasControlChar(req.ReferenceID) {
		return "", fmt.Errorf("%w: reference_id must be non-empty without control characters", ErrInvalidGatewayRequest)
	}
	if strings.TrimSpace(req.Description) == "" || hasControlChar(req.Description) {
		return "", fmt.Errorf("%w: description must be non-empty without control characters", ErrInvalidGatewayRequest)
	}
	if req.MinPartialAmount.IsNegative() {
		return "", fmt.Errorf("%w: min_partial_amount cannot be negative", ErrInvalidGatewayRequest)
	}
	if !req.PartialPayment && !req.MinPartialAmount.IsZero() {
		return "", fmt.Errorf("%w: min_partial_amount requires partial_payment to be enabled", ErrInvalidGatewayRequest)
	}
	if req.MinPartialAmount.Paise() >= req.Amount.Paise() {
		return "", fmt.Errorf("%w: min_partial_amount must be strictly less than payment link amount", ErrInvalidGatewayRequest)
	}
	if !req.ExpiresAt.IsZero() && (req.ExpiresAt.Unix() <= 0 || req.ExpiresAt.UTC().Year() > 9999) {
		return "", fmt.Errorf("%w: expires_at must be a positive Unix timestamp within RFC 3339 year <= 9999", ErrInvalidGatewayRequest)
	}
	if err := validateOptionalGatewayURL(req.CallbackURL, "callback_url"); err != nil {
		return "", err
	}
	if err := validateOptionalGatewayURL(req.NotifyURL, "notify_url"); err != nil {
		return "", err
	}
	return normalizeGatewayCurrency(req.Currency)
}

// sanitizeGatewayErrorBody collapses control characters/whitespace, redacts any reflected
// secrets, and truncates to at most 512 bytes on a valid UTF-8 rune boundary.
func sanitizeGatewayErrorBody(body []byte, secrets ...string) string {
	s := string(body)
	for _, secret := range secrets {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[REDACTED]")
		}
	}
	var sb strings.Builder
	sb.Grow(min(len(s), maxGatewayErrorBodyBytes))
	prevSpace := true
	for _, r := range s {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			if !prevSpace {
				sb.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		sb.WriteRune(r)
		prevSpace = false
	}
	clean := strings.TrimSpace(sb.String())
	if len(clean) <= maxGatewayErrorBodyBytes {
		return clean
	}
	const ellipsis = "..."
	limit := maxGatewayErrorBodyBytes - len(ellipsis)
	cut := limit
	for cut > 0 && !utf8.RuneStart(clean[cut]) {
		cut--
	}
	return clean[:cut] + ellipsis
}

// parseFlexStringID extracts a string identifier from a JSON token that may be encoded
// as either a JSON string (e.g. "2142312") or a JSON integer (e.g. 2142312).
func parseFlexStringID(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err == nil {
			return s
		}
		return ""
	}
	return string(trimmed)
}

// doGatewayJSON marshals reqBody as JSON, sends an authenticated HTTP request using client,
// enforces bounded response reads and 512-byte sanitized error truncation, and unmarshals
// successful 2xx JSON payloads into out.
func doGatewayJSON(
	ctx context.Context,
	client *http.Client,
	provider PaymentGatewayProvider,
	method string,
	endpoint string,
	reqBody any,
	out any,
	setAuth func(*http.Request),
	secrets ...string,
) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidGatewayRequest)
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("%w: failed to encode %s request: %w", ErrInvalidGatewayRequest, provider, err)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("%w: failed to construct %s HTTP request: %w", ErrGatewayAPI, provider, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	setAuth(req)

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s HTTP request failed: %w", ErrGatewayAPI, provider, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, defaultGatewayMaxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("%w: failed to read %s response body: %w", ErrGatewayAPI, provider, err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &GatewayAPIError{
			Provider:   provider,
			StatusCode: resp.StatusCode,
			Message:    sanitizeGatewayErrorBody(body, secrets...),
		}
	}

	if len(body) > defaultGatewayMaxResponseBytes {
		return fmt.Errorf("%w: %s response exceeds %d-byte limit", ErrGatewayAPI, provider, defaultGatewayMaxResponseBytes)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: failed to decode %s response JSON: %w", ErrGatewayAPI, provider, err)
	}
	return nil
}
