---
name: go-fintech-india-money-tax
description: Exact integer-paise Money arithmetic, FlexPaise exact-paise JSON rupee unmarshaler, overflow-safe GST tax-split & inclusive extraction/state-split (CalculateGSTAmount, CalculateTaxableFromInclusive, CalculateGSTFromInclusiveByState, CalculateGSTFromInclusive, GSTSlab025, GSTSlab3, CGST + SGST vs IGST), stateless base TDS & FY/monthly-aggregate statutory TDS calculator (CalculateBaseTDS, CalculateTDSWithThreshold, CalculateTDSWithAggregates, TDSThresholdInput, 194C-194R, Section 194I monthly rent aggregate, Finance Act 2025, ITA 2025 Section 393(1), Section 206AA/397(2)), ITA 1961/2025 statutory section & form concordance, Section 80G/133 cash donation ceiling validator, exact-paise cash runway & multi-FY cashflow projections, Indian Lakh/Crore formatting, Rupee amount-in-words, Indian Financial Year (FY) & Advance Tax calendars, AR/AP invoice aging, EPF/ESIC/Form 24Q/Gratuity/Challan payroll compliance, and Tally Prime XML vouchers using github.com/abeta-dev/go-fintech-india (v0.17.0).
---

# `go-fintech-india-money-tax` Subskill (`v0.17.0`)

Import: `fintech "github.com/abeta-dev/go-fintech-india"`

## 1. Exact Paise `Money` & `FlexPaise` JSON Construction (`money.go`, `flex_paise.go`, `currency.go`)

Always prefer exact integer paise or decimal string constructors over floating-point inputs:

```go
// Preferred exact constructors:
m1 := fintech.NewMoney(125050)              // ₹1,250.50 (125,050 paise)
m2 := fintech.NewMoneyFromRupees(1250)      // ₹1,250.00 (125,000 paise)
m3, err := fintech.ParseINR("₹1,25,050.75") // Parses Indian/Western commas & ₹ symbol; a third decimal rounds half away from zero
m4, err := fintech.ParseINRExact("1.005")  // errors.Is(err, fintech.ErrSubPaisa): more than two decimal digits (even "1.000") is rejected, not rounded

total := m1.Add(m2) // Wrapping int64 arithmetic (also: Sub, Mul, Abs, Negate); use AddChecked/SubChecked/MulChecked/NewMoneyFromRupeesChecked (ErrMoneyOverflow) for untrusted amounts

// Exact integer-paise JSON rupee decoding for gateways emitting numbers (499.95, 500) OR strings ("499.95", "12.5") without float64:
var payload struct {
	OrderAmount fintech.FlexPaise `json:"order_amount"`
}
_ = json.Unmarshal([]byte(`{"order_amount":499.95}`), &payload) // payload.OrderAmount.Paise() == 49995, .Money() == NewMoney(49995)
```

### Penny-Exact `Split` & `Allocate` (Zero Lost Paise)
When splitting an invoice across installments or allocating tax/discounts by ratios, use `Split(n)` or `Allocate(weights...)` (Hare-Niemeyer largest remainder method) so remainder paise are distributed deterministically (`sum(parts) == original`):

```go
// Split ₹100.00 across 3 equal installments -> [33.34, 33.33, 33.33]
parts, err := fintech.NewMoneyFromRupees(100).Split(3)

// Allocate ₹1,000.00 across 50:30:20 ratio (variadic int weights)
alloc, err := fintech.NewMoneyFromRupees(1000).Allocate(50, 30, 20)
```

### Overflow-Safe GST Tax-Split & Stateless Helpers (`gst_tax.go`) & Statutory / Base TDS (`tds.go`)
```go
// 1. Stateless GST & CGST Rule 35 inclusive extraction / state-split (0 allocs/op, zero ±1 paisa drift)
// Standard slabs include GSTSlab0 (0%), GSTSlab025 (0.25%), GSTSlab3 (3%), GSTSlab5 (5%), GSTSlab12 (12% legacy), GSTSlab18 (18%), GSTSlab28 (28% legacy), GSTSlab40 (40% GST 2.0 w.e.f. 22 Sep 2025).
// RoundToNearestRupee(m) applies CGST Section 170 whole-rupee half-up rounding across [math.MinInt64, math.MaxInt64].
gstTax, err := fintech.CalculateGSTAmount(fintech.NewMoneyFromRupees(10000), fintech.GSTSlab18) // ₹1,800.00
taxable, gstPart, err := fintech.CalculateTaxableFromInclusive(fintech.NewMoneyFromRupees(11800), fintech.GSTSlab18) // ₹10,000.00 + ₹1,800.00
inclByState, err := fintech.CalculateGSTFromInclusiveByState(fintech.NewMoneyFromRupees(100), fintech.GSTSlab18, "29", "29") // Taxable ₹84.74, CGST ₹7.63, SGST ₹7.63
inclByGSTIN, err := fintech.CalculateGSTFromInclusive(fintech.NewMoneyFromRupees(10300), fintech.GSTSlab3, "29AACCG0527D1Z0", "27AACCG0527D1Z4") // IGST ₹300.00

// 2. Intra-State (CGST + SGST with zero paise drift) vs Inter-State (IGST) by GSTIN or 2-digit State Code
gst, err := fintech.CalculateGST(
	fintech.NewMoneyFromRupees(10000),
	fintech.GSTSlab18, // 1800 bps (18%)
	"29AACCG0527D1Z0", // Seller: Karnataka (29)
	"27AACCG0527D1Z4", // Buyer: Maharashtra (27) -> SupplyInterState (IGST)
)
// Or by 2-digit state codes directly (returns ErrGSTAmountOverflow if TaxableAmount + TotalTax > math.MaxInt64):
byState, err := fintech.CalculateGSTByState(fintech.NewMoneyFromRupees(10000), fintech.GSTSlab18, "29", "29")

// 3. Stateless Base TDS (no synthetic PAN; composable with TDSRateBps or Section 197 LDC rates)
rateBps, err := fintech.TDSRateBps(fintech.TDSSection194JProfessional)
baseTDS, err := fintech.CalculateBaseTDS(fintech.NewMoneyFromRupees(50000), rateBps) // ₹5,000.00

// 4. Statutory TDS Deduction & FY-Aware Thresholds (194A-194R, Finance Act 2025, ITA 2025 Sec 393(1), Sec 206AA/397(2))
// Note: Section 194C Challan ITNS 281N / TRACES codes are 393(1)-1023 (Ind/HUF, 1%) and 393(1)-1024 (Others, 2%);
// Section 194A requires explicit sub-qualifiers: 194A(BANK_SENIOR) 1020, 194A(BANK) 1021, 194A(OTHER) 1022 (bare 194A fails closed).
tds, err := fintech.CalculateTDS(
	fintech.NewMoneyFromRupees(50000),
	fintech.TDSSection194JProfessional, // 1000 bps (10%), or 2000 bps (20%) if PAN invalid (500 bps / 5% for 194O/194Q)
	"ABCPE1234F",
)
// FY-aware threshold evaluation (194J ₹50k FY25+, 194I ₹50k/mo FY25+, 194R ₹20k, 194Q excess-only >₹50L, 194O Ind/HUF ₹5L):
fy26 := fintech.FinancialYear{Year: 2026}
rule, err := fintech.TDSThreshold(fintech.TDSSection194RBenefit, fy26) // Code: "393(1)-1033"
// Zero-alloc date-aware payment code (never hand-code 393(1)-xxxx; derive kind from PAN via DeducteeKindFromPAN; use TDSPaymentCodeIST for UTC server timestamps):
kind, err := fintech.DeducteeKindFromPAN("ABCPE1234F") // DeducteeKindIndividualHUF
res, err := fintech.TDSPaymentCode("194C", kind, time.Now()) // res.PaymentCode, res.ChallanCode, res.Citation (zero time fails closed with ErrInvalidDate; conflicting 194C_IND/194C_OTH kind fails closed with ErrConflictingDeducteeKind)
withThreshold, err := fintech.CalculateTDSWithThreshold(
	fintech.NewMoneyFromRupees(25000),
	fintech.NewMoney(0),
	fintech.TDSSection194RBenefit,
	"ABCPE1234F",
	fy26,
)
// Section 194I FY 2025-26+ split monthly rent (₹30,000 + ₹30,000 crossing ₹50,000/month triggers full-month catch-up; NetPayable = Gross - TDS):
rentSplit, err := fintech.CalculateTDSWithAggregates(fintech.TDSThresholdInput{
	Gross:           fintech.NewMoneyFromRupees(30000),
	PriorMonthTotal: fintech.NewMoneyFromRupees(30000),
	Section:         fintech.TDSSection194ILandBuilding,
	DeducteePAN:     "ABCCE1234F",
	FinancialYear:   fy26,
})
_, _, _, _, _, _, _, _, _, _ = gstTax, taxable, gstPart, inclByState, inclByGSTIN, baseTDS, rule, res, tds, rentSplit
_ = withThreshold
```

## 2. Indian Numbering System (`12,34,567.89`) & Amount in Words (`currency.go`, `words.go`)

- **`fintech.FormatINR(m.Paise())` / `fintech.FormatINRSymbol(m.Paise())`**: Formats using the Indian `3-2-2` digit grouping (`12,34,567.89` / `₹12,34,567.89`).
- **`fintech.AppendINR(dst, paise)` / `fintech.AppendINRSymbol(dst, paise)`**: Zero-allocation `[]byte` formatter for high-throughput CSV/JSON/PDF export loops.
- **`fintech.InWords(m)` / `fintech.NumberToIndianWords(n)`**: Produces statutory Indian banking & invoice wording:
  - `fintech.InWords(fintech.NewMoney(12500050))` → `"Rupees One Lakh Twenty-Five Thousand and Fifty Paise Only"`

## 3. Indian Financial Year (`April 1 – March 31`) & Advance Tax (`fy.go`)

```go
fy := fintech.FYFromDate(time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC))
// fy.Label() == "FY 2026-27"
// fy.AssessmentYear() == "AY 2027-28"

startUTC, endUTC := fy.BoundsUTCIST()
// Half-open [2026-03-31 18:30:00 UTC, 2027-03-31 18:30:00 UTC) for DB range filters
// (created_at >= startUTC && created_at < endUTC), aligned with FYFromDateIST (0 allocs/op;
// fails closed with zero UTC timestamps outside [1, 9998])

q := fy.Quarter(time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC))
// q == 1 (Q1: Apr–Jun, Q2: Jul–Sep, Q3: Oct–Dec, Q4: Jan–Mar)

dueDates := fy.AdvanceTaxDueDates()
// Returns statutory 15-Jun (15%), 15-Sep (45%), 15-Dec (75%), 15-Mar (100%) schedules
```

## 4. MCA Schedule III Trade Receivables Aging (`aging.go`)

Use `fintech.NewAgingReport(asOfDate)` and `fintech.CategorizeAging(dueDate, asOfDate)` to classify open invoices into statutory MCA Schedule III buckets (`Bucket0To30`, `Bucket31To60`, `Bucket61To90`, `Bucket91To180`, `BucketAbove180`):

```go
report := fintech.NewAgingReport(asOfDate)
report.AddInvoice("INV-001", dueDate, fintech.NewMoneyFromRupees(25000)) // bucket and total wrap on int64 overflow
if err := report.AddInvoiceChecked("INV-002", dueDate, untrusted); err != nil {
	// errors.Is(err, fintech.ErrMoneyOverflow); the report is left unchanged
}
bucketTotal := report.BucketAmount(fintech.Bucket31To60)
```

## 5. Statutory Payroll (EPF/ESIC, Form 24Q TDS, Gratuity, Challans) & Tally Prime XML (`payroll_epf_esic.go`, `payroll_tds24q.go`, `gratuity.go`, `challan.go`, `tally_xml.go`)

- **EPF/EPS/EDLI & ESIC**: `fintech.CalculateEPF(basicMoney)`, `fintech.CalculateEPFWithOptions(wages, opts)` (s.2(b) wages excluding HRA/StatutoryBonus, optional ₹15k cap, 0.50% EDLI/Admin, post-2014 EPS exclusion), `fintech.CalculateESIC(grossMoney)` & `fintech.CalculateESICWithOptions(grossMoney, opts)` (Reg 31A next-higher-rupee rounding, ₹25k PwD ceiling, active contribution period), `fintech.RenderEPFECR(rows)`, and CWE-1236 hardened `fintech.WriteESICCSV(dst, rows)` / `fintech.RenderESICCSV(rows)`.
- **Form 24Q Salary TDS**: `fintech.CalculateTDS24Q(in)` (New & Old regimes, age brackets, non-annualized one-time bonuses, surcharge + exact marginal relief, YTD projection, Section 206AA 20% floor), `fintech.CalculateMonthlyTDS24Q(monthlyGrossMoney)`, and CWE-1236 hardened `fintech.WriteTDS24QCSV(dst, rows)` / `fintech.RenderTDS24QCSV(rows)`.
- **Statutory Gratuity & Challan Interest**: `fintech.CalculateGratuity(in)` (`(basicDA*15*countedYears + 13) / 26`, s.2A(2) 240/190d, s.4(2) >6m rounding, death/disablement waiver, 1-year fixed-term vesting), `fintech.StatutoryChallanDueDate(kind, year, month)`, `fintech.CalculateSimpleAnnualInterest(principal, annualRateBps, daysLate)`, `fintech.CalculateTDS201Interest(tax, deductionDate, dueDate, paymentDate)`, and `fintech.CalculateTDS201InterestRule119A(tax, deductionDate, dueDate, paymentDate)` (Rule 119A(c) ₹100 truncation).
- **Tally Prime XML**: `fintech.WriteTallyVouchersXML(dst, companyName, vouchers)` / `fintech.RenderTallyVouchersXML(companyName, vouchers)` enforcing exact double-entry debit/credit balance in integer `Money` paise across `Receipt`, `Payment`, `Journal`, `Contra`, `Sales`, `Purchase`, `Credit Note`, and `Debit Note`.

## 6. ITA 1961 ↔ ITA 2025 Concordance, Section 80G/133 Donations & Cash Runway (`taxref.go`, `donation80g.go`, `runway.go`)

- **Statutory Concordance (`taxref.go`, `0 allocs/op`)**: Use `fintech.ActiveTaxAct(asOf)`, `fintech.ActiveTaxActIST(asOf)`, `fintech.ResolveTaxReference(key, asOf)`, and `fintech.ListTaxReferences()` to resolve 16 direct-tax sections and forms (including `TaxRefTDS194A`) across the 1 April 2026 transition (`TaxAct1961` vs `TaxAct2025`, e.g., `Section 393 (194C of the 1961 Act)`, `Section 133 (80G of the 1961 Act)`, `Form 140 (Form 26Q)`, `Form 114 (Form 10BE)`).
- **Section 80G / Section 133 Donation Cap (`donation80g.go`, `0 allocs/op`)**: Use `fintech.IsCashDonationOver80GCap(mode, amount)` and `fintech.EvaluateDonation80G(in)` to enforce the `CashDonation80GLimit` (₹2,000.00 / `200,000` paise) statutory cash ceiling, validate optional donor PAN via `ValidatePAN`, compute overflow-safe 50%/100% deductions, and resolve date-aware certificate/statement form labels (`Form 10BE` vs `Form 114`, `Form 10BD` vs `Form 113`).
- **Treasury Cash Runway & Cashflow Projections (`runway.go`)**: Use `fintech.CalculateCashRunway(in)` (exact `int64` paise burn, `RunwayMonthsHundredths` + `RunwayMonths()`, 30-day banking-month `RunwayDays`, UTC `DepletionDate`, `SelfSustaining`) and `fintech.ProjectCashflow(in)` (1–10 year Indian `FinancialYear` revenue/cost/surplus/fixed-cost-ratio bps compounding with overflow guards).
