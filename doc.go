// Package fintechin provides a zero-dependency Indian fintech, identity, taxation,
// banking, and accounting accelerator for Go.
//
// Designed for high-throughput transactional backends, payment gateways, ERPs,
// neo-banks, and e-commerce platforms operating within the Indian financial ecosystem.
//
// Features & Standards Compliance:
//   - Money & Currency: Remainder-safe integer paise financial arithmetic, overflow-checked
//     arithmetic (AddChecked, SubChecked, MulChecked, NewMoneyFromRupeesChecked), proportional
//     allocation algorithms, exact integer-paise JSON rupee unmarshaling without float64
//     drift (FlexPaise), Lakhs & Crores formatting (e.g. ₹12,34,567.89), and legal
//     words representation for cheque printing per Indian banking conventions.
//   - Statutory Taxation & Accounting: Deterministic GST tax-split (CGST + SGST vs IGST)
//     plus overflow-safe stateless GST, CGST Rule 35 inclusive extraction/state-split, and
//     CGST Section 170 whole-rupee rounding (CalculateGSTAmount, CalculateTaxableFromInclusive,
//     CalculateGSTFromInclusiveByState, CalculateGSTFromInclusive, RoundToNearestRupee,
//     GSTSlab025, GSTSlab3, GSTSlab40), statutory TDS withholding across Sections
//     194C/194J/194H/194I/194R/194Q/194O with stateless base-rate calculation (CalculateBaseTDS),
//     date-aware Section 393(1) Challan ITNS 281N payment-code resolution (TDSPaymentCode,
//     DeducteeKindFromPAN covering 194A bank senior/non-senior/non-bank 1020/1021/1022, 194C
//     1023/1024, 194J(a)/(b)/(ba) 1026/1027/1028, 194R/in-kind 1033/1034, 194H/194I/194Q/194O),
//     Finance Act 2025 & Income Tax Act 2025 Section 393(1) FY and Section 194I monthly
//     aggregate thresholds (CalculateTDSWithThreshold, CalculateTDSWithAggregates,
//     TDSThresholdInput) and Section 206AA / Section 397(2) escalation, Income-tax Act 1961 <-> Income-tax Act 2025 statutory
//     section & form concordance (ResolveTaxReference, ActiveTaxAct, TaxRefTDS194A), Section 80G / Section 133
//     cash donation cap enforcement & deduction eligibility (EvaluateDonation80G), exact
//     integer-paise treasury cash runway & multi-FY cashflow projection (CalculateCashRunway,
//     ProjectCashflow), Indian Financial Year (April 1 to March 31) lifecycle and
//     half-open IST-to-UTC bounds (FinancialYear.BoundsUTCIST), quarterly
//     advance tax installment schedules (Section 208/211), and MCA Schedule III trade
//     receivables aging bucketing.
//   - Identity Verification (UIDAI & Income Tax): Official Verhoeff D5 checksum
//     validation and statutory masking (XXXX-XXXX-1234) for Aadhaar numbers,
//     plus entity type classification (Individual, Company, Firm, Trust, etc.)
//     and structural validation for PAN.
//   - Indirect Taxation (GSTN): Full 15-character GSTIN validation with state code
//     lookup (all 38 States, Union Territories, and GSTN jurisdictions via StateName
//     and StateCodeFromAbbrev) and ISO/IEC 7064 Mod 36,36 checksum.
//   - Statutory Payroll, Gratuity & Challan Compliance: EPF/EPS/EDLI/Admin calculators
//     (Section 2(b) wage components, G.S.R. 609(E) post-2014 EPS exclusion, EPFO ECR),
//     ESIC Regulation 31A whole-rupee ceiling & PwD/active contribution period rules,
//     Form 24Q Section 192 salary TDS (New & Old regimes, age brackets, one-time bonuses,
//     surcharge with marginal relief, Section 206AA 20% floor, CWE-1236 hardened CSV),
//     Payment of Gratuity Act 1972 / Code on Social Security 2020 calculator, statutory
//     challan due dates & Section 201(1A)(ii)/7Q/39(5)(a) interest, and balanced
//     double-entry Tally Prime XML voucher generation.
//   - Interbank & Clearing (RBI): 11-character IFSC validation with bank code and
//     branch identification, 9-digit MICR transit code parsing (City, Bank, Branch).
//   - Retail Payments & Payment Gateways (NPCI, Razorpay, Cashfree, PhonePe): UPI Intent
//     QR code and URI generation/parsing, VPA / UPI handle verification, bank account number
//     masking, constant-time webhook signature verification with injectable-clock Cashfree
//     replay defense (ValidateCashfreeWebhookAt, VerifyCashfreeWebhookAt), and opt-in
//     pure-stdlib payment gateway adapters & registry (PaymentGatewayAdapter, GatewayRegistry,
//     RazorpayAdapter, CashfreeAdapter).
//   - Telecom: Indian mobile number validation and E.164 standardization (+91).
//   - AI/LLM PII Airlock & Redaction: Unstructured-text Indian PII scanning and
//     redaction (ScanText, RedactText) across GSTIN, PAN, Aadhaar (Verhoeff D5),
//     +91 mobile numbers, IFSC, UPI VPAs, and context-anchored OTPs with
//     synthetic test-placeholder allowlists and salted SHA-256 pseudonymization.
//
// All operations are thread-safe, zero external dependency, and strictly rely
// upon the Go standard library.
package fintechin
