# Indian Statutory Payroll Compliance (`payroll_epf_esic.go`, `payroll_tds24q.go`)

Zero-dependency, deterministic integer-paise calculators and statutory return formatters for Indian monthly payroll compliance.

## EPF & EPS (`CalculateEPF`, `RenderEPFECR`)

Under the Employees' Provident Funds & Miscellaneous Provisions Act, 1952:

| Component | Statutory Rule | Constant / Rate |
| :--- | :--- | :--- |
| **Wage Ceiling (EPS / EDLI)** | ₹15,000 / month | `EPFWageCeilingPaise` (`1500000`) |
| **Employee EPF** | `12.00%` of Basic + DA wages | Rounded to nearest rupee per EPFO ECR |
| **Employer EPS** | `8.33%` of EPS wages (capped at `₹15,000`) | Capped at `EPSMonthlyCapPaise` (`125000` / ₹1,250) |
| **Employer EPF (Diff)** | `12.00%` Total Employer minus Employer EPS (`3.67%` within ceiling) | Zero-drift residual (`TotalEmployer - EmployerEPS`) |

### EPFO Unified Portal ECR Format (`RenderEPFECR`)

Produces `#~#`-delimited 11-column ECR lines:

```text
UAN#~#MemberName#~#GrossWages#~#EPFWages#~#EPSWages#~#EDLIWages#~#EPFContriRemitted#~#EPSContriRemitted#~#EPFEPSDiffRemitted#~#NCPDays#~#RefundOfAdvances
```

Fields are sanitized to strip embedded `#~#` delimiters and line breaks.

## ESIC (`CalculateESIC`, `WriteESICCSV`, `RenderESICCSV`)

Under the Employees' State Insurance Act, 1948:

| Component | Statutory Rule | Constant / Rate |
| :--- | :--- | :--- |
| **Monthly Gross Wage Ceiling** | Eligible when `0 < gross <= ₹21,000` | `ESICWageCeilingPaise` (`2100000`) |
| **Employee Contribution** | `0.75%` of monthly gross wages | Exact integer-paise rounding |
| **Employer Contribution** | `3.25%` of monthly gross wages | Exact integer-paise rounding |

`WriteESICCSV` streams and `RenderESICCSV` returns an RFC 4180 CSV containing ESIC-eligible rows (`Eligible == true`).

## Example

```go
epf := fintechin.CalculateEPF(fintechin.NewMoneyFromRupees(15000))
// epf.EmployeeEPF.Rupees() == 1800
// epf.EmployerEPS.Rupees() == 1250
// epf.EmployerEPFDiff.Rupees() == 550

esic := fintechin.CalculateESIC(fintechin.NewMoneyFromRupees(18000))
// esic.Eligible == true
// esic.EmployeeContribution.String() == "135.00"
// esic.EmployerContribution.String() == "585.00"
```

## Salary TDS Form 24Q (`payroll_tds24q.go`)

Pure Indian New Tax Regime (FY 2025-26 / FY 2026-27) Section 192 salary TDS estimator:

| Rule / Slab | FY 2025-26 & FY 2026-27 New Tax Regime | Constant / Notes |
| :--- | :--- | :--- |
| **Standard Deduction** | ₹75,000 | `NewRegimeStandardDeductionPaise` (`7500000`) |
| **Section 87A Rebate** | Full rebate up to ₹12,00,000 taxable income | `NewRegimeRebate87ALimitPaise` (`120000000`) + marginal relief |
| **Progressive Slabs** | `0–4L: 0%`, `4–8L: 5%`, `8–12L: 10%`, `12–16L: 15%`, `16–20L: 20%`, `20–24L: 25%`, `>24L: 30%` | Exact integer-paise calculation |
| **Health & Education Cess** | `4%` on tax after rebate | `HealthEducationCessRateBps` (`400`) |
| **Monthly TDS** | `AnnualTax / 12` | Rounded to nearest paisa |

### Example (`CalculateMonthlyTDS24Q`, `WriteTDS24QCSV`, `RenderTDS24QCSV`)

```go
est := fintechin.CalculateMonthlyTDS24Q(fintechin.NewMoneyFromRupees(150000))
// est.TaxableIncome.Rupees() == 1725000
// est.AnnualTax.Rupees() == 150800
// est.MonthlyTDS.String() == "12566.67"
```
