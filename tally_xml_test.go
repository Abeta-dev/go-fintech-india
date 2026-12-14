// SPDX-License-Identifier: MIT

package fintechin

import (
	"encoding/xml"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestRenderTallyVouchersXMLSuccess(t *testing.T) {
	vouchers := []TallyVoucher{
		{
			Date:          time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC),
			VoucherType:   TallyVoucherJournal,
			VoucherNumber: "JV-2026-001",
			Narration:     "Monthly payroll accrual & statutory deductions <Apr 2026>",
			Entries: []TallyLedgerEntry{
				{LedgerName: "Salaries & Wages", Amount: NewMoneyFromRupees(-100000)},
				{LedgerName: "Salary Payable", Amount: NewMoneyFromRupees(88200)},
				{LedgerName: "EPF Payable", Amount: NewMoneyFromRupees(1800)},
				{LedgerName: "TDS 192 Payable", Amount: NewMoneyFromRupees(10000)},
			},
		},
		{
			Date:          time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC),
			VoucherType:   TallyVoucherPayment,
			VoucherNumber: "PAY-001",
			Entries: []TallyLedgerEntry{
				{LedgerName: "Salary Payable", Amount: NewMoneyFromRupees(-88200)},
				{LedgerName: "HDFC Bank Current A/c", Amount: NewMoneyFromRupees(88200)},
			},
		},
		{
			Date:        time.Date(2026, 5, 2, 0, 0, 0, 0, time.UTC),
			VoucherType: TallyVoucherReceipt,
			Entries: []TallyLedgerEntry{
				{LedgerName: "HDFC Bank Current A/c", Amount: NewMoneyFromRupees(-59000)},
				{LedgerName: "Acme Corp <Vendor>", Amount: NewMoneyFromRupees(59000)},
			},
		},
		{
			Date:        time.Date(2026, 5, 3, 0, 0, 0, 0, time.UTC),
			VoucherType: TallyVoucherContra,
			Entries: []TallyLedgerEntry{
				{LedgerName: "Petty Cash", Amount: NewMoneyFromRupees(-5000)},
				{LedgerName: "HDFC Bank Current A/c", Amount: NewMoneyFromRupees(5000)},
			},
		},
		{
			Date:        time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC),
			VoucherType: TallyVoucherSales,
			Entries: []TallyLedgerEntry{
				{LedgerName: "Beta Industries Ltd", Amount: NewMoneyFromRupees(-11800)},
				{LedgerName: "Consulting Revenue", Amount: NewMoneyFromRupees(10000)},
				{LedgerName: "Output IGST 18%", Amount: NewMoneyFromRupees(1800)},
			},
		},
		{
			Date:          time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
			VoucherType:   TallyVoucherPurchase,
			VoucherNumber: "PUR-001",
			Entries: []TallyLedgerEntry{
				{LedgerName: "Cloud Hosting Expense", Amount: NewMoneyFromRupees(-10000)},
				{LedgerName: "Input IGST 18%", Amount: NewMoneyFromRupees(-1800)},
				{LedgerName: "Gamma Cloud Pvt Ltd", Amount: NewMoneyFromRupees(11800)},
			},
		},
		{
			Date:          time.Date(2026, 5, 6, 0, 0, 0, 0, time.UTC),
			VoucherType:   TallyVoucherCreditNote,
			VoucherNumber: "CN-001",
			Entries: []TallyLedgerEntry{
				{LedgerName: "Sales Return", Amount: NewMoneyFromRupees(-2000)},
				{LedgerName: "Beta Industries Ltd", Amount: NewMoneyFromRupees(2000)},
			},
		},
		{
			Date:          time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC),
			VoucherType:   TallyVoucherDebitNote,
			VoucherNumber: "DN-001",
			Entries: []TallyLedgerEntry{
				{LedgerName: "Gamma Cloud Pvt Ltd", Amount: NewMoneyFromRupees(-1000)},
				{LedgerName: "Purchase Return", Amount: NewMoneyFromRupees(1000)},
			},
		},
	}

	raw, err := RenderTallyVouchersXML(`Acme & Co. "India" Pvt Ltd`, vouchers)
	if err != nil {
		t.Fatalf("RenderTallyVouchersXML unexpected error: %v", err)
	}

	xmlStr := string(raw)
	if !strings.Contains(xmlStr, "<SVCURRENTCOMPANY>Acme &amp; Co. &#34;India&#34; Pvt Ltd</SVCURRENTCOMPANY>") {
		t.Errorf("company XML escaping missing in output:\n%s", xmlStr)
	}
	if !strings.Contains(xmlStr, "<ISDEEMEDPOSITIVE>Yes</ISDEEMEDPOSITIVE>") {
		t.Errorf("expected ISDEEMEDPOSITIVE Yes for debit entry")
	}
	if !strings.Contains(xmlStr, "<AMOUNT>-100000.00</AMOUNT>") {
		t.Errorf("expected exact integer-paise debit formatting in output:\n%s", xmlStr)
	}

	var parsed tallyEnvelope
	if err := xml.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("output XML failed round-trip xml.Unmarshal: %v", err)
	}
	if len(parsed.Body.ImportData.RequestData.Messages) != 8 {
		t.Fatalf("parsed %d messages, want 8", len(parsed.Body.ImportData.RequestData.Messages))
	}
	if parsed.Body.ImportData.RequestDesc.StaticVariables.CurrentCompany != `Acme & Co. "India" Pvt Ltd` {
		t.Errorf("round-trip company = %q", parsed.Body.ImportData.RequestDesc.StaticVariables.CurrentCompany)
	}
}

func TestRenderTallyVouchersXMLWithinRoundingTolerance(t *testing.T) {
	v := TallyVoucher{
		Date:        time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
		VoucherType: TallyVoucherJournal,
		Entries: []TallyLedgerEntry{
			{LedgerName: "Expense A/c", Amount: NewMoneyFromRupees(-100)},
			{LedgerName: "Payable A/c", Amount: NewMoney(3333)},
			{LedgerName: "Tax Payable A/c", Amount: NewMoney(6666)}, // sum = -1 paisa (within tolerance)
		},
	}
	if _, err := RenderTallyVouchersXML("Acme Pvt Ltd", []TallyVoucher{v}); err != nil {
		t.Fatalf("expected ±0.01 tolerance to pass, got error: %v", err)
	}
}

func TestWriteTallyVouchersXMLWriterErrors(t *testing.T) {
	vouchers := []TallyVoucher{
		{
			Date:        time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
			VoucherType: TallyVoucherJournal,
			Entries: []TallyLedgerEntry{
				{LedgerName: "A", Amount: NewMoneyFromRupees(-100)},
				{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
			},
		},
	}

	if err := WriteTallyVouchersXML(&failingPayrollWriter{failAfter: 0}, "Acme Pvt Ltd", vouchers); err == nil {
		t.Errorf("expected write error on XML header write")
	}
	if err := WriteTallyVouchersXML(&failingPayrollWriter{failAfter: 1}, "Acme Pvt Ltd", vouchers); err == nil {
		t.Errorf("expected write error on XML body encode")
	}
}

func TestRenderTallyVouchersXMLErrors(t *testing.T) {
	validDate := time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		company string
		voucher TallyVoucher
		wantErr error
	}{
		{
			name:    "empty company",
			company: "   ",
			wantErr: ErrEmptyTallyCompanyName,
		},
		{
			name:    "unsupported voucher type",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherType("CreditNote"),
				Entries: []TallyLedgerEntry{
					{LedgerName: "A", Amount: NewMoneyFromRupees(-100)},
					{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
				},
			},
			wantErr: ErrUnsupportedTallyVoucher,
		},
		{
			name:    "zero date",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "A", Amount: NewMoneyFromRupees(-100)},
					{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
				},
			},
			wantErr: ErrInvalidTallyVoucherDate,
		},
		{
			name:    "fewer than two entries",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "A", Amount: NewMoneyFromRupees(-100)},
				},
			},
			wantErr: ErrEmptyTallyLedgerEntries,
		},
		{
			name:    "empty ledger name",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: " ", Amount: NewMoneyFromRupees(-100)},
					{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
				},
			},
			wantErr: ErrEmptyTallyLedgerName,
		},
		{
			name:    "zero amount entry",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "A", Amount: NewMoney(0)},
					{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
				},
			},
			wantErr: ErrInvalidTallyEntryAmount,
		},
		{
			name:    "unbalanced entries",
			company: "Acme Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "A", Amount: NewMoneyFromRupees(-100)},
					{LedgerName: "B", Amount: NewMoney(9950)},
				},
			},
			wantErr: ErrUnbalancedTallyVoucher,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var vouchers []TallyVoucher
			if tc.company != "   " {
				vouchers = []TallyVoucher{tc.voucher}
			}
			_, err := RenderTallyVouchersXML(tc.company, vouchers)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
		})
	}
}
