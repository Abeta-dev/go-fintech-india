// SPDX-License-Identifier: MIT

package fintechin

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// DefaultRazorpayBaseURL is the production Razorpay REST API v1 base URL.
const DefaultRazorpayBaseURL = "https://api.razorpay.com"

// RazorpayConfig configures an opt-in, pure-stdlib RazorpayAdapter.
// WebhookSecret may be omitted when only creating orders or payment links;
// VerifyWebhook fails closed with ErrMalformedWebhook if WebhookSecret is empty.
type RazorpayConfig struct {
	KeyID         string
	KeySecret     string
	WebhookSecret string
	BaseURL       string
	HTTPClient    *http.Client
}

// String returns a secret-redacted representation of RazorpayConfig safe for logs and telemetry.
func (c RazorpayConfig) String() string {
	return fmt.Sprintf(
		"RazorpayConfig{KeyID:%q, KeySecret:%q, WebhookSecret:%q, BaseURL:%q, HTTPClient:%t}",
		c.KeyID, redactSecretPresence(c.KeySecret), redactSecretPresence(c.WebhookSecret), c.BaseURL, c.HTTPClient != nil,
	)
}

// GoString implements fmt.GoStringer so %#v never leaks KeySecret or WebhookSecret.
func (c RazorpayConfig) GoString() string {
	return c.String()
}

// RazorpayAdapter implements PaymentGatewayAdapter for Razorpay REST API v1 using
// only the Go standard library. All outbound calls are opt-in and require a caller context.
type RazorpayAdapter struct {
	keyID          string
	keySecret      string
	basicAuthToken string
	webhookSecret  string
	baseURL        string
	client         *http.Client
}

// String returns a secret-redacted representation of RazorpayAdapter safe for logs and telemetry.
func (a RazorpayAdapter) String() string {
	return fmt.Sprintf(
		"RazorpayAdapter{KeyID:%q, KeySecret:%q, BasicAuth:%q, WebhookSecret:%q, BaseURL:%q}",
		a.keyID, redactSecretPresence(a.keySecret), redactSecretPresence(a.basicAuthToken), redactSecretPresence(a.webhookSecret), a.baseURL,
	)
}

// GoString implements fmt.GoStringer so %#v never leaks keySecret, basicAuthToken, or webhookSecret.
func (a RazorpayAdapter) GoString() string {
	return a.String()
}

var (
	_ PaymentGatewayAdapter = (*RazorpayAdapter)(nil)
	_ fmt.Stringer          = RazorpayConfig{}
	_ fmt.GoStringer        = RazorpayConfig{}
	_ fmt.Stringer          = (*RazorpayAdapter)(nil)
	_ fmt.GoStringer        = (*RazorpayAdapter)(nil)
)

// NewRazorpayAdapter validates cfg fail-closed and constructs a RazorpayAdapter.
// KeyID and KeySecret are required and must not contain control characters; KeyID
// must not contain ':' per HTTP Basic Auth RFC 7617. WebhookSecret is trimmed and
// fails closed on whitespace-only values (an empty WebhookSecret is permitted for
// outbound-only usage and fails closed on VerifyWebhook). When HTTPClient is nil
// or has nil CheckRedirect, an SSRF-safe non-redirecting redirect policy is enforced
// without mutating the caller's *http.Client.
func NewRazorpayAdapter(cfg RazorpayConfig) (*RazorpayAdapter, error) {
	if hasControlChar(cfg.KeyID) || hasControlChar(cfg.KeySecret) {
		return nil, fmt.Errorf("%w: razorpay credentials contain control characters", ErrInvalidGatewayConfig)
	}
	webhookSecret, err := normalizeOptionalWebhookSecret(cfg.WebhookSecret)
	if err != nil {
		return nil, err
	}
	keyID := strings.TrimSpace(cfg.KeyID)
	keySecret := strings.TrimSpace(cfg.KeySecret)
	if keyID == "" || keySecret == "" {
		return nil, fmt.Errorf("%w: razorpay key_id and key_secret are required", ErrInvalidGatewayConfig)
	}
	if strings.ContainsRune(keyID, ':') {
		return nil, fmt.Errorf("%w: razorpay key_id must not contain ':'", ErrInvalidGatewayConfig)
	}
	baseURL, err := validateGatewayBaseURL(cfg.BaseURL, DefaultRazorpayBaseURL)
	if err != nil {
		return nil, err
	}
	return &RazorpayAdapter{
		keyID:          keyID,
		keySecret:      keySecret,
		basicAuthToken: base64.StdEncoding.EncodeToString([]byte(keyID + ":" + keySecret)),
		webhookSecret:  webhookSecret,
		baseURL:        baseURL,
		client:         resolveGatewayHTTPClient(cfg.HTTPClient),
	}, nil
}

// Provider returns ProviderRazorpay.
func (a *RazorpayAdapter) Provider() PaymentGatewayProvider {
	return ProviderRazorpay
}

// Capabilities returns the feature set supported by RazorpayAdapter.
func (a *RazorpayAdapter) Capabilities() GatewayCapabilities {
	return GatewayCapabilities{
		Orders:          true,
		PaymentLinks:    true,
		WebhookVerify:   true,
		UPI:             true,
		PartialPayments: true,
	}
}

type razorpayOrderRequest struct {
	Amount   int64             `json:"amount"`
	Currency string            `json:"currency"`
	Receipt  string            `json:"receipt"`
	Notes    map[string]string `json:"notes,omitempty"`
}

type razorpayOrderResponse struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Receipt  string `json:"receipt"`
	Status   string `json:"status"`
}

func (a *RazorpayAdapter) setAuthHeaders(httpReq *http.Request) {
	httpReq.SetBasicAuth(a.keyID, a.keySecret)
}

// CreateOrder creates a Razorpay order via POST /v1/orders with exact integer paise.
func (a *RazorpayAdapter) CreateOrder(ctx context.Context, req CreateOrderRequest) (*CreateOrderResponse, error) {
	req, err := validateOrderBaseRequest(req)
	if err != nil {
		return nil, err
	}

	payload := razorpayOrderRequest{
		Amount:   req.Amount.Paise(),
		Currency: req.Currency,
		Receipt:  req.ReferenceID,
		Notes:    req.Notes,
	}

	var raw razorpayOrderResponse
	err = doGatewayJSON(ctx, gatewayJSONRequest{
		client:   a.client,
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: a.baseURL + "/v1/orders",
		reqBody:  payload,
		out:      &raw,
		setAuth:  a.setAuthHeaders,
		secrets:  []string{a.keySecret, a.basicAuthToken, a.webhookSecret},
	})
	if err != nil {
		return nil, err
	}
	if raw.ID == "" {
		return nil, fmt.Errorf("%w: razorpay order response missing id", ErrGatewayAPI)
	}
	if raw.Amount < 0 {
		return nil, fmt.Errorf("%w: razorpay order response returned negative amount", ErrGatewayAPI)
	}
	if raw.Currency == "" {
		raw.Currency = req.Currency
	}

	return &CreateOrderResponse{
		Provider:        ProviderRazorpay,
		OrderID:         raw.ID,
		ProviderOrderID: raw.ID,
		ReferenceID:     raw.Receipt,
		Amount:          NewMoney(raw.Amount),
		Currency:        raw.Currency,
		Status:          raw.Status,
	}, nil
}

type razorpayCustomer struct {
	Name    string `json:"name,omitempty"`
	Email   string `json:"email,omitempty"`
	Contact string `json:"contact,omitempty"`
}

type razorpayLinkNotify struct {
	SMS   bool `json:"sms"`
	Email bool `json:"email"`
}

type razorpayPaymentLinkRequest struct {
	Amount                int64               `json:"amount"`
	Currency              string              `json:"currency"`
	ReferenceID           string              `json:"reference_id"`
	Description           string              `json:"description"`
	AcceptPartial         bool                `json:"accept_partial,omitempty"`
	FirstMinPartialAmount int64               `json:"first_min_partial_amount,omitempty"`
	ExpireBy              int64               `json:"expire_by,omitempty"`
	Customer              *razorpayCustomer   `json:"customer,omitempty"`
	Notify                *razorpayLinkNotify `json:"notify,omitempty"`
	CallbackURL           string              `json:"callback_url,omitempty"`
	CallbackMethod        string              `json:"callback_method,omitempty"`
	Notes                 map[string]string   `json:"notes,omitempty"`
}

type razorpayPaymentLinkResponse struct {
	ID          string `json:"id"`
	ReferenceID string `json:"reference_id"`
	ShortURL    string `json:"short_url"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Status      string `json:"status"`
}

// CreatePaymentLink creates a Razorpay payment link via POST /v1/payment_links with exact integer paise.
func (a *RazorpayAdapter) CreatePaymentLink(ctx context.Context, req CreatePaymentLinkRequest) (*CreatePaymentLinkResponse, error) {
	req, err := validatePaymentLinkBaseRequest(req)
	if err != nil {
		return nil, err
	}

	payload := razorpayPaymentLinkRequest{
		Amount:        req.Amount.Paise(),
		Currency:      req.Currency,
		ReferenceID:   req.ReferenceID,
		Description:   req.Description,
		AcceptPartial: req.PartialPayment,
		Notify: &razorpayLinkNotify{
			SMS:   req.NotifySMS,
			Email: req.NotifyEmail,
		},
		Notes: req.Notes,
	}
	if req.PartialPayment && req.MinPartialAmount.IsPositive() {
		payload.FirstMinPartialAmount = req.MinPartialAmount.Paise()
	}
	if !req.ExpiresAt.IsZero() {
		payload.ExpireBy = req.ExpiresAt.Unix()
	}
	if req.Customer.Name != "" || req.Customer.Email != "" || req.Customer.Phone != "" {
		payload.Customer = &razorpayCustomer{
			Name:    req.Customer.Name,
			Email:   req.Customer.Email,
			Contact: req.Customer.Phone,
		}
	}
	if req.CallbackURL != "" {
		payload.CallbackURL = req.CallbackURL
		payload.CallbackMethod = "get"
	}

	var raw razorpayPaymentLinkResponse
	err = doGatewayJSON(ctx, gatewayJSONRequest{
		client:   a.client,
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: a.baseURL + "/v1/payment_links",
		reqBody:  payload,
		out:      &raw,
		setAuth:  a.setAuthHeaders,
		secrets:  []string{a.keySecret, a.basicAuthToken, a.webhookSecret},
	})
	if err != nil {
		return nil, err
	}
	if raw.ID == "" || !isValidGatewayPaymentURL(raw.ShortURL) {
		return nil, fmt.Errorf("%w: razorpay payment link response missing valid id or https short_url", ErrGatewayAPI)
	}
	if raw.Amount < 0 {
		return nil, fmt.Errorf("%w: razorpay payment link response returned negative amount", ErrGatewayAPI)
	}
	if raw.Currency == "" {
		raw.Currency = req.Currency
	}

	return &CreatePaymentLinkResponse{
		Provider:    ProviderRazorpay,
		LinkID:      raw.ID,
		ReferenceID: raw.ReferenceID,
		ShortURL:    raw.ShortURL,
		Amount:      NewMoney(raw.Amount),
		Currency:    raw.Currency,
		Status:      raw.Status,
	}, nil
}

type razorpayWebhookEnvelope struct {
	Event     string `json:"event"`
	CreatedAt int64  `json:"created_at"`
	Payload   struct {
		Payment *struct {
			Entity struct {
				ID       string `json:"id"`
				OrderID  string `json:"order_id"`
				Amount   int64  `json:"amount"`
				Currency string `json:"currency"`
				Status   string `json:"status"`
			} `json:"entity"`
		} `json:"payment"`
		Order *struct {
			Entity struct {
				ID       string `json:"id"`
				Receipt  string `json:"receipt"`
				Amount   int64  `json:"amount"`
				Currency string `json:"currency"`
				Status   string `json:"status"`
			} `json:"entity"`
		} `json:"order"`
		PaymentLink *struct {
			Entity struct {
				ID          string `json:"id"`
				ReferenceID string `json:"reference_id"`
				Amount      int64  `json:"amount"`
				Currency    string `json:"currency"`
				Status      string `json:"status"`
			} `json:"entity"`
		} `json:"payment_link"`
	} `json:"payload"`
}

// VerifyWebhook cryptographically validates the raw Razorpay webhook payload using
// X-Razorpay-Signature via ValidateRazorpayWebhook before parsing the event envelope.
func (a *RazorpayAdapter) VerifyWebhook(payload []byte, headers http.Header) (*GatewayWebhookEvent, error) {
	sig := headers.Get("X-Razorpay-Signature")
	if err := ValidateRazorpayWebhook(payload, sig, a.webhookSecret); err != nil {
		return nil, err
	}

	var env razorpayWebhookEnvelope
	if err := json.Unmarshal(payload, &env); err != nil {
		return nil, fmt.Errorf("%w: invalid razorpay webhook JSON: %w", ErrMalformedWebhook, err)
	}
	if env.Event == "" {
		return nil, fmt.Errorf("%w: razorpay webhook missing event", ErrMalformedWebhook)
	}

	ev := &GatewayWebhookEvent{
		Provider:   ProviderRazorpay,
		EventType:  env.Event,
		RawPayload: append(json.RawMessage(nil), payload...),
	}
	if env.CreatedAt > 0 {
		ev.EventTimestamp = time.Unix(env.CreatedAt, 0).UTC()
	}

	if env.Payload.Payment != nil {
		e := env.Payload.Payment.Entity
		ev.PaymentID = e.ID
		ev.OrderID = e.OrderID
		ev.Amount = NewMoney(e.Amount)
		ev.Currency = e.Currency
		ev.Status = e.Status
	}
	if env.Payload.Order != nil {
		e := env.Payload.Order.Entity
		if ev.OrderID == "" {
			ev.OrderID = e.ID
		}
		if ev.ReferenceID == "" {
			ev.ReferenceID = e.Receipt
		}
		if ev.Amount.IsZero() && e.Amount != 0 {
			ev.Amount = NewMoney(e.Amount)
		}
		if ev.Currency == "" {
			ev.Currency = e.Currency
		}
		if ev.Status == "" {
			ev.Status = e.Status
		}
	}
	if env.Payload.PaymentLink != nil {
		e := env.Payload.PaymentLink.Entity
		ev.PaymentLinkID = e.ID
		if ev.ReferenceID == "" {
			ev.ReferenceID = e.ReferenceID
		}
		if ev.Amount.IsZero() && e.Amount != 0 {
			ev.Amount = NewMoney(e.Amount)
		}
		if ev.Currency == "" {
			ev.Currency = e.Currency
		}
		if ev.Status == "" {
			ev.Status = e.Status
		}
	}

	return ev, nil
}
