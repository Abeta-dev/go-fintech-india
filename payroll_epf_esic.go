// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"io"
	"strconv"
	"strings"
)

const (
	// EPFWageCeilingPaise is the statutory monthly wage ceiling for EPF/EPS (₹15,000 = 1,500,000 paise).
	EPFWageCeilingPaise int64 = 15_000 * 100
	// EPSMonthlyCapPaise is the maximum monthly Employer EPS contribution (₹1,250 = 125,000 paise).
	EPSMonthlyCapPaise int64 = 1_250 * 100
	// ESICWageCeilingPaise is the statutory monthly gross wage ceiling for ESIC eligibility (₹21,000 = 2,100,000 paise).
	ESICWageCeilingPaise int64 = 21_000 * 100

	epfEmployeeRateBps      int64 = 1200 // 12.00%
	epfEmployerTotalRateBps int64 = 1200 // 12.00%
	epsEmployerRateBps      int64 = 833  // 8.33%
	esicEmployeeRateBps     int64 = 75   // 0.75%
	esicEmployerRateBps     int64 = 325  // 3.25%
	epfECRDelimiter               = "#~#"
)

// EPFBreakdown holds the deterministic integer-paise Employee Provident Fund (EPF)
// and Employee Pension Scheme (EPS) contribution breakdown.
type EPFBreakdown struct {
	BasicSalary       Money
	EPFWages          Money
	EPSWages          Money
	EmployeeEPF       Money
	EmployerEPS       Money
	EmployerEPFDiff   Money
	TotalEmployer     Money
	TotalContribution Money
	AboveWageCeiling  bool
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
	return ((paise + 50) / 100) * 100
}

// CalculateEPF computes monthly Employee (12%) and Employer (8.33% EPS capped at ₹1,250,
// plus 3.67% / residual EPF difference) contributions in exact integer paise rounded to
// the nearest rupee per EPFO ECR rules.
func CalculateEPF(basicSalary Money) EPFBreakdown {
	basicPaise := basicSalary.Paise()
	if basicPaise <= 0 {
		return EPFBreakdown{}
	}

	epfWagesPaise := roundToNearestRupeePaise(basicPaise)
	aboveCeiling := basicPaise > EPFWageCeilingPaise
	epsWagesPaise := min(epfWagesPaise, EPFWageCeilingPaise)

	employeeEPFPaise := roundToNearestRupeePaise((epfWagesPaise*epfEmployeeRateBps + 5000) / 10000)
	totalEmployerPaise := roundToNearestRupeePaise((epfWagesPaise*epfEmployerTotalRateBps + 5000) / 10000)
	employerEPSPaise := min(roundToNearestRupeePaise((epsWagesPaise*epsEmployerRateBps+5000)/10000), EPSMonthlyCapPaise)
	employerEPFDiffPaise := totalEmployerPaise - employerEPSPaise

	return EPFBreakdown{
		BasicSalary:       basicSalary,
		EPFWages:          NewMoney(epfWagesPaise),
		EPSWages:          NewMoney(epsWagesPaise),
		EmployeeEPF:       NewMoney(employeeEPFPaise),
		EmployerEPS:       NewMoney(employerEPSPaise),
		EmployerEPFDiff:   NewMoney(employerEPFDiffPaise),
		TotalEmployer:     NewMoney(totalEmployerPaise),
		TotalContribution: NewMoney(employeeEPFPaise + totalEmployerPaise),
		AboveWageCeiling:  aboveCeiling,
	}
}

// CalculateESIC computes monthly ESIC eligibility (gross salary <= ₹21,000) and
// Employee (0.75%) / Employer (3.25%) contributions in exact integer paise.
func CalculateESIC(grossSalary Money) ESICBreakdown {
	grossPaise := grossSalary.Paise()
	if grossPaise <= 0 {
		return ESICBreakdown{}
	}
	if grossPaise > ESICWageCeilingPaise {
		return ESICBreakdown{
			GrossSalary: grossSalary,
			Eligible:    false,
		}
	}

	employeePaise := (grossPaise*esicEmployeeRateBps + 5000) / 10000
	employerPaise := (grossPaise*esicEmployerRateBps + 5000) / 10000

	return ESICBreakdown{
		GrossSalary:          grossSalary,
		Eligible:             true,
		EmployeeContribution: NewMoney(employeePaise),
		EmployerContribution: NewMoney(employerPaise),
		TotalContribution:    NewMoney(employeePaise + employerPaise),
	}
}

func sanitizeECRField(s string) string {
	cleaned := strings.ReplaceAll(s, epfECRDelimiter, " ")
	cleaned = strings.NewReplacer("\r", " ", "\n", " ").Replace(cleaned)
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
// (monthly gross salary <= ₹21,000) to dst.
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
			strings.TrimSpace(row.ESICNumber),
			strings.TrimSpace(row.EmployeeName),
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
