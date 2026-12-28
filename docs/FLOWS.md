# End-to-End Execution Flows — `go-fintech-india` (`v0.16.0`)

> **Step 3 of the Mandatory Grounding Order** (`AGENTS.md` -> `docs/ARCHITECTURE.md` -> **`docs/FLOWS.md`** -> `skills/*/SKILL.md` -> `docs/CODEGRAPH.md` -> targeted source reads only for verification).

This document traces the seven core execution flows across `github.com/abeta-dev/go-fintech-india` (`v0.16.0`, Go `1.26.0`) before reading raw source files.

---

## 1. B2B GST Invoice & Statutory TDS Calculation Flow

```mermaid
flowchart LR
    Input["Line Items (int64 paise)\nSeller GSTIN · Buyer GSTIN\nVendor PAN · TDS Section"] --> V["1. ValidateGSTIN\n(Mod-36 + State Code)\nValidatePAN"]
    V --> Pos["2. Place of Supply\nStateCode(seller) == StateCode(buyer)?"]
    Pos -->|Same State| Intra["3a. SupplyIntraState\nCalculateGST -> CGST + SGST\n(half + remainder, zero drift)"]
    Pos -->|Different State| Inter["3b. SupplyInterState\nCalculateGST -> IGST"]
    Intra --> TDS["4. CalculateTDS / CalculateTDSWithThreshold / CalculateTDSWithAggregates\n(FY & 194I monthly thresholds, ITA 2025 Sec 393(1) codes,\nSec 206AA/397(2) 20% or 5% for 194O/194Q)"]
    Inter --> TDS
    TDS --> Format["5. FormatINR / AppendINR\n+ InWords (legal invoice text)"]
```

### Flow Invariants
- `CalculateGSTAmount(taxable, rateBps)` and `CalculateTaxableFromInclusive(gross, rateBps)` execute stateless GST addition and CGST Rule 35 inclusive-to-taxable extraction (`taxable + gst == gross`) in `0 allocs/op` with overflow-safe unified `mulDivHalfUp` quotient-remainder `int64` arithmetic across `[0, math.MaxInt64]`, without requiring seller/buyer GSTINs or state codes (covering all 8 statutory slabs including `GSTSlab025` 0.25%, `GSTSlab3` 3.00%, and 56th GST Council "GST 2.0" `GSTSlab40` 40.00%, plus CGST Section 170 `RoundToNearestRupee`).
- `CalculateGSTFromInclusiveByState(gross, rateBps, sellerStateCode, buyerStateCode)` and `CalculateGSTFromInclusive(gross, rateBps, sellerGSTIN, buyerGSTIN)` extract taxable value + total GST per CGST Rule 35 and split intra-state `CGST + SGST` (each at half the rate, rounded separately, so the heads are equal) or inter-state `IGST` (including Centre Jurisdiction `"99"` -> `"99"`) in `0 allocs/op` so `TaxableAmount + CGST + SGST == TotalInvoiceAmount == gross` with zero ±1 paisa drift.
- `CalculateGST` validates both 15-character GSTINs first, then delegates to `CalculateGSTByState`, which reuses `CalculateGSTAmount` and fails closed with `ErrGSTAmountOverflow` if `TaxableAmount + TotalTax > math.MaxInt64`.
- Intra-state CGST and SGST are each computed at half the rate and rounded separately, so the two heads are always equal and `CGST + SGST == TotalTax` without rounding drift.
- `CalculateBaseTDS(base, rateBps)` computes stateless half-up TDS in `0 allocs/op` across `[0, math.MaxInt64]` without requiring a deductee PAN (composable with `TDSRateBps(section)` or Section 197 lower-deduction certificate rates).
- `CalculateTDS`, `CalculateTDSWithThreshold`, and `CalculateTDSWithAggregates` inspect `deducteePAN` via `ValidatePAN` (and `EntityType` for Section `194O(2)` Individual/HUF ₹5,00,000 eligibility): an empty or invalid PAN automatically escalates withholding to `Section206AA194OQRateBps` (`500` bps / `5.0%`) for `194O`/`194Q` and `Section206AARateBps` (`2000` bps / `20.0%`) for all other sections (`194C`/`194J`/`194H`/`194I`/`194R`), setting `Section206AAApplied = true`.
- `TDSThreshold(section, fy)`, `CalculateTDSWithThreshold(gross, priorFYTotal, section, pan, fy)`, and `CalculateTDSWithAggregates(TDSThresholdInput)` resolve Pre-FA 2025 (`< 2025`), Finance Act 2025 (`2025`: `194J` ₹50,000, `194H` ₹20,000, `194I` ₹50,000/month with split-payment `PriorMonthTotal` catch-up on crossing and gross-only deduction once already exceeded in the month, no annual catch-up), and Income Tax Act 2025 (`>= 2026`) Section `393(1)` Challan ITNS 281N / TRACES payment codes (`393(1)-1023` for `194C` Individual/HUF and `393(1)-1024` for `194C` Others under Table Sl. No. 6(i) — distinct from `1021` which is Section `194A` bank non-senior interest) in `0 allocs/op` with overflow-proof `int64` arithmetic.
- `TDSPaymentCode(section, deducteeKind, asOf)`, `TDSPaymentCodeIST(section, deducteeKind, asOf)`, and `DeducteeKindFromPAN(pan)` resolve date-aware Section `393(1)` payment codes and sub-clause-preserving citations in `0 allocs/op` across canonical labels, hyphenated/underscore statutory labels (`194-C`, `194A(BANK-SENIOR)`, `194-A(OTHER)`), and `TDSSection` constants (`194C_IND`, `194J_PROF`): explicit `194A(BANK_SENIOR)` (`1020`), `194A(BANK)` (`1021`), `194A(OTHER)` (`1022`), `194C` (`1023`/`1024`), `194J(a)/(b)/(ba)` (`1026`/`1027`/`1028`), `194R`/`194R(INKIND)` (`1033`/`1034`), failing closed on bare `194A`/`194I`/`194J` (`ErrAmbiguousTDSSection`), zero `asOf` (`ErrInvalidDate`), and conflicting pre-qualified deductee kinds (`ErrConflictingDeducteeKind`).

---

## 2. Bulk Unstructured-Text Indian PII Airlock Flow (`ScanText` / `RedactText`)

```mermaid
flowchart TD
    Text["Unstructured Text\n(LLM prompt, chat, email, transcript)"] --> Scan["1. Multi-Detector Pass\n(GSTIN, PAN, Aadhaar, Phone, IFSC, UPI, OTP)"]
    Scan --> Valid["2. Cryptographic & Structural Filtering\n- GSTIN: Mod-36 checksum\n- Aadhaar: Verhoeff D5 checksum\n- UPI: reject email domains (.com, .co.in, etc.)\n- OTP: require OTP/verification context anchor"]
    Valid --> Allow["3. Allowlist Filtering\n(WithDefaultTestAllowlist / custom allowlist)"]
    Allow --> Dedup["4. Precedence & Overlap Resolution\n(e.g., 15-char GSTIN wins over embedded 10-char PAN)"]
    Dedup --> Mode{"5. RedactText Mode"}
    Mode -->|RedactPlaceholder| P["[PAN_1], [AADHAAR_1], ..."]
    Mode -->|RedactMask| M["UIDAI / partial mask\n(XXXX-XXXX-1234)"]
    Mode -->|RedactHash| H["Salted SHA-256 token\n(deterministic joinable pseudonym)"]
```

### Flow Invariants
- **Strict precedence**: Longer composite identifiers supersede embedded sub-identifiers (a valid GSTIN is reported once as `PIITypeGSTIN`, never double-counted as an embedded `PIITypePAN`).
- **Low false-positive rate**: Numeric 12-digit strings fail unless Verhoeff D5 passes; email addresses (`user@hdfcbank.com`, `alice@sbi.co.in`) are rejected by the UPI scanner while valid sentence-ending VPAs (`rohan@okhdfcbank.`) match cleanly.
- **Deterministic output**: Matches are sorted by ascending byte offset (`Start`, `End`) and replaced in a single linear pass.

---

## 3. Offline-First IFSC Bank Resolution Flow (`ifsc.go`, `ifsc_resolver.go`)

1. `ValidateIFSC(code)` validates the 11-character RBI structure (`^[A-Z]{4}0[A-Z0-9]{6}$`).
2. `OfflineIFSCResolver.Resolve(ctx, code)` performs an `O(1)` in-memory bank-prefix lookup with zero network I/O.
3. Optional `FallbackResolver` chains `OfflineIFSCResolver` -> `HTTPResolver` (e.g., Razorpay IFSC API) when branch-level metadata is required, honoring `ctx` deadlines and `http.Client` timeouts.

---

## 4. NPCI UPI Deep-Link, Payment Gateway Adapters & Webhook Flow (`upi.go`, `webhook.go`, `flex_paise.go`, `gateway.go`, `gateway_razorpay.go`, `gateway_cashfree.go`)

### Outbound UPI Intent / QR URI
1. `GenerateUPIURI(params)` validates VPA syntax (`ValidateUPI`), rejects CRLF/control characters, enforces positive decimal `Amount`, strict `http://`/`https://` `URL` schemes, and `INR` currency, and encodes a spec-compliant `upi://pay?...` URI.
2. `ParseUPIURI(raw)` reverses and strictly validates incoming payment URIs (rejecting unexpected path segments, percent-encoded CRLF, invalid `am` amounts, and non-`http`/`https` `url` schemes) into structured fields.

### Opt-In Pure-Stdlib Payment Gateway Adapters (`GatewayRegistry`, `RazorpayAdapter`, `CashfreeAdapter`)
1. Callers register configured adapters into `GatewayRegistry` (`ProviderRazorpay`, `ProviderCashfree`) after fail-closed config validation (rejecting missing credentials, control characters, or non-HTTPS non-loopback `BaseURL`).
2. `CreateOrder` and `CreatePaymentLink` require caller `context.Context`, default to an SSRF-safe non-redirecting `*http.Client` (`ErrGatewayRedirectBlocked`, 15s timeout), cap responses at 1 MiB, and return 512-byte secret-redacted `GatewayAPIError` on non-2xx responses.
3. **Razorpay** sends exact integer paise to `POST /v1/orders` and `POST /v1/payment_links` using HTTP Basic Auth (redacting both raw secret and base64 Basic token from errors).
4. **Cashfree** sends `x-client-id`, `x-client-secret`, and `x-api-version` (default `2023-08-01`) with exact JSON decimal `order_amount`/`link_amount` (zero `float64`) and decodes rupee string/number responses via `FlexPaise` into exact `int64` paise.

### Inbound Payment Webhooks
1. Caller reads the **raw HTTP request body bytes** prior to JSON unmarshaling.
2. Gateway-specific verifier runs constant-time cryptographic verification:
   - **Razorpay** (`VerifyRazorpayWebhook` / `RazorpayAdapter.VerifyWebhook`): HMAC-SHA256 hex digest against `X-Razorpay-Signature`.
   - **Cashfree** (`VerifyCashfreeWebhook`, injectable-clock `ValidateCashfreeWebhookAt`/`VerifyCashfreeWebhookAt`, and `CashfreeAdapter.VerifyWebhook`): Mandatory positive replay-window tolerance (`tolerance <= 0` and zero `now` fail closed with `ErrMalformedWebhook`) + exact `±tolerance` boundary check (`+1ns` drift returns `ErrExpiredWebhook`) + HMAC-SHA256 base64/hex digest over `timestamp + rawBody`.
   - **PhonePe** (`VerifyPhonePeWebhook`): SHA-256 over `base64Payload + saltKey` + `###saltIndex` suffix verification.
3. Only after verification succeeds does application code unmarshal and mutate order state.

---

## 5. Indian Financial Year, Advance Tax & MCA Schedule III Aging Flow (`fy.go`, `aging.go`)

1. `FYFromDate(t)` / `FYFromDateIST(t)` (and IST-evaluated `CurrentFY()`) map any `time.Time` to India's statutory April 1 – March 31 `FinancialYear` and quarter boundaries, while `fy.BoundsUTCIST()` returns the zero-allocation half-open UTC interval `[Apr 1 00:00:00 IST, next Apr 1 00:00:00 IST)` (`[Mar 31 18:30:00 UTC, next Mar 31 18:30:00 UTC)`) for database range filters aligned identically with `FYFromDateIST` (failing closed with empty zero UTC timestamps when `fy.Year` is outside `[1, 9998]`).
2. `AdvanceTaxDueDates(fy)` computes the statutory cumulative instalments (`15%` Jun 15, `45%` Sep 15, `75%` Dec 15, `100%` Mar 15) as `[]AdvanceTaxInstallment`.
3. `NewAgingReport(asOf, items)` / `CategorizeAging(days)` classifies open receivables/payables into statutory buckets (`Bucket0To30`, `Bucket31To60`, `Bucket61To90`, `Bucket91To180`, `BucketAbove180`) with exact paise bucket totals.

---

## 6. Statutory Payroll (EPF/ESIC/24Q/Gratuity/Challan) & Tally Prime XML Flow (`payroll_epf_esic.go`, `payroll_tds24q.go`, `gratuity.go`, `challan.go`, `tally_xml.go`)

1. Compute exact integer-paise EPF/EPS/EDLI/Admin (`CalculateEPF`, `CalculateEPFWithOptions` excluding `HRA`/`StatutoryBonus` per EPF Act s.2(b), optional ₹15,000 cap & G.S.R. 609(E) post-2014 EPS exclusion) and ESIC (`CalculateESIC`, `CalculateESICWithOptions` with Reg 31A next-higher-rupee rounding, ₹25,000 PwD ceiling, and active contribution period continuity), then stream `#~#`-delimited EPFO ECR (`RenderEPFECR`) or CWE-1236 hardened ESIC CSV (`WriteESICCSV` / `RenderESICCSV`).
2. Estimate monthly Section 192 salary TDS (`CalculateTDS24Q` / `CalculateMonthlyTDS24Q`) across New and Old Tax Regimes (age brackets, non-annualized one-time bonuses, surcharge tiers with exact Surcharge Marginal Relief, YTD gross/tax projection, and Section 206AA 20% floor for missing/invalid PANs) and export CWE-1236 hardened Form 24Q CSV (`WriteTDS24QCSV` / `RenderTDS24QCSV`).
3. Compute statutory gratuity (`CalculateGratuity` under Payment of Gratuity Act 1972 s.2A(2), s.4(2), s.4(1) proviso & Code on Social Security 2020 1-year fixed-term vesting) and statutory challan deadlines/late-deposit interest (`StatutoryChallanDueDate`, `CalculateSimpleAnnualInterest`, `CalculateTDS201Interest`).
4. Construct balanced double-entry `TallyVoucher` ledgers (`Receipt`, `Payment`, `Journal`, `Contra`, `Sales`, `Purchase`, `Credit Note`, `Debit Note`) in exact `Money` paise and emit Tally Prime XML (`WriteTallyVouchersXML` / `RenderTallyVouchersXML`), rejecting unbalanced postings.

---

## 7. ITA 1961 ↔ ITA 2025 Concordance, Section 80G/133 Donations & Treasury Cash Runway Flow (`taxref.go`, `donation80g.go`, `runway.go`)

1. `ActiveTaxAct(asOf)` and `ResolveTaxReference(key, asOf)` resolve any of the 16 direct-tax sections and forms (`TDS_192`, `TDS_194A`..`TDS_194R`, `SECTION_80G`, `SECTION_11`, `SECTION_12AB`, `FORM_24Q`, `FORM_26Q`, `FORM_10BD`, `FORM_10BE`) in `0 allocs/op`, emitting 1961 Act labels before `2026-04-01` and Income-tax Act, 2025 / Income-tax Rules, 2026 active + dual cross-reference labels on/after `2026-04-01`.
2. `EvaluateDonation80G(in)` validates positive `Money` amounts, supported `DonationPaymentMode`, optional `DonorPAN` via `ValidatePAN`, and 50%/100% rates (`5000`/`10000` bps), rejects cash donations strictly above `CashDonation80GLimit` (`₹2,000.00` / `200,000` paise via `IsCashDonationOver80GCap`), computes exact overflow-safe integer-paise deductions, and tags date-aware `SectionLabel`, `CertificateForm` (`Form 10BE` vs `Form 114`), and `StatementForm` (`Form 10BD` vs `Form 113`) via `ResolveTaxReference`.
3. `CalculateCashRunway(in)` and `ProjectCashflow(in)` evaluate monthly burn, self-sustainability, exact hundredths-of-a-month runway (`RunwayMonths()`), 30-day banking-month `RunwayDays`, deterministic UTC `DepletionDate`, and 1–10 year Indian `FinancialYear` revenue/cost/surplus/fixed-cost-ratio compounding in pure signed overflow-checked `int64` paise arithmetic.
