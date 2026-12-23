---
name: go-fintech-india-payments-upi
description: NPCI UPI VPA validation, PSP handle lookup, upi://pay deep-link URI generation/parsing, constant-time Razorpay/Cashfree (including injectable-clock ValidateCashfreeWebhookAt)/PhonePe webhook verification, and opt-in pure-stdlib Razorpay & Cashfree gateway adapters using github.com/abeta-dev/go-fintech-india (v0.16.0).
---

# `go-fintech-india-payments-upi` Subskill (`v0.16.0`)

Import: `fintech "github.com/abeta-dev/go-fintech-india"`

## 1. UPI VPA Validation & Known PSP Handle Verification (`upi.go`)

`ValidateUPI` validates the full `username@handle` VPA, while `IsKnownPSPHandle` checks the PSP handle suffix (the substring after `@`):

```go
vpa := "merchant.store@okaxis"
if err := fintech.ValidateUPI(vpa); err != nil {
	return err
}

handle := vpa[strings.IndexByte(vpa, '@')+1:]
if !fintech.IsKnownPSPHandle(handle) {
	// Warn or reject unrecognized NPCI PSP handle
}
```

## 2. NPCI `upi://pay` Deep-Link Generation & Parsing (`upi.go`)

Generate QR-ready and intent-ready `upi://pay` URIs compliant with the NPCI UPI Linking Specification (with CRLF injection guards, strict positive decimal `am`, `http://`/`https://`-only `url` validation via `ErrInvalidUPIURL`, path-segment validation, and query escaping across both `GenerateUPIURI` and `ParseUPIURI`):

```go
uri, err := fintech.GenerateUPIURI(fintech.UPIParams{
	PayeeAddress: "abeta.vendors@okicici",
	PayeeName:    "Abeta Vendors Pvt Ltd",
	Amount:       "4999.00",
	Currency:     "INR",
	Note:         "Vendor Invoice INV-2026-0891",
	RefID:        "INV-2026-0891",
	MerchantCode: "5411",
})
// Round-trip parser:
parsed, err := fintech.ParseUPIURI(uri)
```

## 3. Constant-Time Payment Gateway Webhook Verification (`webhook.go`)

Always read the **raw unparsed HTTP request body bytes** (`io.ReadAll(io.LimitReader(r.Body, maxBytes))`) before JSON unmarshaling, and verify signatures in constant time:

### Razorpay (`X-Razorpay-Signature`)
```go
err := fintech.ValidateRazorpayWebhook(
	rawBody,
	r.Header.Get("X-Razorpay-Signature"),
	webhookSecret,
)
```

### Cashfree (`x-webhook-signature` + `x-webhook-timestamp`)
```go
err := fintech.ValidateCashfreeWebhook(
	rawBody,
	r.Header.Get("x-webhook-signature"),
	r.Header.Get("x-webhook-timestamp"),
	webhookSecret,
	5*time.Minute, // replay tolerance window (must be > 0; <= 0 fails closed with ErrMalformedWebhook)
)

// Injectable-clock variant for deterministic replay-window testing (zero now fails closed with ErrMalformedWebhook):
err = fintech.ValidateCashfreeWebhookAt(
	rawBody,
	r.Header.Get("x-webhook-signature"),
	r.Header.Get("x-webhook-timestamp"),
	webhookSecret,
	5*time.Minute,
	clock.Now(),
)
```

### PhonePe (`X-VERIFY` `SHA256(responseBase64 + saltKey) + "###" + saltIndex`)
```go
err := fintech.ValidatePhonePeWebhook(
	responseBase64,
	r.Header.Get("X-VERIFY"),
	saltKey,
	saltIndex,
)
```

## 4. Opt-In Pure-Stdlib Payment Gateway Adapters & Registry (`gateway.go`, `gateway_razorpay.go`, `gateway_cashfree.go`)

Use `RazorpayAdapter` and `CashfreeAdapter` (zero external dependencies, fail-closed config validation, secret-redacting `String()`/`GoString()` on configs and adapters, SSRF-safe non-redirecting default `*http.Client` with 15s timeout, optional `IdempotencyKey` forwarded as `x-idempotency-key` on Cashfree `POST /pg/orders` & `POST /pg/links`, fail-closed HTTPS `ShortURL`/`LinkURL` and non-negative response amount guards, bounded 1 MiB response reads, 512-byte secret-redacted `GatewayAPIError`, `FlexPaise` exact-paise decoding) via `GatewayRegistry`:

```go
reg := fintech.NewGatewayRegistry()

rzp, err := fintech.NewRazorpayAdapter(fintech.RazorpayConfig{
	KeyID:         os.Getenv("RAZORPAY_KEY_ID"),
	KeySecret:     os.Getenv("RAZORPAY_KEY_SECRET"),
	WebhookSecret: os.Getenv("RAZORPAY_WEBHOOK_SECRET"),
})
cf, err := fintech.NewCashfreeAdapter(fintech.CashfreeConfig{
	ClientID:      os.Getenv("CASHFREE_CLIENT_ID"),
	ClientSecret:  os.Getenv("CASHFREE_CLIENT_SECRET"),
	WebhookSecret: os.Getenv("CASHFREE_WEBHOOK_SECRET"),
	BaseURL:       fintech.CashfreeSandboxBaseURL, // defaults to DefaultCashfreeBaseURL
})
_ = reg.Register(rzp)
_ = reg.Register(cf)

adapter, _ := reg.Get(fintech.ProviderCashfree)
order, err := adapter.CreateOrder(ctx, fintech.CreateOrderRequest{
	Amount:         fintech.NewMoney(49995), // ₹499.95 in exact integer paise
	ReferenceID:    "ord_2026_001",
	IdempotencyKey: "idem-ord-2026-001", // optional; sent as x-idempotency-key on Cashfree
	Customer:       fintech.GatewayCustomer{ID: "cust_01", Phone: "9876543210"},
})
event, err := adapter.VerifyWebhook(rawBody, r.Header)
```
