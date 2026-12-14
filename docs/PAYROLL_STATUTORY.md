# Indian Statutory Payroll Compliance (`payroll_epf_esic.go`, `payroll_tds24q.go`, `gratuity.go`, `challan.go`)

Zero-dependency, deterministic integer-paise calculators and CWE-1236 hardened statutory return formatters for Indian monthly payroll compliance.

## EPF, EPS, EDLI & Admin Charges (`CalculateEPF`, `CalculateEPFWithOptions`, `RenderEPFECR`)

Under the Employees' Provident Funds & Miscellaneous Provisions Act, 1952 (including Section 2(b) and G.S.R. 609(E)):

| Component | Statutory Rule | Constant / Rate |
| :--- | :--- | :--- |
| **Wage Ceiling (EPS / EDLI)** | ₹15,000 / month | `EPFWageCeilingPaise` (`1500000`) |
| **Section 2(b) Wages (`EPFWagesInput`)** | Includes `BasicPlusDA`, `RetainingAllowance`, `SpecialAllowances`; explicitly excludes `StatutoryBonus` & `HRA` | `CalculateEPFWithOptions(wages, opts)` |
| **Employee EPF** | `12.00%` of EPF wages (optional ₹15,000 cap via `CapAtWageCeiling`) | Rounded to nearest rupee per EPFO ECR |
| **Employer EPS** | `8.33%` of EPS wages (capped at `₹1,250`, or `0` when `ExcludeEPSPost2014High` applies above ₹15,000) | `EPSMonthlyCapPaise` (`125000`) |
| **Employer EPF (Diff)** | `12.00%` Total Employer minus Employer EPS (`3.67%` within ceiling, or full `12%` when EPS excluded) | Zero-drift residual (`TotalEmployer - EmployerEPS`) |
| **Employer EDLI (Account 21)** | `0.50%` of EDLI wages (capped at `₹15,000`, max `₹75/mo`) when `IncludeEDLIAndAdmin` is enabled | `EPFEDLIRateBps` (`50`) |
| **Employer Admin (Account 2)** | `0.50%` of EPF wages when `IncludeEDLIAndAdmin` is enabled | `EPFAdminChargeRateBps` (`50`) |

### EPFO Unified Portal ECR Format (`RenderEPFECR`)

Produces `#~#`-delimited 11-column ECR lines:

```text
UAN#~#MemberName#~#GrossWages#~#EPFWages#~#EPSWages#~#EDLIWages#~#EPFContriRemitted#~#EPSContriRemitted#~#EPFEPSDiffRemitted#~#NCPDays#~#RefundOfAdvances
```

Fields are sanitized to strip embedded `#~#` delimiters and line breaks.

## ESIC (`CalculateESIC`, `CalculateESICWithOptions`, `WriteESICCSV`, `RenderESICCSV`)

Under the Employees' State Insurance Act, 1948 and ESI (General) Regulations, 1950 (Regulation 31A / Section 39(5)):

| Component | Statutory Rule | Constant / Rate |
| :--- | :--- | :--- |
| **Standard Monthly Ceiling** | Eligible when `0 < gross <= ₹21,000` | `ESICWageCeilingPaise` (`2100000`) |
| **PwD Monthly Ceiling** | Eligible when `0 < gross <= ₹25,000` (`IsPersonWithDisability: true`) | `ESICPwDWageCeilingPaise` (`2500000`) |
| **Active Contribution Period** | Preserves coverage through Apr–Sep / Oct–Mar when `ActiveContributionPeriod: true` | `ESICOptions` |
| **Employee Contribution** | `0.75%` of monthly gross wages | Rounded **up** to next higher whole rupee (Reg 31A) |
| **Employer Contribution** | `3.25%` of monthly gross wages | Rounded **up** to next higher whole rupee (Reg 31A) |

`WriteESICCSV` streams and `RenderESICCSV` returns an RFC 4180 CSV containing ESIC-eligible rows with CWE-1236 CSV formula injection sanitization (stripping leading Unicode whitespace, control characters, and invisible format runes) across all string cells.

## Salary TDS Form 24Q (`CalculateTDS24Q`, `CalculateMonthlyTDS24Q`, `WriteTDS24QCSV`, `RenderTDS24QCSV`)

Section 192 salary TDS estimator across both **New Tax Regime** (`TaxRegimeNew`, FY 2025-26 / FY 2026-27) and **Old Tax Regime** (`TaxRegimeOld`):

| Feature / Rule | New Tax Regime (`TaxRegimeNew`) | Old Tax Regime (`TaxRegimeOld`) |
| :--- | :--- | :--- |
| **Standard Deduction** | ₹75,000 (`NewRegimeStandardDeductionPaise`) | ₹50,000 (`OldRegimeStandardDeductionPaise`) |
| **Age Brackets (`AgeBracket`)** | Uniform slabs across ages | `AgeBelow60` (₹2.5L), `AgeSenior60` (₹3L), `AgeSuperSenior` (₹5L) |
| **Section 87A Rebate** | Full rebate up to ₹12,00,000 + marginal relief | Up to ₹12,500 (`OldRegimeRebate87AMaxPaise`) for taxable `<= ₹5,00,000` |
| **Surcharge + Marginal Relief** | `>50L: 10%`, `>1Cr: 15%`, `>2Cr: 25%` (capped at 25%) | `>50L: 10%`, `>1Cr: 15%`, `>2Cr: 25%`, `>5Cr: 37%` |
| **One-Time Bonus & YTD** | `OneTimeBonus` added once (never × 12); supports `GrossEarnedYTD`, `TaxAlreadyDeductedYTD`, `RemainingMonths` | Same |
| **Section 206AA Floor** | `20%` floor when `PAN` is empty or fails `ValidatePAN` (when taxable above basic exemption) | Same |
| **Health & Education Cess** | `4%` (`HealthEducationCessRateBps`) on tax + surcharge | Same |

`WriteTDS24QCSV` and `RenderTDS24QCSV` neutralize CWE-1236 formula injection across all string columns.

## Gratuity (`gratuity.go`: `CalculateGratuity`)

Computes exact integer-paise gratuity `(MonthlyBasicPlusDA * 15 * CountedYears + 13) / 26`:

- **Section 2A(2)**: `4 years + 240 days` (6-day week) or `4 years + 190 days` (`FiveDayWorkWeek: true`) deemed 5 years continuous service.
- **Section 4(2)**: Service remainder strictly exceeding 6 months rounds up to the next year using month-end-clamped calendar arithmetic (preventing Mar 31 / Aug 31 / Feb 29 date rollover).
- **Section 4(1) Proviso**: `DeathOrDisablement: true` waives the minimum service requirement.
- **Code on Social Security, 2020**: `FixedTerm: true` vests after 1 completed year.
- **Statutory Ceiling**: Defaults to `GratuityCeilingPaise` (`₹20,00,000`) with optional `Ceiling` override.

## Statutory Challan Due Dates & Interest (`challan.go`)

- **`StatutoryChallanDueDate(kind, wageYear, wageMonth)`**: Returns 15th of following month for `ChallanTypeEPF` / `ChallanTypeESIC`, and 7th of following month for `ChallanTypeTDS192` except March deductions which are due **April 30** under Rule 30(2).
- **`CalculateSimpleAnnualInterest(principal, annualRateBps, daysLate)`**: Overflow-free 365-day simple annual interest in exact paise (`EPFInterestRateAnnualBps = 1200`, `ESICInterestRateAnnualBps = 1200`).
- **`CalculateTDS201Interest(taxAmount, deductionDate, dueDate, paymentDate)`**: Section 201(1A)(ii) late-deposit interest at `1.50%` (`TDS201LateDepositMonthlyRateBps = 150`) per calendar month or part thereof from `deductionDate` through `paymentDate` (`0` if paid on/before `dueDate`).
