// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"unicode"
)

const (
	// EPFWageCeilingPaise is the statutory monthly wage ceiling for EPF/EPS (₹15,000 = 1,500,000 paise).
	EPFWageCeilingPaise int64 = 15_000 * 100
	// EPSMonthlyCapPaise is the maximum monthly Employer EPS contribution (₹1,250 = 125,000 paise).
	EPSMonthlyCapPaise int64 = 1_250 * 100
	// ESICWageCeilingPaise is the statutory monthly gross wage ceiling for ESIC eligibility (₹21,000 = 2,100,000 paise).
	ESICWageCeilingPaise int64 = 21_000 * 100
	// ESICPwDWageCeilingPaise is the statutory monthly gross wage ceiling for Persons with Disabilities under ESIC (₹25,000 = 2,500,000 paise).
	ESICPwDWageCeilingPaise int64 = 25_000 * 100
	// EPFEDLIRateBps is the statutory employer Employees' Deposit-Linked Insurance (EDLI) rate in basis points (0.50% = 50 bps).
	EPFEDLIRateBps int64 = 50
	// EPFAdminChargeRateBps is the statutory employer EPF Account-2 administrative charge rate in basis points (0.50% = 50 bps).
	EPFAdminChargeRateBps int64 = 50

	epfEmployeeRateBps      int64 = 1200 // 12.00%
	epfEmployerTotalRateBps int64 = 1200 // 12.00%
	epsEmployerRateBps      int64 = 833  // 8.33%
	esicEmployeeRateBps     int64 = 75   // 0.75%
	esicEmployerRateBps     int64 = 325  // 3.25%
	epfECRDelimiter               = "#~#"
)

// EPFWagesInput specifies monthly wage components under Section 2(b) of the
// Employees' Provident Funds & Miscellaneous Provisions Act, 1952.
// BasicPlusDA, RetainingAllowance, and SpecialAllowances are included in
// contributory EPF wages; StatutoryBonus and HRA are explicitly excluded.
type EPFWagesInput struct {
	BasicPlusDA        Money
	RetainingAllowance Money
	SpecialAllowances  Money
	StatutoryBonus     Money
	HRA                Money
}

// EPFOptions configures statutory EPF, EPS, EDLI, and administrative charge rules.
type EPFOptions struct {
	// CapAtWageCeiling caps contributory EPF wages at EPFWageCeilingPaise (₹15,000/month).
	CapAtWageCeiling bool
	// IncludeEDLIAndAdmin includes employer EDLI (0.50% capped at ₹15,000 wages) and
	// EPF Account-2 administrative charges (0.50% of EPF wages) in TotalEmployerCost.
	IncludeEDLIAndAdmin bool
	// ExcludeEPSPost2014High applies G.S.R. 609(E) (effective 1 Sep 2014): new EPF entrants
	// with contributory EPF wages above ₹15,000 are excluded from EPS, directing the full
	// 12% employer contribution into EmployerEPFDiff (EPF Account 1).
	ExcludeEPSPost2014High bool
}

// EPFBreakdown holds the deterministic integer-paise Employee Provident Fund (EPF),
// Employee Pension Scheme (EPS), EDLI, and administrative charge breakdown.
type EPFBreakdown struct {
	BasicSalary          Money
	EPFWages             Money
	EPSWages             Money
	EmployeeEPF          Money
	EmployerEPS          Money
	EmployerEPFDiff      Money
	TotalEmployer        Money
	EmployerEDLI         Money
	EmployerAdminCharges Money
	TotalEmployerCost    Money
	TotalContribution    Money
	AboveWageCeiling     bool
}

// ESICOptions configures statutory ESIC eligibility rules under the ESI Act, 1948.
type ESICOptions struct {
	// IsPersonWithDisability raises the monthly gross wage ceiling from ₹21,000
	// (ESICWageCeilingPaise) to ₹25,000 (ESICPwDWageCeilingPaise).
	IsPersonWithDisability bool
	// ActiveContributionPeriod preserves ESIC coverage through the end of the current
	// 6-month contribution period (Apr–Sep or Oct–Mar) even if gross wages cross the ceiling.
	ActiveContributionPeriod bool
}

// ESICBreakdown holds the deterministic integer-paise Employees' State Insurance (ESIC)
// eligibility status and contribution breakdown.
type ESICBreakdown struct {
	GrossSalary          Money
	Eligible             bool
	EmployeeContribution Money
	EmployerContribution Money
	TotalContribution    Money
}

// PayrollStatutoryRow represents an employee's monthly wage record for EPFO ECR
// and ESIC monthly return generation.
type PayrollStatutoryRow struct {
	UAN            string
	ESICNumber     string
	EmployeeName   string
	GrossSalary    Money
	BasicSalary    Money
	NCPDays        int
	RefundAdvances int64
}

func roundToNearestRupeePaise(paise int64) int64 {
	if paise <= 0 {
		return 0
	}
	q, r := paise/100, paise%100
	if r >= 50 {
		q++
	}
	return q * 100
}

func ceilToNextRupeePaise(paise int64) int64 {
	if paise <= 0 {
		return 0
	}
	q, r := paise/100, paise%100
	if r > 0 {
		q++
	}
	return q * 100
}

// mulDivBpsCeil computes ceil(amount * rateBps / 10000) in exact signed int64
// arithmetic without overflowing for any amount in [0, math.MaxInt64] and rateBps in [0, 10000].
func mulDivBpsCeil(amount, rateBps int64) int64 {
	q, r := amount/10_000, amount%10_000
	return q*rateBps + (r*rateBps+9_999)/10_000
}

func isCSVLeadingControlOrSpace(r rune) bool {
	return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
}

func isCSVFormulaTrigger(b byte) bool {
	switch b {
	case '=', '+', '-', '@', '\t', '\r', '\n', '|', '%':
		return true
	default:
		return false
	}
}

func isPureFiniteNumber(s string) bool {
	if s == "" {
		return false
	}
	i := 0
	if s[0] == '-' {
		i = 1
		if i == len(s) {
			return false
		}
	}
	digitsBefore := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		digitsBefore++
		i++
	}
	if digitsBefore == 0 {
		return false
	}
	if i == len(s) {
		return true
	}
	if s[i] != '.' {
		return false
	}
	i++
	digitsAfter := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		digitsAfter++
		i++
	}
	return digitsAfter > 0 && i == len(s)
}

// sanitizeCSVCell neutralizes CWE-1236 CSV formula injection by stripping leading
// Unicode whitespace, control characters, and invisible format runes (unicode.IsSpace,
// unicode.IsControl, unicode.Cf) before checking spreadsheet formula triggers
// (=, +, -, @, \t, \r, \n, |, %). Pure finite numbers (^-?\d+(?:\.\d+)?$) without
// leading whitespace/control characters are preserved unquoted.
func sanitizeCSVCell(s string) string {
	if s == "" {
		return ""
	}
	stripped := strings.TrimLeftFunc(s, isCSVLeadingControlOrSpace)
	hadLeading := len(stripped) < len(s)
	if !hadLeading && isPureFiniteNumber(s) {
		return s
	}
	if isCSVFormulaTrigger(s[0]) || (stripped != "" && isCSVFormulaTrigger(stripped[0])) {
		return "'" + s
	}
	return strings.TrimSpace(stripped)
}

// CalculateEPFWithOptions computes monthly Employee (12%) and Employer (8.33% EPS capped
// at ₹1,250 plus residual EPF difference, plus optional 0.50% EDLI and 0.50% admin charges)
// contributions in exact integer paise rounded to the nearest rupee per EPFO ECR rules.
// Per Section 2(b) of the EPF Act, BasicPlusDA, RetainingAllowance, and SpecialAllowances
// are included while StatutoryBonus and HRA are explicitly excluded.
func CalculateEPFWithOptions(wages EPFWagesInput, opts EPFOptions) EPFBreakdown {
	rawEPFWagesPaise := max(0, wages.BasicPlusDA.Paise()) +
		max(0, wages.RetainingAllowance.Paise()) +
		max(0, wages.SpecialAllowances.Paise())
	if rawEPFWagesPaise <= 0 {
		return EPFBreakdown{}
	}

	aboveCeiling := rawEPFWagesPaise > EPFWageCeilingPaise
	epfWagesPaise := roundToNearestRupeePaise(rawEPFWagesPaise)
	if opts.CapAtWageCeiling && epfWagesPaise > EPFWageCeilingPaise {
		epfWagesPaise = EPFWageCeilingPaise
	}

	employeeEPFPaise := roundToNearestRupeePaise(mulDivBpsHalfUp(epfWagesPaise, epfEmployeeRateBps))
	totalEmployerPaise := roundToNearestRupeePaise(mulDivBpsHalfUp(epfWagesPaise, epfEmployerTotalRateBps))

	var (
		epsWagesPaise    int64
		employerEPSPaise int64
	)
	if !opts.ExcludeEPSPost2014High || !aboveCeiling {
		epsWagesPaise = min(epfWagesPaise, EPFWageCeilingPaise)
		employerEPSPaise = min(roundToNearestRupeePaise(mulDivBpsHalfUp(epsWagesPaise, epsEmployerRateBps)), EPSMonthlyCapPaise)
	}
	employerEPFDiffPaise := totalEmployerPaise - employerEPSPaise

	var (
		employerEDLIPaise  int64
		employerAdminPaise int64
	)
	if opts.IncludeEDLIAndAdmin {
		edliWagesPaise := min(epfWagesPaise, EPFWageCeilingPaise)
		employerEDLIPaise = roundToNearestRupeePaise(mulDivBpsHalfUp(edliWagesPaise, EPFEDLIRateBps))
		employerAdminPaise = roundToNearestRupeePaise(mulDivBpsHalfUp(epfWagesPaise, EPFAdminChargeRateBps))
	}

	totalEmployerCostPaise := totalEmployerPaise + employerEDLIPaise + employerAdminPaise

	return EPFBreakdown{
		BasicSalary:          NewMoney(rawEPFWagesPaise),
		EPFWages:             NewMoney(epfWagesPaise),
		EPSWages:             NewMoney(epsWagesPaise),
		EmployeeEPF:          NewMoney(employeeEPFPaise),
		EmployerEPS:          NewMoney(employerEPSPaise),
		EmployerEPFDiff:      NewMoney(employerEPFDiffPaise),
		TotalEmployer:        NewMoney(totalEmployerPaise),
		EmployerEDLI:         NewMoney(employerEDLIPaise),
		EmployerAdminCharges: NewMoney(employerAdminPaise),
		TotalEmployerCost:    NewMoney(totalEmployerCostPaise),
		TotalContribution:    NewMoney(employeeEPFPaise + totalEmployerPaise),
		AboveWageCeiling:     aboveCeiling,
	}
}

// CalculateEPF computes monthly Employee (12%) and Employer (8.33% EPS capped at ₹1,250,
// plus 3.67% / residual EPF difference) contributions in exact integer paise rounded to
// the nearest rupee per EPFO ECR rules.
func CalculateEPF(basicSalary Money) EPFBreakdown {
	return CalculateEPFWithOptions(EPFWagesInput{BasicPlusDA: basicSalary}, EPFOptions{})
}

// CalculateESICWithOptions computes monthly ESIC eligibility and Employee (0.75%) /
// Employer (3.25%) contributions in exact integer paise rounded up to the next higher
// whole rupee per ESI (General) Regulations Reg 31A / Section 39(5).
func CalculateESICWithOptions(grossSalary Money, opts ESICOptions) ESICBreakdown {
	grossPaise := grossSalary.Paise()
	if grossPaise <= 0 {
		return ESICBreakdown{}
	}
	ceiling := ESICWageCeilingPaise
	if opts.IsPersonWithDisability {
		ceiling = ESICPwDWageCeilingPaise
	}
	if !opts.ActiveContributionPeriod && grossPaise > ceiling {
		return ESICBreakdown{
			GrossSalary: grossSalary,
			Eligible:    false,
		}
	}

	employeePaise := ceilToNextRupeePaise(mulDivBpsCeil(grossPaise, esicEmployeeRateBps))
	employerPaise := ceilToNextRupeePaise(mulDivBpsCeil(grossPaise, esicEmployerRateBps))

	return ESICBreakdown{
		GrossSalary:          grossSalary,
		Eligible:             true,
		EmployeeContribution: NewMoney(employeePaise),
		EmployerContribution: NewMoney(employerPaise),
		TotalContribution:    NewMoney(employeePaise + employerPaise),
	}
}

// CalculateESIC computes monthly ESIC eligibility (gross salary <= ₹21,000) and
// Employee (0.75%) / Employer (3.25%) contributions in exact integer paise rounded up
// to the next higher whole rupee per ESI (General) Regulations Reg 31A / Section 39(5).
func CalculateESIC(grossSalary Money) ESICBreakdown {
	return CalculateESICWithOptions(grossSalary, ESICOptions{})
}

func sanitizeECRField(s string) string {
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	cleaned = strings.ReplaceAll(cleaned, epfECRDelimiter, " ")
	return strings.TrimSpace(cleaned)
}

// RenderEPFECR formats employee payroll rows into the EPFO Unified Portal
// Electronic Challan cum Return (ECR) `#~#`-delimited text format.
func RenderEPFECR(rows []PayrollStatutoryRow) string {
	if len(rows) == 0 {
		return ""
	}

	var b strings.Builder
	for i, row := range rows {
		if i > 0 {
			b.WriteByte('\n')
		}
		epf := CalculateEPF(row.BasicSalary)
		grossPaise := max(0, row.GrossSalary.Paise())
		grossRupees := max(roundToNearestRupeePaise(grossPaise)/100, epf.EPFWages.Rupees())
		ncpDays := max(0, row.NCPDays)
		refund := max(0, row.RefundAdvances)

		fields := []string{
			sanitizeECRField(row.UAN),
			sanitizeECRField(row.EmployeeName),
			strconv.FormatInt(grossRupees, 10),
			strconv.FormatInt(epf.EPFWages.Rupees(), 10),
			strconv.FormatInt(epf.EPSWages.Rupees(), 10),
			strconv.FormatInt(epf.EPSWages.Rupees(), 10), // EDLI wages share the ₹15,000 ceiling
			strconv.FormatInt(epf.EmployeeEPF.Rupees(), 10),
			strconv.FormatInt(epf.EmployerEPS.Rupees(), 10),
			strconv.FormatInt(epf.EmployerEPFDiff.Rupees(), 10),
			strconv.Itoa(ncpDays),
			strconv.FormatInt(refund, 10),
		}
		b.WriteString(strings.Join(fields, epfECRDelimiter))
	}
	return b.String()
}

// WriteESICCSV writes an RFC 4180 CSV for ESIC-eligible employees
// (monthly gross salary <= ₹21,000) to dst, neutralizing CWE-1236
// spreadsheet formula injection across all string cells.
func WriteESICCSV(dst io.Writer, rows []PayrollStatutoryRow) error {
	records := make([][]string, 0, len(rows)+1)
	records = append(records, []string{
		"IP Number",
		"Employee Name",
		"Gross Wages (INR)",
		"Employee Contribution (0.75%)",
		"Employer Contribution (3.25%)",
		"Total Contribution (INR)",
		"NCP Days",
	})

	for _, row := range rows {
		esic := CalculateESIC(row.GrossSalary)
		if !esic.Eligible {
			continue
		}
		records = append(records, []string{
			sanitizeCSVCell(row.ESICNumber),
			sanitizeCSVCell(row.EmployeeName),
			esic.GrossSalary.String(),
			esic.EmployeeContribution.String(),
			esic.EmployerContribution.String(),
			esic.TotalContribution.String(),
			strconv.Itoa(max(0, row.NCPDays)),
		})
	}

	return csv.NewWriter(dst).WriteAll(records)
}

// RenderESICCSV generates an RFC 4180 CSV byte slice for ESIC-eligible employees
// (monthly gross salary <= ₹21,000).
func RenderESICCSV(rows []PayrollStatutoryRow) ([]byte, error) {
	var buf bytes.Buffer
	err := WriteESICCSV(&buf, rows)
	return buf.Bytes(), err
}
