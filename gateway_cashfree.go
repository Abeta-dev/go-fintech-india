// SPDX-License-Identifier: MIT

package fintechin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const (
	// DefaultCashfreeBaseURL is the production Cashfree PG API base URL.
	DefaultCashfreeBaseURL = "https://api.cashfree.com"
	// CashfreeSandboxBaseURL is the Cashfree PG sandbox API base URL.
	CashfreeSandboxBaseURL = "https://sandbox.cashfree.com"
	// DefaultCashfreeAPIVersion is the default x-api-version header sent to Cashfree PG endpoints.
	DefaultCashfreeAPIVersion = "2023-08-01"
	// DefaultCashfreeWebhookTolerance is the default replay tolerance window for Cashfree webhooks.
	DefaultCashfreeWebhookTolerance = 5 * time.Minute
)

// CashfreeConfig configures an opt-in, pure-stdlib CashfreeAdapter.
// WebhookSecret may be omitted when only creating orders or payment links;
// VerifyWebhook fails closed with ErrMalformedWebhook if WebhookSecret is empty.
// Note that Cashfree PG typically signs webhooks with ClientSecret.
type CashfreeConfig struct {
	ClientID         string
	ClientSecret     string
	WebhookSecret    string
	APIVersion       string
	BaseURL          string
	WebhookTolerance time.Duration
	HTTPClient       *http.Client
	Now              func() time.Time
}

// String returns a secret-redacted representation of CashfreeConfig safe for logs and telemetry.
func (c CashfreeConfig) String() string {
	return fmt.Sprintf(
		"CashfreeConfig{ClientID:%q, ClientSecret:%q, WebhookSecret:%q, APIVersion:%q, BaseURL:%q, WebhookTolerance:%s, HTTPClient:%t, Now:%t}",
		c.ClientID, redactSecretPresence(c.ClientSecret), redactSecretPresence(c.WebhookSecret), c.APIVersion, c.BaseURL, c.WebhookTolerance, c.HTTPClient != nil, c.Now != nil,
	)
}

// GoString implements fmt.GoStringer so %#v never leaks ClientSecret or WebhookSecret.
func (c CashfreeConfig) GoString() string {
	return c.String()
}

// CashfreeAdapter implements PaymentGatewayAdapter for Cashfree PG API using
// only the Go standard library, FlexPaise exact-paise JSON decoding, and an
// injectable clock for deterministic webhook replay-window verification.
type CashfreeAdapter struct {
	clientID         string
	clientSecret     string
	webhookSecret    string
	apiVersion       string
	baseURL          string
	webhookTolerance time.Duration
	client           *http.Client
	now              func() time.Time
}

// String returns a secret-redacted representation of CashfreeAdapter safe for logs and telemetry.
func (a CashfreeAdapter) String() string {
	return fmt.Sprintf(
		"CashfreeAdapter{ClientID:%q, ClientSecret:%q, WebhookSecret:%q, APIVersion:%q, BaseURL:%q, WebhookTolerance:%s}",
		a.clientID, redactSecretPresence(a.clientSecret), redactSecretPresence(a.webhookSecret), a.apiVersion, a.baseURL, a.webhookTolerance,
	)
}

// GoString implements fmt.GoStringer so %#v never leaks clientSecret or webhookSecret.
func (a CashfreeAdapter) GoString() string {
	return a.String()
}

var (
	_ PaymentGatewayAdapter = (*CashfreeAdapter)(nil)
	_ fmt.Stringer          = CashfreeConfig{}
	_ fmt.GoStringer        = CashfreeConfig{}
	_ fmt.Stringer          = (*CashfreeAdapter)(nil)
	_ fmt.GoStringer        = (*CashfreeAdapter)(nil)
)

// NewCashfreeAdapter validates cfg fail-closed and constructs a CashfreeAdapter.
// ClientID and ClientSecret are required and must not contain control characters.
// WebhookSecret is trimmed and fails closed on whitespace-only values (empty
// WebhookSecret is permitted for outbound-only usage and fails closed on
// VerifyWebhook; Cashfree PG typically signs webhooks using ClientSecret).
// APIVersion defaults to DefaultCashfreeAPIVersion ("2023-08-01"), BaseURL defaults
// to DefaultCashfreeBaseURL, WebhookTolerance defaults to DefaultCashfreeWebhookTolerance
// (negative values fail closed), HTTPClient defaults to an SSRF-safe non-redirecting
// *http.Client with a 15-second timeout (and preserves redirect blocking on custom
// clients whose CheckRedirect is nil without mutating the caller's struct), and Now
// defaults to time.Now.
func NewCashfreeAdapter(cfg CashfreeConfig) (*CashfreeAdapter, error) {
	if hasControlChar(cfg.ClientID) || hasControlChar(cfg.ClientSecret) {
		return nil, fmt.Errorf("%w: cashfree credentials contain control characters", ErrInvalidGatewayConfig)
	}
	webhookSecret, err := normalizeOptionalWebhookSecret(cfg.WebhookSecret)
	if err != nil {
		return nil, err
	}
	if hasControlChar(cfg.APIVersion) {
		return nil, fmt.Errorf("%w: cashfree api_version contains control characters", ErrInvalidGatewayConfig)
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("%w: cashfree client_id and client_secret are required", ErrInvalidGatewayConfig)
	}
	apiVersion := strings.TrimSpace(cfg.APIVersion)
	if apiVersion == "" {
		apiVersion = DefaultCashfreeAPIVersion
	}
	if cfg.WebhookTolerance < 0 {
		return nil, fmt.Errorf("%w: cashfree webhook tolerance cannot be negative", ErrInvalidGatewayConfig)
	}
	tolerance := cfg.WebhookTolerance
	if tolerance == 0 {
		tolerance = DefaultCashfreeWebhookTolerance
	}
	baseURL, err := validateGatewayBaseURL(cfg.BaseURL, DefaultCashfreeBaseURL)
	if err != nil {
		return nil, err
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	return &CashfreeAdapter{
		clientID:         clientID,
		clientSecret:     clientSecret,
		webhookSecret:    webhookSecret,
		apiVersion:       apiVersion,
		baseURL:          baseURL,
		webhookTolerance: tolerance,
		client:           resolveGatewayHTTPClient(cfg.HTTPClient),
		now:              nowFn,
	}, nil
}

// Provider returns ProviderCashfree.
func (a *CashfreeAdapter) Provider() PaymentGatewayProvider {
	return ProviderCashfree
}

// Capabilities returns the feature set supported by CashfreeAdapter.
func (a *CashfreeAdapter) Capabilities() GatewayCapabilities {
	return GatewayCapabilities{
		Orders:          true,
		PaymentLinks:    true,
		WebhookVerify:   true,
		UPI:             true,
		PartialPayments: true,
	}
}

func (a *CashfreeAdapter) setAuthHeaders(httpReq *http.Request, idempotencyKey string) {
	httpReq.Header.Set("x-client-id", a.clientID)
	httpReq.Header.Set("x-client-secret", a.clientSecret)
	httpReq.Header.Set("x-api-version", a.apiVersion)
	if idempotencyKey != "" {
		httpReq.Header.Set("x-idempotency-key", idempotencyKey)
	}
}

type cashfreeOrderCustomer struct {
	CustomerID    string `json:"customer_id"`
	CustomerName  string `json:"customer_name,omitempty"`
	CustomerEmail string `json:"customer_email,omitempty"`
	CustomerPhone string `json:"customer_phone"`
}

type cashfreeMeta struct {
	ReturnURL string `json:"return_url,omitempty"`
	NotifyURL string `json:"notify_url,omitempty"`
}

type cashfreeOrderRequest struct {
	OrderID         string                `json:"order_id"`
	OrderAmount     json.Number           `json:"order_amount"`
	OrderCurrency   string                `json:"order_currency"`
	OrderNote       string                `json:"order_note,omitempty"`
	CustomerDetails cashfreeOrderCustomer `json:"customer_details"`
	OrderMeta       *cashfreeMeta         `json:"order_meta,omitempty"`
	OrderTags       map[string]string     `json:"order_tags,omitempty"`
}

type cashfreeOrderResponse struct {
	CFOrderID        json.RawMessage `json:"cf_order_id"`
	OrderID          string          `json:"order_id"`
	OrderAmount      FlexPaise       `json:"order_amount"`
	OrderCurrency    string          `json:"order_currency"`
	OrderStatus      string          `json:"order_status"`
	PaymentSessionID string          `json:"payment_session_id"`
}

// CreateOrder creates a Cashfree order via POST /pg/orders.
// Outbound order_amount is encoded as an exact JSON decimal number (no float64),
// optional IdempotencyKey is sent as x-idempotency-key, and response order_amount
// is decoded via FlexPaise so string or number rupee responses never suffer floating-point drift.
func (a *CashfreeAdapter) CreateOrder(ctx context.Context, req CreateOrderRequest) (*CreateOrderResponse, error) {
	req, err := validateOrderBaseRequest(req)
	if err != nil {
		return nil, err
	}
	if req.Customer.ID == "" || req.Customer.Phone == "" {
		return nil, fmt.Errorf("%w: cashfree order requires customer id and phone", ErrInvalidGatewayRequest)
	}

	payload := cashfreeOrderRequest{
		OrderID:       req.ReferenceID,
		OrderAmount:   json.Number(req.Amount.String()),
		OrderCurrency: req.Currency,
		OrderNote:     req.Description,
		CustomerDetails: cashfreeOrderCustomer{
			CustomerID:    req.Customer.ID,
			CustomerName:  req.Customer.Name,
			CustomerEmail: req.Customer.Email,
			CustomerPhone: req.Customer.Phone,
		},
		OrderTags: req.Notes,
	}
	if req.ReturnURL != "" || req.NotifyURL != "" {
		payload.OrderMeta = &cashfreeMeta{
			ReturnURL: req.ReturnURL,
			NotifyURL: req.NotifyURL,
		}
	}

	var raw cashfreeOrderResponse
	err = doGatewayJSON(ctx, gatewayJSONRequest{
		client:   a.client,
		provider: ProviderCashfree,
		method:   http.MethodPost,
		endpoint: a.baseURL + "/pg/orders",
		reqBody:  payload,
		out:      &raw,
		setAuth: func(httpReq *http.Request) {
			a.setAuthHeaders(httpReq, req.IdempotencyKey)
		},
		secrets: []string{a.clientSecret, a.webhookSecret},
	})
	if err != nil {
		return nil, err
	}
	if raw.OrderID == "" {
		return nil, fmt.Errorf("%w: cashfree order response missing order_id", ErrGatewayAPI)
	}
	if raw.OrderAmount.Paise() < 0 {
		return nil, fmt.Errorf("%w: cashfree order response returned negative order_amount", ErrGatewayAPI)
	}
	if raw.OrderCurrency == "" {
		raw.OrderCurrency = req.Currency
	}

	return &CreateOrderResponse{
		Provider:         ProviderCashfree,
		OrderID:          raw.OrderID,
		ProviderOrderID:  parseFlexStringID(raw.CFOrderID),
		ReferenceID:      raw.OrderID,
		Amount:           raw.OrderAmount.Money(),
		Currency:         raw.OrderCurrency,
		Status:           raw.OrderStatus,
		PaymentSessionID: raw.PaymentSessionID,
	}, nil
}

type cashfreeLinkCustomer struct {
	CustomerName  string `json:"customer_name,omitempty"`
	CustomerEmail string `json:"customer_email,omitempty"`
	CustomerPhone string `json:"customer_phone"`
}

type cashfreeLinkNotify struct {
	SendSMS   bool `json:"send_sms"`
	SendEmail bool `json:"send_email"`
}

type cashfreeLinkRequest struct {
	LinkID                   string               `json:"link_id"`
	LinkAmount               json.Number          `json:"link_amount"`
	LinkCurrency             string               `json:"link_currency"`
	LinkPurpose              string               `json:"link_purpose"`
	LinkPartialPayments      bool                 `json:"link_partial_payments,omitempty"`
	LinkMinimumPartialAmount json.Number          `json:"link_minimum_partial_amount,omitempty"`
	LinkExpiryTime           string               `json:"link_expiry_time,omitempty"`
	CustomerDetails          cashfreeLinkCustomer `json:"customer_details"`
	LinkNotify               cashfreeLinkNotify   `json:"link_notify"`
	LinkMeta                 *cashfreeMeta        `json:"link_meta,omitempty"`
	LinkNotes                map[string]string    `json:"link_notes,omitempty"`
}

type cashfreeLinkResponse struct {
	CFLinkID     json.RawMessage `json:"cf_link_id"`
	LinkID       string          `json:"link_id"`
	LinkURL      string          `json:"link_url"`
	LinkAmount   FlexPaise       `json:"link_amount"`
	LinkCurrency string          `json:"link_currency"`
	LinkStatus   string          `json:"link_status"`
}

// CreatePaymentLink creates a Cashfree payment link via POST /pg/links with exact
// decimal rupee encoding, optional x-idempotency-key header, explicit link_notify
// and link_notes fields, and FlexPaise decoding.
func (a *CashfreeAdapter) CreatePaymentLink(ctx context.Context, req CreatePaymentLinkRequest) (*CreatePaymentLinkResponse, error) {
	req, err := validatePaymentLinkBaseRequest(req)
	if err != nil {
		return nil, err
	}
	if req.Customer.Phone == "" {
		return nil, fmt.Errorf("%w: cashfree payment link requires customer phone", ErrInvalidGatewayRequest)
	}
	if req.PartialPayment && !req.MinPartialAmount.IsPositive() {
		return nil, fmt.Errorf("%w: cashfree partial payment links require a positive min_partial_amount", ErrInvalidGatewayRequest)
	}

	payload := cashfreeLinkRequest{
		LinkID:              req.ReferenceID,
		LinkAmount:          json.Number(req.Amount.String()),
		LinkCurrency:        req.Currency,
		LinkPurpose:         req.Description,
		LinkPartialPayments: req.PartialPayment,
		CustomerDetails: cashfreeLinkCustomer{
			CustomerName:  req.Customer.Name,
			CustomerEmail: req.Customer.Email,
			CustomerPhone: req.Customer.Phone,
		},
		LinkNotify: cashfreeLinkNotify{
			SendSMS:   req.NotifySMS,
			SendEmail: req.NotifyEmail,
		},
		LinkNotes: req.Notes,
	}
	if req.PartialPayment {
		payload.LinkMinimumPartialAmount = json.Number(req.MinPartialAmount.String())
	}
	if !req.ExpiresAt.IsZero() {
		payload.LinkExpiryTime = req.ExpiresAt.UTC().Format(time.RFC3339)
	}
	if req.CallbackURL != "" || req.NotifyURL != "" {
		payload.LinkMeta = &cashfreeMeta{
			ReturnURL: req.CallbackURL,
			NotifyURL: req.NotifyURL,
		}
	}

	var raw cashfreeLinkResponse
	err = doGatewayJSON(ctx, gatewayJSONRequest{
		client:   a.client,
		provider: ProviderCashfree,
		method:   http.MethodPost,
		endpoint: a.baseURL + "/pg/links",
		reqBody:  payload,
		out:      &raw,
		setAuth: func(httpReq *http.Request) {
			a.setAuthHeaders(httpReq, req.IdempotencyKey)
		},
		secrets: []string{a.clientSecret, a.webhookSecret},
	})
	if err != nil {
		return nil, err
	}
	if raw.LinkID == "" || !isValidGatewayPaymentURL(raw.LinkURL) {
		return nil, fmt.Errorf("%w: cashfree payment link response missing valid link_id or https link_url", ErrGatewayAPI)
	}
	if raw.LinkAmount.Paise() < 0 {
		return nil, fmt.Errorf("%w: cashfree payment link response returned negative link_amount", ErrGatewayAPI)
	}
	if raw.LinkCurrency == "" {
		raw.LinkCurrency = req.Currency
	}

	return &CreatePaymentLinkResponse{
		Provider:    ProviderCashfree,
		LinkID:      raw.LinkID,
		ReferenceID: raw.LinkID,
		ShortURL:    raw.LinkURL,
		Amount:      raw.LinkAmount.Money(),
		Currency:    raw.LinkCurrency,
		Status:      raw.LinkStatus,
	}, nil
}

type cashfreeWebhookLink struct {
	CFLinkID       json.RawMessage `json:"cf_link_id"`
	LinkID         string          `json:"link_id"`
	LinkAmount     *FlexPaise      `json:"link_amount"`
	LinkAmountPaid *FlexPaise      `json:"link_amount_paid"`
	LinkCurrency   string          `json:"link_currency"`
	LinkStatus     string          `json:"link_status"`
}

type cashfreeWebhookEnvelope struct {
	Type      string `json:"type"`
	EventTime string `json:"event_time"`
	Data      struct {
		// Top-level Payment Link fields per live Cashfree PAYMENT_LINK_EVENT schema.
		CFLinkID       json.RawMessage `json:"cf_link_id"`
		LinkID         string          `json:"link_id"`
		LinkAmount     *FlexPaise      `json:"link_amount"`
		LinkAmountPaid *FlexPaise      `json:"link_amount_paid"`
		LinkCurrency   string          `json:"link_currency"`
		LinkStatus     string          `json:"link_status"`

		Order *struct {
			OrderID           string          `json:"order_id"`
			OrderAmount       *FlexPaise      `json:"order_amount"`
			OrderCurrency     string          `json:"order_currency"`
			TransactionID     json.RawMessage `json:"transaction_id"`
			TransactionStatus string          `json:"transaction_status"`
		} `json:"order"`
		Payment *struct {
			CFPaymentID     json.RawMessage `json:"cf_payment_id"`
			PaymentAmount   *FlexPaise      `json:"payment_amount"`
			PaymentCurrency string          `json:"payment_currency"`
			PaymentStatus   string          `json:"payment_status"`
		} `json:"payment"`
		// Compatibility fallback for nested link payloads.
		Link *cashfreeWebhookLink `json:"link"`
	} `json:"data"`
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstNonZeroFlexAmount(vals ...*FlexPaise) Money {
	for _, v := range vals {
		if v != nil && v.Int64() != 0 {
			return v.Money()
		}
	}
	return Money{}
}

func populateCashfreeWebhookEvent(ev *GatewayWebhookEvent, env *cashfreeWebhookEnvelope) {
	var (
		payID, payCurrency, payStatus             string
		payAmount                                 *FlexPaise
		ordID, ordCurrency, ordTxnID, ordTxnState string
		ordAmount                                 *FlexPaise
		fbLinkID, fbLinkCurrency, fbLinkStatus    string
		fbLinkAmount, fbLinkAmountPaid            *FlexPaise
	)
	if env.Data.Payment != nil {
		payID = parseFlexStringID(env.Data.Payment.CFPaymentID)
		payAmount = env.Data.Payment.PaymentAmount
		payCurrency = env.Data.Payment.PaymentCurrency
		payStatus = env.Data.Payment.PaymentStatus
	}
	if env.Data.Order != nil {
		ordID = env.Data.Order.OrderID
		ordAmount = env.Data.Order.OrderAmount
		ordCurrency = env.Data.Order.OrderCurrency
		ordTxnID = parseFlexStringID(env.Data.Order.TransactionID)
		ordTxnState = env.Data.Order.TransactionStatus
	}
	if env.Data.Link != nil {
		fbLinkID = env.Data.Link.LinkID
		fbLinkAmount = env.Data.Link.LinkAmount
		fbLinkAmountPaid = env.Data.Link.LinkAmountPaid
		fbLinkCurrency = env.Data.Link.LinkCurrency
		fbLinkStatus = env.Data.Link.LinkStatus
	}

	linkID := firstNonEmpty(env.Data.LinkID, fbLinkID)
	linkCurrency := firstNonEmpty(env.Data.LinkCurrency, fbLinkCurrency)
	linkStatus := firstNonEmpty(env.Data.LinkStatus, fbLinkStatus)

	ev.OrderID = ordID
	ev.PaymentLinkID = linkID
	ev.ReferenceID = firstNonEmpty(linkID, ordID)
	ev.PaymentID = firstNonEmpty(payID, ordTxnID)
	if env.Type == "PAYMENT_LINK_EVENT" {
		ev.Status = firstNonEmpty(linkStatus, payStatus, ordTxnState)
	} else {
		ev.Status = firstNonEmpty(payStatus, ordTxnState, linkStatus)
	}
	ev.Currency = firstNonEmpty(payCurrency, ordCurrency, linkCurrency)
	ev.Amount = firstNonZeroFlexAmount(
		payAmount,
		ordAmount,
		env.Data.LinkAmountPaid,
		fbLinkAmountPaid,
		env.Data.LinkAmount,
		fbLinkAmount,
	)
}

// VerifyWebhook cryptographically validates the raw Cashfree webhook payload using
// x-webhook-signature and x-webhook-timestamp via ValidateCashfreeWebhookAt with the
// adapter's injectable clock before decoding amounts with FlexPaise.
func (a *CashfreeAdapter) VerifyWebhook(payload []byte, headers http.Header) (*GatewayWebhookEvent, error) {
	sig := headers.Get("x-webhook-signature")
	ts := headers.Get("x-webhook-timestamp")
	if err := ValidateCashfreeWebhookAt(payload, sig, ts, a.webhookSecret, a.webhookTolerance, a.now()); err != nil {
		return nil, err
	}

	var env cashfreeWebhookEnvelope
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, fmt.Errorf("%w: invalid cashfree webhook JSON: %w", ErrMalformedWebhook, err)
	}
	if env.Type == "" {
		return nil, fmt.Errorf("%w: cashfree webhook missing type", ErrMalformedWebhook)
	}

	ev := &GatewayWebhookEvent{
		Provider:   ProviderCashfree,
		EventType:  env.Type,
		RawPayload: append(json.RawMessage(nil), payload...),
	}
	if parsedTime, err := time.Parse(time.RFC3339, env.EventTime); err == nil {
		ev.EventTimestamp = parsedTime.UTC()
	} else {
		tsTime, _ := parseCashfreeTimestamp(ts)
		ev.EventTimestamp = tsTime.UTC()
	}

	populateCashfreeWebhookEvent(ev, &env)
	return ev, nil
}
