// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/csv"
	"io"
	"strings"
)

const (
	// NewRegimeStandardDeductionPaise is the salaried standard deduction under the New Tax Regime
	// for FY 2025-26 / FY 2026-27 (₹75,000 = 7,500,000 paise).
	NewRegimeStandardDeductionPaise int64 = 75_000 * 100
	// NewRegimeRebate87ALimitPaise is the Section 87A resident rebate taxable income threshold
	// under the New Tax Regime for FY 2025-26 / FY 2026-27 (₹12,00,000 = 120,000,000 paise).
	NewRegimeRebate87ALimitPaise int64 = 12_00_000 * 100
	// HealthEducationCessRateBps is the statutory 4% Health and Education Cess in basis points.
	HealthEducationCessRateBps int64 = 400
)

type taxSlab struct {
	upperPaise int64
	rateBps    int64
}

// Union Budget 2025/2026 New Tax Regime slabs (FY 2025-26 and FY 2026-27).
var newRegimeSlabs = []taxSlab{
	{upperPaise: 4_00_000 * 100, rateBps: 0},
	{upperPaise: 8_00_000 * 100, rateBps: 500},
	{upperPaise: 12_00_000 * 100, rateBps: 1000},
	{upperPaise: 16_00_000 * 100, rateBps: 1500},
	{upperPaise: 20_00_000 * 100, rateBps: 2000},
	{upperPaise: 24_00_000 * 100, rateBps: 2500},
}

const newRegimeTopSlabRateBps int64 = 3000

// TDS24QEstimate holds the annualized and monthly salary TDS breakdown under the
// Indian New Tax Regime (Section 192 / Form 24Q).
type TDS24QEstimate struct {
	MonthlyGross        Money
	AnnualGross         Money
	StandardDeduction   Money
	TaxableIncome       Money
	SlabTax             Money
	Rebate87A           Money
	MarginalRelief      Money
	TaxAfterRebate      Money
	HealthEducationCess Money
	AnnualTax           Money
	MonthlyTDS          Money
}

// TDS24QRow represents a single employee salary TDS line item for Form 24Q CSV export.
type TDS24QRow struct {
	PAN          string
	EmployeeName string
	SectionCode  string
	PaymentDate  string
	MonthlyGross Money
}

func computeNewRegimeSlabTaxPaise(taxablePaise int64) int64 {
	if taxablePaise <= 0 {
		return 0
	}

	var (
		totalTaxPaise int64
		prevUpper     int64
	)

	for _, slab := range newRegimeSlabs {
		if taxablePaise <= prevUpper {
			break
		}
		sliceUpper := min(taxablePaise, slab.upperPaise)
		sliceAmount := sliceUpper - prevUpper
		if sliceAmount > 0 && slab.rateBps > 0 {
			totalTaxPaise += (sliceAmount*slab.rateBps + 5000) / 10000
		}
		prevUpper = slab.upperPaise
	}

	if taxablePaise > prevUpper {
		excess := taxablePaise - prevUpper
		totalTaxPaise += (excess*newRegimeTopSlabRateBps + 5000) / 10000
	}

	return totalTaxPaise
}

// CalculateMonthlyTDS24Q estimates monthly salary TDS under Section 192 using the
// FY 2025-26 / FY 2026-27 New Tax Regime (₹75,000 standard deduction, Section 87A
// rebate up to ₹12,00,000 taxable income with marginal relief, and 4% Health & Education Cess).
func CalculateMonthlyTDS24Q(monthlyGross Money) TDS24QEstimate {
	monthlyPaise := monthlyGross.Paise()
	if monthlyPaise <= 0 {
		return TDS24QEstimate{}
	}

	annualGrossPaise := monthlyPaise * 12
	stdDeductionPaise := min(annualGrossPaise, NewRegimeStandardDeductionPaise)
	taxablePaise := annualGrossPaise - stdDeductionPaise

	slabTaxPaise := computeNewRegimeSlabTaxPaise(taxablePaise)

	var (
		rebate87APaise      int64
		marginalReliefPaise int64
	)
	taxAfterRebatePaise := slabTaxPaise

	if taxablePaise <= NewRegimeRebate87ALimitPaise {
		rebate87APaise = slabTaxPaise
		taxAfterRebatePaise = 0
	} else {
		excessOverLimit := taxablePaise - NewRegimeRebate87ALimitPaise
		if slabTaxPaise > excessOverLimit {
			marginalReliefPaise = slabTaxPaise - excessOverLimit
			taxAfterRebatePaise = excessOverLimit
		}
	}

	cessPaise := (taxAfterRebatePaise*HealthEducationCessRateBps + 5000) / 10000
	annualTaxPaise := taxAfterRebatePaise + cessPaise
	monthlyTDSPaise := (annualTaxPaise + 6) / 12

	return TDS24QEstimate{
		MonthlyGross:        monthlyGross,
		AnnualGross:         NewMoney(annualGrossPaise),
		StandardDeduction:   NewMoney(stdDeductionPaise),
		TaxableIncome:       NewMoney(taxablePaise),
		SlabTax:             NewMoney(slabTaxPaise),
		Rebate87A:           NewMoney(rebate87APaise),
		MarginalRelief:      NewMoney(marginalReliefPaise),
		TaxAfterRebate:      NewMoney(taxAfterRebatePaise),
		HealthEducationCess: NewMoney(cessPaise),
		AnnualTax:           NewMoney(annualTaxPaise),
		MonthlyTDS:          NewMoney(monthlyTDSPaise),
	}
}

// WriteTDS24QCSV writes an RFC 4180 CSV summary for monthly Form 24Q salary TDS deductions to dst.
func WriteTDS24QCSV(dst io.Writer, rows []TDS24QRow) error {
	records := make([][]string, 0, len(rows)+1)
	records = append(records, []string{
		"PAN",
		"Employee Name",
		"Section",
		"Payment Date",
		"Monthly Gross (INR)",
		"Annual Taxable (INR)",
		"Annual Tax (INR)",
		"Monthly TDS (INR)",
	})

	for _, row := range rows {
		est := CalculateMonthlyTDS24Q(row.MonthlyGross)
		section := strings.TrimSpace(row.SectionCode)
		if section == "" {
			section = "192"
		}
		records = append(records, []string{
			strings.ToUpper(strings.TrimSpace(row.PAN)),
			strings.TrimSpace(row.EmployeeName),
			section,
			strings.TrimSpace(row.PaymentDate),
			est.MonthlyGross.String(),
			est.TaxableIncome.String(),
			est.AnnualTax.String(),
			est.MonthlyTDS.String(),
		})
	}

	return csv.NewWriter(dst).WriteAll(records)
}

// RenderTDS24QCSV generates an RFC 4180 CSV summary for monthly Form 24Q salary TDS deductions.
func RenderTDS24QCSV(rows []TDS24QRow) ([]byte, error) {
	var buf bytes.Buffer
	err := WriteTDS24QCSV(&buf, rows)
	return buf.Bytes(), err
}
