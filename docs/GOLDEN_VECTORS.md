# Golden Vectors — `go-fintech-india` (`v0.16.0`)

Machine-readable statutory conformance vectors shared by this Go library and the TypeScript package `@abeta.dev/india`. Both test suites load the same JSON files and must produce identical results.

- Location: `testdata/golden_<domain>_fy<YYYY>-<YY>.json` (`gst`, `tds`) for frozen cross-repo `india-tax-kyc-v1` shared fixtures, plus additive `testdata/golden_tds_aggregates_fy<YYYY>-<YY>.json` fixtures for `tds_aggregates` (`CalculateTDSWithAggregates`, `library_min_version: v0.14.0`).
- Go consumer: `TestGoldenVectors` in `golden_vectors_test.go` loads every `testdata/golden_*.json`.
- Other languages: copy the `testdata/golden_*.json` files verbatim (pin the `library_min_version`) and implement the small dispatcher below.

## File schema (`schema_version: 1`)

| Field | Meaning |
| :--- | :--- |
| `schema_version` | Integer, currently `1`. Breaking schema changes bump it. |
| `domain` | `gst` or `tds`. |
| `tax_year`, `tax_year_start`, `tax_year_end` | Indian financial year label (`FY2025-26`) and ISO dates (`2025-04-01` .. `2026-03-31`). |
| `governing_act` | `CGST_ACT_2017`, `ITA_1961` or `ITA_2025`. |
| `library`, `library_min_version` | Producing library and the first version that satisfies every vector. |
| `amount_unit` | Always `paise`. Every amount is a **decimal string** (e.g. `"9223372036854775807"`) so int64 values survive JavaScript; parse with `BigInt`. |
| `rate_unit` | Basis points (`1800` = 18.00%). |
| `verification_levels` | Definitions of the `verification` values used by vectors. |
| `vectors[]` | Test cases (below). |

### Vector

| Field | Meaning |
| :--- | :--- |
| `id` | Unique, stable identifier. |
| `function` | Operation under test (table below). |
| `description` | Human-readable intent. |
| `citation` | `{act, section, rule, notification, text}`; `act` and `text` are always set, and at least one of `section`/`rule`/`notification` is set. |
| `verification` | `arithmetic` (exact big-integer reference), `library` (implemented by the library, not independently verified), `secondary` (corroborated by published commentary, official text not retrieved), `official` (cross-checked against gazette/portal text), `unverified` (do not rely on; consumers may skip). |
| `input` | Function arguments (snake_case). |
| `expected` | Either result fields or `{"error": "<ErrName>"}`. |

### Functions

| `function` | Go API | Input | Expected |
| :--- | :--- | :--- | :--- |
| `gst_amount` | `CalculateGSTAmount` | `taxable_paise`, `rate_bps` | `gst_paise` |
| `gst_inclusive` | `CalculateTaxableFromInclusive` | `gross_paise`, `rate_bps` | `taxable_paise`, `gst_paise` |
| `gst_by_state` | `CalculateGSTByState` | `taxable_paise`, `rate_bps`, `seller_state`, `buyer_state` | `supply_type`, `cgst_paise`, `sgst_paise`, `igst_paise`, `total_tax_paise`, `total_invoice_paise` |
| `round_to_nearest_rupee` | `RoundToNearestRupee` | `paise` | `paise` |
| `tds_threshold` | `CalculateTDSWithThreshold` | `section` (`194C_IND`, `194J_PROF`, ...), `gross_paise`, `prior_fy_total_paise`, `pan` (empty = missing; valid fixtures satisfy ITD entity charset `[ABCFGHLJPT]`), `fy_start_year` | `threshold_exceeded`, `cumulative_amount_paise`, `single_limit_paise`, `monthly_limit_paise`, `annual_limit_paise`, `taxable_base_paise`, `base_rate_bps`, `effective_rate_bps`, `section_206aa_applied`, `tds_paise`, `net_payable_paise`, `statutory_code` |
| `tds_aggregates` | `CalculateTDSWithAggregates` | `section` (`194I_LAND`, `194I_PLANT`, ...), `gross_paise`, `prior_fy_total_paise`, `prior_month_total_paise`, `pan` (empty = missing; valid fixtures satisfy ITD entity charset `[ABCFGHLJPT]`), `fy_start_year` | `threshold_exceeded`, `cumulative_amount_paise`, `monthly_cumulative_amount_paise`, `single_limit_paise`, `monthly_limit_paise`, `annual_limit_paise`, `taxable_base_paise`, `base_rate_bps`, `effective_rate_bps`, `section_206aa_applied`, `tds_paise`, `net_payable_paise`, `statutory_code` |
| `tds_payment_code` | `TDSPaymentCode` | `section` (`194C`, `194A(BANK_SENIOR)`, `194A(BANK)`, `194A(OTHER)`, `194J(a)`, `194J(b)`, `194J(DIRECTOR)`, `194R(INKIND)`, hyphenated forms, or `TDSSection` aliases like `194C_IND`/`194J_PROF`), `deductee_kind` (`INDIVIDUAL_HUF`, `OTHER`, empty), `as_of` (`YYYY-MM-DD`) | `section`, `deductee_kind`, `act`, `payment_code`, `challan_code`, `citation` |

Error names: `ErrNegativeTaxableAmount`, `ErrInvalidGSTRate`, `ErrGSTAmountOverflow`, `ErrInvalidStateCode`, `ErrNegativeTDSAmount`, `ErrTDSAmountOverflow`, `ErrInvalidFinancialYear`, `ErrUnsupportedTDSSection`, `ErrAmbiguousTDSSection`, `ErrDeducteeKindRequired`, `ErrConflictingDeducteeKind`, `ErrInvalidDate`, `ErrUnknownTDSPaymentSection`, `ErrUnknownDeducteeKind`. Non-Go consumers only need to match the error *name* to their own error type.

## Verification honesty

Only figures the library already implements, or that were corroborated through web search, are included. No vector is marked `official`; the fixtures were produced without retrieving gazette/portal text, so rates, thresholds and codes are `secondary` or `library`. Codes `393(1)-1006/1008/1009/1031/1033/1035` are `library` (implemented, not independently verified); `1020/1021/1022/1023/1024/1026/1027/1028/1034` are `secondary`. All valid-PAN fixture inputs satisfy ITD entity charset `[ABCFGHLJPT]` (`ABCPE1234F` / `ABCCE1234F`). Re-verify against TRACES/CBDT before filing.

## Adding vectors

Add vectors to the file for the matching tax year, keep ids unique, compute `expected` from an independent reference (exact big-integer arithmetic or published worked examples) rather than from the library, and run `go test -run TestGoldenVectors .`.
