// SPDX-License-Identifier: MIT

package fintechin

import (
	"encoding/xml"
	"errors"
	"math"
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
				{LedgerName: "Abeta Corp <Vendor>", Amount: NewMoneyFromRupees(59000)},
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

	raw, err := RenderTallyVouchersXML(`Abeta & Co. "India" Pvt Ltd`, vouchers)
	if err != nil {
		t.Fatalf("RenderTallyVouchersXML unexpected error: %v", err)
	}

	xmlStr := string(raw)
	if !strings.Contains(xmlStr, "<SVCURRENTCOMPANY>Abeta &amp; Co. &#34;India&#34; Pvt Ltd</SVCURRENTCOMPANY>") {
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
	if parsed.Body.ImportData.RequestDesc.StaticVariables.CurrentCompany != `Abeta & Co. "India" Pvt Ltd` {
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
	if _, err := RenderTallyVouchersXML("Abeta Pvt Ltd", []TallyVoucher{v}); err != nil {
		t.Fatalf("expected ±0.01 tolerance to pass, got error: %v", err)
	}

	// Verify invalid XML 1.0 control characters are stripped without U+FFFD corruption
	ctrlVoucher := TallyVoucher{
		Date:          time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC),
		VoucherType:   TallyVoucherJournal,
		VoucherNumber: "JV\x00-\x0b001\x7f",
		Narration:     "Payroll\x01\x0c\x1f accrual\ufffe\uffff\tApr",
		Entries: []TallyLedgerEntry{
			{LedgerName: "Salaries\x00 A/c", Amount: NewMoney(-(1<<30 - 1))},
			{LedgerName: "Bank\x07 A/c", Amount: NewMoney(1 << 30)}, // +1 paisa across tallySumBase boundary
		},
	}
	ctrlXML, err := RenderTallyVouchersXML("Abeta\x00 Pvt Ltd", []TallyVoucher{ctrlVoucher})
	if err != nil {
		t.Fatalf("unexpected error rendering sanitized control chars: %v", err)
	}
	if strings.Contains(string(ctrlXML), "\ufffd") {
		t.Fatalf("XML output contains U+FFFD replacement char:\n%s", string(ctrlXML))
	}
	var parsed tallyEnvelope
	if err := xml.Unmarshal(ctrlXML, &parsed); err != nil {
		t.Fatalf("sanitized XML failed round-trip unmarshal: %v", err)
	}
	if parsed.Body.ImportData.RequestDesc.StaticVariables.CurrentCompany != "Abeta Pvt Ltd" {
		t.Errorf("sanitized company = %q", parsed.Body.ImportData.RequestDesc.StaticVariables.CurrentCompany)
	}
	gotV := parsed.Body.ImportData.RequestData.Messages[0].Voucher
	if gotV.VoucherNumber != "JV-001" || gotV.Narration != "Payroll accrual\tApr" || gotV.Entries[0].LedgerName != "Salaries A/c" {
		t.Errorf("unexpected sanitized voucher fields: %+v", gotV)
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

	if err := WriteTallyVouchersXML(&failingPayrollWriter{failAfter: 0}, "Abeta Pvt Ltd", vouchers); err == nil {
		t.Errorf("expected write error on XML header write")
	}
	if err := WriteTallyVouchersXML(&failingPayrollWriter{failAfter: 1}, "Abeta Pvt Ltd", vouchers); err == nil {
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
			company: "Abeta Pvt Ltd",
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
			company: "Abeta Pvt Ltd",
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
			company: "Abeta Pvt Ltd",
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
			company: "Abeta Pvt Ltd",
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
			company: "Abeta Pvt Ltd",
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
			company: "Abeta Pvt Ltd",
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
		{
			name:    "control-char-only company name rejected as empty",
			company: "\x00\x0b\x0c\x1f",
			wantErr: ErrEmptyTallyCompanyName,
		},
		{
			name:    "control-char-only ledger name rejected as empty",
			company: "Abeta Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "\x00\x07\x7f", Amount: NewMoneyFromRupees(-100)},
					{LedgerName: "B", Amount: NewMoneyFromRupees(100)},
				},
			},
			wantErr: ErrEmptyTallyLedgerName,
		},
		{
			name:    "int64 wrap-around bypass attempt via two MinInt64 debits rejected",
			company: "Abeta Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "Dr1", Amount: NewMoney(math.MinInt64)},
					{LedgerName: "Dr2", Amount: NewMoney(math.MinInt64)},
				},
			},
			wantErr: ErrUnbalancedTallyVoucher,
		},
		{
			name:    "int64 wrap-around bypass attempt via MaxInt64 credits rejected",
			company: "Abeta Pvt Ltd",
			voucher: TallyVoucher{
				Date:        validDate,
				VoucherType: TallyVoucherJournal,
				Entries: []TallyLedgerEntry{
					{LedgerName: "Cr1", Amount: NewMoney(math.MaxInt64)},
					{LedgerName: "Cr2", Amount: NewMoney(math.MaxInt64)},
					{LedgerName: "Cr3", Amount: NewMoney(2)},
				},
			},
			wantErr: ErrUnbalancedTallyVoucher,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var vouchers []TallyVoucher
			if tc.wantErr != ErrEmptyTallyCompanyName {
				vouchers = []TallyVoucher{tc.voucher}
			}
			_, err := RenderTallyVouchersXML(tc.company, vouchers)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}
		})
	}
}
