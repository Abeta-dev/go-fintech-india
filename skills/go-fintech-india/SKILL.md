---
name: go-fintech-india
description: Umbrella router and integration guide for github.com/abeta-dev/go-fintech-india (v0.18.0, zero external dependencies). Use when building Indian FinTech, B2B vendor portals, GST invoicing, statutory TDS calculators, ITA 1961/2025 statutory concordance, Section 80G/133 donation compliance, treasury cash runway & FY cashflow projections, EPF/ESIC/Form 24Q/Gratuity/Challan payroll compliance, Tally Prime XML, KYC validation, AI/LLM Indian PII scanning & redaction, FlexPaise exact-paise JSON rupee decoding, UPI deep links, Razorpay/Cashfree/PhonePe webhooks, or opt-in pure-stdlib Razorpay & Cashfree gateway adapters in Go.
---

# `go-fintech-india` Umbrella Skill (`v0.18.0`)

Module (`go.mod` import path): `github.com/abeta-dev/go-fintech-india` (`v0.18.0`, `Go 1.26.0`, zero external dependencies)

## When to Use

- Performing exact Indian Rupee (`INR`) paise arithmetic, deterministic GST tax-splits (`CGST + SGST` vs `IGST`), statutory TDS deductions (with Section 206AA), Lakh/Crore formatting, or Indian English amount-in-words conversion
- Validating Indian KYC and statutory identifiers (`GSTIN`, `PAN`, `Aadhaar`, `IFSC`, `MICR`, `UPI VPA`, Indian mobile numbers, bank account numbers)
- Scanning and redacting unstructured text (chats, emails, support transcripts, LLM PII airlocks) for Indian PII (`ScanText`, `RedactText` covering GSTIN, PAN, Aadhaar Verhoeff D5, `+91` phones, IFSC, UPI VPAs, and OTPs with synthetic test allowlists)
- Resolving IFSC codes to RBI bank/branch metadata offline in `<100ns` (`OfflineIFSCResolver`) or with live HTTP fallback (`FallbackResolver`)
- Generating or parsing NPCI `upi://pay` URIs, verifying Razorpay, Cashfree (with injectable-clock `ValidateCashfreeWebhookAt`), and PhonePe webhooks, or invoking opt-in pure-stdlib `RazorpayAdapter` and `CashfreeAdapter` via `GatewayRegistry`
- Computing Indian Financial Year (`April 1 – March 31`) quarters, Advance Tax due dates, or MCA Schedule III AR/AP invoice aging buckets

## Subskill Routing

| Capability Area | Subskill | Key Symbols |
| :--- | :--- | :--- |
| **Money, GST/TDS Tax, Concordance, 80G, Cash Runway, FY Calendar, Payroll & Aging** | [`go-fintech-india-money-tax`](../go-fintech-india-money-tax/SKILL.md) | `Money`, `NewMoney`, `NewMoneyFromRupees`, `NewMoneyFromRupeesChecked`, `NewMoneyFromFloat`, `AddChecked`, `SubChecked`, `MulChecked`, `ErrMoneyOverflow`, `FlexPaise`, `NewFlexPaise`, `ErrInvalidFlexPaise`, `Split`, `Allocate`, `CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`, `RoundToNearestRupee`, `CalculateGST`, `CalculateGSTByState`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40`, `IsValidGSTStateCode`, `GSTBreakdown`, `ErrGSTAmountOverflow`, `SupplyType`, `CalculateBaseTDS`, `CalculateTDS`, `CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`, `TDSThresholdInput`, `TDSThreshold`, `TDSThresholdRule`, `TDSThresholdBreakdown`, `TDSRateBps`, `TDSPaymentCode`, `TDSPaymentCodeIST`, `TDSPaymentCodeResult`, `DeducteeKind`, `DeducteeKindFromPAN`, `ErrConflictingDeducteeKind`, `ErrInvalidDate`, `TDSBreakdown`, `TDSSection`, `TDSSection194RBenefit`, `Section206AA194OQRateBps`, `ErrInvalidTDSRate`, `ActiveTaxAct`, `ActiveTaxActIST`, `ResolveTaxReference`, `ListTaxReferences`, `TaxRefTDS194A`, `CashDonation80GLimit`, `IsCashDonationOver80GCap`, `EvaluateDonation80G`, `CalculateCashRunway`, `ProjectCashflow`, `FormatINR`, `FormatINRSymbol`, `AppendINR`, `AppendINRSymbol`, `ParseINR`, `ParseINRExact`, `ErrSubPaisa`, `InWords`, `NumberToIndianWords`, `CurrentFY`, `FYFromDate`, `FYFromDateIST`, `FinancialYear.BoundsUTCIST`, `ParseFY`, `AdvanceTaxDueDates`, `NewAgingReport`, `CategorizeAging`, `AgingReport.AddInvoiceChecked`, `CalculateEPF`, `CalculateEPFWithOptions`, `CalculateESIC`, `CalculateESICWithOptions`, `RenderEPFECR`, `WriteESICCSV`, `CalculateTDS24Q`, `CalculateMonthlyTDS24Q`, `WriteTDS24QCSV`, `CalculateGratuity`, `StatutoryChallanDueDate`, `CalculateSimpleAnnualInterest`, `CalculateTDS201Interest`, `CalculateTDS201InterestRule119A`, `WriteTallyVouchersXML`, `RenderTallyVouchersXML` |
| **Statutory KYC, Banking Identifiers & Bulk PII Airlock** | [`go-fintech-india-kyc-statutory`](../go-fintech-india-kyc-statutory/SKILL.md) | `ScanText`, `RedactText`, `PIIMatch`, `PIIType`, `WithRedactionMode`, `WithDefaultTestAllowlist`, `ValidateGSTIN`, `ExtractPAN`, `StateCode`, `StateCodeFromAbbrev`, `StateName`, `ValidatePAN`, `EntityType`, `EntityTypeFromPAN`, `MatchesSurname`, `MaskPAN`, `ValidateAadhaar`, `MaskAadhaar`, `FormatAadhaar`, `ValidateIFSC`, `NewOfflineIFSCResolver`, `NewHTTPResolver`, `NewFallbackResolver`, `ValidateMICR`, `ValidateMobile`, `NormalizeMobile`, `FormatE164`, `ValidateBankAccount`, `MaskBankAccount` |
| **UPI Deep Links, Gateway Adapters & Webhooks** | [`go-fintech-india-payments-upi`](../go-fintech-india-payments-upi/SKILL.md) | `ValidateUPI`, `IsValidUPI`, `IsKnownPSPHandle`, `UPIParams`, `GenerateUPIURI`, `ParseUPIURI`, `ValidateRazorpayWebhook`, `VerifyRazorpayWebhook`, `ValidateCashfreeWebhook`, `VerifyCashfreeWebhook`, `ValidateCashfreeWebhookAt`, `VerifyCashfreeWebhookAt`, `ValidatePhonePeWebhook`, `VerifyPhonePeWebhook`, `PaymentGatewayProvider`, `ProviderRazorpay`, `ProviderCashfree`, `PaymentGatewayAdapter`, `GatewayRegistry`, `NewGatewayRegistry`, `RazorpayAdapter`, `NewRazorpayAdapter`, `CashfreeAdapter`, `NewCashfreeAdapter` |

## Architectural Invariants

1. **Zero `float64` for Currency Math**: Never use `float64` for rupees or tax calculations. Always store and compute in integer paise (`fintech.Money` via `NewMoney(paise)` or `NewMoneyFromRupees(rupees)`).
2. **Zero External Dependencies**: Do not add third-party packages to `go.mod`.
3. **100% Exported Symbol Truth Gate**: Any new exported symbol (`func`, `type`, method, `const`, `var`) must be listed in `CHANGELOG.md` under `### Added` or `./scripts/check_version.sh` will fail.

## Mandatory Verification Gates

Before committing or opening a PR in `go-fintech-india`, run all repository verification gates:

```bash
./scripts/check_secrets.sh
./scripts/check_coverage.sh
./scripts/check_version.sh
./scripts/test_verify_release.sh
go test -race ./...
(cd examples/checkout_verification && go test -race -cover ./...)
```

- **`./scripts/check_secrets.sh`**: TruffleHog verified git-history secret scanner + credential/key/token/DSN scanner.
- **`./scripts/check_coverage.sh`**: Enforces statement coverage (`100.0%` statement coverage across root package and `examples/checkout_verification`) and updates `.github/badges/coverage.json`.
- **`./scripts/check_version.sh`**: Verifies `v0.18.0` version parity across `CHANGELOG.md`, `README.md`, and `docs/index.html`, checks `gofmt`, and validates all exported symbols listed under `### Added` in `CHANGELOG.md`.
- **`./scripts/test_verify_release.sh`**: Runs the automated test suite for `scripts/verify_release.sh` (proxy retry backoff, failure manifests, and SemVer prereleases).
