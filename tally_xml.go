// SPDX-License-Identifier: MIT

package fintechin

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"time"
)

// TallyVoucherType represents a supported Tally Prime accounting voucher type.
type TallyVoucherType string

const (
	// TallyVoucherReceipt represents a Tally Prime Receipt voucher.
	TallyVoucherReceipt TallyVoucherType = "Receipt"
	// TallyVoucherPayment represents a Tally Prime Payment voucher.
	TallyVoucherPayment TallyVoucherType = "Payment"
	// TallyVoucherJournal represents a Tally Prime Journal voucher.
	TallyVoucherJournal TallyVoucherType = "Journal"
	// TallyVoucherContra represents a Tally Prime Contra voucher.
	TallyVoucherContra TallyVoucherType = "Contra"
	// TallyVoucherSales represents a Tally Prime Sales voucher.
	TallyVoucherSales TallyVoucherType = "Sales"
	// TallyVoucherPurchase represents a Tally Prime Purchase voucher.
	TallyVoucherPurchase TallyVoucherType = "Purchase"
	// TallyVoucherCreditNote represents a Tally Prime Credit Note voucher.
	TallyVoucherCreditNote TallyVoucherType = "Credit Note"
	// TallyVoucherDebitNote represents a Tally Prime Debit Note voucher.
	TallyVoucherDebitNote TallyVoucherType = "Debit Note"
)

var (
	// ErrEmptyTallyCompanyName indicates the target Tally company name is blank.
	ErrEmptyTallyCompanyName = errors.New("tally: company name is required")
	// ErrUnsupportedTallyVoucher indicates an unrecognized TallyVoucherType.
	ErrUnsupportedTallyVoucher = errors.New("tally: unsupported voucher type")
	// ErrInvalidTallyVoucherDate indicates the voucher date is zero.
	ErrInvalidTallyVoucherDate = errors.New("tally: voucher date is required")
	// ErrEmptyTallyLedgerEntries indicates a voucher has fewer than two ledger entries.
	ErrEmptyTallyLedgerEntries = errors.New("tally: voucher must contain at least two ledger entries")
	// ErrEmptyTallyLedgerName indicates a ledger entry has an empty ledger name.
	ErrEmptyTallyLedgerName = errors.New("tally: ledger entry name is required")
	// ErrInvalidTallyEntryAmount indicates a ledger entry amount is zero.
	ErrInvalidTallyEntryAmount = errors.New("tally: ledger entry amount must be non-zero")
	// ErrUnbalancedTallyVoucher indicates the sum of voucher ledger entries exceeds ₹0.01 tolerance.
	ErrUnbalancedTallyVoucher = errors.New("tally: voucher debit and credit entries must balance to zero within ₹0.01")
)

// TallyLedgerEntry represents a single double-entry ledger posting in a Tally Prime voucher.
// Negative Amount denotes a Debit (Dr, ISDEEMEDPOSITIVE="Yes") and positive Amount
// denotes a Credit (Cr, ISDEEMEDPOSITIVE="No") following Tally Prime's XML import schema.
type TallyLedgerEntry struct {
	LedgerName string
	Amount     Money
}

// TallyVoucher represents a double-entry Tally Prime accounting voucher for XML import.
type TallyVoucher struct {
	Date          time.Time
	VoucherType   TallyVoucherType
	VoucherNumber string
	Narration     string
	Entries       []TallyLedgerEntry
}

type tallyEnvelope struct {
	XMLName xml.Name    `xml:"ENVELOPE"`
	Header  tallyHeader `xml:"HEADER"`
	Body    tallyBody   `xml:"BODY"`
}

type tallyHeader struct {
	TallyRequest string `xml:"TALLYREQUEST"`
}

type tallyBody struct {
	ImportData tallyImportData `xml:"IMPORTDATA"`
}

type tallyImportData struct {
	RequestDesc tallyRequestDesc `xml:"REQUESTDESC"`
	RequestData tallyRequestData `xml:"REQUESTDATA"`
}

type tallyRequestDesc struct {
	ReportName      string               `xml:"REPORTNAME"`
	StaticVariables tallyStaticVariables `xml:"STATICVARIABLES"`
}

type tallyStaticVariables struct {
	CurrentCompany string `xml:"SVCURRENTCOMPANY"`
}

type tallyRequestData struct {
	Messages []tallyMessage `xml:"TALLYMESSAGE"`
}

type tallyMessage struct {
	XMLNS   string          `xml:"xmlns:UDF,attr"`
	Voucher tallyVoucherXML `xml:"VOUCHER"`
}

type tallyVoucherXML struct {
	VchType       string                `xml:"VCHTYPE,attr"`
	Action        string                `xml:"ACTION,attr"`
	Date          string                `xml:"DATE"`
	VoucherType   string                `xml:"VOUCHERTYPENAME"`
	VoucherNumber string                `xml:"VOUCHERNUMBER,omitempty"`
	Narration     string                `xml:"NARRATION,omitempty"`
	Entries       []tallyLedgerEntryXML `xml:"ALLLEDGERENTRIES.LIST"`
}

type tallyLedgerEntryXML struct {
	LedgerName       string `xml:"LEDGERNAME"`
	IsDeemedPositive string `xml:"ISDEEMEDPOSITIVE"`
	Amount           string `xml:"AMOUNT"`
}

func isValidTallyVoucherType(vt TallyVoucherType) bool {
	switch vt {
	case TallyVoucherReceipt, TallyVoucherPayment, TallyVoucherJournal, TallyVoucherContra,
		TallyVoucherSales, TallyVoucherPurchase, TallyVoucherCreditNote, TallyVoucherDebitNote:
		return true
	default:
		return false
	}
}

const tallySumBase int64 = 1 << 30

func isInvalidXML10Char(r rune) bool {
	return (r < 0x20 && r != '\t' && r != '\n' && r != '\r') ||
		r == 0x7f || r == '\ufffe' || r == '\uffff'
}

func sanitizeTallyXMLText(s string) string {
	cleaned := strings.Map(func(r rune) rune {
		if isInvalidXML10Char(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(cleaned)
}

func buildTallyVoucherXML(v TallyVoucher) (tallyVoucherXML, error) {
	if !isValidTallyVoucherType(v.VoucherType) {
		return tallyVoucherXML{}, ErrUnsupportedTallyVoucher
	}
	if v.Date.IsZero() {
		return tallyVoucherXML{}, ErrInvalidTallyVoucherDate
	}
	if len(v.Entries) < 2 {
		return tallyVoucherXML{}, ErrEmptyTallyLedgerEntries
	}

	var (
		sumHi      int64
		sumLo      int64
		xmlEntries = make([]tallyLedgerEntryXML, 0, len(v.Entries))
	)
	for _, entry := range v.Entries {
		ledger := sanitizeTallyXMLText(entry.LedgerName)
		if ledger == "" {
			return tallyVoucherXML{}, ErrEmptyTallyLedgerName
		}
		amountPaise := entry.Amount.Paise()
		if amountPaise == 0 {
			return tallyVoucherXML{}, ErrInvalidTallyEntryAmount
		}
		sumHi += amountPaise / tallySumBase
		sumLo += amountPaise % tallySumBase
		sumHi += sumLo / tallySumBase
		sumLo %= tallySumBase

		deemedPositive := "No"
		if amountPaise < 0 {
			deemedPositive = "Yes"
		}
		xmlEntries = append(xmlEntries, tallyLedgerEntryXML{
			LedgerName:       ledger,
			IsDeemedPositive: deemedPositive,
			Amount:           entry.Amount.String(),
		})
	}

	if sumHi < -1 || sumHi > 1 {
		return tallyVoucherXML{}, ErrUnbalancedTallyVoucher
	}
	totalPaise := sumHi*tallySumBase + sumLo
	if totalPaise < -1 || totalPaise > 1 {
		return tallyVoucherXML{}, ErrUnbalancedTallyVoucher
	}

	return tallyVoucherXML{
		VchType:       string(v.VoucherType),
		Action:        "Create",
		Date:          v.Date.Format("20060102"),
		VoucherType:   string(v.VoucherType),
		VoucherNumber: sanitizeTallyXMLText(v.VoucherNumber),
		Narration:     sanitizeTallyXMLText(v.Narration),
		Entries:       xmlEntries,
	}, nil
}

func buildTallyEnvelope(companyName string, vouchers []TallyVoucher) (tallyEnvelope, error) {
	company := sanitizeTallyXMLText(companyName)
	if company == "" {
		return tallyEnvelope{}, ErrEmptyTallyCompanyName
	}

	messages := make([]tallyMessage, 0, len(vouchers))
	for _, v := range vouchers {
		voucherXML, err := buildTallyVoucherXML(v)
		if err != nil {
			return tallyEnvelope{}, err
		}
		messages = append(messages, tallyMessage{
			XMLNS:   "TallyUDF",
			Voucher: voucherXML,
		})
	}

	return tallyEnvelope{
		Header: tallyHeader{TallyRequest: "Import Data"},
		Body: tallyBody{
			ImportData: tallyImportData{
				RequestDesc: tallyRequestDesc{
					ReportName:      "Vouchers",
					StaticVariables: tallyStaticVariables{CurrentCompany: company},
				},
				RequestData: tallyRequestData{
					Messages: messages,
				},
			},
		},
	}, nil
}

// WriteTallyVouchersXML validates and writes Tally Prime XML import vouchers for the
// specified company to dst. Every voucher must use a supported VoucherType (Receipt, Payment,
// Journal, Contra, Sales, Purchase, Credit Note, Debit Note) and have balanced debit/credit
// entries summing to 0 within ₹0.01.
func WriteTallyVouchersXML(dst io.Writer, companyName string, vouchers []TallyVoucher) error {
	env, err := buildTallyEnvelope(companyName, vouchers)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(dst, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(dst)
	enc.Indent("", "  ")
	if err := enc.Encode(env); err != nil {
		return err
	}
	_, err = io.WriteString(dst, "\n")
	return err
}

// RenderTallyVouchersXML validates and renders Tally Prime XML import vouchers for the
// specified company. Every voucher must use a supported VoucherType (Receipt, Payment,
// Journal, Contra, Sales, Purchase, Credit Note, Debit Note) and have balanced debit/credit
// entries summing to 0 within ₹0.01.
func RenderTallyVouchersXML(companyName string, vouchers []TallyVoucher) ([]byte, error) {
	var buf bytes.Buffer
	if err := WriteTallyVouchersXML(&buf, companyName, vouchers); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
