# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.18.0] - 2026-12-29

Exact-paisa rupee input parsing (`ParseINRExact`, `ErrSubPaisa`) and overflow-checked trade receivables aging (`AgingReport.AddInvoiceChecked`, `ErrMoneyOverflow`), plus `ErrMoneyOverflow` wrapping on `ParseINR` int64 overflow errors and clarified rounding/wrapping godoc on `ParseINR` and `AddInvoice` — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 31 domain files (479 exported symbols, 127 golden vectors) and zero external dependencies.

### Added
- `ParseINRExact` rejects amounts with strictly more than two decimal digits (trailing zeros included, as `"1.000"`) with `ErrSubPaisa` instead of rounding them, for payment requests and ledger imports where a rounded amount would be wrong. Malformed and overflowing input keeps `ParseINR`'s error and never reports `ErrSubPaisa`.
- `AddInvoiceChecked` on `AgingReport` adds an invoice with overflow checks and returns `ErrMoneyOverflow`, leaving the report unchanged, instead of wrapping the bucket and total.

### Changed
- `ParseINR` overflow errors (an amount outside int64 paise) now also wrap `ErrMoneyOverflow`. The error text gains that suffix; every other error and every parsed value is unchanged.

### Documentation
- `ParseINR` godoc now states that a third decimal is rounded half away from zero (`"-1.005"` is -101 paise) and later digits are ignored; `AddInvoice` godoc states that sums wrap.
- Verified `100.0%` statement coverage across the root package and `examples/checkout_verification`, synchronized `docs/CODEGRAPH.md` across all 31 domain files (479 exported AST `file:line` symbol coordinates), and aligned `AGENTS.md`, `README.md`, `SECURITY.md` (`0.18.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` governance/agent/instruction specs to `v0.18.0`.


## [0.17.0] - 2026-12-28

Overflow-checked `Money` arithmetic (`AddChecked`, `SubChecked`, `MulChecked`, `NewMoneyFromRupeesChecked`, `ErrMoneyOverflow`), decimal-exact `NewMoneyFromFloat` and scientific-notation JSON rupee rounding, strict PAN 4th-character assigned holder-type validation (`ErrInvalidPANEntityType`), and per-head half-rate CGST/SGST rounding across `CalculateGSTByState`, `CalculateGST`, `CalculateGSTFromInclusiveByState`, and `CalculateGSTFromInclusive` — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 31 domain files (476 exported symbols, 127 golden vectors) and zero external dependencies.

### Added
- `AddChecked`, `SubChecked`, `MulChecked`, `NewMoneyFromRupeesChecked`, `ErrMoneyOverflow`: Overflow-checked `Money` arithmetic that returns `ErrMoneyOverflow` instead of wrapping. `Add`, `Sub`, `Mul` and `NewMoneyFromRupees` keep their wrapping behaviour, now documented, for compatibility.

### Fixed
- `NewMoneyFromFloat` and JSON rupee numbers in scientific notation now round the float's shortest decimal form (as `strconv` prints it) with the same integer half-up rule as `ParseINR`, so `NewMoneyFromFloat(1.005)` is 101 paise instead of 100. Out-of-range values still saturate in `NewMoneyFromFloat` and fail closed (now wrapping `ErrMoneyOverflow`) in JSON decoding.
- `ValidatePAN` now rejects a well-formed PAN whose 4th (holder-type) character is not an assigned code (`P`, `C`, `H`, `F`, `A`, `T`, `B`, `L`, `J`, `G`) with `ErrInvalidPANEntityType`. Previously `ABCDE1234F` validated, so `CalculateTDS` and `CalculateTDSWithThreshold` skipped the Section 206AA / Section 397(2) no-PAN rate for it.
- `CalculateGSTByState`, `CalculateGST`, `CalculateGSTFromInclusiveByState` and `CalculateGSTFromInclusive` now compute intra-state CGST and SGST each at half the rate and round them separately, so the two heads are always equal. Previously the full-rate tax was rounded once and the odd paisa went to SGST (taxable ₹100.06 at 18% gave CGST 9.00 and SGST 9.01; it now gives 9.01 each, total 18.02). For inclusive amounts the taxable value absorbs the difference so taxable plus tax still equals the gross. The shared golden vector `gst-by-state-02` was updated to this rule.

### Documentation
- Verified `100.0%` statement coverage across the root package and `examples/checkout_verification`, synchronized `docs/CODEGRAPH.md` across all 31 domain files (476 exported AST `file:line` symbol coordinates), and aligned `AGENTS.md`, `README.md`, `SECURITY.md` (`0.17.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` governance/agent/instruction specs to `v0.17.0`.

## [0.16.0] - 2026-12-23

Additive pure-stdlib Indian payment primitives: injectable-clock Cashfree webhook verification (`ValidateCashfreeWebhookAt`, `VerifyCashfreeWebhookAt`), exact integer-paise JSON rupee unmarshaler (`FlexPaise`, `ErrInvalidFlexPaise`) decoding both JSON numbers and JSON strings in `0 allocs/op` without `float64` arithmetic, and opt-in pure-stdlib Razorpay & Cashfree payment gateway adapters (`PaymentGatewayAdapter`, `GatewayRegistry`, `RazorpayAdapter`, `CashfreeAdapter`) with SSRF-safe non-redirecting default HTTP client, secret-redacting `String`/`GoString` formatting, idempotency keys (`IdempotencyKey`), bounded response reads, and 512-byte secret-redacted error truncation — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 31 domain files (471 exported symbols, 127 golden vectors) and zero external dependencies. No breaking changes.

### Added
- `ValidateCashfreeWebhookAt`, `VerifyCashfreeWebhookAt`: Injectable-clock Cashfree webhook HMAC-SHA256 + replay-window verifiers accepting an explicit reference `time.Time` (`now`), accepting exact `±tolerance` boundaries, rejecting zero `now` (`ErrMalformedWebhook`), non-positive tolerance (`ErrMalformedWebhook`), and `+1ns` expired or future-drifted timestamps (`ErrExpiredWebhook`) across both second and millisecond epoch timestamps and base64/hex signatures, with stack-buffered O(1) wrong-length signature rejection eliminating unbounded `strings.ToLower` allocation DoS across Razorpay, Cashfree, and PhonePe verifiers; `ValidateCashfreeWebhook` delegates directly to `ValidateCashfreeWebhookAt` using `time.Now()` for 100% backward compatibility (`webhook.go`).
- `FlexPaise`, `NewFlexPaise`, `ErrInvalidFlexPaise`, `Money`, `Int64`, `Paise`, `String`, `MarshalJSON`, `UnmarshalJSON`: Exact signed `int64`-paise JSON monetary wrapper that unmarshals Indian Rupee JSON values encoded as either RFC 8259 JSON numbers (`499.95`, `500`, `0`, `-12.5`) or JSON strings (`"499.95"`, `"500"`, `"12.5"`) directly into integer paise in `0 allocs/op` with zero `float64` intermediate arithmetic, rejecting unquoted leading zeros (`00`, `01`, `-01`) and non-JSON Unicode whitespace outside quotes, guarding `[math.MinInt64, math.MaxInt64]` against overflow, failing closed with `ErrInvalidFlexPaise` on `null`, empty values, `NaN`/`Inf`, scientific notation, or >2 fractional digits, and marshaling deterministically as exact two-decimal rupee JSON strings (`flex_paise.go`).
- `PaymentGatewayProvider`, `ProviderRazorpay`, `ProviderCashfree`, `ErrInvalidGatewayConfig`, `ErrInvalidGatewayRequest`, `ErrGatewayProviderNotFound`, `ErrGatewayAPI`, `ErrGatewayRedirectBlocked`, `GatewayAPIError`, `Error`, `Unwrap`, `GatewayCapabilities`, `GatewayCustomer`, `CreateOrderRequest`, `CreateOrderResponse`, `CreatePaymentLinkRequest`, `CreatePaymentLinkResponse`, `GatewayWebhookEvent`, `PaymentGatewayAdapter`, `GatewayRegistry`, `NewGatewayRegistry`, `Register`, `Get`, `Unregister`, `Providers`: Opt-in pure-stdlib Indian payment gateway contract, normalized order/link/webhook models in exact `Money` paise (including `MinPartialAmount`, optional `IdempotencyKey`, trimmed/control-char-validated `Customer` & `Notes`, and RFC 3339 `<= 9999` expiry guards), concurrency-safe provider registry (`GatewayRegistry`), SSRF-safe non-redirecting HTTP client policy (defaulting and preserving redirect blocking on custom `*http.Client` instances with `nil` `CheckRedirect` without mutating caller structs), hardened `netip` loopback/URL and fail-closed HTTPS upstream payment URL validation, strict canonical-integer/string ID parsing, bounded 1 MiB response reads, and 512-byte UTF-8-safe secret-redacted error sanitization (`gateway.go`).
- `DefaultRazorpayBaseURL`, `RazorpayConfig`, `RazorpayAdapter`, `NewRazorpayAdapter`, `String`, `GoString`, `Provider`, `Capabilities`, `CreateOrder`, `CreatePaymentLink`, `VerifyWebhook`: Pure-stdlib Razorpay REST API v1 adapter supporting HTTP Basic Auth (`keyID:keySecret`), secret-redacting `String`/`GoString` formatting, HTTP POST to `/v1/orders` and `/v1/payment_links` (explicit `notify` flags, `first_min_partial_amount`, fail-closed HTTPS `ShortURL` and non-negative response amount checks), and constant-time `X-Razorpay-Signature` webhook verification via `ValidateRazorpayWebhook` with fail-closed config validation and secret/Basic-token error redaction (`gateway_razorpay.go`).
- `DefaultCashfreeBaseURL`, `CashfreeSandboxBaseURL`, `DefaultCashfreeAPIVersion`, `DefaultCashfreeWebhookTolerance`, `CashfreeConfig`, `CashfreeAdapter`, `NewCashfreeAdapter`, `String`, `GoString`: Pure-stdlib Cashfree PG API adapter (`x-client-id`, `x-client-secret`, `x-api-version` defaulting to `2023-08-01`, optional `x-idempotency-key` header via `IdempotencyKey`) with secret-redacting `String`/`GoString` formatting, HTTP POST to `/pg/orders` (exact JSON number encoding + `FlexPaise` response decoding + non-negative amount check) and `/pg/links` (`link_notes`, explicit `link_notify`, required `link_minimum_partial_amount` when `PartialPayment` is enabled, fail-closed HTTPS `LinkURL` & non-negative amount check), and injectable-clock webhook verification via `ValidateCashfreeWebhookAt` covering live top-level `PAYMENT_LINK_EVENT` (preserving `link_status` precedence over `order.transaction_status`) and order/payment schemas with fail-closed config validation and secret error redaction (`gateway_cashfree.go`).

### Documentation
- Added comprehensive `httptest.Server`, concurrency (`-race`), boundary, and error-redaction tests in `webhook_test.go`, `flex_paise_test.go`, and `gateway_test.go` (`100.0%` statement coverage across root package and `examples/checkout_verification`), runnable `ExampleValidateCashfreeWebhookAt`, `ExampleFlexPaise`, and `ExampleNewGatewayRegistry` in `example_test.go`, `FuzzFlexPaiseJSON` and `FuzzValidateCashfreeWebhookAt` in `fuzz_test.go`, regenerated `docs/CODEGRAPH.md` across all 31 domain files (471 exported AST `file:line` symbol coordinates), and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.16.x` Active / Current), `doc.go`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` governance/agent/instruction specs to `v0.16.0`.

## [0.15.0] - 2026-12-22

Additive zero-allocation (`0 allocs/op`) IST-to-UTC Indian Financial Year interval helper (`FinancialYear.BoundsUTCIST`) returning the exact half-open UTC interval `[Apr 1 00:00:00 IST of fy.Year, Apr 1 00:00:00 IST of fy.Year+1)` (`Mar 31 18:30:00 UTC` inclusive through `Mar 31 18:30:00 UTC` exclusive) aligned identically with `FYFromDateIST` and failing closed outside RFC 3339-safe `[1, 9998]` years — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 27 domain files (406 exported symbols, 127 golden vectors) and zero external dependencies. No breaking changes.

### Added
- `FinancialYear`, `BoundsUTCIST`: Zero-allocation (`0 allocs/op`) half-open UTC interval helper returning `[Apr 1 00:00:00 IST of fy.Year, Apr 1 00:00:00 IST of fy.Year+1)` converted to UTC (`Mar 31 18:30:00 UTC` of `fy.Year` inclusive through `Mar 31 18:30:00 UTC` of `fy.Year+1` exclusive) for database and ledger range filters (`created_at >= startUTC && created_at < endUTC`), aligned identically with `FYFromDateIST`, and failing closed with `(time.Time{}, time.Time{})` (empty zero UTC interval) for years outside `[1, 9998]` to guard against zero/negative financial years, signed `int` overflow on `fy.Year+1`, and RFC 3339 `[0001, 9999]` serialization bounds (`fy.go`).

### Documentation
- Added table-driven leap-year and boundary tests, zero-allocation guard (`TestFinancialYearBoundsUTCISTZeroAllocs`), benchmark (`BenchmarkFinancialYearBoundsUTCIST`), runnable `ExampleFinancialYear_BoundsUTCIST` in `example_test.go`, `FuzzFinancialYearBoundsUTCIST` in `fuzz_test.go`, regenerated `docs/CODEGRAPH.md` across all 27 domain files (406 exported AST `file:line` symbol coordinates), and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.15.x` Active / Current), `doc.go`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` governance/agent/instruction specs to `v0.15.0`.

## [0.14.0] - 2026-12-22

Additive Section `194I` FY 2025-26+ / Income-tax Act 2025 Section `393(1)` Table Sl. No. 2(ii) monthly aggregate rent withholding evaluator (`CalculateTDSWithAggregates`, `TDSThresholdInput`) with dedicated `tds_threshold.go` extraction and additive `tds_aggregates` statutory conformance golden vectors (`testdata/golden_tds_aggregates_fy2025-26.json`, `testdata/golden_tds_aggregates_fy2026-27.json`) — strictly in exact `int64` paise (`Money`) with `0 allocs/op` hot paths, `100.0%` statement coverage across 27 domain files (405 exported symbols, 127 golden vectors), and zero external dependencies. No breaking changes.

### Added
- `TDSThresholdInput`, `CalculateTDSWithAggregates`: Zero-allocation (`0 allocs/op`), overflow-safe statutory TDS threshold evaluator accepting GST-exclusive `Gross`, `PriorFYTotal`, and `PriorMonthTotal` in exact integer paise (`Money`), implementing Section 194I FY 2025-26+ / Income-tax Act 2025 Section `393(1)` Table Sl. No. 2(ii) ₹50,000 per-month-or-part-of-a-month aggregate rent withholding (exempt up to `₹50,000`, full-month aggregate catch-up on the crossing payment while preserving `NetPayable = Gross - TDSAmount`, and gross-only deduction on subsequent payments in the same month) alongside `PriorMonthTotal` and `MonthlyCumulativeAmount` fields on `TDSThresholdBreakdown`; `CalculateTDSWithThreshold` remains 100% backward-compatible by delegating with a zero `PriorMonthTotal` (`tds_threshold.go`).

### Changed
- `tds_threshold.go`, `tds.go`: Extracted FY and monthly-aggregate threshold evaluation (`TDSThresholdRule`, `TDSThresholdInput`, `TDSThresholdBreakdown`, `TDSThreshold`, `CalculateTDSWithAggregates`, `CalculateTDSWithThreshold`) into dedicated `tds_threshold.go` (same `package fintechin`, zero breaking changes) while keeping Section `393(1)` payment-code resolution (`TDSPaymentCode`, `TDSPaymentCodeIST`, `DeducteeKindFromPAN`) in `tds.go` for cross-repo `india-tax-kyc-v1` wire-parity continuity and `<= 750` LOC cohesion per file.

### Documentation
- Added dedicated additive `tds_aggregates` statutory conformance fixtures in `testdata/golden_tds_aggregates_fy2025-26.json` and `testdata/golden_tds_aggregates_fy2026-27.json` (preserving byte-for-byte SHA-256 `india-tax-kyc-v1` parity on frozen `testdata/golden_tds_fy2025-26.json` and `testdata/golden_tds_fy2026-27.json`; documented in `docs/GOLDEN_VECTORS.md`), added runnable `ExampleCalculateTDSWithAggregates` in `example_test.go`, added independent `FuzzCalculateTDSWithAggregates` in `fuzz_test.go`, added `TestCalculateTDSWithAggregatesZeroAllocs`, regenerated `docs/CODEGRAPH.md` across all 27 domain files (405 exported AST `file:line` symbol coordinates), and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.14.x` Active / Current), `doc.go`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` governance/agent/instruction specs to `v0.14.0`.

## [0.13.0] - 2026-12-21

Additive IST-aware statutory boundary helpers (`TDSPaymentCodeIST`, `ActiveTaxActIST`, `FYFromDateIST`) and fail-closed validation sentinels (`ErrConflictingDeducteeKind`, `ErrInvalidDate`, `ErrInvalidUPIURL`), paired with comprehensive overflow, parser, payroll, challan, UPI URI, Cashfree webhook, and Module Code-Owner Agent security hardening — strictly in exact `int64` paise (`Money`) with `0 allocs/op` hot paths, `100.0%` statement coverage across 26 domain files (403 exported symbols), and zero external dependencies. No breaking changes.

### Added
- `ErrConflictingDeducteeKind`, `ErrInvalidDate`, `TDSPaymentCodeIST`: Fail-closed error sentinels for conflicting pre-qualified `TDSPaymentCode` deductee kinds (e.g. `"194C_IND"` paired with `DeducteeKindOther`) and missing zero `time.Time{}` dates, plus zero-allocation (`0 allocs/op`) IST-aware `TDSPaymentCodeIST` (`tds.go`).
- `ActiveTaxActIST`, `FYFromDateIST`: Zero-allocation (`0 allocs/op`) India Standard Time (`UTC+05:30`) statutory boundary helpers aligning UTC server timestamps with India's midnight 1 April cutoff (`taxref.go`, `fy.go`).
- `ErrInvalidUPIURL`: Error sentinel rejecting non-`http://`/`https://` or hostless `url` reference parameters (e.g. `javascript:`, `data:`) across both `GenerateUPIURI` and `ParseUPIURI` (`upi.go`).

### Fixed
- `money.go`: Eliminated silent float-to-`int64` undefined-behavior overflow in `Money.UnmarshalJSON`, `Money.Scan`, and `NewMoneyFromFloat`; plain JSON decimal numbers now parse via exact integer decimal arithmetic (`ParseINR`) without IEEE-754 rounding drift, scientific-notation/float64 inputs fail closed on `NaN`, `±Inf`, and out-of-range paise (including `float64(math.MaxInt64/100)`), and `NewMoneyFromFloat` saturates deterministically at `[math.MinInt64, math.MaxInt64]` (`0` for `NaN`).
- `tds.go`: Fixed `TDSPaymentCode` silently overwriting explicit conflicting `DeducteeKind` values on pre-qualified aliases (`"194C_IND"`, `"194C_OTH"`), failed closed on zero `asOf` (`ErrInvalidDate`), and extended zero-allocation route normalization to strip `_` alongside `-` and ASCII whitespace so `"194A(BANK-SENIOR)"` and `"194A(BANK SENIOR)"` resolve cleanly alongside `"194A(BANK_SENIOR)"`.
- `currency.go`: Fixed `ParseINR` accounting-parentheses sign handling so `"(+100)"` and `"(-100)"` fail closed as multiple signs instead of returning `-100.00`, and restricted comma stripping strictly to the integer rupee portion so commas inside fractional paise (`"100.5,0"`) are rejected.
- `payroll_tds24q.go`: Fixed Section 206AA triggering on zero-tax employees covered by Section 87A rebate (`taxAfterRebatePaise > 0` instead of `slabTaxPaise > 0`) and cleared stale `HealthEducationCess` to `0` when the flat 20% Section 206AA floor supersedes normal tax per CBDT Section 192 guidance.
- `challan.go`: Fixed `CalculateTDS201InterestRule119A` to return the accurate late calendar-month count even when truncated principal `< ₹100` yields zero interest.
- `fy.go`: Evaluated `CurrentFY()` in India Standard Time (`UTC+05:30`) via `FYFromDateIST`.

### Security
- `upi.go`: Hardened `GenerateUPIURI` and `ParseUPIURI` to validate `am` via exact integer `ParseINR` (eliminating `float64` parsing and int64-overflowing amounts), reject raw and percent-encoded CR/LF/NUL/ASCII control bytes across all query keys and values (`ErrInvalidUPICRLF`), reject unexpected path segments (`upi://pay/evil?...`), fragments, embedded userinfo (`ErrInvalidUPIScheme`), duplicate payment parameters (`pa`, `am`, `url`), malformed query percent-encoding, and unsafe `url` values (non-`http`/`https`, empty hostname, userinfo phishing/open-redirect, backslashes, whitespace, out-of-range ports, and percent-encoded `%0d`/`%0a`/`%00`) via `ErrInvalidUPIURL`.
- `.github/workflows/module-agent-review.yml`, `scripts/module_agent_review.sh`: Hardened Module Code-Owner Agent gate against rubber-stamp approvals (blocking on unresolved non-outdated review threads, unresolved `NEEDS FIXES`/`**[P0`/`**[P1` reviews on HEAD without newer `MERGE-READY`/`LGTM`, or active non-bot `CHANGES_REQUESTED`, dismissing stale bot approvals and posting `⏸️ HOLD — Unresolved Review Findings`) and added changed-file tracking-prefix, forbidden-brand, and machine-path hygiene checks.
- `webhook.go`: Hardened `ValidateCashfreeWebhook` to fail closed (`ErrMalformedWebhook`) when `tolerance <= 0` instead of silently skipping timestamp replay-window checks, and eliminated `math.MinInt64` duration negation wrap-around on extreme far-future timestamps.

### Documentation
- Regenerated `docs/CODEGRAPH.md` across all 26 domain files (403 exported AST `file:line` symbol coordinates), added `ExampleTDSPaymentCodeIST` in `example_test.go`, and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.13.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/GOLDEN_VECTORS.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `scripts/check_version.sh`, and `.github/` agent/instruction/workflow specs to `v0.13.0`.

## [0.12.0] - 2026-12-18

Additive release for consumers that must never hand-code TDS payment codes and for cross-language statutory conformance: a zero-allocation (`0 allocs/op`) `TDSPaymentCode(section, deducteeKind, asOf)` resolver built on an immutable Section `393(1)` Challan ITNS 281N / TRACES specification registry and ITA 1961 / ITA 2025 concordance (`TaxRefTDS194A`), plus machine-readable golden vectors (`testdata/golden_*.json`, schema v1, versioned by tax year) for GST and TDS that Go and TypeScript (`@abeta.dev/india`) test suites can both consume. 397 exported symbols across 26 domain files, `100.0%` statement coverage, zero external dependencies. No breaking changes.

### Added
- `TDSPaymentCode`, `TDSPaymentCodeResult`, `DeducteeKind`, `DeducteeKindUnspecified`, `DeducteeKindIndividualHUF`, `DeducteeKindOther`, `DeducteeKindFromPAN`, `ErrUnknownTDSPaymentSection`, `ErrAmbiguousTDSSection`, `ErrUnknownDeducteeKind`, `ErrDeducteeKindRequired`, `TaxRefTDS194A`: Zero-allocation (`0 allocs/op`) TDS payment-code and statutory citation resolver supporting canonical labels, hyphenated statutory labels (`194-C`, `194-I(a)`, `194-J(b)`, `194-A(OTHER)`), and library `TDSSection` constants (`194C_IND`, `194C_OTH`, `194I_PLANT`, `194I_LAND`, `194J_TECH`, `194J_PROF`). On/after 1 April 2026 returns the Section `393(1)` Challan ITNS 281N code (`194A(BANK_SENIOR)` `393(1)-1020`, `194A(BANK)` `393(1)-1021`, `194A(OTHER)` `393(1)-1022`, `194C` Individual/HUF `393(1)-1023`, `194C` Others `393(1)-1024`, `194J(a)` `393(1)-1026`, `194J(b)` `393(1)-1027`, `194J(ba)` / `194J(DIRECTOR)` `393(1)-1028`, `194R` `393(1)-1033`, `194R(INKIND)` `393(1)-1034`, plus `194H`/`194I`/`194Q`/`194O`) with sub-clause-preserving citations; before 1 April 2026 returns the Income-tax Act, 1961 section label with empty numeric codes. Bare `194A`, `194I`, and `194J` fail closed with `ErrAmbiguousTDSSection`; bare `194C` without a deductee kind fails closed with `ErrDeducteeKindRequired`. Added `TaxRefTDS194A` concordance entry in `taxref.go` (`16` registered keys).

### Documentation & Fixtures
- `testdata/golden_gst_fy2025-26.json`, `testdata/golden_tds_fy2025-26.json`, `testdata/golden_tds_fy2026-27.json`: Golden vectors (schema v1, amounts as decimal-string paise, valid ITD entity PANs `[ABCFGHLJPT]`) each carrying a statutory citation, tax year and a `verification` level (`arithmetic`, `library`, `secondary`, `official`, `unverified`); `TestGoldenVectors` loads every fixture strictly (`DisallowUnknownFields`) and asserts full library output including limits, cumulative amounts, citations, and deductee kinds. Schema and consumer guidance in `docs/GOLDEN_VECTORS.md`. Figures not independently verified against official text are flagged `library` rather than presented as verified.

## [0.11.0] - 2026-12-17

Overflow-safe GST, `Money.Allocate`, `Money.String`, `ParseINR`, Form 24Q payroll, and statutory challan interest arithmetic across the full signed 64-bit range (`gst_tax.go`, `money.go`, `currency.go`, `payroll_tds24q.go`, `challan.go`), stateless base-amount GST/inclusive-tax extraction, inclusive state/GSTIN tax-split & CGST Section 170 rounding primitives (`CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`, `RoundToNearestRupee`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40`), stateless base TDS & FY-aware historical/monthly threshold refinements (`CalculateBaseTDS`, `TDSThresholdRule.MonthlyAggregateLimit`, pre-FY2024 `194H`/`194O` rates), Rule 119A(c) Section 201(1A) interest (`CalculateTDS201InterestRule119A`), repo-wide security hardening (`upi.go`, `gstin.go`, `donation80g.go`), and verified Income-tax Act, 2025 Section `393(1)` / Challan ITNS 281N TRACES Section `194C` concordance documentation (`393(1)-1023` Individual/HUF vs `393(1)-1024` Others) — strictly in exact `int64` paise (`Money`) with `0 allocs/op` hot paths, `100.0%` statement coverage across 26 domain files (385 exported symbols), and zero external dependencies.

### Added
- `CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`, `RoundToNearestRupee`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40`, `ErrGSTAmountOverflow`: Zero-allocation, overflow-safe stateless and inclusive GST primitives in exact integer paise (`Money`): compute GST from a GST-exclusive taxable value and rate in basis points without requiring seller/buyer GSTINs or state codes (`CalculateGSTAmount`), extract GST-exclusive taxable value and tax component from a GST-inclusive gross amount per CGST Rule 35 with guaranteed conservation (`taxable + gst == gross`) (`CalculateTaxableFromInclusive`), split GST-inclusive gross amounts directly into intra-state `CGST + SGST` (assigning odd paise to `SGST`) or inter-state `IGST` with zero ±1 paisa drift (`CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`), round monetary amounts to the nearest whole rupee per CGST Section 170 across `[math.MinInt64, math.MaxInt64]` (`RoundToNearestRupee`), add statutory `GSTSlab025` (`0.25%` rough diamonds/precious stones), `GSTSlab3` (`3.00%` gold/bullion/jewellery), and 56th GST Council "GST 2.0" `GSTSlab40` (`40.00%` luxury/demerit w.e.f. 22 Sep 2025; `GSTSlab12`/`GSTSlab28` documented as pre-22-Sep-2025 legacy slabs), and fail closed via `ErrGSTAmountOverflow` if `TaxableAmount + TotalTax` would exceed `math.MaxInt64` in `CalculateGSTByState` or `CalculateGST` (`gst_tax.go`).
- `CalculateBaseTDS`, `ErrInvalidTDSRate`: Zero-allocation, overflow-safe stateless base TDS calculator in exact integer paise (`Money`) accepting a non-negative base amount and explicit rate in `[0, 10000]` basis points (composable with `TDSRateBps` for statutory base-rate estimation without fabricating a synthetic PAN, or usable with custom Section 197 lower-deduction certificate rates); added `MonthlyAggregateLimit` on `TDSThresholdRule` and `MonthlyLimit` on `TDSThresholdBreakdown` to explicitly model Section 194I FY 2025-26+ ₹50,000/month thresholds while retaining backward compatibility (`tds.go`).
- `CalculateTDS201InterestRule119A`: Overflow-safe Section 201(1A)(ii) late-deposit TDS interest helper applying Income-tax Rules, 1962 Rule 119A(c) ₹100 principal truncation prior to 1.50%/month interest calculation (`challan.go`).

### Fixed
- `money.go`: Eliminated unchecked signed `int64` multiplication overflow in `Money.Allocate` (`m.paise * int64(r)`) and unchecked ratio-sum overflow (`totalWeight += int64(r)`) using overflow-safe quotient-remainder arithmetic across `[math.MinInt64, math.MaxInt64]` and `slices.SortStableFunc`; fixed `math.MinInt64` signed negation overflow in `Money.String()` (propagating to `MarshalJSON`/`MarshalText`) via unsigned magnitude conversion (`"-92233720368547758.08"`) and documented two's-complement `math.MinInt64` caveats on `Abs()`/`Negate()`.
- `gst_tax.go`: Eliminated signed `int64` multiplication overflow in `CalculateGSTByState` (and `CalculateGST`) via unified `mulDivHalfUp` / `mulDivBpsHalfUp` quotient-remainder arithmetic with `ErrGSTAmountOverflow` guard; fixed Centre Jurisdiction (`"99"` -> `"99"`) supplies to classify as inter-state IGST (`SupplyInterState`) rather than intra-state `CGST + SGST`.
- `tds.go`: Fixed `CalculateTDSWithThreshold` zero-gross (`gross == 0`) false trigger when `priorFYTotal > AnnualAggregateLimit` so zero-rupee payments never set `ThresholdExceeded` or `Section206AAApplied`; restored pre-Finance (No. 2) Act, 2024 historical rates (`fy.Year <= 2023`) of `500` bps (5%) for Section 194H and `100` bps (1%) for Section 194O.
- `currency.go`: Replaced `float64` fractional rounding in `ParseINR` (which misrounded `"0.285"` to `28` paise) with pure integer decimal rounding, rejected empty `.`/`,` and non-ASCII digits, and guarded `rupees*100 + paise` against silent signed `int64` wrap-around while permitting exact `math.MinInt64` (`"-92233720368547758.08"`).
- `payroll_tds24q.go`, `challan.go`: Guarded `CalculateTDS24Q` annualized recurring/bonus/YTD projections against signed `int64` overflow via saturating non-negative arithmetic; upgraded `CalculateSimpleAnnualInterest` and `CalculateTDS201Interest` to 128-bit `math/bits` overflow-safe arithmetic saturating cleanly at `math.MaxInt64`.

### Security
- `upi.go`: Hardened `GenerateUPIURI` against `NaN`/`±Inf`, scientific notation (`1e99`), underscores (`1_000`), hex floats (`0x1p10`), and non-decimal amount strings by enforcing strict finite positive decimal syntax `^\d+(\.\d{1,2})?$`.
- `gstin.go`, `pii.go`: Rejected invalid `'0'` entity registration code at GSTIN position 13 (enforcing `[1-9A-Z]` per GSTN specification).
- `donation80g.go`: Hardened `IsCashDonationOver80GCap` with trimmed case-insensitive matching (`strings.EqualFold`) so lowercase or whitespace-padded `"cash"` cannot bypass the statutory ₹2,000 Section 80G(5D) / Section 133 ceiling.
- `.github/workflows/ci.yml`, `aidlc-gates.yml`, `codeql.yml`: Wired `-fuzz=... -fuzztime=5000x` execution across all `Fuzz*` targets in `ci.yml`, and expanded `pull_request.branches` in `aidlc-gates.yml` and `codeql.yml` to include `'feat/**'` and `'stack/**'`.

### Documentation
- Verified and documented Income-tax Act, 2025 Section `393(1)` Table Sl. No. 6(i) / Challan ITNS 281N TRACES payment code concordance for Section `194C` (`393(1)-1023` for Individual/HUF contractors at `1%` and `393(1)-1024` for Company/Firm/LLP/other contractors at `2%`, distinct from TRACES code `1021` which applies to Section `194A` interest) across `tds.go` and `taxref.go`.
- Regenerated `docs/CODEGRAPH.md` across all 26 domain files (385 exported AST `file:line` symbol coordinates), updated `doc.go`, added runnable `ExampleCalculateGSTAmount`, `ExampleCalculateTaxableFromInclusive`, `ExampleCalculateGSTFromInclusiveByState`, `ExampleCalculateGSTFromInclusive`, `ExampleRoundToNearestRupee`, `ExampleCalculateBaseTDS`, and `ExampleCalculateTDS201InterestRule119A` in `example_test.go`, added `FuzzCalculateGST` and `FuzzMoneyAllocate` (and extended `FuzzInWords` & `FuzzCalculateTDS`) in `fuzz_test.go`, and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.11.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/VERSIONING.md`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `.github/module-agents.json`, `.github/copilot-instructions.md`, `.github/agents/*.agent.md`, `.github/instructions/*.instructions.md`, `.github/workflows/issue-triage.yml`, `scripts/check_version.sh`, and `docs/index.html` to `v0.11.0`.

## [0.10.0] - 2026-12-16

Income-tax Act, 1961 to Income-tax Act, 2025 / Income-tax Rules, 2026 statutory section and form concordance (`taxref.go`), Section 80G / Section 133 statutory cash donation ceiling & deduction eligibility validator (`donation80g.go`), and overflow-safe exact integer-paise treasury cash runway & multi-year Indian FY cashflow scenario projector (`runway.go`) — strictly in exact `int64` paise (`Money`) with `0 allocs/op` hot-path resolution, `100.0%` statement coverage across 26 domain files (373 exported symbols), and zero external dependencies.

### Added
- `TaxActVersion`, `TaxAct1961`, `TaxAct2025`, `IncomeTaxAct2025EffectiveDate`, `TaxRefKey`, `TaxRefTDS192`, `TaxRefTDS194C`, `TaxRefTDS194H`, `TaxRefTDS194I`, `TaxRefTDS194J`, `TaxRefTDS194O`, `TaxRefTDS194Q`, `TaxRefTDS194R`, `TaxRefSection80G`, `TaxRefSection11`, `TaxRefSection12AB`, `TaxRefForm24Q`, `TaxRefForm26Q`, `TaxRefForm10BD`, `TaxRefForm10BE`, `TaxReference`, `ErrUnknownTaxRefKey`, `ActiveTaxAct`, `ResolveTaxReference`, `ListTaxReferences`: Zero-allocation statutory concordance mapping between the Income-tax Act, 1961 (and Income-tax Rules, 1962) and the Income-tax Act, 2025 (and Income-tax Rules, 2026, effective 1 April 2026 / FY 2026-27 onwards) returning date-aware active labels and dual cross-reference labels (e.g., `"Section 393 (194C of the 1961 Act)"`, `"Section 133 (80G of the 1961 Act)"`, `"Form 140 (Form 26Q)"`, `"Form 114 (Form 10BE)"`) (`taxref.go`).
- `CashDonation80GLimit`, `DonationPaymentMode`, `DonationModeCash`, `DonationModeUPI`, `DonationModeNEFT`, `DonationModeRTGS`, `DonationModeIMPS`, `DonationModeCheque`, `DonationModeDD`, `DonationModeCard`, `DonationModeBankTransfer`, `Donation80GInput`, `Donation80GResult`, `ErrInvalidDonationAmount`, `ErrInvalidDonationMode`, `ErrInvalidDonationDate`, `ErrInvalidDoneeURN`, `ErrInvalidDeductionRate`, `IsCashDonationOver80GCap`, `EvaluateDonation80G`: Zero-allocation statutory Section 80G(5D) / Income-tax Act, 2025 Section 133 cash donation ceiling enforcement (₹2,000.00 / `200,000` paise), required non-zero `DonationDate`, optional donor PAN validation via `ValidatePAN`, optional 16-character Form 10AC/10AD `DoneeURN` validation, overflow-safe exact integer-paise 50%/100% deduction computation, and date-aware certificate/statement form tagging (`Form 10BE` vs `Form 114`, `Form 10BD` vs `Form 113`) via `ResolveTaxReference` (`donation80g.go`).
- `CashRunwayInput`, `CashRunwayReport`, `RunwayMonths`, `CashflowScenarioInput`, `CashflowYearProjection`, `ErrInvalidRunwayInput`, `ErrInvalidHorizon`, `ErrProjectionOverflow`, `CalculateCashRunway`, `ProjectCashflow`: Overflow-safe exact `int64` paise treasury cash runway calculator (handling self-sustaining net-positive cashflows, zero-cash immediate depletion, exact hundredths-of-a-month integer precision with `RunwayMonths` accessor, 30-day banking-month runway days, and deterministic UTC `DepletionDate`) and 1–10 year Indian Financial Year cashflow/surplus/fixed-cost-ratio compounding projector (`runway.go`).

### Documentation
- Regenerated `docs/CODEGRAPH.md` across all 26 domain files (373 exported AST `file:line` symbol coordinates), updated `doc.go`, added runnable `ExampleResolveTaxReference`, `ExampleEvaluateDonation80G`, `ExampleCalculateCashRunway`, and `ExampleProjectCashflow` in `example_test.go`, added `FuzzCalculateCashRunwayAndProjection` in `fuzz_test.go`, and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.10.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/VERSIONING.md`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `.github/CODEOWNERS`, `.github/module-agents.json`, `.github/copilot-instructions.md`, `.github/agents/*.agent.md`, `.github/instructions/*.instructions.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `.github/workflows/issue-triage.yml`, `scripts/check_version.sh`, and `/impeccable`-audited `docs/index.html` to `v0.10.0`.

## [0.9.0] - 2026-12-14

Statutory Section 194R & FY-aware TDS exemption thresholds across Finance Act 2025 (FY 2025-26) and Income Tax Act 2025 Section 393(1) unified payment codes (FY 2026-27+) with Section 206AA(1) second-proviso / Section 397(2) `5%` non-PAN cap for `194O`/`194Q`, post-`v0.8.0` security and statutory overflow hardening (CWE-1236 Unicode whitespace/format-rune CSV formula injection & EPFO ECR control-char stripping, Gratuity month-end/leap-day rollover & overflow saturation, Tally XML `int64` split-base balance wrap-around & XML 1.0 control-char sanitization, and `int64` overflow elimination across EPF/ESIC/Form 24Q/Challan), and GitHub Copilot custom agents, setup steps, CVE-2026-54316-hardened `/ai-review`, and deterministic zero-secret `issue-triage` automation — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 23 domain files (318 exported symbols) and zero external dependencies.

### Added
- `TDSSection194RBenefit`: Statutory Section 194R TDS section constant (10.00% = 1000 bps) for business or profession benefits and perquisites in cash or kind, integrated into `TDSRateBps` and `CalculateTDS` with automatic Section 206AA (`Section206AARateBps`) escalation when PAN is missing or invalid (`tds.go`).
- `Section206AA194OQRateBps`: Statutory reduced higher TDS rate (5.00% = 500 bps) under the second proviso to Section 206AA(1) / Income Tax Act 2025 Section 397(2) when a deductee fails to furnish a valid PAN under Section 194O or Section 194Q (`tds.go`).
- `TDSThresholdRule`, `TDSThreshold`, `ErrInvalidFinancialYear`: Deterministic statutory single-payment (or monthly) and annual aggregate TDS exemption threshold lookup by `TDSSection` and `FinancialYear`, supporting pre-Finance Act 2025 thresholds (FY 2024-25 and earlier: 194J ₹30,000, 194H ₹15,000, 194I ₹2,40,000/FY), Finance Act 2025 rationalized limits (FY 2025-26: 194J ₹50,000/FY, 194H ₹20,000/FY, 194I ₹50,000 per month or part of a month with no annual catch-up), and Income Tax Act 2025 Section 393(1) unified table codes (FY 2026-27+, including 393(1)-1027 and 393(1)-1033) (`tds.go`).
- `TDSThresholdBreakdown`, `CalculateTDSWithThreshold`, `ErrTDSAmountOverflow`: Zero-allocation, overflow-safe integer-paise (`Money`) statutory TDS threshold evaluator handling exempt payments below limits, Section 194Q excess-only deduction above ₹50,00,000, Section 194O Individual/HUF-with-PAN ₹5,00,000 exemption vs ₹0 threshold for Companies/Firms/missing PAN, Section 194I monthly threshold w.e.f. FY 2025-26, cumulative annual aggregate catch-up crossing, and Section 206AA / Section 397(2) non-PAN escalation (`20%` general, `5%` for `194O`/`194Q`) (`tds.go`).

### Changed
- `.github/copilot-instructions.md`, `.github/instructions/*.instructions.md`, `.github/agents/*.agent.md`: Added repository-wide and path-scoped GitHub Copilot instructions (`go`, `docs`, `workflows`) plus 4 specialized custom agents (`pr-reviewer`, `security-auditor`, `docs-sync`, `go-module-engineer`) enforcing the 6-step grounding order, exact `int64` paise precision, Indian PII/statutory invariants, and workflow hardening.
- `.github/workflows/copilot-setup-steps.yml`, `.github/workflows/ai-pr-review.yml`, `.github/workflows/issue-triage.yml`: Added SHA-pinned Node 24 Copilot setup workflow (Go `1.26.0`, `golangci-lint`, `govulncheck`, SHA-256-verified `impeccable`), CVE-2026-54316 fork-safe maintainer `/ai-review` workflow (trusted `main`-only checkout, read-only `gh api` PR diff capped at 24 KiB wrapped in `<UNTRUSTED_PR_DATA>`), and deterministic zero-secret `issue-triage` workflow.

### Fixed
- `payroll_epf_esic.go`, `payroll_tds24q.go`: Eliminated `int64` multiplication overflow across EPF, ESIC (`ActiveContributionPeriod`), and Form 24Q bps/ratio calculations using overflow-safe `mulDivBpsHalfUp` and `mulDivBpsCeil` decomposition.
- `gratuity.go`: Fixed month-end and leap-day `AddDate` calendar rollover in `CalculateGratuity` (e.g., Mar 31 / Aug 31 + 6 months and Feb 29 anniversaries) via month-end-clamped calendar arithmetic so Section 4(2) `> 6 months` rounding never under-counts a year, and added overflow-safe saturation before statutory ceiling capping.
- `challan.go`: Eliminated `int64` multiplication overflow in `CalculateTDS201Interest` via quotient-remainder decomposition matching `CalculateSimpleAnnualInterest`.
- `tally_xml.go`: Replaced wrapping `int64` voucher balance accumulation with overflow-proof split-base arithmetic so extreme `math.MinInt64`/`math.MaxInt64` entries cannot wrap modulo $2^{64}$ to bypass `ErrUnbalancedTallyVoucher`.

### Security
- `payroll_epf_esic.go`, `payroll_tds24q.go`: Closed CWE-1236 CSV formula injection bypasses in `WriteESICCSV`, `RenderESICCSV`, `WriteTDS24QCSV`, and `RenderTDS24QCSV` by stripping all leading Unicode whitespace (`unicode.IsSpace`, including `\u0085`, `\u2000`–`\u200a`, `\u3000`), control characters (`unicode.IsControl`), and invisible format runes (`unicode.Cf`, e.g. `\u200b`, `\u200c`, `\u2060`, `\ufeff`) before checking formula trigger prefixes (`=`, `+`, `-`, `@`, `\t`, `\r`, `\n`, `|`, `%`), permitting only pure finite numbers without leading control characters; hardened `RenderEPFECR` against ASCII/Unicode control characters.
- `tally_xml.go`: Stripped invalid XML 1.0 control characters (`\x00`–`\x08`, `\x0b`, `\x0c`, `\x0e`–`\x1f`, `\x7f`, `\ufffe`, `\uffff`) across company names, ledger names, voucher numbers, and narrations prior to empty-field checks and `encoding/xml` serialization to prevent `U+FFFD` corruption and control-character-only empty-name bypasses.

### Documentation
- Regenerated `docs/CODEGRAPH.md` across all 23 domain files (318 exported AST `file:line` symbol coordinates), added runnable `ExampleTDSThreshold` and `ExampleCalculateTDSWithThreshold` in `example_test.go`, added `FuzzCalculateTDS` in `fuzz_test.go`, and synchronized `AGENTS.md`, `README.md`, `SECURITY.md` (`0.9.x` Active / Current), `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/VERSIONING.md`, `docs/PAYROLL_STATUTORY.md`, `docs/TALLY_XML.md`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `.github/copilot-instructions.md`, `.github/agents/*.agent.md`, `.github/instructions/*.instructions.md`, `.github/module-agents.json`, `.github/PULL_REQUEST_TEMPLATE.md`, `scripts/check_version.sh`, and `/impeccable`-audited `docs/index.html` to `v0.9.0` (with companion `go-libs` `v0.10.0`).

## [0.8.0] - 2026-12-14

Statutory payroll accuracy upgrades (EPF Section 2(b) wage components, EDLI/Admin charges, post-2014 EPS exclusion, ESIC Regulation 31A whole-rupee ceiling & PwD/active contribution period options, Form 24Q Old & New Tax Regimes with age brackets, one-time bonuses, surcharge & exact marginal relief, and Section 206AA 20% floor), Payment of Gratuity Act 1972 / Code on Social Security 2020 calculator (`gratuity.go`), statutory challan due dates & late-deposit interest (`challan.go`), Tally Prime `Purchase`/`Credit Note`/`Debit Note` voucher types, GSTIN state abbreviation lookup (`StateCodeFromAbbrev`), and CWE-1236 CSV formula injection hardening — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 23 domain files (310 exported symbols) and zero external dependencies.

### Added
- `ESICPwDWageCeilingPaise`, `EPFEDLIRateBps`, `EPFAdminChargeRateBps`, `EPFWagesInput`, `EPFOptions`, `ESICOptions`, `CalculateEPFWithOptions`, `CalculateESICWithOptions`: Extended EPF/EPS/EDLI/Admin and ESIC calculators supporting Section 2(b) wage component filtering (excluding `HRA` and `StatutoryBonus`), optional ₹15,000 wage-ceiling cap, 0.50% EDLI + 0.50% Admin charges (`EmployerEDLI`, `EmployerAdminCharges`, `TotalEmployerCost`), G.S.R. 609(E) post-2014 EPS exclusion, ESIC ₹25,000 PwD ceiling, and active contribution period coverage continuity (`payroll_epf_esic.go`).
- `TaxRegime`, `TaxRegimeNew`, `TaxRegimeOld`, `AgeBracket`, `AgeBelow60`, `AgeSenior60`, `AgeSuperSenior`, `OldRegimeStandardDeductionPaise`, `OldRegimeRebate87ALimitPaise`, `OldRegimeRebate87AMaxPaise`, `TDS24QInput`, `CalculateTDS24Q`: Comprehensive Section 192 / Form 24Q salary TDS estimator supporting New and Old Tax Regimes, below-60 / senior (60+) / super-senior (80+) slabs, non-annualized one-time bonuses, surcharge (`10%`/`15%`/`25%`/`37%` Old, capped at `25%` New) with exact Surcharge Marginal Relief, YTD gross/tax projection, and Section 206AA `20%` floor for missing/invalid PANs (`payroll_tds24q.go`).
- `GratuityCeilingPaise`, `GratuityInput`, `GratuityBreakdown`, `CalculateGratuity`: Statutory gratuity calculator in exact integer paise `(basicDA*15*countedYears + 13) / 26` implementing Payment of Gratuity Act 1972 s.2A(2) (`4y + 240d` / `4y + 190d`), s.4(2) (`> 6 months` rounding), s.4(1) proviso (death/disablement waiver), ₹20,00,000 ceiling (with override), and Code on Social Security 2020 1-year fixed-term vesting (`gratuity.go`).
- `StatutoryChallanType`, `ChallanTypeEPF`, `ChallanTypeESIC`, `ChallanTypeTDS192`, `EPFInterestRateAnnualBps`, `ESICInterestRateAnnualBps`, `TDS201LateDepositMonthlyRateBps`, `ErrUnsupportedChallanType`, `ErrInvalidWagePeriod`, `StatutoryChallanDueDate`, `CalculateSimpleAnnualInterest`, `CalculateTDS201Interest`: Statutory payroll challan due date resolver (15th for EPF/ESIC; 7th for TDS 192, April 30 for March), overflow-free 365-day simple annual interest (EPF s.7Q / ESIC s.39(5)(a)), and Income Tax Act s.201(1A)(ii) 1.5%/calendar-month late TDS deposit interest (`challan.go`).
- `TallyVoucherPurchase`, `TallyVoucherCreditNote`, `TallyVoucherDebitNote`: Extended Tally Prime XML voucher types (`Purchase`, `Credit Note`, `Debit Note`) in `tally_xml.go`.
- `StateCodeFromAbbrev`: Case-insensitive mapping from all 38 Indian State, Union Territory, and GSTN jurisdiction abbreviations (including ISO 3166-2:IN and legacy aliases such as `TG`/`TS`, `OD`/`OR`, `CG`/`CT`, `UK`/`UT`, `DNHDD`/`DN`/`DD`, `LA`) to 2-digit GST state codes (`gstin.go`).

### Fixed
- `payroll_epf_esic.go`: Fixed ESIC employee and employer contribution rounding in `CalculateESIC` and `CalculateESICWithOptions` to round up to the next higher whole rupee per ESI (General) Regulations Reg 31A / Section 39(5).

### Security
- `payroll_epf_esic.go`, `payroll_tds24q.go`: Hardened `WriteESICCSV`, `RenderESICCSV`, `WriteTDS24QCSV`, and `RenderTDS24QCSV` against CWE-1236 CSV formula injection by stripping leading whitespace and invisible/control characters (`\x00`–`\x20`, `\u00a0`, `\u200b`, `\ufeff`) before checking formula trigger prefixes (`=`, `+`, `-`, `@`, `\t`, `\r`, `\n`, `|`, `%`), permitting only pure finite numbers without leading control characters.

### Documentation
- Regenerated `docs/CODEGRAPH.md` across all 23 domain files (310 exported AST `file:line` symbol coordinates), added runnable `ExampleCalculateGratuity`, `ExampleStatutoryChallanDueDate`, and `ExampleStateCodeFromAbbrev` in `example_test.go`, and updated `docs/PAYROLL_STATUTORY.md`, `docs/TALLY_XML.md`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/VERSIONING.md`, `AGENTS.md`, `README.md`, `SECURITY.md`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, `.github/CODEOWNERS`, `.github/module-agents.json`, and `/impeccable`-audited `docs/index.html` to `v0.8.0`.

## [0.7.1] - 2026-12-10

Automated PR documentation, `llms.txt` parity, 21-domain-file CodeGraph/CODEOWNERS completeness, and zero-local-path guardrails (`scripts/check_docs_guardrails.sh`) wired into `scripts/check_version.sh`, plus synchronized `v0.7.1` docs and portals (`100.0%` statement coverage, zero external dependencies).

### Changed
- Added `scripts/check_docs_guardrails.sh` (invoked automatically by `scripts/check_version.sh` on every PR) enforcing byte-for-byte `llms.txt` ↔ `docs/llms.txt` parity, zero hardcoded local paths across all tracked files, `vX.Y.Z` lock-step across canonical docs/skills/portal, and live 21-domain-file parity across `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, and `.github/CODEOWNERS`.

### Documentation
- Synchronized `AGENTS.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `README.md`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, `docs/index.html`, `llms.txt`, `docs/llms.txt`, and `skills/*/SKILL.md` to `v0.7.1`.

## [0.7.0] - 2026-12-09

Indian statutory payroll compliance (EPF/EPS & ESIC calculators + EPFO ECR / ESIC CSV exporters, FY 2025-26/2026-27 New Tax Regime Form 24Q salary TDS estimator + CSV exporter) and balanced double-entry Tally Prime XML voucher generation — strictly in exact `int64` paise (`Money`) with `100.0%` statement coverage across 21 domain files (270 exported symbols) and zero external dependencies.

### Added
- `EPFWageCeilingPaise`, `EPSMonthlyCapPaise`, `ESICWageCeilingPaise`, `EPFBreakdown`, `ESICBreakdown`, `PayrollStatutoryRow`, `CalculateEPF`, `CalculateESIC`, `RenderEPFECR`, `WriteESICCSV`, `RenderESICCSV`: Indian statutory EPF/EPS and ESIC contribution calculators in exact integer paise (`Money`) with EPFO `#~#`-delimited ECR text and ESIC CSV export (`payroll_epf_esic.go`, `docs/PAYROLL_STATUTORY.md`).
- `NewRegimeStandardDeductionPaise`, `NewRegimeRebate87ALimitPaise`, `HealthEducationCessRateBps`, `TDS24QEstimate`, `TDS24QRow`, `CalculateMonthlyTDS24Q`, `WriteTDS24QCSV`, `RenderTDS24QCSV`: FY 2025-26 / FY 2026-27 New Tax Regime Section 192 salary TDS estimator in exact integer paise (`Money`, ₹75,000 standard deduction, Section 87A rebate up to ₹12,00,000 with marginal relief, 4% cess) and Form 24Q CSV exporter (`payroll_tds24q.go`, `docs/PAYROLL_STATUTORY.md`).
- `TallyVoucherType`, `TallyVoucherReceipt`, `TallyVoucherPayment`, `TallyVoucherJournal`, `TallyVoucherContra`, `TallyVoucherSales`, `TallyLedgerEntry`, `TallyVoucher`, `WriteTallyVouchersXML`, `RenderTallyVouchersXML`, `ErrEmptyTallyCompanyName`, `ErrUnsupportedTallyVoucher`, `ErrInvalidTallyVoucherDate`, `ErrEmptyTallyLedgerEntries`, `ErrEmptyTallyLedgerName`, `ErrInvalidTallyEntryAmount`, `ErrUnbalancedTallyVoucher`: Tally Prime XML voucher generator in exact integer paise (`Money`) validating balanced double-entry debit/credit postings within ₹0.01 (`tally_xml.go`, `docs/TALLY_XML.md`).

### Changed
- Updated SHA-pinned GitHub Actions dependencies across workflows and fixed `.github/workflows/module-agent-review.yml` to dismiss stale `CHANGES_REQUESTED` bot reviews before approving.

### Documentation
- Regenerated `docs/CODEGRAPH.md` across all 21 domain files (270 exported AST `file:line` symbol coordinates), added `docs/PAYROLL_STATUTORY.md` and `docs/TALLY_XML.md`, and synchronized `AGENTS.md`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/VERSIONING.md`, `README.md`, `llms.txt`, `docs/llms.txt`, `skills/*/SKILL.md`, and `/impeccable`-audited `docs/index.html` to `v0.7.0`.

## [0.6.1] - 2026-11-29

Mandatory 6-step AI agent grounding contract (`AGENTS.md` -> `docs/ARCHITECTURE.md` -> `docs/FLOWS.md` -> `skills/<domain>/SKILL.md` -> `docs/CODEGRAPH.md` -> targeted verification) and `/impeccable` documentation portal synchronization (`100.0%` statement coverage, zero external dependencies).

### Documentation
- Added `docs/ARCHITECTURE.md` (zero-dependency architecture blueprint, 3 domain clusters, integer paise invariants, and security boundaries), `docs/FLOWS.md` (end-to-end GST/TDS, bulk PII airlock, offline IFSC, UPI/webhook HMAC, and FY/aging flows), and `docs/CODEGRAPH.md` (deterministic AST exported symbol index with `file:line` coordinates across all 18 domain files).
- Updated `AGENTS.md`, `llms.txt`, `docs/llms.txt`, `docs/index.html` (`/impeccable` audit & grounding links + ecosystem version sync), `docs/VERSIONING.md`, `README.md`, and Agent Skills to `v0.6.1`.

## [0.6.0] - 2026-04-15

Bulk unstructured-text Indian PII scanner and redactor (`ScanText`, `RedactText`) for chats, emails, support tickets, and AI/LLM PII airlocks covering GSTIN (Mod-36), PAN, UIDAI Aadhaar (Verhoeff D5), Indian mobile numbers (`+91`/DoT), RBI IFSC, NPCI UPI VPAs, and context-anchored OTPs with synthetic test-placeholder allowlists (`100.0%` statement coverage across 18 domain files and 182 exported symbols, zero external dependencies).

### Added
- `ScanText`, `RedactText`, `PIIMatch`, `PIIType`, `AllPIITypes`: Unstructured-text Indian PII scanner and single-pass redactor resolving overlapping spans (GSTIN over embedded PAN, `+91` phone over inner digits) and preventing email-domain false positives.
- `PIITypeGSTIN`, `PIITypePAN`, `PIITypeAadhaar`, `PIITypeIFSC`, `PIITypePhone`, `PIITypeUPI`, `PIITypeOTP`: Typed Indian PII and credential categories validated by existing zero-dependency statutory checksums and registries.
- `RedactionMode`, `RedactPlaceholder`, `RedactMask`, `RedactHash`, `PIIOption`, `WithPIITypes`, `WithRedactionMode`, `WithRedactionSalt`, `WithAllowlist`, `WithDefaultTestAllowlist`, `WithRequireKnownIFSCBank`, `WithRequireKnownUPIHandle`, `WithCustomRedactor`: Configurable redaction policies including typed placeholders (`[REDACTED:PAN]`), statutory partial masking (`XXXX-XXXX-7058`), salted SHA-256 deterministic pseudonyms (`[PAN:3f8a9c12]`), synthetic test-fixture allowlists, and custom vault redactors.

## [0.5.0] - 2026-04-12

Deterministic Indian GST tax-split calculator (`CGST + SGST` intra-state vs `IGST` inter-state) and Statutory TDS section calculator (`194C`, `194J`, `194H`, `194I`, `194Q`, `194O` with automatic Section 206AA `20%` non-PAN escalation) in exact integer paise (`100.0%` statement coverage across 17 domain files and 157 exported symbols).

### Added
- `CalculateGST`, `CalculateGSTByState`, `IsValidGSTStateCode`, `GSTBreakdown`, `SupplyType`, `SupplyIntraState`, `SupplyInterState`: Deterministic integer-paise GST tax-split calculator resolving intra-state (`CGST + SGST` with zero paise drift) vs inter-state (`IGST`) supplies from full 15-character GSTINs or 2-digit Indian state codes (`01`–`38`, `97`, `99`).
- `GSTSlab0`, `GSTSlab5`, `GSTSlab12`, `GSTSlab18`, `GSTSlab28`, `ErrInvalidGSTRate`, `ErrNegativeTaxableAmount`: Standard Indian GST rate slabs in basis points (`0`, `500`, `1200`, `1800`, `2800` bps) and validation sentinels.
- `TDSRateBps`, `CalculateTDS`, `TDSBreakdown`, `TDSSection`, `Section206AARateBps`: Statutory Income Tax TDS deduction and net-payable calculator in exact integer paise with automatic Section 206AA (`2000` bps / `20.0%`) escalation when the deductee PAN is missing or invalid.
- `TDSSection194CIndividual`, `TDSSection194COther`, `TDSSection194JTechnical`, `TDSSection194JProfessional`, `TDSSection194HCommission`, `TDSSection194IPlant`, `TDSSection194ILandBuilding`, `TDSSection194QPurchase`, `TDSSection194OECommerce`, `ErrUnsupportedTDSSection`, `ErrNegativeTDSAmount`: Statutory TDS section identifiers (`194C`, `194J`, `194H`, `194I`, `194Q`, `194O`) and error sentinels.

## [0.4.0] - 2026-11-21

GitHub Pages interactive documentation portal deployment, `llms.txt` AI discovery index, Abeta Go Ecosystem navigation, SHA-pinned CodeQL / OpenSSF Scorecard / Dependabot supply-chain security workflows, and 4 Module Code-Owner Agents with automated multi-skill PR review and approval.

### Changed
- `.github/workflows/pages.yml`, `docs/index.html`: Added automated GitHub Pages deployment workflow for the interactive documentation portal (`https://abeta-dev.github.io/go-fintech-india/`).
- `llms.txt`, `docs/llms.txt`, `README.md`: Added machine-readable `llms.txt` AI context discovery index and Abeta Go Ecosystem cross-repository navigation links (`go-libs`, `go-app-kit`, `go-fintech-india`, `cloud-native-observability`).
- `.github/workflows/codeql.yml`, `.github/workflows/scorecard.yml`, `.github/dependabot.yml`, `.github/PULL_REQUEST_TEMPLATE.md`: Added SHA-pinned CodeQL semantic analysis, OpenSSF Scorecard supply-chain security scanning, automated Dependabot configuration, and upgraded PR verification checklist.
- `.github/CODEOWNERS`, `.github/module-agents.json`, `scripts/module_agent_review.sh`, `.github/workflows/module-agent-review.yml`, `AGENTS.md`: Added 4 Module Code-Owner Agents (`@go-fintech-india-kyc-statutory-agent`, `@go-fintech-india-money-tax-agent`, `@go-fintech-india-payments-upi-agent`, `@go-fintech-india-platform-governance-agent`) with automated GitHub Actions PR review, deduplicated review updates, and live `/impeccable`, `@uncle-bob-craft`, `@effective-agent-skills`, and `@security-auditor` verification gates.

## [0.3.0] - 2026-11-05

Canonical Go module path migration to `github.com/abeta-dev/go-fintech-india`, Go 1.26.0 toolchain baseline alignment, `math.MinInt64` overflow protection in `InWords`, runnable checkout & onboarding verification blueprint in `examples/checkout_verification`, interactive static documentation portal in `docs/index.html`, TruffleHog & credential-leak security gate (`scripts/check_secrets.sh`), expanded `pkg.go.dev` testable examples across all 15 source files, `100.0%` statement coverage across the entire repository, and 100% compile-verified `SKILL.md` signatures.

### Changed
- `go.mod`, `README.md`, `example_test.go`, `.github/workflows/release.yml`: Migrated canonical Go module path to `github.com/abeta-dev/go-fintech-india` and upgraded Go baseline to `go 1.26.0`.
- `examples/checkout_verification/`: Added end-to-end runnable Indian B2B checkout & vendor KYC onboarding example (`main.go`, `main_test.go`, `README.md`) with `100.0%` statement coverage.
- `docs/index.html`: Added Impeccable-verified single-file documentation portal with dark/light theme support, statutory specification matrix, zero-allocation benchmark profile, and copyable install command synchronized via `scripts/check_version.sh`.
- `scripts/check_secrets.sh`, `.github/workflows/ci.yml`, `.github/RELEASE_PROCEDURE.md`: Added TruffleHog git-history secret scanning and high-confidence credential/key/token/DSN leak prevention gate in CI and release procedures.
- `example_test.go`: Added testable `Example` functions covering all 15 package files (`ValidateUPI`, `GenerateUPIURI`, `ParseUPIURI`, `ValidateRazorpayWebhook`, `ValidateCashfreeWebhook`, `ValidatePhonePeWebhook`, `OfflineIFSCResolver`, `FYFromDate`, `AdvanceTaxDueDates`, `NewAgingReport`, `ValidateMICR`, `NormalizeMobile`, `FormatE164`, `ValidateBankAccount`, `MaskBankAccount`).
- `.github/badges/coverage.json`, `scripts/check_coverage.sh`: Achieved `100.0%` statement coverage across every function and package in the repository (`root` and `examples/checkout_verification`).
- `AGENTS.md`, `skills/`: Synchronized all 4 `SKILL.md` subskills with exact exported function signatures, canonical `github.com/abeta-dev/go-fintech-india` imports, and mandatory verification gates (`check_secrets.sh`, `check_coverage.sh`, `check_version.sh`, `test_verify_release.sh`).

### Fixed
- `words.go`: Fixed `int64` two's-complement negation overflow in `InWords(NewMoney(math.MinInt64))` by computing `rupees` and `paise` before sign negation.
- `.github/workflows/release.yml`: Fixed changelog notes extraction to match the exact `${TAG#v}` release section.

## [0.2.6] - 2026-11-05

Portable multi-model AI Agent Skills (`SKILL.md`), root `AGENTS.md` context router, and updated README skill routing documentation.

### Changed
- `AGENTS.md`, `skills/`: Added portable multi-model `AGENTS.md` router and 4 modular Agent Skills (`go-fintech-india`, `go-fintech-india-money-tax`, `go-fintech-india-kyc-statutory`, `go-fintech-india-payments-upi`) for LLM coding assistants.
- `README.md`: Added AI Agent Skills & Multi-Model Context Routing reference table and bumped release references to `v0.2.6`.

## [0.2.5] - 2026-09-24

Interactive pkg.go.dev documentation examples, unified CI Quality Gate with intelligent path filtering, dynamic shields coverage badge endpoint, and repository attribution update.

### Added
- `example_test.go`: Comprehensive testable `Example` functions for `Money`, `FormatINR`, `ValidatePAN`, `ValidateGSTIN`, `ValidateAadhaar`, `ValidateIFSC`, `ValidateUPI`, `ValidateMobile`, `FYFromDate`, `AdvanceTaxDueDates`, and payment webhook verifiers (`VerifyRazorpayWebhook`, `VerifyCashfreeWebhook`, `VerifyPhonePeWebhook`) enabling interactive documentation on pkg.go.dev.

### Changed
- `.github/workflows/ci.yml`: Introduced unified CI Quality Gate workflow with intelligent path filtering (`dorny/paths-filter`).
- Repository attribution and community guidelines updated to reflect `abeta-dev`.

### Fixed
- `.github/badges/coverage.json`: Tracked coverage endpoint JSON directly in the repository to resolve 404 resource not found errors on custom Shields.io badges.

## [0.2.4] - 2026-09-17

Automated verification of immutable Go module releases, proxy resolution retry backoff, SemVer 2.0 prerelease support, and release verification manifest persistence.

### Added
- `scripts/verify_release.sh`: Comprehensive Go module release verifier with exponential backoff and proxy cache isolation.
- `scripts/test_verify_release.sh`: Automated test harness verifying proxy retries, failure manifests, and SemVer prerelease parsing.

### Changed
- `.github/workflows/release.yml`: Persist `release-manifest.json` as a CI artifact and attach it directly to published GitHub releases.
- `.github/workflows/release.yml`: Ensure release immutability without deleting existing releases.
- `scripts/check_version.sh`: Enhanced SemVer 2.0 pattern supporting prerelease tags and dynamic tag verification.
- `CONTRIBUTING.md`: Documented the 3-step release verification and tag publishing workflow.

## [0.2.3] - 2026-09-17

High-throughput currency streaming benchmarks, offline bank branch resolution guarantees, and statutory payment gateway webhook verification documentation.

### Added
- `AppendINR`, `AppendINRSymbol`: Zero-allocation buffer streaming methods benchmarked at ~17.29 ns/op (0 B/op, 0 allocs/op) for high-frequency financial ledger rendering and zero-overhead JSON streaming.
- `IFSCResolver`: Production offline (`OfflineIFSCResolver`) and resilient HTTP fallback (`FallbackResolver`) branch resolution verified at ~71.07 ns/op with sub-microsecond local caching.
- `VerifyRazorpayWebhook`, `ValidateRazorpayWebhook`, `VerifyCashfreeWebhook`, `ValidateCashfreeWebhook`, `VerifyPhonePeWebhook`, `ValidatePhonePeWebhook`: Timing-safe statutory webhook verification benchmarks and replay defense documentation across major Indian payment gateways.

### Performance
- High-efficiency integer paise formatting: single-allocation `FormatINR` (~24.30 ns/op) and zero-allocation `AppendINR` (~17.29 ns/op).
- Offline bank branch resolution with `OfflineIFSCResolver` running at ~71.07 ns/op with minimal memory footprint.
- Constant-time HMAC-SHA256 and SHA256 webhook verification protecting against timing attacks on payment notification callbacks.

## [0.2.2] - 2026-09-16

Clean-slate architecture: No backward compatibility preserved. Statutory validation and cryptographic webhook interfaces are designed strictly for modern Go 1.25+ microservices with no legacy shims, as no external developers are actively consuming pre-release revisions.

### Added
- `Money`: Exact integer paise monetary struct representing INR currency (1 INR = 100 paise).
- `NewMoney`, `NewMoneyFromRupees`, `NewMoneyFromFloat`: Constructors with strict rounding.
- `Paise`, `Rupees`, `Float64`, `IsZero`, `IsPositive`, `IsNegative`, `Abs`, `Negate`, `Add`, `Sub`, `Mul`: Integer arithmetic primitives.
- `Split`: Remainder-safe split distributing leftover paise to earlier elements.
- `Allocate`: Proportional allocation across weight vectors using the Hare-Niemeyer largest-remainder method without penny-dropping.
- `FormatINR`, `FormatINRSymbol`, `AppendINR`, `AppendINRSymbol`: Indian numbering system formatting with Lakhs and Crores grouping (e.g. `₹12,34,567.89`) and zero-allocation buffer streaming.
- `ParseINR`: Robust parsing of Indian currency strings with support for symbols, commas, and negative values.
- `NumberToIndianWords`, `InWords`: Legal words representation in Indian numbering system for cheque printing per Indian banking conventions.
- `FinancialYear`, `FYFromDate`, `CurrentFY`, `ParseFY`: Complete Indian Financial Year lifecycle management (April 1 to March 31).
- `AdvanceTaxInstallment`, `AdvanceTaxDueDates`: Statutory advance tax schedules under Section 211 of the Income Tax Act.
- `AgingBucket`, `Bucket0To30`, `Bucket31To60`, `Bucket61To90`, `Bucket91To180`, `BucketAbove180`, `AllAgingBuckets`, `CategorizeAging`: Statutory trade receivables aging under MCA Schedule III.
- `AgingItem`, `AgingReport`, `NewAgingReport`: Aggregate receivables aging reporting engine.
- `ValidateAadhaar`, `IsValidAadhaar`, `CalculateVerhoeffCheckDigit`, `MaskAadhaar`, `FormatAadhaar`: Official UIDAI Verhoeff Dihedral D5 checksum verification and statutory masking (`XXXX-XXXX-1234`).
- `ValidatePAN`, `IsValidPAN`, `PANEntityType`, `EntityType`, `EntityTypeFromPAN`, `MatchesSurname`, `MaskPAN`: Income Tax Department PAN format validation, entity type classification, surname validation, and masking.
- `ValidateGSTIN`, `IsValidGSTIN`, `CalculateGSTINChecksum`, `ExtractPAN`, `StateCode`, `StateName`: Full 15-character GSTIN verification with ISO/IEC 7064 Mod 36,36 checksum and 37 State/UT code registry.
- `ValidateIFSC`, `IsValidIFSC`, `BankCode`, `BranchCode`, `BankNameFromIFSC`: RBI 11-character IFSC validation with bank code and branch lookup.
- `ValidateMICR`, `IsValidMICR`, `MICRCityCode`, `MICRBankCode`, `MICRBranchCode`: 9-digit MICR transit code parsing for cheque clearing.
- `ValidateUPI`, `IsValidUPI`, `IsKnownPSPHandle`, `UPIParams`, `GenerateUPIURI`, `ParseUPIURI`: NPCI UPI Virtual Payment Address (VPA) verification and Intent URI / QR code generation and parsing.
- `ValidateMobile`, `IsValidMobile`, `NormalizeMobile`, `FormatE164`: Department of Telecommunications (DoT) 10-digit mobile number validation and E.164 standardization (`+91`).
- `ValidateBankAccount`, `IsValidBankAccount`, `MaskBankAccount`: Indian bank account number validation (9 to 18 digits) and masking.
- `VerifyRazorpayWebhook`, `ValidateRazorpayWebhook`, `VerifyCashfreeWebhook`, `ValidateCashfreeWebhook`, `VerifyPhonePeWebhook`, `ValidatePhonePeWebhook`: Cryptographic timing-safe webhook signature verification and statutory validation for major Indian payment gateways (Razorpay, Cashfree with replay defense, and PhonePe).
- `BankBranch`, `IFSCResolver`, `OfflineIFSCResolver`, `NewOfflineIFSCResolver`, `HTTPResolver`, `NewHTTPResolver`, `FallbackResolver`, `NewFallbackResolver`, `WithHTTPClient`, `WithBaseURL`: Dynamic, offline, and fallback Indian bank branch metadata resolution.
- `ErrBranchNotFound`, `ErrInvalidSignature`, `ErrExpiredWebhook`, `ErrMalformedWebhook`: Domain errors for webhooks and branch lookup.
