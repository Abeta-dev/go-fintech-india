# Tally Prime XML Voucher Export (`tally_xml.go`)

Zero-dependency Tally Prime XML import voucher generator (`WriteTallyVouchersXML`, `RenderTallyVouchersXML`) using exact integer-paise `Money` amounts, strict double-entry balance validation, and safe `encoding/xml` escaping.

## Supported Voucher Types

- `TallyVoucherReceipt` (`"Receipt"`)
- `TallyVoucherPayment` (`"Payment"`)
- `TallyVoucherJournal` (`"Journal"`)
- `TallyVoucherContra` (`"Contra"`)
- `TallyVoucherSales` (`"Sales"`)
- `TallyVoucherPurchase` (`"Purchase"`)
- `TallyVoucherCreditNote` (`"Credit Note"`)
- `TallyVoucherDebitNote` (`"Debit Note"`)

## Debit / Credit Convention & Validation

Following Tally Prime's XML import specification (`ALLLEDGERENTRIES.LIST`):
- **Debit (`Dr`)**: Negative `Amount` (`Money`, `ISDEEMEDPOSITIVE="Yes"`).
- **Credit (`Cr`)**: Positive `Amount` (`Money`, `ISDEEMEDPOSITIVE="No"`).
- **Double-Entry Balance**: Each voucher must contain at least two non-zero entries whose `Amount` paise values sum to `0` within `₹0.01` (`ErrUnbalancedTallyVoucher`), validated with overflow-proof split-base arithmetic across the full `int64` range.
- **XML Safety**: Invalid XML 1.0 control characters (`\x00`–`\x08`, `\x0b`, `\x0c`, `\x0e`–`\x1f`, `\x7f`, `\ufffe`, `\uffff`) are stripped before empty-field checks and company names, ledger names, voucher numbers, and narrations are marshaled via Go's `encoding/xml` to prevent XML injection and `U+FFFD` corruption.

## Example

```go
xmlBytes, err := fintechin.RenderTallyVouchersXML("Abeta Industries Pvt Ltd", []fintechin.TallyVoucher{
	{
		Date:          time.Date(2026, 4, 30, 0, 0, 0, 0, time.UTC),
		VoucherType:   fintechin.TallyVoucherJournal,
		VoucherNumber: "JV-001",
		Narration:     "Monthly payroll accrual",
		Entries: []fintechin.TallyLedgerEntry{
			{LedgerName: "Salaries & Wages", Amount: fintechin.NewMoneyFromRupees(-100000)},
			{LedgerName: "Salary Payable", Amount: fintechin.NewMoneyFromRupees(90000)},
			{LedgerName: "TDS 192 Payable", Amount: fintechin.NewMoneyFromRupees(10000)},
		},
	},
})
```
