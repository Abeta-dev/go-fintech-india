// SPDX-License-Identifier: MIT

package fintechin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

type stubEmptyProviderAdapter struct {
	provider PaymentGatewayProvider
}

func (s stubEmptyProviderAdapter) Provider() PaymentGatewayProvider { return s.provider }
func (s stubEmptyProviderAdapter) Capabilities() GatewayCapabilities {
	return GatewayCapabilities{}
}
func (s stubEmptyProviderAdapter) CreateOrder(_ context.Context, _ CreateOrderRequest) (*CreateOrderResponse, error) {
	return nil, nil
}
func (s stubEmptyProviderAdapter) CreatePaymentLink(_ context.Context, _ CreatePaymentLinkRequest) (*CreatePaymentLinkResponse, error) {
	return nil, nil
}
func (s stubEmptyProviderAdapter) VerifyWebhook(_ []byte, _ http.Header) (*GatewayWebhookEvent, error) {
	return nil, nil
}

type failingReadCloser struct{}

func (failingReadCloser) Read(_ []byte) (int, error) { return 0, errors.New("simulated read error") }
func (failingReadCloser) Close() error               { return nil }

type gatewayRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn gatewayRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestGatewayAPIError(t *testing.T) {
	eWithMsg := &GatewayAPIError{Provider: ProviderRazorpay, StatusCode: 400, Message: "bad request"}
	if !errors.Is(eWithMsg, ErrGatewayAPI) {
		t.Fatalf("expected errors.Is(ErrGatewayAPI) to match")
	}
	if !strings.Contains(eWithMsg.Error(), "razorpay") || !strings.Contains(eWithMsg.Error(), "400") || !strings.Contains(eWithMsg.Error(), "bad request") {
		t.Fatalf("unexpected Error(): %q", eWithMsg.Error())
	}

	eNoMsg := &GatewayAPIError{Provider: ProviderCashfree, StatusCode: 502}
	if eNoMsg.Error() != "fintechin: cashfree gateway API error (status 502)" {
		t.Fatalf("unexpected empty-message Error(): %q", eNoMsg.Error())
	}
}

func TestGatewayRegistryAndConcurrency(t *testing.T) {
	rzp, err := NewRazorpayAdapter(RazorpayConfig{KeyID: "rzp_test_1", KeySecret: "secret_1"})
	if err != nil {
		t.Fatalf("NewRazorpayAdapter: %v", err)
	}
	cf, err := NewCashfreeAdapter(CashfreeConfig{ClientID: "cf_id_1", ClientSecret: "cf_secret_1"})
	if err != nil {
		t.Fatalf("NewCashfreeAdapter: %v", err)
	}

	// Zero-value registry works safely without calling NewGatewayRegistry.
	var zeroReg GatewayRegistry
	if err := zeroReg.Register(rzp); err != nil {
		t.Fatalf("zero-value Register: %v", err)
	}
	if _, err := zeroReg.Get(ProviderRazorpay); err != nil {
		t.Fatalf("zero-value Get: %v", err)
	}

	reg := NewGatewayRegistry()
	if err := reg.Register(nil); !errors.Is(err, ErrInvalidGatewayConfig) {
		t.Fatalf("Register(nil) = %v, want ErrInvalidGatewayConfig", err)
	}
	if err := reg.Register(stubEmptyProviderAdapter{provider: "   "}); !errors.Is(err, ErrInvalidGatewayConfig) {
		t.Fatalf("Register(empty provider) = %v, want ErrInvalidGatewayConfig", err)
	}

	if err := reg.Register(rzp); err != nil {
		t.Fatalf("Register(rzp): %v", err)
	}
	if err := reg.Register(cf); err != nil {
		t.Fatalf("Register(cf): %v", err)
	}

	providers := reg.Providers()
	if len(providers) != 2 || providers[0] != ProviderCashfree || providers[1] != ProviderRazorpay {
		t.Fatalf("Providers() = %v, want [cashfree razorpay]", providers)
	}

	gotRzp, err := reg.Get(ProviderRazorpay)
	if err != nil || gotRzp.Provider() != ProviderRazorpay {
		t.Fatalf("Get(razorpay) = (%v, %v)", gotRzp, err)
	}
	if _, err := reg.Get(PaymentGatewayProvider("unknown")); !errors.Is(err, ErrGatewayProviderNotFound) {
		t.Fatalf("Get(unknown) = %v, want ErrGatewayProviderNotFound", err)
	}

	if !reg.Unregister(ProviderCashfree) {
		t.Fatalf("Unregister(cashfree) = false, want true")
	}
	if reg.Unregister(ProviderCashfree) {
		t.Fatalf("second Unregister(cashfree) = true, want false")
	}

	// Concurrent safety under -race.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				_ = reg.Register(cf)
				_ = reg.Providers()
			} else {
				_, _ = reg.Get(ProviderRazorpay)
				_ = reg.Unregister(ProviderCashfree)
			}
		}(i)
	}
	wg.Wait()
}

func TestGatewayHelpersAndSanitization(t *testing.T) {
	// URL validation edge cases
	if u, err := validateGatewayBaseURL("https://api.example.com///", DefaultRazorpayBaseURL); err != nil || u != "https://api.example.com" {
		t.Fatalf("validateGatewayBaseURL valid https = (%q, %v)", u, err)
	}
	if u, err := validateGatewayBaseURL("http://localhost:8080/", DefaultRazorpayBaseURL); err != nil || u != "http://localhost:8080" {
		t.Fatalf("validateGatewayBaseURL localhost = (%q, %v)", u, err)
	}
	if u, err := validateGatewayBaseURL("http://[::1]:8080", DefaultRazorpayBaseURL); err != nil || u != "http://[::1]:8080" {
		t.Fatalf("validateGatewayBaseURL ipv6 loopback = (%q, %v)", u, err)
	}
	if isLoopbackHost("::1%eth0") {
		t.Fatalf("isLoopbackHost must reject zoned IPv6 loopback")
	}
	if !isLoopbackHost("::ffff:127.0.0.1") {
		t.Fatalf("isLoopbackHost should accept unmapped IPv4 loopback")
	}
	for _, bad := range []string{
		"   ",
		"https://api.razorpay.com/ path",
		"https://api.razorpay.com\\evil",
		"http://api.razorpay.com",
		"ftp://api.razorpay.com",
		"https:api.razorpay.com",
		"https://user:pass@api.razorpay.com",
		"https://api.razorpay.com?a=1",
		"https://api.razorpay.com?",
		"https://api.razorpay.com#frag",
		"https://api.razorpay.com#",
		"https://",
		"https://api.razorpay.com/\r\n",
		"https://[::1",
		"https://api.razorpay.com:0",
		"https://api.razorpay.com:70000",
		"https://api.razorpay.com/v1/../admin",
		"https://api.razorpay.com/%2e%2e/admin",
		"https://api.razorpay.com/%2fadmin",
		"https://api.razorpay.com/%5cadmin",
		"https://api.razorpay.com/%252e",
		"https://api.razorpay.com/%00",
		"https://api.razorpay.com/%0d%0a",
		"http://[::1%25eth0]:8080",
	} {
		if _, err := validateGatewayBaseURL(bad, DefaultRazorpayBaseURL); !errors.Is(err, ErrInvalidGatewayConfig) {
			t.Errorf("validateGatewayBaseURL(%q) = %v, want ErrInvalidGatewayConfig", bad, err)
		}
	}

	for _, badOpt := range []string{
		"javascript:alert(1)",
		"https://user:pass@merchant.example/cb",
		"https://merchant.example/cb\n",
		"https://merchant.example/cb with space",
		"https://merchant.example\\cb",
		"https://merchant.example/cb?a=%0d%0aSet-Cookie:x",
		"https://merchant.example/cb?a=%00",
		"https://merchant.example:70000/cb",
		"https://[::1",
	} {
		if err := validateOptionalGatewayURL(badOpt, "callback_url"); !errors.Is(err, ErrInvalidGatewayRequest) {
			t.Errorf("validateOptionalGatewayURL(%q) = %v, want ErrInvalidGatewayRequest", badOpt, err)
		}
	}

	// resolveGatewayHTTPClient preserves explicit CheckRedirect and enforces redirect blocking on nil CheckRedirect without mutating caller struct.
	customWithPolicy := &http.Client{
		Timeout: 2 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	if resolved := resolveGatewayHTTPClient(customWithPolicy); resolved != customWithPolicy {
		t.Fatalf("resolveGatewayHTTPClient should return caller client when CheckRedirect is set")
	}
	customNilRedirect := &http.Client{Timeout: 3 * time.Second}
	resolvedClone := resolveGatewayHTTPClient(customNilRedirect)
	if resolvedClone == customNilRedirect || customNilRedirect.CheckRedirect != nil || resolvedClone.CheckRedirect == nil {
		t.Fatalf("resolveGatewayHTTPClient must shallow-copy without mutating caller client")
	}
	if err := resolvedClone.CheckRedirect(nil, nil); !errors.Is(err, ErrGatewayRedirectBlocked) {
		t.Fatalf("cloned CheckRedirect = %v, want ErrGatewayRedirectBlocked", err)
	}

	// Sanitization: redacts secrets, collapses control chars, and truncates safely at <= 512 bytes on UTF-8 rune boundary.
	for _, prefix := range []string{"line1\r\n\tsecret_token_xyz ", "a", "ab"} {
		longUTF8 := prefix + strings.Repeat("₹", 200)
		sanitized := sanitizeGatewayErrorBody([]byte(longUTF8), "secret_token_xyz", "")
		if len(sanitized) > maxGatewayErrorBodyBytes || !utf8.ValidString(sanitized) {
			t.Fatalf("sanitized invalid UTF-8 or exceeded %d bytes: len=%d", maxGatewayErrorBodyBytes, len(sanitized))
		}
		if strings.Contains(sanitized, "secret_token_xyz") {
			t.Fatalf("secret not redacted in %q", sanitized)
		}
		if strings.ContainsAny(sanitized, "\r\n\t") || !strings.HasSuffix(sanitized, "...") {
			t.Fatalf("control chars or truncation suffix unexpected: %q", sanitized)
		}
	}
	if got := sanitizeGatewayErrorBody([]byte("err secret_token_xyz"), "secret_token_xyz"); !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in %q", got)
	}

	// Explicit currency normalization
	if c, err := normalizeGatewayCurrency(" inr "); err != nil || c != "INR" {
		t.Fatalf("normalizeGatewayCurrency(\" inr \") = (%q, %v)", c, err)
	}

	// parseFlexStringID edge cases (strict strings & canonical integers only)
	if got := parseFlexStringID(nil); got != "" {
		t.Fatalf("parseFlexStringID(nil) = %q", got)
	}
	if got := parseFlexStringID(json.RawMessage("null")); got != "" {
		t.Fatalf("parseFlexStringID(null) = %q", got)
	}
	if got := parseFlexStringID(json.RawMessage(`"id_123"`)); got != "id_123" {
		t.Fatalf("parseFlexStringID(string) = %q", got)
	}
	if got := parseFlexStringID(json.RawMessage(`987654`)); got != "987654" {
		t.Fatalf("parseFlexStringID(number) = %q", got)
	}
	if got := parseFlexStringID(json.RawMessage(`0`)); got != "0" {
		t.Fatalf("parseFlexStringID(0) = %q", got)
	}
	if got := parseFlexStringID(json.RawMessage(`-42`)); got != "-42" {
		t.Fatalf("parseFlexStringID(-42) = %q", got)
	}
	for _, invalidID := range []string{
		`"unterminated`,
		`-`,
		`01`,
		`12.34`,
		`1e5`,
		`true`,
		`false`,
		`{"a":1}`,
		`[1]`,
	} {
		if got := parseFlexStringID(json.RawMessage(invalidID)); got != "" {
			t.Errorf("parseFlexStringID(%s) = %q, want empty", invalidID, got)
		}
	}

	// isValidGatewayPaymentURL rejects javascript:/data:/http:// and accepts https://
	if !isValidGatewayPaymentURL("https://rzp.io/i/abc") {
		t.Fatalf("isValidGatewayPaymentURL must accept valid https URL")
	}
	for _, badPayURL := range []string{
		"",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"http://payments.example.com/pay",
		"https://user:pass@payments.example.com/pay",
	} {
		if isValidGatewayPaymentURL(badPayURL) {
			t.Errorf("isValidGatewayPaymentURL(%q) = true, want false", badPayURL)
		}
	}

	// doGatewayJSON low-level error branches (nil ctx, marshal error, bad method, body read error, oversized body, nil setAuth).
	var out map[string]any
	var nilCtx context.Context
	if err := doGatewayJSON(nilCtx, gatewayJSONRequest{
		client:   newDefaultGatewayHTTPClient(),
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: "https://example.com",
		reqBody:  map[string]any{},
		out:      &out,
	}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("nil ctx error = %v, want ErrInvalidGatewayRequest", err)
	}
	if err := doGatewayJSON(context.Background(), gatewayJSONRequest{
		client:   newDefaultGatewayHTTPClient(),
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: "https://example.com",
		reqBody:  make(chan int),
		out:      &out,
	}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("marshal error = %v, want ErrInvalidGatewayRequest", err)
	}
	if err := doGatewayJSON(context.Background(), gatewayJSONRequest{
		client:   newDefaultGatewayHTTPClient(),
		provider: ProviderRazorpay,
		method:   "BAD METHOD",
		endpoint: "https://example.com",
		reqBody:  map[string]any{},
		out:      &out,
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("invalid method error = %v, want ErrGatewayAPI", err)
	}

	readFailClient := &http.Client{
		Transport: gatewayRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Body: failingReadCloser{}}, nil
		}),
	}
	if err := doGatewayJSON(context.Background(), gatewayJSONRequest{
		client:   readFailClient,
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: "https://example.com",
		reqBody:  map[string]any{},
		out:      &out,
		setAuth:  func(*http.Request) {},
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("body read error = %v, want ErrGatewayAPI", err)
	}

	oversizeClient := &http.Client{
		Transport: gatewayRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
			big := strings.Repeat("a", defaultGatewayMaxResponseBytes+16)
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(big))}, nil
		}),
	}
	if err := doGatewayJSON(context.Background(), gatewayJSONRequest{
		client:   oversizeClient,
		provider: ProviderRazorpay,
		method:   http.MethodPost,
		endpoint: "https://example.com",
		reqBody:  map[string]any{},
		out:      &out,
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("oversize response error = %v, want ErrGatewayAPI", err)
	}
}

func TestRazorpayAdapterConfigValidation(t *testing.T) {
	badConfigs := []RazorpayConfig{
		{KeyID: "", KeySecret: "sec"},
		{KeyID: "rzp_1", KeySecret: ""},
		{KeyID: "rzp:bad", KeySecret: "sec"},
		{KeyID: "rzp\n1", KeySecret: "sec"},
		{KeyID: "rzp_1", KeySecret: "sec\r"},
		{KeyID: "rzp_1", KeySecret: "sec", WebhookSecret: "wh\x00"},
		{KeyID: "rzp_1", KeySecret: "sec", WebhookSecret: "   "},
		{KeyID: "rzp_1", KeySecret: "sec", BaseURL: "http://api.razorpay.com"},
	}
	for i, cfg := range badConfigs {
		if _, err := NewRazorpayAdapter(cfg); !errors.Is(err, ErrInvalidGatewayConfig) {
			t.Errorf("case %d: NewRazorpayAdapter = %v, want ErrInvalidGatewayConfig", i, err)
		}
	}

	a, err := NewRazorpayAdapter(RazorpayConfig{KeyID: "rzp_test_key", KeySecret: "rzp_test_secret"})
	if err != nil {
		t.Fatalf("valid default config failed: %v", err)
	}
	if a.Provider() != ProviderRazorpay {
		t.Fatalf("Provider() = %q", a.Provider())
	}
	caps := a.Capabilities()
	if !caps.Orders || !caps.PaymentLinks || !caps.WebhookVerify || !caps.UPI || !caps.PartialPayments {
		t.Fatalf("unexpected capabilities: %+v", caps)
	}

	// Secret-redacting String() and GoString() never leak credentials via %v, %+v, or %#v.
	const (
		rzpSecret   = "rzp_live_top_secret_value"
		rzpWHSecret = "rzp_wh_top_secret_value"
	)
	rzpBasic := base64.StdEncoding.EncodeToString([]byte("rzp_test_key:" + rzpSecret))
	cfgWithSecrets := RazorpayConfig{
		KeyID:         "rzp_test_key",
		KeySecret:     rzpSecret,
		WebhookSecret: rzpWHSecret,
	}
	aWithSecrets, err := NewRazorpayAdapter(cfgWithSecrets)
	if err != nil {
		t.Fatalf("NewRazorpayAdapter(with secrets): %v", err)
	}
	for _, formatted := range []string{
		fmt.Sprintf("%v", cfgWithSecrets),
		fmt.Sprintf("%+v", cfgWithSecrets),
		fmt.Sprintf("%#v", cfgWithSecrets),
		fmt.Sprintf("%v", &cfgWithSecrets),
		fmt.Sprintf("%v", aWithSecrets),
		fmt.Sprintf("%+v", aWithSecrets),
		fmt.Sprintf("%#v", aWithSecrets),
		fmt.Sprintf("%v", *aWithSecrets),
		fmt.Sprintf("%+v", *aWithSecrets),
		fmt.Sprintf("%#v", *aWithSecrets),
	} {
		if strings.Contains(formatted, rzpSecret) || strings.Contains(formatted, rzpWHSecret) || strings.Contains(formatted, rzpBasic) {
			t.Fatalf("Razorpay formatted output leaked secret: %q", formatted)
		}
		if !strings.Contains(formatted, "[REDACTED]") {
			t.Fatalf("Razorpay formatted output missing [REDACTED]: %q", formatted)
		}
	}
	// Empty WebhookSecret renders empty (not redacted) and nil pointers format cleanly.
	if s := fmt.Sprintf("%v %v", a, (*RazorpayAdapter)(nil)); !strings.Contains(s, `WebhookSecret:""`) || !strings.Contains(s, "<nil>") {
		t.Fatalf("unexpected empty-secret/nil formatting: %q", s)
	}
}

func TestRazorpayAdapterOrdersAndLinks(t *testing.T) {
	const (
		keyID     = "rzp_test_id"
		keySecret = "rzp_super_secret_999"
	)

	var handler http.HandlerFunc
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
	}))
	defer srv.Close()

	adapter, err := NewRazorpayAdapter(RazorpayConfig{
		KeyID:         keyID,
		KeySecret:     keySecret,
		WebhookSecret: "rzp_wh_sec",
		BaseURL:       srv.URL,
	})
	if err != nil {
		t.Fatalf("NewRazorpayAdapter: %v", err)
	}

	// 1. CreateOrder happy path
	handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		u, p, ok := r.BasicAuth()
		if !ok || u != keyID || p != keySecret {
			t.Errorf("unexpected basic auth: ok=%v u=%q", ok, u)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode order body: %v", err)
		}
		if body["amount"] != float64(49995) || body["currency"] != "INR" || body["receipt"] != "rcpt_1001" {
			t.Errorf("unexpected order request body: %+v", body)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"order_RZP001","amount":49995,"receipt":"rcpt_1001","status":"created"}`))
	}

	orderResp, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount:      NewMoney(49995),
		ReferenceID: "  rcpt_1001  ",
		Description: "  Checkout  ",
		Notes:       map[string]string{"env": "test"},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if orderResp.Provider != ProviderRazorpay || orderResp.OrderID != "order_RZP001" ||
		orderResp.Amount.Paise() != 49995 || orderResp.Currency != "INR" || orderResp.Status != "created" {
		t.Fatalf("unexpected CreateOrderResponse: %+v", orderResp)
	}

	// 2. CreateOrder error cases (request validation, missing id, negative amount, API error with secret redaction, redirect blocked, bad JSON)
	for _, badReq := range []CreateOrderRequest{
		{Amount: NewMoney(0), ReferenceID: "r1"},
		{Amount: NewMoney(100), ReferenceID: "   "},
		{Amount: NewMoney(100), ReferenceID: "r1\r\n"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "bad\n"},
		{Amount: NewMoney(100), ReferenceID: "r1", Customer: GatewayCustomer{ID: "c\n1"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Customer: GatewayCustomer{Name: "A\rb"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Customer: GatewayCustomer{Email: "a@b\x00.com"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Customer: GatewayCustomer{Phone: "987\t654"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Notes: map[string]string{"bad\nkey": "val"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Notes: map[string]string{"key": "bad\rval"}},
		{Amount: NewMoney(100), ReferenceID: "r1", IdempotencyKey: "   "},
		{Amount: NewMoney(100), ReferenceID: "r1", IdempotencyKey: "idem\r\nkey"},
		{Amount: NewMoney(100), ReferenceID: "r1", ReturnURL: "ftp://bad"},
		{Amount: NewMoney(100), ReferenceID: "r1", NotifyURL: "ftp://bad"},
		{Amount: NewMoney(100), ReferenceID: "r1", Currency: "IN"},
		{Amount: NewMoney(100), ReferenceID: "r1", Currency: "123"},
	} {
		if _, err := adapter.CreateOrder(context.Background(), badReq); !errors.Is(err, ErrInvalidGatewayRequest) {
			t.Errorf("CreateOrder(%+v) = %v, want ErrInvalidGatewayRequest", badReq, err)
		}
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"amount":49995}`))
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r1"}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("missing id error = %v, want ErrGatewayAPI", err)
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"order_NEG","amount":-500,"receipt":"r1","status":"created"}`))
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r1"}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("negative amount error = %v, want ErrGatewayAPI", err)
	}

	basicTok := base64.StdEncoding.EncodeToString([]byte(keyID + ":" + keySecret))
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("error echoing " + keySecret + " and Basic " + basicTok + "\r\n" + strings.Repeat("x", 600)))
	}
	_, err = adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r1"})
	var apiErr *GatewayAPIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected GatewayAPIError 400, got %v", err)
	}
	if strings.Contains(apiErr.Message, keySecret) || strings.Contains(apiErr.Message, basicTok) || len(apiErr.Message) > maxGatewayErrorBodyBytes {
		t.Fatalf("sanitized error leaked secret/token or exceeded 512 bytes: %q", apiErr.Message)
	}

	// Redirect blocked by default SSRF-safe HTTP client.
	handler = func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r1"}); !errors.Is(err, ErrGatewayRedirectBlocked) {
		t.Fatalf("redirect error = %v, want ErrGatewayRedirectBlocked", err)
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`not-json`))
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r1"}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("bad json error = %v, want ErrGatewayAPI", err)
	}

	// Canceled context fails closed on Razorpay CreateOrder and CreatePaymentLink.
	canceledCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := adapter.CreateOrder(canceledCtx, CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "r_cancel"}); !errors.Is(err, context.Canceled) || !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("canceled CreateOrder = %v, want context.Canceled + ErrGatewayAPI", err)
	}
	if _, err := adapter.CreatePaymentLink(canceledCtx, CreatePaymentLinkRequest{Amount: NewMoney(100), ReferenceID: "l_cancel", Description: "d"}); !errors.Is(err, context.Canceled) || !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("canceled CreatePaymentLink = %v, want context.Canceled + ErrGatewayAPI", err)
	}

	// 3. CreatePaymentLink happy path (full fields incl. MinPartialAmount, explicit notify + missing currency fallback)
	exp := time.Date(2026, time.December, 31, 23, 59, 59, 0, time.UTC)
	handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/payment_links" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode link body: %v", err)
		}
		notify, _ := body["notify"].(map[string]any)
		cust, _ := body["customer"].(map[string]any)
		if body["amount"] != float64(250000) || body["first_min_partial_amount"] != float64(50000) ||
			body["reference_id"] != "inv_001" || body["description"] != "Invoice #001" ||
			cust["name"] != "Asha" || cust["email"] != "asha@example.com" || cust["contact"] != "+919876543210" ||
			body["callback_method"] != "get" || body["expire_by"] != float64(exp.Unix()) ||
			notify["sms"] != false || notify["email"] != false {
			t.Errorf("unexpected link body: %+v", body)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"plink_001","reference_id":"inv_001","short_url":"https://rzp.io/i/abc","amount":250000,"status":"created"}`))
	}
	linkResp, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{
		Amount:           NewMoneyFromRupees(2500),
		ReferenceID:      "  inv_001  ",
		Description:      "  Invoice #001  ",
		Customer:         GatewayCustomer{Name: "  Asha  ", Email: " asha@example.com ", Phone: " +919876543210 "},
		CallbackURL:      "https://merchant.example/cb",
		ExpiresAt:        exp,
		NotifySMS:        false,
		NotifyEmail:      false,
		PartialPayment:   true,
		MinPartialAmount: NewMoneyFromRupees(500),
		Notes:            map[string]string{"inv": "001"},
	})
	if err != nil {
		t.Fatalf("CreatePaymentLink: %v", err)
	}
	if linkResp.LinkID != "plink_001" || linkResp.ShortURL != "https://rzp.io/i/abc" || linkResp.Currency != "INR" || linkResp.Amount.Paise() != 250000 {
		t.Fatalf("unexpected CreatePaymentLinkResponse: %+v", linkResp)
	}

	// Payment link validation & upstream errors
	for _, badLink := range []CreatePaymentLinkRequest{
		{Amount: NewMoney(0), ReferenceID: "r1", Description: "desc"},
		{Amount: NewMoney(100), ReferenceID: "", Description: "desc"},
		{Amount: NewMoney(100), ReferenceID: "r1\n", Description: "desc"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: ""},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "bad\rdesc"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", Customer: GatewayCustomer{Email: "bad\n@example.com"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", Notes: map[string]string{"k": "v\x00"}},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", IdempotencyKey: "   "},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", IdempotencyKey: "id\n1"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", MinPartialAmount: NewMoney(-1), PartialPayment: true},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", MinPartialAmount: NewMoney(50), PartialPayment: false},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", MinPartialAmount: NewMoney(100), PartialPayment: true},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", ExpiresAt: time.Unix(-10, 0)},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", ExpiresAt: time.Date(10000, time.January, 1, 0, 0, 0, 0, time.UTC)},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", CallbackURL: "javascript:bad"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", NotifyURL: "javascript:bad"},
		{Amount: NewMoney(100), ReferenceID: "r1", Description: "desc", Currency: "IN"},
	} {
		if _, err := adapter.CreatePaymentLink(context.Background(), badLink); !errors.Is(err, ErrInvalidGatewayRequest) {
			t.Errorf("CreatePaymentLink(%+v) = %v, want ErrInvalidGatewayRequest", badLink, err)
		}
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom"}`))
	}
	if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{Amount: NewMoney(100), ReferenceID: "r1", Description: "d"}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("link 500 error = %v, want ErrGatewayAPI", err)
	}

	for _, badLinkPayload := range []string{
		`{"id":"plink_002"}`,
		`{"id":"plink_002","short_url":"javascript:alert(1)","amount":100}`,
		`{"id":"plink_002","short_url":"data:text/html,evil","amount":100}`,
		`{"id":"plink_002","short_url":"http://insecure.example/pay","amount":100}`,
		`{"id":"plink_002","short_url":"https://rzp.io/i/ok","amount":-100}`,
	} {
		payload := badLinkPayload
		handler = func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(payload))
		}
		if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{Amount: NewMoney(100), ReferenceID: "r1", Description: "d"}); !errors.Is(err, ErrGatewayAPI) {
			t.Fatalf("bad upstream payment link %s error = %v, want ErrGatewayAPI", payload, err)
		}
	}
}

func TestRazorpayAdapterVerifyWebhook(t *testing.T) {
	whSecret := "rzp_wh_test_secret"
	adapter, err := NewRazorpayAdapter(RazorpayConfig{
		KeyID:         "rzp_id",
		KeySecret:     "rzp_sec",
		WebhookSecret: whSecret,
	})
	if err != nil {
		t.Fatalf("NewRazorpayAdapter: %v", err)
	}

	sign := func(body []byte) http.Header {
		mac := hmac.New(sha256.New, []byte(whSecret))
		mac.Write(body)
		h := make(http.Header)
		h.Set("X-Razorpay-Signature", hex.EncodeToString(mac.Sum(nil)))
		return h
	}

	// Payment captured event
	payPayload := []byte(`{"event":"payment.captured","created_at":1775001600,"payload":{"payment":{"entity":{"id":"pay_1","order_id":"order_1","amount":49995,"currency":"INR","status":"captured"}}}}`)
	ev, err := adapter.VerifyWebhook(payPayload, sign(payPayload))
	if err != nil {
		t.Fatalf("VerifyWebhook payment: %v", err)
	}
	if ev.Provider != ProviderRazorpay || ev.EventType != "payment.captured" || ev.PaymentID != "pay_1" ||
		ev.OrderID != "order_1" || ev.Amount.Paise() != 49995 || ev.Currency != "INR" || ev.Status != "captured" ||
		ev.EventTimestamp.Unix() != 1775001600 {
		t.Fatalf("unexpected payment event: %+v", ev)
	}

	// Order paid event (no payment section)
	ordPayload := []byte(`{"event":"order.paid","payload":{"order":{"entity":{"id":"order_2","receipt":"rcpt_2","amount":120000,"currency":"INR","status":"paid"}}}}`)
	ev, err = adapter.VerifyWebhook(ordPayload, sign(ordPayload))
	if err != nil {
		t.Fatalf("VerifyWebhook order: %v", err)
	}
	if ev.OrderID != "order_2" || ev.ReferenceID != "rcpt_2" || ev.Amount.Paise() != 120000 || ev.Currency != "INR" || ev.Status != "paid" {
		t.Fatalf("unexpected order event: %+v", ev)
	}

	// Payment link paid event
	linkPayload := []byte(`{"event":"payment_link.paid","payload":{"payment_link":{"entity":{"id":"plink_3","reference_id":"inv_3","amount":55000,"currency":"INR","status":"paid"}}}}`)
	ev, err = adapter.VerifyWebhook(linkPayload, sign(linkPayload))
	if err != nil {
		t.Fatalf("VerifyWebhook payment_link: %v", err)
	}
	if ev.PaymentLinkID != "plink_3" || ev.ReferenceID != "inv_3" || ev.Amount.Paise() != 55000 || ev.Currency != "INR" || ev.Status != "paid" {
		t.Fatalf("unexpected payment_link event: %+v", ev)
	}

	// Invalid signature
	if _, err := adapter.VerifyWebhook(payPayload, http.Header{"X-Razorpay-Signature": {"bad"}}); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("invalid sig = %v, want ErrInvalidSignature", err)
	}

	// Valid signature over invalid JSON
	badJSON := []byte(`{bad`)
	if _, err := adapter.VerifyWebhook(badJSON, sign(badJSON)); !errors.Is(err, ErrMalformedWebhook) {
		t.Fatalf("bad JSON = %v, want ErrMalformedWebhook", err)
	}

	// Valid signature over missing event field
	noEvent := []byte(`{"payload":{}}`)
	if _, err := adapter.VerifyWebhook(noEvent, sign(noEvent)); !errors.Is(err, ErrMalformedWebhook) {
		t.Fatalf("missing event = %v, want ErrMalformedWebhook", err)
	}
}

func TestCashfreeAdapterConfigValidation(t *testing.T) {
	badConfigs := []CashfreeConfig{
		{ClientID: "", ClientSecret: "sec"},
		{ClientID: "cf_1", ClientSecret: ""},
		{ClientID: "cf\n1", ClientSecret: "sec"},
		{ClientID: "cf_1", ClientSecret: "sec\r"},
		{ClientID: "cf_1", ClientSecret: "sec", WebhookSecret: "wh\n"},
		{ClientID: "cf_1", ClientSecret: "sec", WebhookSecret: "   "},
		{ClientID: "cf_1", ClientSecret: "sec", APIVersion: "2023\r\n"},
		{ClientID: "cf_1", ClientSecret: "sec", WebhookTolerance: -time.Second},
		{ClientID: "cf_1", ClientSecret: "sec", BaseURL: "http://api.cashfree.com"},
	}
	for i, cfg := range badConfigs {
		if _, err := NewCashfreeAdapter(cfg); !errors.Is(err, ErrInvalidGatewayConfig) {
			t.Errorf("case %d: NewCashfreeAdapter = %v, want ErrInvalidGatewayConfig", i, err)
		}
	}

	a, err := NewCashfreeAdapter(CashfreeConfig{
		ClientID:     "cf_id",
		ClientSecret: "cf_sec",
		BaseURL:      CashfreeSandboxBaseURL,
	})
	if err != nil {
		t.Fatalf("valid sandbox config failed: %v", err)
	}
	if a.Provider() != ProviderCashfree {
		t.Fatalf("Provider() = %q", a.Provider())
	}
	caps := a.Capabilities()
	if !caps.Orders || !caps.PaymentLinks || !caps.WebhookVerify || !caps.UPI || !caps.PartialPayments {
		t.Fatalf("unexpected capabilities: %+v", caps)
	}

	// Secret-redacting String() and GoString() never leak credentials via %v, %+v, or %#v.
	const (
		cfSecret   = "cf_live_top_secret_value"
		cfWHSecret = "cf_wh_top_secret_value"
	)
	cfgWithSecrets := CashfreeConfig{
		ClientID:      "cf_id",
		ClientSecret:  cfSecret,
		WebhookSecret: cfWHSecret,
		BaseURL:       CashfreeSandboxBaseURL,
	}
	aWithSecrets, err := NewCashfreeAdapter(cfgWithSecrets)
	if err != nil {
		t.Fatalf("NewCashfreeAdapter(with secrets): %v", err)
	}
	for _, formatted := range []string{
		fmt.Sprintf("%v", cfgWithSecrets),
		fmt.Sprintf("%+v", cfgWithSecrets),
		fmt.Sprintf("%#v", cfgWithSecrets),
		fmt.Sprintf("%v", &cfgWithSecrets),
		fmt.Sprintf("%v", aWithSecrets),
		fmt.Sprintf("%+v", aWithSecrets),
		fmt.Sprintf("%#v", aWithSecrets),
		fmt.Sprintf("%v", *aWithSecrets),
		fmt.Sprintf("%+v", *aWithSecrets),
		fmt.Sprintf("%#v", *aWithSecrets),
	} {
		if strings.Contains(formatted, cfSecret) || strings.Contains(formatted, cfWHSecret) {
			t.Fatalf("Cashfree formatted output leaked secret: %q", formatted)
		}
		if !strings.Contains(formatted, "[REDACTED]") {
			t.Fatalf("Cashfree formatted output missing [REDACTED]: %q", formatted)
		}
	}
	if s := fmt.Sprintf("%v %v", a, (*CashfreeAdapter)(nil)); !strings.Contains(s, `WebhookSecret:""`) || !strings.Contains(s, "<nil>") {
		t.Fatalf("unexpected empty-secret/nil Cashfree formatting: %q", s)
	}
}

func TestCashfreeAdapterOrdersLinksAndWebhooks(t *testing.T) {
	const (
		clientID     = "cf_test_client"
		clientSecret = "cf_super_secret_888"
		whSecret     = "cf_webhook_secret_777"
	)

	fixedNow := time.Date(2026, time.July, 10, 10, 0, 0, 0, time.UTC)

	var handler http.HandlerFunc
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
	}))
	defer srv.Close()

	customClient := srv.Client()
	adapter, err := NewCashfreeAdapter(CashfreeConfig{
		ClientID:         clientID,
		ClientSecret:     clientSecret,
		WebhookSecret:    "  " + whSecret + "  ",
		WebhookTolerance: 5 * time.Minute,
		BaseURL:          srv.URL,
		HTTPClient:       customClient,
		Now:              func() time.Time { return fixedNow },
	})
	if err != nil {
		t.Fatalf("NewCashfreeAdapter: %v", err)
	}
	if customClient.CheckRedirect != nil {
		t.Fatalf("NewCashfreeAdapter mutated caller HTTPClient.CheckRedirect")
	}

	// Custom HTTPClient with nil CheckRedirect must still block redirects to prevent x-client-secret leak.
	handler = func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data", http.StatusFound)
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount: NewMoney(100), ReferenceID: "o_redir", Customer: GatewayCustomer{ID: "c1", Phone: "9876543210"},
	}); !errors.Is(err, ErrGatewayRedirectBlocked) {
		t.Fatalf("custom HTTPClient redirect = %v, want ErrGatewayRedirectBlocked", err)
	}

	// Canceled context fails closed on Cashfree CreateOrder and CreatePaymentLink.
	cfCanceled, cfCancel := context.WithCancel(context.Background())
	cfCancel()
	if _, err := adapter.CreateOrder(cfCanceled, CreateOrderRequest{
		Amount: NewMoney(100), ReferenceID: "o_cancel", Customer: GatewayCustomer{ID: "c1", Phone: "9876543210"},
	}); !errors.Is(err, context.Canceled) || !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("canceled Cashfree CreateOrder = %v, want context.Canceled + ErrGatewayAPI", err)
	}
	if _, err := adapter.CreatePaymentLink(cfCanceled, CreatePaymentLinkRequest{
		Amount: NewMoney(100), ReferenceID: "l_cancel", Description: "d", Customer: GatewayCustomer{Phone: "9876543210"},
	}); !errors.Is(err, context.Canceled) || !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("canceled Cashfree CreatePaymentLink = %v, want context.Canceled + ErrGatewayAPI", err)
	}

	// 1. CreateOrder happy path with string order_amount, numeric cf_order_id, trimmed fields & x-idempotency-key
	handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/pg/orders" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-client-id") != clientID || r.Header.Get("x-client-secret") != clientSecret ||
			r.Header.Get("x-api-version") != DefaultCashfreeAPIVersion || r.Header.Get("x-idempotency-key") != "idem-ord-001" {
			t.Errorf("unexpected cashfree headers: %+v", r.Header)
		}
		rawBody, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(rawBody), `"order_amount":499.95`) ||
			!strings.Contains(string(rawBody), `"order_id":"ord_cf_1"`) ||
			!strings.Contains(string(rawBody), `"customer_id":"cust_1"`) ||
			!strings.Contains(string(rawBody), `"customer_phone":"9876543210"`) {
			t.Errorf("unexpected order request payload: %s", rawBody)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cf_order_id":2142312,"order_id":"ord_cf_1","order_amount":"499.95","order_status":"ACTIVE","payment_session_id":"session_xyz"}`))
	}

	ordResp, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount:         NewMoney(49995),
		ReferenceID:    "  ord_cf_1  ",
		Description:    "  Checkout order  ",
		Customer:       GatewayCustomer{ID: " cust_1 ", Name: " Rohan ", Email: " rohan@example.com ", Phone: " 9876543210 "},
		ReturnURL:      "https://merchant.example/return",
		NotifyURL:      "https://merchant.example/notify",
		IdempotencyKey: "  idem-ord-001  ",
		Notes:          map[string]string{"channel": "web"},
	})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if ordResp.Provider != ProviderCashfree || ordResp.OrderID != "ord_cf_1" || ordResp.ProviderOrderID != "2142312" ||
		ordResp.Amount.Paise() != 49995 || ordResp.Currency != "INR" || ordResp.PaymentSessionID != "session_xyz" {
		t.Fatalf("unexpected Cashfree CreateOrderResponse: %+v", ordResp)
	}

	// CreateOrder validation & error paths
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(0), ReferenceID: "o1"}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("zero amount error = %v", err)
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{Amount: NewMoney(100), ReferenceID: "o1"}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("missing customer id/phone error = %v", err)
	}

	handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-idempotency-key") != "" {
			t.Errorf("expected empty x-idempotency-key when omitted, got %q", r.Header.Get("x-idempotency-key"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cf_order_id":"1","order_amount":500}`))
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount: NewMoney(50000), ReferenceID: "o1", Customer: GatewayCustomer{ID: "c1", Phone: "9876543210"},
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("missing order_id error = %v", err)
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cf_order_id":"1","order_id":"o1","order_amount":"-50.00"}`))
	}
	if _, err := adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount: NewMoney(50000), ReferenceID: "o1", Customer: GatewayCustomer{ID: "c1", Phone: "9876543210"},
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("negative order_amount error = %v, want ErrGatewayAPI", err)
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid " + clientSecret))
	}
	_, err = adapter.CreateOrder(context.Background(), CreateOrderRequest{
		Amount: NewMoney(50000), ReferenceID: "o1", Customer: GatewayCustomer{ID: "c1", Phone: "9876543210"},
	})
	var cfErr *GatewayAPIError
	if !errors.As(err, &cfErr) || strings.Contains(cfErr.Message, clientSecret) {
		t.Fatalf("expected redacted GatewayAPIError, got %v", err)
	}

	// 2. CreatePaymentLink happy path (verifies link_notes, link_notify, x-idempotency-key & numeric FlexPaise response)
	exp := time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC)
	handler = func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/pg/links" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-idempotency-key") != "idem-lnk-42" {
			t.Errorf("expected x-idempotency-key idem-lnk-42, got %q", r.Header.Get("x-idempotency-key"))
		}
		rawBody, _ := io.ReadAll(r.Body)
		var decoded map[string]any
		if err := json.Unmarshal(rawBody, &decoded); err != nil {
			t.Fatalf("decode link request: %v", err)
		}
		notify, _ := decoded["link_notify"].(map[string]any)
		notes, _ := decoded["link_notes"].(map[string]any)
		if notify["send_sms"] != true || notify["send_email"] != false || notes["invoice"] != "INV-42" ||
			!strings.Contains(string(rawBody), `"link_minimum_partial_amount":250.00`) {
			t.Errorf("unexpected link_notify / link_notes / link_minimum_partial_amount: %s", rawBody)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"cf_link_id":"cfl_9","link_id":"lnk_42","link_url":"https://payments.cashfree.com/links/lnk_42","link_amount":1250.5,"link_status":"ACTIVE"}`))
	}

	linkResp, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{
		Amount:           NewMoney(125050),
		ReferenceID:      "  lnk_42  ",
		Description:      "  Invoice INV-42  ",
		Customer:         GatewayCustomer{Name: " Meera ", Email: " meera@example.com ", Phone: " 9876543210 "},
		CallbackURL:      "https://merchant.example/cb",
		NotifyURL:        "https://merchant.example/wh",
		ExpiresAt:        exp,
		NotifySMS:        true,
		NotifyEmail:      false,
		PartialPayment:   true,
		MinPartialAmount: NewMoneyFromRupees(250),
		IdempotencyKey:   "  idem-lnk-42  ",
		Notes:            map[string]string{"invoice": "INV-42"},
	})
	if err != nil {
		t.Fatalf("CreatePaymentLink: %v", err)
	}
	if linkResp.LinkID != "lnk_42" || linkResp.ShortURL != "https://payments.cashfree.com/links/lnk_42" ||
		linkResp.Amount.Paise() != 125050 || linkResp.Currency != "INR" || linkResp.Status != "ACTIVE" {
		t.Fatalf("unexpected Cashfree CreatePaymentLinkResponse: %+v", linkResp)
	}

	// Payment link validation & error paths
	if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{Amount: NewMoney(0), ReferenceID: "l1", Description: "d"}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("zero link amount error = %v", err)
	}
	if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{Amount: NewMoney(100), ReferenceID: "l1", Description: "d"}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("missing link phone error = %v", err)
	}
	if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{
		Amount: NewMoney(10000), ReferenceID: "l1", Description: "d", Customer: GatewayCustomer{Phone: "9876543210"}, PartialPayment: true,
	}); !errors.Is(err, ErrInvalidGatewayRequest) {
		t.Fatalf("partial payment without min_partial_amount = %v, want ErrInvalidGatewayRequest", err)
	}

	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`upstream down`))
	}
	if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{
		Amount: NewMoney(100), ReferenceID: "l1", Description: "d", Customer: GatewayCustomer{Phone: "9876543210"},
	}); !errors.Is(err, ErrGatewayAPI) {
		t.Fatalf("link 502 error = %v", err)
	}

	for _, badLinkPayload := range []string{
		`{"link_id":"l1","link_amount":"100.00"}`,
		`{"link_id":"l1","link_url":"javascript:alert(1)","link_amount":"100.00"}`,
		`{"link_id":"l1","link_url":"data:text/html,evil","link_amount":"100.00"}`,
		`{"link_id":"l1","link_url":"http://payments.cashfree.com/links/l1","link_amount":"100.00"}`,
		`{"link_id":"l1","link_url":"https://payments.cashfree.com/links/l1","link_amount":"-10.00"}`,
	} {
		payload := badLinkPayload
		handler = func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(payload))
		}
		if _, err := adapter.CreatePaymentLink(context.Background(), CreatePaymentLinkRequest{
			Amount: NewMoney(10000), ReferenceID: "l1", Description: "d", Customer: GatewayCustomer{Phone: "9876543210"},
		}); !errors.Is(err, ErrGatewayAPI) {
			t.Fatalf("bad upstream cashfree link %s error = %v, want ErrGatewayAPI", payload, err)
		}
	}

	// 3. VerifyWebhook with injectable clock
	signCF := func(ts string, body []byte) http.Header {
		mac := hmac.New(sha256.New, []byte(whSecret))
		mac.Write([]byte(ts))
		mac.Write(body)
		h := make(http.Header)
		h.Set("x-webhook-signature", base64.StdEncoding.EncodeToString(mac.Sum(nil)))
		h.Set("x-webhook-timestamp", ts)
		return h
	}

	tsNow := strconv.FormatInt(fixedNow.Unix(), 10)
	tsNowMilli := strconv.FormatInt(fixedNow.UnixMilli(), 10)

	// Payment + Order webhook with RFC3339 event_time and string FlexPaise amount
	whPay := []byte(`{"type":"PAYMENT_SUCCESS_WEBHOOK","event_time":"2026-07-10T10:00:00Z","data":{"order":{"order_id":"ord_9","order_amount":"499.95","order_currency":"INR"},"payment":{"cf_payment_id":778899,"payment_amount":"499.95","payment_currency":"INR","payment_status":"SUCCESS"}}}`)
	ev, err := adapter.VerifyWebhook(whPay, signCF(tsNow, whPay))
	if err != nil {
		t.Fatalf("VerifyWebhook payment: %v", err)
	}
	if ev.Provider != ProviderCashfree || ev.EventType != "PAYMENT_SUCCESS_WEBHOOK" || ev.OrderID != "ord_9" ||
		ev.PaymentID != "778899" || ev.Amount.Paise() != 49995 || ev.Status != "SUCCESS" || ev.Currency != "INR" ||
		!ev.EventTimestamp.Equal(fixedNow) {
		t.Fatalf("unexpected Cashfree webhook event: %+v", ev)
	}

	// Fallback to order_amount (when payment_amount is null) and header timestamp fallback (no event_time)
	whOrderFallback := []byte(`{"type":"PAYMENT_USER_DROPPED_WEBHOOK","data":{"order":{"order_id":"ord_10","order_amount":500,"order_currency":"INR"},"payment":{"cf_payment_id":"cfp_10","payment_amount":null,"payment_status":"USER_DROPPED"}}}`)
	ev, err = adapter.VerifyWebhook(whOrderFallback, signCF(tsNowMilli, whOrderFallback))
	if err != nil {
		t.Fatalf("VerifyWebhook order fallback: %v", err)
	}
	if ev.Amount.Paise() != 50000 || ev.Currency != "INR" || ev.PaymentID != "cfp_10" || !ev.EventTimestamp.Equal(fixedNow) {
		t.Fatalf("unexpected order fallback event: %+v", ev)
	}

	// Live Cashfree PAYMENT_LINK_EVENT schema (top-level fields inside data + data.order): PAID
	// link_status ("PAID") must take precedence over order.transaction_status ("SUCCESS").
	whLinkPaid := []byte(`{"type":"PAYMENT_LINK_EVENT","event_time":"2026-07-10T10:00:00Z","data":{"cf_link_id":123456,"link_id":"lnk_paid_1","link_status":"PAID","link_currency":"INR","link_amount":500,"link_amount_paid":500,"order":{"order_id":"CFPay_ord_1","order_amount":500,"transaction_id":990011,"transaction_status":"SUCCESS"}}}`)
	ev, err = adapter.VerifyWebhook(whLinkPaid, signCF(tsNow, whLinkPaid))
	if err != nil {
		t.Fatalf("VerifyWebhook live PAYMENT_LINK_EVENT PAID: %v", err)
	}
	if ev.PaymentLinkID != "lnk_paid_1" || ev.ReferenceID != "lnk_paid_1" || ev.OrderID != "CFPay_ord_1" ||
		ev.PaymentID != "990011" || ev.Status != "PAID" || ev.Currency != "INR" || ev.Amount.Paise() != 50000 {
		t.Fatalf("unexpected live PAID link event: %+v", ev)
	}

	// Regression: live Cashfree PAYMENT_LINK_EVENT PARTIALLY_PAID with order.transaction_status="SUCCESS"
	// must report link_status ("PARTIALLY_PAID"), never letting transaction_status overwrite it.
	whLinkPartialWithOrder := []byte(`{"type":"PAYMENT_LINK_EVENT","event_time":"2026-07-10T10:00:00Z","data":{"cf_link_id":123459,"link_id":"lnk_part_ord","link_status":"PARTIALLY_PAID","link_currency":"INR","link_amount":"1000.00","link_amount_paid":"400.50","order":{"order_id":"CFPay_ord_2","order_amount":"400.50","transaction_id":990012,"transaction_status":"SUCCESS"}}}`)
	ev, err = adapter.VerifyWebhook(whLinkPartialWithOrder, signCF(tsNow, whLinkPartialWithOrder))
	if err != nil {
		t.Fatalf("VerifyWebhook live PAYMENT_LINK_EVENT PARTIALLY_PAID with order: %v", err)
	}
	if ev.PaymentLinkID != "lnk_part_ord" || ev.ReferenceID != "lnk_part_ord" || ev.OrderID != "CFPay_ord_2" ||
		ev.PaymentID != "990012" || ev.Status != "PARTIALLY_PAID" || ev.Currency != "INR" || ev.Amount.Paise() != 40050 {
		t.Fatalf("unexpected live PARTIALLY_PAID with order link event: %+v", ev)
	}

	// Live Cashfree PAYMENT_LINK_EVENT schema: PARTIALLY_PAID (without order, falls back to link_amount_paid & link_status)
	whLinkPartial := []byte(`{"type":"PAYMENT_LINK_EVENT","data":{"cf_link_id":"123457","link_id":"lnk_part_2","link_status":"PARTIALLY_PAID","link_currency":"INR","link_amount":"1000.00","link_amount_paid":"400.50"}}`)
	ev, err = adapter.VerifyWebhook(whLinkPartial, signCF(tsNow, whLinkPartial))
	if err != nil {
		t.Fatalf("VerifyWebhook live PAYMENT_LINK_EVENT PARTIALLY_PAID: %v", err)
	}
	if ev.PaymentLinkID != "lnk_part_2" || ev.ReferenceID != "lnk_part_2" || ev.Status != "PARTIALLY_PAID" ||
		ev.Currency != "INR" || ev.Amount.Paise() != 40050 {
		t.Fatalf("unexpected live PARTIALLY_PAID link event: %+v", ev)
	}

	// Live Cashfree PAYMENT_LINK_EVENT schema: EXPIRED (link_amount_paid == 0, falls back to link_amount & link_status)
	whLinkExpired := []byte(`{"type":"PAYMENT_LINK_EVENT","data":{"cf_link_id":123458,"link_id":"lnk_exp_3","link_status":"EXPIRED","link_currency":"INR","link_amount":750,"link_amount_paid":0}}`)
	ev, err = adapter.VerifyWebhook(whLinkExpired, signCF(tsNow, whLinkExpired))
	if err != nil {
		t.Fatalf("VerifyWebhook live PAYMENT_LINK_EVENT EXPIRED: %v", err)
	}
	if ev.PaymentLinkID != "lnk_exp_3" || ev.ReferenceID != "lnk_exp_3" || ev.Status != "EXPIRED" ||
		ev.Currency != "INR" || ev.Amount.Paise() != 75000 {
		t.Fatalf("unexpected live EXPIRED link event: %+v", ev)
	}

	// Compatibility fallback for nested data.link payloads & empty amount fallback
	whLinkNested := []byte(`{"type":"PAYMENT_LINK_EVENT","data":{"link":{"link_id":"lnk_88","link_amount":"12.5","link_currency":"INR","link_status":"PAID"}}}`)
	ev, err = adapter.VerifyWebhook(whLinkNested, signCF(tsNow, whLinkNested))
	if err != nil {
		t.Fatalf("VerifyWebhook nested link fallback: %v", err)
	}
	if ev.PaymentLinkID != "lnk_88" || ev.ReferenceID != "lnk_88" || ev.Amount.Paise() != 1250 || ev.Status != "PAID" || ev.Currency != "INR" {
		t.Fatalf("unexpected nested link webhook event: %+v", ev)
	}
	whEmptyData := []byte(`{"type":"PAYMENT_LINK_EVENT","data":{}}`)
	ev, err = adapter.VerifyWebhook(whEmptyData, signCF(tsNow, whEmptyData))
	if err != nil || !ev.Amount.IsZero() || ev.ReferenceID != "" {
		t.Fatalf("empty data webhook = (%+v, %v)", ev, err)
	}

	// Expired webhook via injectable clock
	tsOld := strconv.FormatInt(fixedNow.Add(-6*time.Minute).Unix(), 10)
	if _, err := adapter.VerifyWebhook(whPay, signCF(tsOld, whPay)); !errors.Is(err, ErrExpiredWebhook) {
		t.Fatalf("expired webhook = %v, want ErrExpiredWebhook", err)
	}

	// Invalid JSON after valid signature
	badPayload := []byte(`{invalid`)
	if _, err := adapter.VerifyWebhook(badPayload, signCF(tsNow, badPayload)); !errors.Is(err, ErrMalformedWebhook) {
		t.Fatalf("bad JSON webhook = %v, want ErrMalformedWebhook", err)
	}

	// Missing type field after valid signature
	noType := []byte(`{"data":{}}`)
	if _, err := adapter.VerifyWebhook(noType, signCF(tsNow, noType)); !errors.Is(err, ErrMalformedWebhook) {
		t.Fatalf("missing type webhook = %v, want ErrMalformedWebhook", err)
	}
}
