# go-fintech-india · v0.18.0

> This repository's public history begins from a single initial commit; see [CHANGELOG.md](CHANGELOG.md) for the version-by-version record of what shipped.

[![CI](https://github.com/abeta-dev/go-fintech-india/actions/workflows/ci.yml/badge.svg)](https://github.com/abeta-dev/go-fintech-india/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/abeta-dev/go-fintech-india.svg)](https://pkg.go.dev/github.com/abeta-dev/go-fintech-india)
[![Docs Portal](https://img.shields.io/badge/docs-abeta--dev.github.io%2Fgo--fintech--india-00ADD8?logo=read-the-docs&logoColor=white)](https://abeta-dev.github.io/go-fintech-india/)
[![llms.txt](https://img.shields.io/badge/llms.txt-AI--Ready-7C3AED)](https://abeta-dev.github.io/go-fintech-india/llms.txt)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Coverage](https://img.shields.io/endpoint?url=https://raw.githubusercontent.com/abeta-dev/go-fintech-india/main/.github/badges/coverage.json)](https://github.com/abeta-dev/go-fintech-india)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/abeta-dev/go-fintech-india/badge)](https://scorecard.dev/viewer/?uri=github.com/abeta-dev/go-fintech-india)

**go-fintech-india** is a zero-dependency, production-grade Go library designed for financial engines, banking gateways, neo-banks, and enterprise ERPs operating in the Indian economy.

Engineered with pure Go standard library primitives, zero heap allocations on verification hot-paths, and strict compliance with Indian statutory authorities (UIDAI, GSTN, Income Tax Department, RBI, NPCI, and MCA).

---

## Key Highlights

- ⚡ **Zero External Dependencies**: 100% pure Go standard library. Zero bloat, zero supply-chain risk.
- 💰 **Exact Integer Paise Math & `FlexPaise` JSON**: Represents all currency as `int64` paise (1 INR = 100 paise) and decodes rupee JSON numbers (`499.95`, `500`) or strings (`"499.95"`, `"12.5"`) via `FlexPaise` without any `float64` intermediate arithmetic. Eliminates IEEE 754 floating-point rounding errors and penny-dropping bugs. `Add`, `Sub` and `Mul` wrap on int64 overflow (about ±92 quadrillion rupees); use `AddChecked`, `SubChecked` and `MulChecked` for untrusted amounts. `ParseINR` rounds a third decimal half away from zero; `ParseINRExact` rejects more than two decimal digits with `ErrSubPaisa`, and `AgingReport.AddInvoiceChecked` returns `ErrMoneyOverflow` instead of wrapping.
- 🧮 **Remainder-Safe Allocations**: Proportional distribution and Hare-Niemeyer weighted allocation guarantee $\sum \text{parts} == \text{total}$.
- 📜 **Indian Lakhs/Crores & Cheque Printing**: Canonical formatting (`₹12,34,567.89`), zero-allocation streaming (`AppendINR`), and legal words conversion for bank cheques and invoices.
- 🛡️ **Statutory Identity Checksums & Bulk Indian PII Airlock**:
  - **Bulk Unstructured-Text PII Scanner & Redactor (`ScanText`, `RedactText`)**: Detects and redacts GSTIN (Mod-36), PAN, UIDAI Aadhaar (Verhoeff $D_5$), `+91` mobile numbers, RBI IFSC, NPCI UPI VPAs (zero email false positives), and context-anchored OTPs across chats, emails, and LLM transcripts with typed placeholders, statutory masking, salted SHA-256 pseudonyms, and `WithDefaultTestAllowlist()`.
  - **UIDAI Aadhaar**: Official Verhoeff Dihedral $D_5$ algorithm validation and statutory masking (`XXXX-XXXX-1234`).
  - **Income Tax PAN**: Structural verification, 4th-character entity classification (Individual, Company, Firm, Trust, etc.), surname cross-validation, and masking.
  - **GSTN GSTIN**: 15-character Mod-36 checksum calculation and full 38 State/UT/GSTN jurisdiction code registry (`StateName`, `StateCodeFromAbbrev`).
- 🏦 **Interbank & Retail Payments**:
  - **RBI IFSC & MICR**: Bank routing validation, 4-letter bank codes, and 9-digit cheque clearing transit codes.
  - **NPCI UPI & Payment Gateways**: VPA validation, PSP handle verification, UPI Intent / QR code URI generator and parser, constant-time webhook verifiers (Razorpay, Cashfree with injectable-clock `ValidateCashfreeWebhookAt`, PhonePe), and opt-in pure-stdlib `RazorpayAdapter`, `CashfreeAdapter`, and `GatewayRegistry`.
  - **Bank Account & Mobile**: RBI account masking, DoT 10-digit mobile verification, and international E.164 standardization (`+91`).
- 📅 **Statutory Accounting, GST Tax-Split & TDS Schedules**:
  - Overflow-safe deterministic GST tax-split, stateless/inclusive helpers & CGST Section 170 rounding (`CalculateGST`, `CalculateGSTByState`, `CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusiveByState`, `CalculateGSTFromInclusive`, `RoundToNearestRupee`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40` per CGST Rule 35 & 56th GST Council "GST 2.0") resolving intra-state (`CGST + SGST` with zero paise drift) vs inter-state (`IGST`, including Centre Jurisdiction `"99"`) supplies across all 38 State/UT/GSTN codes (`01`–`38`, `97`, `99`).
  - Statutory Income Tax TDS section, stateless base TDS, FY & Section `194I` monthly aggregate threshold & zero-alloc payment-code calculator (`CalculateBaseTDS`, `CalculateTDS`, `CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`, `TDSThresholdInput`, `TDSThreshold`, `TDSRateBps`, `TDSPaymentCode`, `TDSPaymentCodeIST`, `DeducteeKindFromPAN`) covering Sections `194A` (`1020`/`1021`/`1022`), `194C` (`1023`/`1024`), `194J` (`1026`/`1027`/`1028`), `194H`, `194I` (including FY 2025-26+ ₹50,000/month split-payment aggregate catch-up), `194R` (`1033`/`1034`), `194Q`, `194O` across Pre-FA 2025, Finance Act 2025 (FY 2025-26), and Income Tax Act 2025 Section `393(1)` Challan ITNS 281N payment codes (FY 2026-27+) with automatic Section 206AA / Section 397(2) higher withholding (`20%` general, `5%` for `194O`/`194Q`) when the deductee PAN is missing or invalid.
  - Income-tax Act, 1961 ↔ Income-tax Act, 2025 / Income-tax Rules, 2026 statutory concordance (`ActiveTaxAct`, `ResolveTaxReference`, `ListTaxReferences`) with zero-allocation date-aware active labels and dual cross-reference labels (`Section 393 (194C of the 1961 Act)`, `Form 140 (Form 26Q)`, `Form 114 (Form 10BE)`).
  - Section 80G(5D) / Section 133 statutory cash donation ceiling enforcement (`CashDonation80GLimit` ₹2,000.00, `IsCashDonationOver80GCap`, `EvaluateDonation80G`) with optional donor PAN verification, exact integer-paise 50%/100% deductions, and date-aware Form 10BE/114 & Form 10BD/113 tags.
  - Overflow-safe exact integer-paise treasury cash runway (`CalculateCashRunway`) and 1–10 year Indian Financial Year cashflow/surplus/fixed-cost-ratio scenario projector (`ProjectCashflow`).
  - Indian Financial Year (April 1 to March 31) and Assessment Year resolution, including zero-allocation half-open IST-to-UTC bounds (`FinancialYear.BoundsUTCIST`) for database and ledger range filters.
  - Advance Tax installment due dates and statutory cumulative percentages (Section 211).
  - MCA Schedule III Trade Receivables aging bucketing (`0-30`, `31-60`, `61-90`, `91-180`, `>180` days).
- 🧾 **Statutory Payroll, Gratuity & Challan Compliance (`docs/PAYROLL_STATUTORY.md`)**:
  - EPF, EPS, EDLI & Admin (`CalculateEPF`, `CalculateEPFWithOptions` with s.2(b) wage components, optional ₹15,000 cap, 0.50% EDLI/Admin, and G.S.R. 609(E) post-2014 EPS exclusion) and `#~#`-delimited EPFO ECR export (`RenderEPFECR`).
  - ESIC eligibility (`<= ₹21,000`, `<= ₹25,000` PwD via `ESICPwDWageCeilingPaise`, active contribution period continuity), Regulation 31A whole-rupee ceiling (`CalculateESIC`, `CalculateESICWithOptions`), and CWE-1236 hardened CSV export (`WriteESICCSV`, `RenderESICCSV`).
  - Section 192 salary TDS (`CalculateTDS24Q`, `CalculateMonthlyTDS24Q`) across New & Old Tax Regimes (age brackets, non-annualized one-time bonuses, surcharge tiers with exact Surcharge Marginal Relief, Section 206AA 20% floor) and CWE-1236 hardened Form 24Q CSV export (`WriteTDS24QCSV`, `RenderTDS24QCSV`).
  - Statutory Gratuity (`CalculateGratuity`, `GratuityCeilingPaise`) under Payment of Gratuity Act 1972 s.2A(2) / s.4(2) / s.4(1) proviso and Code on Social Security 2020 1-year fixed-term vesting, plus challan due dates & Section 201(1A)(ii)/7Q/39(5)(a) interest (`StatutoryChallanDueDate`, `CalculateSimpleAnnualInterest`, `CalculateTDS201Interest`, `CalculateTDS201InterestRule119A`).
- 📒 **Tally Prime XML Export (`docs/TALLY_XML.md`)**:
  - Balanced double-entry Tally Prime XML voucher generator (`WriteTallyVouchersXML`, `RenderTallyVouchersXML`) using exact `Money` amounts, supporting `Receipt`, `Payment`, `Journal`, `Contra`, `Sales`, `Purchase`, `Credit Note`, and `Debit Note` with `encoding/xml` escaping.

---

## Installation

```bash
go get github.com/abeta-dev/go-fintech-india@v0.18.0
```

---

## TDS Payment Codes & Golden Vectors

```go
// Never hand-code "393(1)-xxxx": resolve it from the section, deductee kind and date (0 allocs/op).
kind, _ := fintechin.DeducteeKindFromPAN("ABCPE1234F") // DeducteeKindIndividualHUF
res, err := fintechin.TDSPaymentCode("194C", kind, time.Now())
// res.PaymentCode == "393(1)-1023" (Individual/HUF) / "393(1)-1024" (Others) on or after 1 April 2026.
// Bare "194A", "194I", and "194J" fail closed with ErrAmbiguousTDSSection; supply explicit sub-qualifiers:
// 194A(BANK_SENIOR) -> 1020, 194A(BANK) -> 1021, 194A(OTHER) -> 1022, 194J(DIRECTOR) -> 1028, 194R(INKIND) -> 1034.
```

Machine-readable GST/TDS golden vectors with statutory citations live in [`testdata/golden_*.json`](testdata/) (schema in [`docs/GOLDEN_VECTORS.md`](docs/GOLDEN_VECTORS.md)). They are designed to be copied verbatim by `@abeta.dev/india` (react-libs) so both implementations share one conformance suite.

## Full Code Examples

### 1. Money Math & Remainder-Safe Split

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	// 100 Rupees = 10,000 paise
	total := fintechin.NewMoneyFromRupees(100)

	// Split 100 rupees evenly among 3 parties
	// Standard division would drop 1 paisa (33.33 * 3 = 99.99).
	// fintechin.Split distributes remainder paise so sum == total.
	parts, _ := total.Split(3)
	for i, part := range parts {
		fmt.Printf("Party %d: %s (%d paise)\n", i+1, part.String(), part.Paise())
	}
	// Output:
	// Party 1: 33.34 (3334 paise)
	// Party 2: 33.33 (3333 paise)
	// Party 3: 33.33 (3333 paise)

	// Proportional allocation (e.g. 50%, 30%, 20%)
	allocated, _ := total.Allocate(50, 30, 20)
	fmt.Printf("Allocated 50%%: %s, 30%%: %s, 20%%: %s\n",
		allocated[0].String(), allocated[1].String(), allocated[2].String())
}
```

### 2. Words in INR & Cheque Printing

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	amount, _ := fintechin.ParseINR("₹12,34,567.89")

	// Print amount in words for cheques per Indian banking conventions
	chequeText := fintechin.InWords(amount)
	fmt.Println(chequeText)
	// Output:
	// Rupees Twelve Lakh Thirty-Four Thousand Five Hundred Sixty-Seven and Eighty-Nine Paise Only

	// Standard number to words
	fmt.Println(fintechin.NumberToIndianWords(10000000))
	// Output: One Crore
}
```

### 3. GSTIN Mod-36 Validation & State Lookup

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	gstin := "29AACCG0527D1Z0"

	if err := fintechin.ValidateGSTIN(gstin); err != nil {
		fmt.Println("Invalid GSTIN:", err)
		return
	}

	stateName, _ := fintechin.StateName(fintechin.StateCode(gstin))
	pan := fintechin.ExtractPAN(gstin)

	fmt.Printf("Valid GSTIN for State: %s (State Code %s), Embedded PAN: %s\n",
		stateName, fintechin.StateCode(gstin), pan)
	// Output:
	// Valid GSTIN for State: Karnataka (State Code 29), Embedded PAN: AACCG0527D
}
```

### 4. Aadhaar Verhoeff Checksum & UIDAI Masking

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	aadhaar := "999941057058"

	// Validates length, non 0/1 start, and Verhoeff dihedral D5 checksum
	if err := fintechin.ValidateAadhaar(aadhaar); err != nil {
		fmt.Println("Invalid Aadhaar:", err)
		return
	}

	// Mask for storage and display (statutory compliance)
	masked := fintechin.MaskAadhaar(aadhaar)
	formatted := fintechin.FormatAadhaar(aadhaar)

	fmt.Printf("Aadhaar Valid: Masked=%s, Formatted=%s\n", masked, formatted)
	// Output:
	// Aadhaar Valid: Masked=XXXX-XXXX-7058, Formatted=9999 4105 7058
}
```

### 5. PAN Entity Parsing & Surname Verification

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	pan := "ABCPE1234F"

	if err := fintechin.ValidatePAN(pan); err != nil {
		fmt.Println("Invalid PAN:", err)
		return
	}

	entity, _ := fintechin.EntityType(pan)
	fmt.Printf("Entity Type: %s\n", entity) // Output: Entity Type: Company

	// Individual PAN example: 4th char is 'P', 5th char is first letter of surname
	indPAN := "ABCDS1234F"
	isSharma := fintechin.MatchesSurname(indPAN, "Sharma")
	fmt.Printf("Matches surname Sharma: %t\n", isSharma) // Output: true

	fmt.Printf("Masked PAN: %s\n", fintechin.MaskPAN(indPAN)) // Output: XXXXX1234X
}
```

### 6. UPI Intent URI & QR Code Generation

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	params := fintechin.UPIParams{
		PayeeAddress: "merchant@okhdfcbank",
		PayeeName:    "SuperStore Enterprises",
		Amount:       "1499.50",
		Note:         "Order #98234",
		RefID:        "TXN98234001",
	}

	// Generate compliant NPCI upi://pay URI
	uri, err := fintechin.GenerateUPIURI(params)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("UPI Intent URI / QR Payload:")
	fmt.Println(uri)
	// Output:
	// upi://pay?am=1499.50&cu=INR&pa=merchant%40okhdfcbank&pn=SuperStore+Enterprises&tn=Order+%2398234&tr=TXN98234001
}
```

### 7. Financial Year & Advance Tax Schedules

```go
package main

import (
	"fmt"
	"time"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	fy := fintechin.FYFromDate(time.Date(2025, time.August, 15, 0, 0, 0, 0, time.UTC))
	fmt.Printf("Current: %s (%s)\n", fy.Label(), fy.AssessmentYear())
	// Output: Current: FY 2025-26 (AY 2026-27)

	// Half-open UTC interval [startUTC, endUTC) matching India's Apr 1 00:00:00 IST boundary
	startUTC, endUTC := fy.BoundsUTCIST()
	fmt.Printf("UTC Bounds (IST FY): [%s, %s)\n", startUTC.Format(time.RFC3339), endUTC.Format(time.RFC3339))
	// Output: UTC Bounds (IST FY): [2025-03-31T18:30:00Z, 2026-03-31T18:30:00Z)

	// Statutory advance tax schedule under Section 211
	installments := fy.AdvanceTaxDueDates()
	for _, inst := range installments {
		fmt.Printf("Q%d Due: %s (Cumulative: %d%%)\n",
			inst.Quarter, inst.DueDate.Format("02 Jan 2006"), inst.PercentageCum)
	}
	// Output:
	// Q1 Due: 15 Jun 2025 (Cumulative: 15%)
	// Q2 Due: 15 Sep 2025 (Cumulative: 45%)
	// Q3 Due: 15 Dec 2025 (Cumulative: 75%)
	// Q4 Due: 15 Mar 2026 (Cumulative: 100%)
}
```

### 8. Webhook Verification (Razorpay, Cashfree, PhonePe) & Opt-In Gateway Adapters

```go
package main

import (
	"context"
	"fmt"
	"time"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	// Razorpay HMAC-SHA256 verification (constant-time)
	if err := fintechin.ValidateRazorpayWebhook(payload, signature, secret); err != nil {
		fmt.Println("Razorpay signature invalid:", err)
	}

	// Cashfree HMAC-SHA256 with replay-attack tolerance window (or ValidateCashfreeWebhookAt with injectable clock)
	if err := fintechin.ValidateCashfreeWebhook(payload, signature, timestampHeader, secret, 5*time.Minute); err != nil {
		fmt.Println("Cashfree signature invalid or expired:", err)
	}

	// PhonePe S2S checksum verification (constant-time)
	if err := fintechin.ValidatePhonePeWebhook(responseBase64, checksum, saltKey, saltIndex); err != nil {
		fmt.Println("PhonePe checksum invalid:", err)
	}

	// Opt-in pure-stdlib gateway adapters & concurrency-safe registry (0 external deps)
	reg := fintechin.NewGatewayRegistry()
	rzp, _ := fintechin.NewRazorpayAdapter(fintechin.RazorpayConfig{
		KeyID: keyID, KeySecret: keySecret, WebhookSecret: secret,
	})
	cf, _ := fintechin.NewCashfreeAdapter(fintechin.CashfreeConfig{
		ClientID: clientID, ClientSecret: clientSecret, WebhookSecret: secret,
	})
	_ = reg.Register(rzp)
	_ = reg.Register(cf)
	adapter, _ := reg.Get(fintechin.ProviderCashfree)
	_, _ = adapter.CreateOrder(context.Background(), fintechin.CreateOrderRequest{
		Amount: fintechin.NewMoney(49995), ReferenceID: "ord_1001",
		Customer: fintechin.GatewayCustomer{ID: "cust_1", Phone: "9876543210"},
	})
}
```

### 9. Indian Bank Branch Resolution (IFSC Lookup)

```go
package main

import (
	"context"
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	// Offline resolver: zero heap allocations, no network dependencies
	offline := fintechin.NewOfflineIFSCResolver()
	branch, err := offline.Resolve(context.Background(), "HDFC0000001")
	if err == nil {
		fmt.Printf("Bank: %s, Branch: %s, State: %s\n", branch.Bank, branch.Branch, branch.State)
	}

	// HTTP resolver: queries live Razorpay IFSC directory API with context & timeout
	httpResolver := fintechin.NewHTTPResolver()
	branch, err = httpResolver.Resolve(context.Background(), "SBIN0000691")
	if err == nil {
		fmt.Printf("Live Bank: %s, City: %s\n", branch.Bank, branch.City)
	}
}
```

### 10. Deterministic GST Tax-Split (`CGST + SGST` vs `IGST`) & FY / Monthly-Aggregate Statutory TDS (`CalculateTDS`, `CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`)

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	// 1. Intra-State vs Inter-State GST Tax-Split & Stateless Helpers (18% = 1800 bps)
	taxable := fintechin.NewMoneyFromRupees(10000)
	gst, _ := fintechin.CalculateGST(taxable, fintechin.GSTSlab18, "29AACCG0527D1Z0", "29AACCG0527D1Z0")
	fmt.Printf("GST (%s): CGST=%s, SGST=%s, Total=%s\n",
		gst.SupplyType, gst.CGST, gst.SGST, gst.TotalInvoiceAmount)
	// Output: GST (INTRA_STATE): CGST=900.00, SGST=900.00, Total=11800.00

	// Stateless GST & CGST Rule 35 inclusive extraction / inclusive state-split (0 allocs/op, zero ±1 paisa drift)
	gstOnly, _ := fintechin.CalculateGSTAmount(taxable, fintechin.GSTSlab18)
	baseVal, extractedGST, _ := fintechin.CalculateTaxableFromInclusive(fintechin.NewMoneyFromRupees(11800), fintechin.GSTSlab18)
	inclSplit, _ := fintechin.CalculateGSTFromInclusiveByState(fintechin.NewMoneyFromRupees(100), fintechin.GSTSlab18, "29", "29")
	fmt.Printf("Stateless GST=%s | Inclusive -> Taxable=%s GST=%s | InclSplit CGST=%s SGST=%s\n",
		gstOnly, baseVal, extractedGST, inclSplit.CGST, inclSplit.SGST)

	// 2. Stateless Base TDS & Statutory TDS Deduction (194J Professional Services @ 10% vs Section 206AA 20% without PAN)
	rateBps, _ := fintechin.TDSRateBps(fintechin.TDSSection194JProfessional)
	baseTDS, _ := fintechin.CalculateBaseTDS(fintechin.NewMoneyFromRupees(50000), rateBps)
	fmt.Printf("Base TDS (%dbps): %s\n", rateBps, baseTDS)
	tds, _ := fintechin.CalculateTDS(fintechin.NewMoneyFromRupees(50000), fintechin.TDSSection194JProfessional, "ABCPE1234F")
	fmt.Printf("TDS (%s): TDS=%s, NetPayable=%s (206AA=%t)\n",
		tds.Section, tds.TDSAmount, tds.NetPayable, tds.Section206AAApplied)
	// Output: TDS (194J_PROF): TDS=5000.00, NetPayable=45000.00 (206AA=false)

	// 3. FY-Aware TDS Thresholds & Section 194R (Income Tax Act 2025 Section 393(1) codes)
	fy26 := fintechin.FinancialYear{Year: 2026}
	rRes, _ := fintechin.CalculateTDSWithThreshold(
		fintechin.NewMoneyFromRupees(25000),
		fintechin.NewMoney(0),
		fintechin.TDSSection194RBenefit,
		"ABCPE1234F",
		fy26,
	)
	fmt.Printf("194R (%s): Exceeded=%t, TDS=%s, NetPayable=%s\n",
		rRes.StatutoryCode, rRes.ThresholdExceeded, rRes.TDSAmount, rRes.NetPayable)
	// Output: 194R (393(1)-1033): Exceeded=true, TDS=2500.00, NetPayable=22500.00

	// 4. Section 194I FY 2025-26+ split monthly rent crossing ₹50,000/month (₹30,000 + ₹30,000)
	rentRes, _ := fintechin.CalculateTDSWithAggregates(fintechin.TDSThresholdInput{
		Gross:           fintechin.NewMoneyFromRupees(30000),
		PriorMonthTotal: fintechin.NewMoneyFromRupees(30000),
		Section:         fintechin.TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	})
	fmt.Printf("194I (%s): Base=%s, TDS=%s, NetPayable=%s\n",
		rentRes.StatutoryCode, rentRes.TaxableBase, rentRes.TDSAmount, rentRes.NetPayable)
	// Output: 194I (393(1)-1009): Base=60000.00, TDS=6000.00, NetPayable=24000.00
}
```

### 11. Bulk Unstructured-Text Indian PII Scanner & Redactor (`ScanText`, `RedactText`)

```go
package main

import (
	"fmt"
	fintechin "github.com/abeta-dev/go-fintech-india"
)

func main() {
	transcript := "PAN BNZPM2501F, Aadhaar 9999 4105 7058, Mobile +91 98765-43210, UPI rohan@okhdfcbank, OTP is 482910."

	// 1. Placeholder redaction for LLM / AI PII airlocks
	redacted, matches := fintechin.RedactText(transcript)
	fmt.Printf("Redacted %d spans: %s\n", len(matches), redacted)

	// 2. Statutory partial masking (preserves safe structural hints)
	masked, _ := fintechin.RedactText(transcript, fintechin.WithRedactionMode(fintechin.RedactMask))
	fmt.Println("Masked:", masked)

	// 3. Deterministic salted pseudonymization (preserves co-reference across turns)
	hashed, _ := fintechin.RedactText(
		transcript,
		fintechin.WithRedactionMode(fintechin.RedactHash),
		fintechin.WithRedactionSalt("tenant-session-salt"),
		fintechin.WithDefaultTestAllowlist(),
	)
	fmt.Println("Pseudonymized:", hashed)
}
```

---

## Benchmark Performance Summary

All algorithms are optimized for zero or minimal heap allocations. Benchmarks run on standard 64-bit architecture:

| Operation | Benchmark Target | Latency (ns/op) | Heap Memory (B/op) | Allocations (allocs/op) |
| :--- | :--- | :--- | :--- | :--- |
| **Aadhaar Verhoeff D5 Checksum** | `BenchmarkValidateAadhaar` | ~38 ns/op | 0 B/op | **0 allocs/op** |
| **GSTIN Mod-36 Checksum** | `BenchmarkValidateGSTIN` | ~51 ns/op | 0 B/op | **0 allocs/op** |
| **PAN Format & Structure** | `BenchmarkValidatePAN` | ~7 ns/op | 0 B/op | **0 allocs/op** |
| **IFSC Code Validation** | `BenchmarkValidateIFSC` | ~7 ns/op | 0 B/op | **0 allocs/op** |
| **UPI VPA Validation** | `BenchmarkValidateUPI` | ~47 ns/op | 0 B/op | **0 allocs/op** |
| **Money Remainder-Safe Split** | `BenchmarkMoneySplit` | ~28 ns/op | 64 B/op | 1 allocs/op |
| **Money Proportional Allocate** | `BenchmarkMoneyAllocate` | ~51 ns/op | 96 B/op | 2 allocs/op |
| **Currency Format INR (Lakhs/Crores)** | `BenchmarkFormatINR` | ~24 ns/op | 0 B/op | **0 allocs/op** |
| **Currency Append INR (Zero Alloc)** | `BenchmarkAppendINR` | ~17 ns/op | 0 B/op | **0 allocs/op** |
| **Currency Parse INR** | `BenchmarkParseINR` | ~306 ns/op | 48 B/op | 2 allocs/op |
| **Offline IFSC Resolution** | `BenchmarkOfflineIFSCResolver` | ~71 ns/op | 144 B/op | 1 allocs/op |
| **Razorpay Webhook Verification** | `BenchmarkVerifyRazorpayWebhook` | ~1.7 µs/op | 664 B/op | 9 allocs/op |
| **Cashfree Webhook Verification** | `BenchmarkVerifyCashfreeWebhook` | ~2.3 µs/op | 776 B/op | 12 allocs/op |
| **PhonePe Webhook Verification** | `BenchmarkVerifyPhonePeWebhook` | ~542 ns/op | 192 B/op | 4 allocs/op |
| **Number to Indian Words (Legal Cheque)**| `BenchmarkInWords` | ~530 ns/op | 400 B/op | 13 allocs/op |
| **Number to Indian Words (Pure Words)** | `BenchmarkNumberToIndianWords` | ~292 ns/op | 240 B/op | 8 allocs/op |

---

## Statutory Standards & Specifications

| Module | Governing Body | Statutory Standard / Reference |
| :--- | :--- | :--- |
| **Aadhaar** | UIDAI | Verhoeff Dihedral Group $D_5$ Checksum Algorithm, UIDAI Masking Regulations |
| **GSTIN** | GSTN / CBIC | ISO/IEC 7064:2003 Mod 36,36 Checksum, CGST Rules 2017 |
| **PAN** | Income Tax Dept (CBDT) | Section 139A of Income Tax Act 1961, Rule 114 of Income Tax Rules |
| **IFSC / MICR** | Reserve Bank of India (RBI) | RBI National Clearing Cell, RTGS / NEFT Procedural Guidelines |
| **UPI** | NPCI | Unified Payments Interface (UPI) Merchant Specifications & QR Intent Guidelines |
| **Mobile** | DoT (Telecom) | National Numbering Plan (NNP) & ITU-T E.164 Recommendation |
| **Financial Year / Tax** | CBDT / MoF | Section 2(9), Section 208/211 of Income Tax Act 1961 |
| **Receivables Aging** | MCA | Companies Act 2013, Schedule III Division I & II |

---

## 🤖 AI Agent Skills & Multi-Model Context Routing

`go-fintech-india` includes vendor-neutral **Agent Skills (`SKILL.md`)**, a root **[`AGENTS.md`](AGENTS.md)** router, and an AI discovery index (**[`llms.txt`](llms.txt)** / **[`https://abeta-dev.github.io/go-fintech-india/llms.txt`](https://abeta-dev.github.io/go-fintech-india/llms.txt)**) for any LLM coding agent (Antigravity, Gemini CLI, Claude Code, OpenAI Codex, Cursor, Windsurf):

| Skill | Path | Covered Capabilities |
| :--- | :--- | :--- |
| **`go-fintech-india` (Umbrella)** | [`skills/go-fintech-india/SKILL.md`](skills/go-fintech-india/SKILL.md) | 479-symbol catalog router across 31 domain files, zero-dependency invariants, and truth gates |
| **`go-fintech-india-money-tax`** | [`skills/go-fintech-india-money-tax/SKILL.md`](skills/go-fintech-india-money-tax/SKILL.md) | Exact `int64` paise `Money`, `FlexPaise` exact integer-paise JSON rupee unmarshaler, `Split`, overflow-safe `Allocate`, GST tax-split & stateless/inclusive helpers (`CalculateGST`, `CalculateGSTByState`, `CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusive`, `CalculateGSTFromInclusiveByState`, `GSTSlab025`, `GSTSlab3`), statutory & stateless TDS (`CalculateBaseTDS`, `CalculateTDS`, `CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`, `TDSThresholdInput`, `TDSThreshold`, `TDSRateBps`, Section `194I` monthly aggregate, Section `194R`, ITA 2025 Section `393(1)`), ITA 1961/2025 concordance (`ResolveTaxReference`, `ActiveTaxAct`), Section 80G/133 cash donation validator (`EvaluateDonation80G`), treasury cash runway & cashflow projections (`CalculateCashRunway`, `ProjectCashflow`), Lakh/Crore `FormatINR`/`AppendINR`, `ParseINRExact`/`ErrSubPaisa`, `InWords`, `FinancialYear` (`BoundsUTCIST`), `AdvanceTaxDueDates`, `AgingReport` (`AddInvoiceChecked`), EPF/ESIC/Form 24Q/Gratuity/Challan (`CalculateEPFWithOptions`, `CalculateESICWithOptions`, `CalculateTDS24Q`, `CalculateGratuity`, `StatutoryChallanDueDate`, `CalculateTDS201Interest`), and Tally Prime XML |
| **`go-fintech-india-kyc-statutory`** | [`skills/go-fintech-india-kyc-statutory/SKILL.md`](skills/go-fintech-india-kyc-statutory/SKILL.md) | `ScanText`/`RedactText` bulk Indian PII airlock, `ValidateGSTIN` (mod-36) & `StateCodeFromAbbrev`, `ValidatePAN`, `ValidateAadhaar` (Verhoeff D5 & `MaskAadhaar`), `ValidateIFSC` + `NewOfflineIFSCResolver`, `ValidateMICR`, `ValidateMobile`, `ValidateBankAccount` |
| **`go-fintech-india-payments-upi`** | [`skills/go-fintech-india-payments-upi/SKILL.md`](skills/go-fintech-india-payments-upi/SKILL.md) | `ValidateUPI`, `IsKnownPSPHandle`, `GenerateUPIURI`/`ParseUPIURI`, constant-time Razorpay/Cashfree (`ValidateCashfreeWebhookAt`)/PhonePe webhook verifiers, and opt-in `RazorpayAdapter`, `CashfreeAdapter`, and `GatewayRegistry` |

---

## 🌐 Abeta Go Ecosystem

`go-fintech-india` is part of the Abeta open-source Go engineering ecosystem:

| Repository | Role | Live Documentation Portal | Go Reference |
| :--- | :--- | :--- | :--- |
| **[`github.com/abeta-dev/go-libs`](https://github.com/abeta-dev/go-libs)** | 50 foundational Go packages (v0.10.0): HTTP compression (`compress` Brotli/Gzip), Gin middleware (`ginmw`), resilience (`retry`, `circuitbreaker`, `ratelimit`), caching, `pgxpool` DB helpers, RBAC/JWKS security, OpenTelemetry, and generic utilities | [abeta-dev.github.io/go-libs](https://abeta-dev.github.io/go-libs/) | [pkg.go.dev/github.com/abeta-dev/go-libs](https://pkg.go.dev/github.com/abeta-dev/go-libs) |
| **[`github.com/abeta-dev/go-fintech-india`](https://github.com/abeta-dev/go-fintech-india)** | Zero-dependency Indian FinTech primitives (v0.18.0): exact `int64` paise math & `FlexPaise` JSON, overflow-safe GST tax-split & inclusive extraction (`CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CGST + SGST` vs `IGST`), stateless base TDS & FY thresholds (`CalculateBaseTDS`, `194C`/`194J`/`194H`/`194I`/`194R`/`194Q`/`194O` + ITA 2025 Sec `393(1)` + `206AA`/`397(2)`), ITA 1961/2025 concordance (`ResolveTaxReference`), Section 80G/133 donation cap (`EvaluateDonation80G`), treasury cash runway & cashflow projections (`CalculateCashRunway`, `ProjectCashflow`), EPF/ESIC/Form 24Q/Gratuity/Challan payroll compliance & Tally XML, bulk Indian PII scanner/redactor (`ScanText`/`RedactText`), GSTIN Mod-36, PAN, Aadhaar Verhoeff D5, IFSC/MICR, NPCI UPI URIs, Razorpay/Cashfree/PhonePe webhooks & opt-in gateway adapters, and Indian FY/Advance Tax calendars | [abeta-dev.github.io/go-fintech-india](https://abeta-dev.github.io/go-fintech-india/) | [pkg.go.dev/github.com/abeta-dev/go-fintech-india](https://pkg.go.dev/github.com/abeta-dev/go-fintech-india) |
| **[`github.com/abeta-dev/go-app-kit`](https://github.com/abeta-dev/go-app-kit)** | Enterprise SaaS application building blocks (v0.9.3): transactional outbox, tamper-evident audit logging, multi-channel notifications, CSV/JSON streaming export, and PDF generation | [abeta-dev.github.io/go-app-kit](https://abeta-dev.github.io/go-app-kit/) | [pkg.go.dev/github.com/abeta-dev/go-app-kit](https://pkg.go.dev/github.com/abeta-dev/go-app-kit) |
| **[`github.com/abeta-dev/cloud-native-observability`](https://github.com/abeta-dev/cloud-native-observability)** | Production LGTM observability stack (v0.5.1): Loki, Grafana, Tempo, Mimir, OpenTelemetry Collector, SRE SLO alerting rules, and GitOps Terraform blueprints | [abeta-dev.github.io/cloud-native-observability](https://abeta-dev.github.io/cloud-native-observability/) | [github.com/abeta-dev/cloud-native-observability](https://github.com/abeta-dev/cloud-native-observability) |

---

## License

MIT License. Copyright (c) 2026 Abeta. See [LICENSE](LICENSE) for details.
