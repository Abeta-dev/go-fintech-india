# System Architecture & Design Blueprint — `go-fintech-india` (`v0.16.0`)

> **Step 2 of the Mandatory Grounding Order** (`AGENTS.md` -> **`docs/ARCHITECTURE.md`** -> `docs/FLOWS.md` -> `skills/*/SKILL.md` -> `docs/CODEGRAPH.md` -> targeted source reads only for verification).

This document defines the architectural invariants, domain decomposition, zero-dependency boundaries, and performance design of `github.com/abeta-dev/go-fintech-india` (`v0.16.0`, Go `1.26.0`, `100.0%` statement coverage).

---

## 1. Core Architectural Tenets

1. **Zero External Dependencies (`100%` Go Standard Library)**:
   - `go.mod` contains **zero** `require` directives and no `go.sum` file.
   - Verified automatically on every PR by `./scripts/check_leaf_imports.sh` using an isolated temporary consumer `go.mod` sandbox.
2. **Flat Single-Package Ergonomics (`package fintechin`)**:
   - Consumers make a single import (`import fintechin "github.com/abeta-dev/go-fintech-india"`) to access all **471 exported symbols** across **31 domain files** with zero internal cross-package coupling.
3. **Exact Integer Monetary Arithmetic (`int64` Paise)**:
   - Floating-point (`float32`/`float64`) currency arithmetic is strictly forbidden.
   - All money, GST tax splits, TDS deductions, and aging totals execute in exact `int64` paise (`1 INR = 100 paise`) with Hare-Niemeyer largest-remainder distribution (`Split`, `Allocate`) so sums never lose or create a single paisa, and `FlexPaise` unmarshals both JSON numbers and JSON strings expressed in rupees directly into exact `int64` paise with zero `float64` intermediate arithmetic.
4. **Zero-Allocation Hot Paths & Constant-Time Cryptography**:
   - Checksum validators (`ValidateGSTIN`, `ValidatePAN`, `ValidateAadhaar`, `ValidateIFSC`), offline IFSC resolution, and `AppendINR` / `AppendINRSymbol` run with zero heap allocations on hot paths.
   - Payment gateway webhook verifiers (`VerifyRazorpayWebhook`, `VerifyCashfreeWebhook`, `VerifyCashfreeWebhookAt`, `VerifyPhonePeWebhook`) exclusively use constant-time comparisons (`crypto/hmac.Equal` / `crypto/subtle.ConstantTimeCompare`).
5. **Strict `N + 2` Deprecation Window**:
   - Governed by [`docs/VERSIONING.md`](VERSIONING.md) and enforced by `./scripts/check_deprecation.sh`.

---

## 2. Domain Architecture (3 Cohesive Clusters, 31 Source Files)

```mermaid
flowchart TB
    Root["package fintechin\n(github.com/abeta-dev/go-fintech-india@v0.16.0)\n0 External Dependencies · 31 Files · 471 Exported Symbols"]

    Root --> MT["1. Money, Tax & Accounting\n(@go-fintech-india-money-tax-agent)"]
    Root --> KYC["2. KYC, Statutory IDs & PII Airlock\n(@go-fintech-india-kyc-statutory-agent)"]
    Root --> PAY["3. UPI, Payment Gateways & Webhooks\n(@go-fintech-india-payments-upi-agent)"]

    MT --> MTFiles["money.go · flex_paise.go · currency.go · words.go · gst_tax.go · tds.go · tds_threshold.go\ntaxref.go · donation80g.go · runway.go · fy.go · aging.go\npayroll_epf_esic.go · payroll_tds24q.go · gratuity.go · challan.go · tally_xml.go"]
    KYC --> KYCFiles["gstin.go · pan.go · aadhaar.go · pii.go\nifsc.go · ifsc_resolver.go · micr.go · phone.go · account.go"]
    PAY --> PAYFiles["upi.go · webhook.go · gateway.go · gateway_razorpay.go · gateway_cashfree.go\nexamples/checkout_verification"]
```

### Cluster Boundaries & Responsibilities

| Cluster | Domain Files | Primary Invariants | Companion Skill |
| :--- | :--- | :--- | :--- |
| **Money, Tax & Accounting** | `money.go`, `flex_paise.go`, `currency.go`, `words.go`, `gst_tax.go`, `tds.go`, `tds_threshold.go`, `taxref.go`, `donation80g.go`, `runway.go`, `fy.go`, `aging.go`, `payroll_epf_esic.go`, `payroll_tds24q.go`, `gratuity.go`, `challan.go`, `tally_xml.go` | Exact `int64` paise (including overflow-safe `[math.MinInt64, math.MaxInt64]` `Money.Allocate`, `Money.String`, `ParseINR`, and zero-float JSON rupee `FlexPaise`), overflow-safe GST tax calculation, CGST Rule 35 inclusive extraction/state-split & CGST Section 170 rounding (`CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`, `RoundToNearestRupee`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40`) with zero-drift `CGST + SGST == TotalTax`, Centre Jurisdiction `"99"` IGST routing, and `ErrGSTAmountOverflow`, stateless base TDS (`CalculateBaseTDS`), zero-allocation date-aware Section `393(1)` payment-code resolution (`TDSPaymentCode`, `TDSPaymentCodeIST`, `DeducteeKindFromPAN` covering `194A` `1020`/`1021`/`1022`, `194C` `1023`/`1024`, `194J(a)/(b)/(ba)` `1026`/`1027`/`1028`, `194R`/`194R(INKIND)` `1033`/`1034`, failing closed on bare `194A`/`194I`/`194J`) and FY/monthly-aggregate statutory TDS thresholds (`CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`, `TDSThresholdInput`, `194C`–`194R`, pre-FY2024 `194H`/`194O` historical rates, Finance Act 2025 Section `194I` ₹50,000/month `MonthlyAggregateLimit` split-payment catch-up & ITA 2025 Section `393(1)` codes) with Section 206AA / Section 397(2) escalation (`20%` general, `5%` for `194O`/`194Q`), ITA 1961 ↔ ITA 2025 statutory section/form concordance (`ResolveTaxReference`, `TaxRefTDS194A` across 16 keys), Section 80G / Section 133 ₹2,000 cash donation ceiling & deduction validator (`EvaluateDonation80G`), overflow-safe exact-paise cash runway & multi-FY cashflow projections (`CalculateCashRunway`, `ProjectCashflow`), Indian 3-2-2 Lakh/Crore grouping, April 1–March 31 FY calendar, MCA Schedule III aging buckets, EPF/ESIC/Form 24Q/Gratuity/Challan (`CalculateTDS201InterestRule119A`) statutory payroll compliance with CWE-1236 Unicode CSV sanitization, and overflow-proof balanced double-entry Tally Prime XML vouchers. | [`skills/go-fintech-india-money-tax/SKILL.md`](../skills/go-fintech-india-money-tax/SKILL.md) |
| **KYC, Statutory IDs & PII Airlock** | `gstin.go`, `pan.go`, `aadhaar.go`, `ifsc.go`, `ifsc_resolver.go`, `micr.go`, `phone.go`, `account.go`, `pii.go` | ISO/IEC 7064 Mod-36 GSTIN checksum & state registry (`01`–`38`, `97`, `99`), Verhoeff D5 Aadhaar checksum + UIDAI `XXXX-XXXX-1234` masking, offline `O(1)` IFSC bank lookup with optional HTTP fallback, overlap-resolved bulk text PII scanning/redaction (`ScanText`, `RedactText`) with zero email-domain UPI false positives. | [`skills/go-fintech-india-kyc-statutory/SKILL.md`](../skills/go-fintech-india-kyc-statutory/SKILL.md) |
| **UPI, Payment Gateways & Webhooks** | `upi.go`, `webhook.go`, `gateway.go`, `gateway_razorpay.go`, `gateway_cashfree.go` | NPCI UPI Linking Spec compliance, CRLF/control-char injection prevention, raw-body constant-time HMAC-SHA256 / SHA-256 verification for Razorpay, Cashfree (with injectable-clock replay window), and PhonePe, plus opt-in pure-stdlib Razorpay & Cashfree gateway adapters (`PaymentGatewayAdapter`, `GatewayRegistry`, `RazorpayAdapter`, `CashfreeAdapter`) with SSRF-safe non-redirecting default HTTP client, bounded response reads, and 512-byte secret-redacted error truncation. | [`skills/go-fintech-india-payments-upi/SKILL.md`](../skills/go-fintech-india-payments-upi/SKILL.md) |

---

## 3. Data & Security Boundaries

- **PII Handling**:
  - `MaskAadhaar` enforces UIDAI masking (`XXXX-XXXX-1234`); raw 12-digit Aadhaar numbers should never be logged.
  - `pii.go` (`ScanText`, `RedactText`) serves as an AI/LLM airlock for unstructured text (chats, transcripts, emails), supporting placeholder, masked, and salted SHA-256 hash redaction modes plus synthetic test-placeholder allowlists (`WithDefaultTestAllowlist()`).
- **Network Isolation**:
  - Every file in the library is 100% offline **except** the explicit opt-in `HTTPResolver` / `FallbackResolver` in `ifsc_resolver.go` and the opt-in payment gateway adapters (`RazorpayAdapter` in `gateway_razorpay.go`, `CashfreeAdapter` in `gateway_cashfree.go`), all of which require caller-supplied `context.Context` and support custom `*http.Client` (defaulting to SSRF-safe non-redirecting timeouts on gateway adapters).
- **SQL & JSON Compatibility**:
  - `Money` implements `database/sql/driver.Valuer`, `sql.Scanner`, `json.Marshaler`, and `json.Unmarshaler`, while `FlexPaise` implements `json.Marshaler` and `json.Unmarshaler` for exact-paise rupee string/number decoding using standard library interfaces only.

---

## 4. Verification & Truth-Gate Architecture

Every change is validated by:
- `./scripts/check_leaf_imports.sh` — Proves zero external imports in an isolated consumer `go.mod`.
- `./scripts/check_deprecation.sh` — Enforces `N + 2` minor-release deprecation windows.
- `./scripts/check_coverage.sh` — Enforces `100.0%` statement coverage on `.` and `./examples/checkout_verification`.
- `./scripts/check_version.sh` — Verifies version parity (`@v0.16.0`), `gofmt`, and existence of every exported symbol documented in `CHANGELOG.md`.
- `./scripts/check_secrets.sh` & `./scripts/module_agent_review.sh` — Secret hygiene and per-domain ownership verification.
