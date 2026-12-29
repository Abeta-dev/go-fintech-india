package fintechin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	fintechin "github.com/abeta-dev/go-fintech-india"
)

func ExampleMoney() {
	// Create Money from Rupees and Paise
	price := fintechin.NewMoneyFromRupees(500) // ₹500.00 (50000 paise)
	fee := fintechin.NewMoney(2550)            // ₹25.50 (2550 paise)
	discount := fintechin.NewMoneyFromRupees(50)

	// Remainder-safe exact integer arithmetic
	total := price.Add(fee)
	net := total.Sub(discount)

	// String formatting with Rupee symbol and standard decimal
	fmt.Printf("Price: %s\n", price)
	fmt.Printf("Fee: %s\n", fee)
	fmt.Printf("Total: %s (Paise: %d)\n", total, total.Paise())
	fmt.Printf("Net: %s (Paise: %d)\n", net, net.Paise())
	fmt.Printf("Formatted: %s\n", fintechin.FormatINRSymbol(net.Paise()))

	// Output:
	// Price: 500.00
	// Fee: 25.50
	// Total: 525.50 (Paise: 52550)
	// Net: 475.50 (Paise: 47550)
	// Formatted: ₹475.50
}

func ExampleMoney_Allocate() {
	// Splitting ₹100 into a 1:1:1 ratio using Hare-Niemeyer largest remainder method
	total := fintechin.NewMoneyFromRupees(100) // 10000 paise
	shares, err := total.Allocate(1, 1, 1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	for i, share := range shares {
		fmt.Printf("Share %d: %s\n", i+1, share)
	}

	// Output:
	// Share 1: 33.34
	// Share 2: 33.33
	// Share 3: 33.33
}

func ExampleValidateAadhaar() {
	valid := "999941057058"
	invalidChecksum := "999941057059"
	invalidPrefix := "123456789012"

	fmt.Printf("%s valid: %t\n", valid, fintechin.IsValidAadhaar(valid))
	fmt.Printf("%s valid: %t (%v)\n", invalidChecksum, fintechin.IsValidAadhaar(invalidChecksum), fintechin.ValidateAadhaar(invalidChecksum))
	fmt.Printf("%s valid: %t (%v)\n", invalidPrefix, fintechin.IsValidAadhaar(invalidPrefix), fintechin.ValidateAadhaar(invalidPrefix))

	// Output:
	// 999941057058 valid: true
	// 999941057059 valid: false (aadhaar: invalid verhoeff checksum)
	// 123456789012 valid: false (aadhaar: number cannot start with 0 or 1)
}

func ExampleMaskAadhaar() {
	raw := "999941057058"
	formatted := "9999 4105 1234"

	fmt.Println(fintechin.MaskAadhaar(raw))
	fmt.Println(fintechin.MaskAadhaar(formatted))

	// Output:
	// XXXX-XXXX-7058
	// XXXX-XXXX-1234
}

func ExampleValidatePAN() {
	valid := "ABCPE1234F"
	invalid := "ABCDE12345"

	fmt.Printf("%s valid: %t\n", valid, fintechin.IsValidPAN(valid))
	fmt.Printf("%s valid: %t (%v)\n", invalid, fintechin.IsValidPAN(invalid), fintechin.ValidatePAN(invalid))

	// Output:
	// ABCPE1234F valid: true
	// ABCDE12345 valid: false (pan: invalid format, must match [A-Z]{5}[0-9]{4}[A-Z]{1})
}

func ExampleEntityType() {
	pans := []string{
		"ABCPE1234F", // P = Individual
		"ABCCE1234F", // C = Company
		"ABCFE1234F", // F = Firm/LLP
		"ABCTE1234F", // T = Trust
	}

	for _, pan := range pans {
		entity, err := fintechin.EntityType(pan)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		fmt.Printf("%s: %s\n", pan, entity)
	}

	// Output:
	// ABCPE1234F: Individual
	// ABCCE1234F: Company
	// ABCFE1234F: Firm/LLP
	// ABCTE1234F: Trust
}

func ExampleValidateGSTIN() {
	gstin := "29AACCG0527D1Z0"

	// Validate 15-character GSTIN with Mod-36 checksum
	err := fintechin.ValidateGSTIN(gstin)
	fmt.Printf("%s valid: %t\n", gstin, err == nil)

	// State identification from first 2 digits
	stateCode := fintechin.StateCode(gstin)
	stateName, _ := fintechin.StateName(stateCode)
	fmt.Printf("State: %s (%s)\n", stateName, stateCode)

	// Checksum calculation for first 14 characters
	checksum, _ := fintechin.CalculateGSTINChecksum(gstin[:14])
	fmt.Printf("Checksum character: %c\n", checksum)

	// Corrupted checksum validation
	invalidGSTIN := "29AACCG0527D1Z1"
	fmt.Printf("%s valid: %t (%v)\n", invalidGSTIN, fintechin.IsValidGSTIN(invalidGSTIN), fintechin.ValidateGSTIN(invalidGSTIN))

	// Output:
	// 29AACCG0527D1Z0 valid: true
	// State: Karnataka (29)
	// Checksum character: 0
	// 29AACCG0527D1Z1 valid: false (gstin: invalid checksum character)
}

func ExampleFormatINR() {
	amountPaise := int64(123456789) // ₹12,34,567.89

	// Indian numbering system formatting (Lakhs and Crores grouping)
	formatted := fintechin.FormatINR(amountPaise)
	withSymbol := fintechin.FormatINRSymbol(amountPaise)

	fmt.Printf("Formatted: %s\n", formatted)
	fmt.Printf("With Symbol: %s\n", withSymbol)

	// Output:
	// Formatted: 12,34,567.89
	// With Symbol: ₹12,34,567.89
}

func ExampleInWords() {
	// Convert Money (integer paise) to legal words for cheques per Indian banking convention
	amount := fintechin.NewMoney(123456789) // ₹12,34,567.89
	chequeWords := fintechin.InWords(amount)
	fmt.Println(chequeWords)

	// Pure number to Indian words
	numberWords := fintechin.NumberToIndianWords(amount.Rupees())
	fmt.Println(numberWords)

	// Output:
	// Rupees Twelve Lakh Thirty-Four Thousand Five Hundred Sixty-Seven and Eighty-Nine Paise Only
	// Twelve Lakh Thirty-Four Thousand Five Hundred Sixty-Seven
}

func ExampleValidateIFSC() {
	validIFSC := "SBIN0000001"
	invalidIFSC := "SBIN1000001" // 5th character must be '0'

	fmt.Printf("%s valid: %t\n", validIFSC, fintechin.IsValidIFSC(validIFSC))
	fmt.Printf("Bank: %s (Code: %s)\n", fintechin.BankNameFromIFSC(validIFSC), fintechin.BankCode(validIFSC))
	fmt.Printf("Branch: %s\n", fintechin.BranchCode(validIFSC))

	err := fintechin.ValidateIFSC(invalidIFSC)
	fmt.Printf("%s error: %v\n", invalidIFSC, err)

	// Output:
	// SBIN0000001 valid: true
	// Bank: State Bank of India (Code: SBIN)
	// Branch: 000001
	// SBIN1000001 error: ifsc: 5th character must be '0'
}

func ExampleOfflineIFSCResolver_Resolve() {
	resolver := fintechin.NewOfflineIFSCResolver()
	branch, err := resolver.Resolve(context.Background(), "HDFC0000123")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%s: %s (Branch: %s)\n", branch.IFSC, branch.Bank, branch.Branch)

	// Output:
	// HDFC0000123: HDFC Bank (Branch: 000123)
}

func ExampleValidateMICR() {
	micr := "400002021"
	fmt.Printf("Valid: %t (City: %s, Bank: %s, Branch: %s)\n",
		fintechin.IsValidMICR(micr),
		fintechin.MICRCityCode(micr),
		fintechin.MICRBankCode(micr),
		fintechin.MICRBranchCode(micr),
	)

	// Output:
	// Valid: true (City: 400, Bank: 002, Branch: 021)
}

func ExampleNormalizeMobile() {
	clean, err := fintechin.NormalizeMobile("+91 98765-43210")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Normalized: %s, E.164: %s\n", clean, fintechin.FormatE164(clean))

	// Output:
	// Normalized: 9876543210, E.164: +919876543210
}

func ExampleValidateBankAccount() {
	acct := "012345678901"
	fmt.Printf("Valid: %t, Masked: %s\n",
		fintechin.IsValidBankAccount(acct),
		fintechin.MaskBankAccount(acct),
	)

	// Output:
	// Valid: true, Masked: XXXXXXXX8901
}

func ExampleGenerateUPIURI() {
	uri, err := fintechin.GenerateUPIURI(fintechin.UPIParams{
		PayeeAddress: "merchant@okhdfcbank",
		PayeeName:    "Abeta Store",
		Amount:       "499.50",
		RefID:        "ORD-1001",
		Note:         "Invoice Payment",
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	parsed, _ := fintechin.ParseUPIURI(uri)
	fmt.Printf("URI: %s\n", uri)
	fmt.Printf("Parsed Payee: %s, Amount: %s, Known PSP: %t\n",
		parsed.PayeeAddress, parsed.Amount, fintechin.IsKnownPSPHandle("okhdfcbank"))

	// Output:
	// URI: upi://pay?am=499.50&cu=INR&pa=merchant%40okhdfcbank&pn=Abeta+Store&tn=Invoice+Payment&tr=ORD-1001
	// Parsed Payee: merchant@okhdfcbank, Amount: 499.50, Known PSP: true
}

func ExampleFYFromDate() {
	date := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	fy := fintechin.FYFromDate(date)
	fmt.Printf("%s (%s), Quarter: Q%d\n", fy.Label(), fy.AssessmentYear(), fy.Quarter(date))

	for _, inst := range fy.AdvanceTaxDueDates() {
		fmt.Printf("Q%d: %s (%d%%)\n", inst.Quarter, inst.DueDate.Format("2006-01-02"), inst.PercentageCum)
	}

	// Output:
	// FY 2026-27 (AY 2027-28), Quarter: Q1
	// Q1: 2026-06-15 (15%)
	// Q2: 2026-09-15 (45%)
	// Q3: 2026-12-15 (75%)
	// Q4: 2027-03-15 (100%)
}

func ExampleFinancialYear_BoundsUTCIST() {
	fy := fintechin.FinancialYear{Year: 2026}
	startUTC, endUTC := fy.BoundsUTCIST()
	fmt.Printf("Start: %s\n", startUTC.Format(time.RFC3339))
	fmt.Printf("End:   %s\n", endUTC.Format(time.RFC3339))

	// Half-open [startUTC, endUTC) matches FYFromDateIST exactly.
	lastMoment := endUTC.Add(-time.Nanosecond)
	fmt.Printf("Contains start: %t (%s)\n", !startUTC.Before(startUTC) && startUTC.Before(endUTC), fintechin.FYFromDateIST(startUTC).Label())
	fmt.Printf("Contains last:  %t (%s)\n", !lastMoment.Before(startUTC) && lastMoment.Before(endUTC), fintechin.FYFromDateIST(lastMoment).Label())
	fmt.Printf("Contains end:   %t (%s)\n", !endUTC.Before(startUTC) && endUTC.Before(endUTC), fintechin.FYFromDateIST(endUTC).Label())

	// Output:
	// Start: 2026-03-31T18:30:00Z
	// End:   2027-03-31T18:30:00Z
	// Contains start: true (FY 2026-27)
	// Contains last:  true (FY 2026-27)
	// Contains end:   false (FY 2027-28)
}

func ExampleNewAgingReport() {
	asOf := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	report := fintechin.NewAgingReport(asOf)
	report.AddInvoice("INV-01", asOf.AddDate(0, 0, -15), fintechin.NewMoneyFromRupees(10000))
	report.AddInvoice("INV-02", asOf.AddDate(0, 0, -45), fintechin.NewMoneyFromRupees(30000))

	fmt.Printf("Count: %d, Total: ₹%s\n", report.Count(), fintechin.FormatINR(report.TotalAmount().Paise()))
	fmt.Printf("0-30 days: ₹%s, 31-60 days: ₹%s (%.0f%%)\n",
		fintechin.FormatINR(report.BucketAmount(fintechin.Bucket0To30).Paise()),
		fintechin.FormatINR(report.BucketAmount(fintechin.Bucket31To60).Paise()),
		report.Percentage(fintechin.Bucket31To60),
	)

	// Output:
	// Count: 2, Total: ₹40,000.00
	// 0-30 days: ₹10,000.00, 31-60 days: ₹30,000.00 (75%)
}

func ExampleValidateRazorpayWebhook() {
	payload := []byte(`{"event":"payment.captured","payload":{"payment":{"entity":{"id":"pay_123"}}}}`)
	secret := "rzp_webhook_secret_key"

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	sig := hex.EncodeToString(mac.Sum(nil))

	fmt.Printf("Razorpay Verified: %t\n", fintechin.VerifyRazorpayWebhook(payload, sig, secret))

	// Cashfree verification with current timestamp
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	cfMac := hmac.New(sha256.New, []byte(secret))
	cfMac.Write([]byte(ts))
	cfMac.Write(payload)
	cfSig := hex.EncodeToString(cfMac.Sum(nil))
	fmt.Printf("Cashfree Verified: %t\n", fintechin.VerifyCashfreeWebhook(payload, cfSig, ts, secret, 5*time.Minute))

	// PhonePe S2S callback verification
	b64 := "eyJzdWNjZXNzIjp0cnVlLCJjb2RlIjoiUEFZTUVOVF9TVUNDRVNTIiwiZGF0YSI6e319"
	saltKey := "phonepe_salt_key"
	saltIdx := 1
	ppHash := sha256.Sum256([]byte(b64 + saltKey))
	checksum := hex.EncodeToString(ppHash[:]) + "###1"
	fmt.Printf("PhonePe Verified: %t\n", fintechin.VerifyPhonePeWebhook(b64, checksum, saltKey, saltIdx))

	// Output:
	// Razorpay Verified: true
	// Cashfree Verified: true
	// PhonePe Verified: true
}

func ExampleCalculateGST() {
	taxable := fintechin.NewMoneyFromRupees(10000) // ₹10,000.00
	sellerGSTIN := "29AACCG0527D1Z0"               // Karnataka (29)
	buyerIntra := "29AACCG0527D1Z0"                // Karnataka (29)
	buyerInter := "27AACCG0527D1Z4"                // Maharashtra (27)

	intra, _ := fintechin.CalculateGST(taxable, fintechin.GSTSlab18, sellerGSTIN, buyerIntra)
	fmt.Printf("%s: CGST=%s, SGST=%s, IGST=%s, Total=%s\n",
		intra.SupplyType, intra.CGST, intra.SGST, intra.IGST, intra.TotalInvoiceAmount)

	inter, _ := fintechin.CalculateGST(taxable, fintechin.GSTSlab18, sellerGSTIN, buyerInter)
	fmt.Printf("%s: CGST=%s, SGST=%s, IGST=%s, Total=%s\n",
		inter.SupplyType, inter.CGST, inter.SGST, inter.IGST, inter.TotalInvoiceAmount)

	// Output:
	// INTRA_STATE: CGST=900.00, SGST=900.00, IGST=0.00, Total=11800.00
	// INTER_STATE: CGST=0.00, SGST=0.00, IGST=1800.00, Total=11800.00
}

func ExampleCalculateGSTByState() {
	taxable := fintechin.NewMoneyFromRupees(1000) // ₹1,000.00
	breakdown, _ := fintechin.CalculateGSTByState(taxable, fintechin.GSTSlab18, "29", "29")
	fmt.Printf("Supply=%s CGST=%s SGST=%s TotalTax=%s\n",
		breakdown.SupplyType, breakdown.CGST, breakdown.SGST, breakdown.TotalTax)

	// Output:
	// Supply=INTRA_STATE CGST=90.00 SGST=90.00 TotalTax=180.00
}

func ExampleCalculateGSTAmount() {
	tax, _ := fintechin.CalculateGSTAmount(fintechin.NewMoneyFromRupees(10000), fintechin.GSTSlab18)
	fmt.Printf("GST @ 18%%: %s\n", tax)

	// Output:
	// GST @ 18%: 1800.00
}

func ExampleCalculateTaxableFromInclusive() {
	taxable, gst, _ := fintechin.CalculateTaxableFromInclusive(fintechin.NewMoneyFromRupees(11800), fintechin.GSTSlab18)
	fmt.Printf("Taxable=%s GST=%s Gross=%s\n", taxable, gst, taxable.Add(gst))

	// Output:
	// Taxable=10000.00 GST=1800.00 Gross=11800.00
}

func ExampleCalculateGSTFromInclusiveByState() {
	// ₹100.00 GST-inclusive @ 18% intra-state: each head is extracted at 9% -> CGST=SGST=7.63, Taxable=84.74 (zero drift)
	br, _ := fintechin.CalculateGSTFromInclusiveByState(fintechin.NewMoneyFromRupees(100), fintechin.GSTSlab18, "29", "29")
	fmt.Printf("%s: Taxable=%s CGST=%s SGST=%s Total=%s\n",
		br.SupplyType, br.TaxableAmount, br.CGST, br.SGST, br.TotalInvoiceAmount)

	// Output:
	// INTRA_STATE: Taxable=84.74 CGST=7.63 SGST=7.63 Total=100.00
}

func ExampleCalculateGSTFromInclusive() {
	br, _ := fintechin.CalculateGSTFromInclusive(fintechin.NewMoneyFromRupees(10300), fintechin.GSTSlab3, "29AACCG0527D1Z0", "27AACCG0527D1Z4")
	fmt.Printf("%s: Taxable=%s IGST=%s Total=%s\n",
		br.SupplyType, br.TaxableAmount, br.IGST, br.TotalInvoiceAmount)

	// Output:
	// INTER_STATE: Taxable=10000.00 IGST=300.00 Total=10300.00
}

func ExampleRoundToNearestRupee() {
	fmt.Println(fintechin.RoundToNearestRupee(fintechin.NewMoney(12349))) // < 50 paise -> ₹123.00
	fmt.Println(fintechin.RoundToNearestRupee(fintechin.NewMoney(12350))) // >= 50 paise -> ₹124.00

	// Output:
	// 123.00
	// 124.00
}

func ExampleCalculateTDS201InterestRule119A() {
	ded := time.Date(2026, time.May, 5, 0, 0, 0, 0, time.UTC)
	due := time.Date(2026, time.May, 7, 0, 0, 0, 0, time.UTC)
	pay := time.Date(2026, time.May, 20, 0, 0, 0, 0, time.UTC)
	months, interest := fintechin.CalculateTDS201InterestRule119A(fintechin.NewMoneyFromRupees(15480), ded, due, pay)
	fmt.Printf("Months=%d Interest=%s\n", months, interest)

	// Output:
	// Months=1 Interest=231.00
}

func ExampleCalculateBaseTDS() {
	rateBps, _ := fintechin.TDSRateBps(fintechin.TDSSection194JProfessional)
	tds, _ := fintechin.CalculateBaseTDS(fintechin.NewMoneyFromRupees(50000), rateBps)
	fmt.Printf("Base TDS @ %dbps: %s\n", rateBps, tds)

	// Output:
	// Base TDS @ 1000bps: 5000.00
}

func ExampleCalculateTDS() {
	gross := fintechin.NewMoneyFromRupees(50000) // ₹50,000.00

	// Valid PAN: 194J Professional Services (10% = 1000 bps)
	withPAN, _ := fintechin.CalculateTDS(gross, fintechin.TDSSection194JProfessional, "ABCPE1234F")
	fmt.Printf("With PAN: Rate=%dbps TDS=%s Net=%s 206AA=%t\n",
		withPAN.EffectiveRateBps, withPAN.TDSAmount, withPAN.NetPayable, withPAN.Section206AAApplied)

	// Missing PAN: Section 206AA higher withholding (20% = 2000 bps)
	noPAN, _ := fintechin.CalculateTDS(gross, fintechin.TDSSection194CIndividual, "")
	fmt.Printf("No PAN: Rate=%dbps TDS=%s Net=%s 206AA=%t\n",
		noPAN.EffectiveRateBps, noPAN.TDSAmount, noPAN.NetPayable, noPAN.Section206AAApplied)

	// Output:
	// With PAN: Rate=1000bps TDS=5000.00 Net=45000.00 206AA=false
	// No PAN: Rate=2000bps TDS=10000.00 Net=40000.00 206AA=true
}

func ExampleTDSThreshold() {
	fy25 := fintechin.FinancialYear{Year: 2025} // FY 2025-26 (Finance Act 2025)
	fy26 := fintechin.FinancialYear{Year: 2026} // FY 2026-27 (Income Tax Act 2025 Sec 393(1))

	ruleJ25, _ := fintechin.TDSThreshold(fintechin.TDSSection194JProfessional, fy25)
	ruleJ26, _ := fintechin.TDSThreshold(fintechin.TDSSection194JProfessional, fy26)
	ruleR26, _ := fintechin.TDSThreshold(fintechin.TDSSection194RBenefit, fy26)

	fmt.Printf("194J FY25: Annual=%s Code=%s\n", ruleJ25.AnnualAggregateLimit, ruleJ25.StatutoryCode)
	fmt.Printf("194J FY26: Annual=%s Code=%s\n", ruleJ26.AnnualAggregateLimit, ruleJ26.StatutoryCode)
	fmt.Printf("194R FY26: Annual=%s Code=%s\n", ruleR26.AnnualAggregateLimit, ruleR26.StatutoryCode)

	// Output:
	// 194J FY25: Annual=50000.00 Code=194J(b)
	// 194J FY26: Annual=50000.00 Code=393(1)-1027
	// 194R FY26: Annual=20000.00 Code=393(1)-1033
}

func ExampleCalculateTDSWithThreshold() {
	fy26 := fintechin.FinancialYear{Year: 2026}

	// Below ₹50,000 FY 2026-27 threshold under Section 194J (Code 393(1)-1027)
	exempt, _ := fintechin.CalculateTDSWithThreshold(
		fintechin.NewMoneyFromRupees(35000),
		fintechin.NewMoney(0),
		fintechin.TDSSection194JProfessional,
		"ABCPE1234F",
		fy26,
	)
	fmt.Printf("Exempt: Exceeded=%t TDS=%s Net=%s\n", exempt.ThresholdExceeded, exempt.TDSAmount, exempt.NetPayable)

	// Crossing ₹50,000 threshold triggers aggregate catch-up on ₹60,000
	crossing, _ := fintechin.CalculateTDSWithThreshold(
		fintechin.NewMoneyFromRupees(25000),
		fintechin.NewMoneyFromRupees(35000),
		fintechin.TDSSection194JProfessional,
		"ABCPE1234F",
		fy26,
	)
	fmt.Printf("Crossing (%s): Base=%s TDS=%s Net=%s\n",
		crossing.StatutoryCode, crossing.TaxableBase, crossing.TDSAmount, crossing.NetPayable)

	// Section 194Q computes 0.1% strictly on excess above ₹50,00,000
	q, _ := fintechin.CalculateTDSWithThreshold(
		fintechin.NewMoneyFromRupees(1500000),
		fintechin.NewMoneyFromRupees(4000000),
		fintechin.TDSSection194QPurchase,
		"ABCPE1234F",
		fy26,
	)
	fmt.Printf("194Q (%s): Base=%s TDS=%s Net=%s\n", q.StatutoryCode, q.TaxableBase, q.TDSAmount, q.NetPayable)

	// Output:
	// Exempt: Exceeded=false TDS=0.00 Net=35000.00
	// Crossing (393(1)-1027): Base=60000.00 TDS=6000.00 Net=19000.00
	// 194Q (393(1)-1031): Base=500000.00 TDS=500.00 Net=1499500.00
}

func ExampleCalculateTDSWithAggregates() {
	fy26 := fintechin.FinancialYear{Year: 2026}

	// Payment 1 in month: ₹30,000 rent is below ₹50,000/month limit
	p1, _ := fintechin.CalculateTDSWithAggregates(fintechin.TDSThresholdInput{
		Gross:         fintechin.NewMoneyFromRupees(30000),
		Section:       fintechin.TDSSection194ILandBuilding,
		DeducteePAN:   "ABCCE1234F",
		FinancialYear: fy26,
	})
	fmt.Printf("Payment 1: Exceeded=%t MonthCum=%s TDS=%s Net=%s\n",
		p1.ThresholdExceeded, p1.MonthlyCumulativeAmount, p1.TDSAmount, p1.NetPayable)

	// Payment 2 in same month: ₹30,000 + ₹30,000 crosses ₹50,000 -> monthly catch-up on ₹60,000
	p2, _ := fintechin.CalculateTDSWithAggregates(fintechin.TDSThresholdInput{
		Gross:           fintechin.NewMoneyFromRupees(30000),
		PriorMonthTotal: fintechin.NewMoneyFromRupees(30000),
		Section:         fintechin.TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	})
	fmt.Printf("Payment 2 (%s): Base=%s TDS=%s Net=%s\n",
		p2.StatutoryCode, p2.TaxableBase, p2.TDSAmount, p2.NetPayable)

	// Payment 3 in same month: ₹15,000 after ₹60,000 already crossed -> deduct on gross only
	p3, _ := fintechin.CalculateTDSWithAggregates(fintechin.TDSThresholdInput{
		Gross:           fintechin.NewMoneyFromRupees(15000),
		PriorMonthTotal: fintechin.NewMoneyFromRupees(60000),
		Section:         fintechin.TDSSection194ILandBuilding,
		DeducteePAN:     "ABCCE1234F",
		FinancialYear:   fy26,
	})
	fmt.Printf("Payment 3 (%s): Base=%s TDS=%s Net=%s\n",
		p3.StatutoryCode, p3.TaxableBase, p3.TDSAmount, p3.NetPayable)

	// Output:
	// Payment 1: Exceeded=false MonthCum=30000.00 TDS=0.00 Net=30000.00
	// Payment 2 (393(1)-1009): Base=60000.00 TDS=6000.00 Net=24000.00
	// Payment 3 (393(1)-1009): Base=15000.00 TDS=1500.00 Net=13500.00
}

func ExampleRedactText() {
	transcript := "PAN BNZPM2501F, Aadhaar 9999 4105 7058, Mobile +91 98765-43210, UPI rohan@okhdfcbank, OTP is 482910."

	redacted, matches := fintechin.RedactText(transcript)
	fmt.Printf("Found %d PII spans\n", len(matches))
	fmt.Println(redacted)

	masked, _ := fintechin.RedactText(transcript, fintechin.WithRedactionMode(fintechin.RedactMask))
	fmt.Println(masked)

	// Output:
	// Found 5 PII spans
	// PAN [REDACTED:PAN], Aadhaar [REDACTED:AADHAAR], Mobile [REDACTED:PHONE], UPI [REDACTED:UPI], OTP is [REDACTED:OTP].
	// PAN XXXXX2501X, Aadhaar XXXX-XXXX-7058, Mobile +91-XXXXXX3210, UPI r***@okhdfcbank, OTP is ******.
}

func ExampleCalculateGratuity() {
	res := fintechin.CalculateGratuity(fintechin.GratuityInput{
		DateOfJoining:      time.Date(2020, time.January, 1, 0, 0, 0, 0, time.UTC),
		AsOf:               time.Date(2025, time.July, 2, 0, 0, 0, 0, time.UTC),
		MonthlyBasicPlusDA: fintechin.NewMoneyFromRupees(52_000),
	})
	fmt.Printf("Eligible=%t CountedYears=%d Payable=%s\n", res.Eligible, res.CountedYears, res.PayableGratuity)

	// Output:
	// Eligible=true CountedYears=6 Payable=180000.00
}

func ExampleStatutoryChallanDueDate() {
	marchTDS, _ := fintechin.StatutoryChallanDueDate(fintechin.ChallanTypeTDS192, 2026, time.March)
	aprilEPF, _ := fintechin.StatutoryChallanDueDate(fintechin.ChallanTypeEPF, 2026, time.April)
	fmt.Printf("March TDS due: %s\n", marchTDS.Format("2006-01-02"))
	fmt.Printf("April EPF due: %s\n", aprilEPF.Format("2006-01-02"))

	// Output:
	// March TDS due: 2026-04-30
	// April EPF due: 2026-05-15
}

func ExampleStateCodeFromAbbrev() {
	mh, _ := fintechin.StateCodeFromAbbrev("MH")
	tg, _ := fintechin.StateCodeFromAbbrev("TS")
	la, _ := fintechin.StateCodeFromAbbrev("LA")
	fmt.Printf("MH=%s TS=%s LA=%s\n", mh, tg, la)

	// Output:
	// MH=27 TS=36 LA=38
}

func ExampleResolveTaxReference() {
	pre := time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC)
	post := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	ref1961, _ := fintechin.ResolveTaxReference(fintechin.TaxRefTDS194C, pre)
	ref2025, _ := fintechin.ResolveTaxReference(fintechin.TaxRefTDS194C, post)
	form2025, _ := fintechin.ResolveTaxReference(fintechin.TaxRefForm26Q, post)

	fmt.Printf("Pre-2026: %s -> %s\n", ref1961.Act, ref1961.DualLabel)
	fmt.Printf("Post-2026: %s -> %s\n", ref2025.Act, ref2025.DualLabel)
	fmt.Printf("Form 26Q Post-2026: %s\n", form2025.DualLabel)

	// Output:
	// Pre-2026: ITA_1961 -> Section 194C
	// Post-2026: ITA_2025 -> Section 393 (194C of the 1961 Act)
	// Form 26Q Post-2026: Form 140 (Form 26Q)
}

func ExampleEvaluateDonation80G() {
	date2026 := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)

	upiRes, _ := fintechin.EvaluateDonation80G(fintechin.Donation80GInput{
		Amount:       fintechin.NewMoneyFromRupees(10_000),
		Mode:         fintechin.DonationModeUPI,
		DonationDate: date2026,
		DonorPAN:     "ABCPE1234F",
	})
	cashRes, _ := fintechin.EvaluateDonation80G(fintechin.Donation80GInput{
		Amount:       fintechin.NewMoneyFromRupees(2_500),
		Mode:         fintechin.DonationModeCash,
		DonationDate: date2026,
	})

	fmt.Printf("UPI: Eligible=%t Deduction=%s Section=%q Cert=%s Stmt=%s\n",
		upiRes.Eligible, upiRes.DeductionAmount, upiRes.SectionLabel, upiRes.CertificateForm, upiRes.StatementForm)
	fmt.Printf("Cash: Eligible=%t CashCapExceeded=%t Deduction=%s\n",
		cashRes.Eligible, cashRes.CashCapExceeded, cashRes.DeductionAmount)

	// Output:
	// UPI: Eligible=true Deduction=5000.00 Section="Section 133 (80G of the 1961 Act)" Cert=Form 114 Stmt=Form 113
	// Cash: Eligible=false CashCapExceeded=true Deduction=0.00
}

func ExampleCalculateCashRunway() {
	report, _ := fintechin.CalculateCashRunway(fintechin.CashRunwayInput{
		LiquidCash:             fintechin.NewMoneyFromRupees(6_00_000),
		MonthlyRecurringInflow: fintechin.NewMoneyFromRupees(1_00_000),
		MonthlyFixedOutflow:    fintechin.NewMoneyFromRupees(2_00_000),
		MonthlyVariableOutflow: fintechin.NewMoneyFromRupees(1_00_000),
		AsOfDate:               time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC),
	})

	fmt.Printf("Burn=%s Runway=%.2fm (%dd) Depletion=%s\n",
		report.MonthlyNetBurn, report.RunwayMonths(), report.RunwayDays, report.DepletionDate.Format("2006-01-02"))

	// Output:
	// Burn=200000.00 Runway=3.00m (90d) Depletion=2026-07-30
}

func ExampleProjectCashflow() {
	rows, _ := fintechin.ProjectCashflow(fintechin.CashflowScenarioInput{
		BaseFY:                fintechin.FinancialYear{Year: 2025},
		BaseRevenue:           fintechin.NewMoneyFromRupees(10_00_000),
		BaseFixedCost:         fintechin.NewMoneyFromRupees(6_00_000),
		BaseVariableCost:      fintechin.NewMoneyFromRupees(2_00_000),
		RevenueGrowthBps:      1000,
		FixedCostGrowthBps:    500,
		VariableCostGrowthBps: 1000,
		HorizonYears:          2,
	})

	for _, r := range rows {
		fmt.Printf("%s: Rev=%s Cost=%s Surplus=%s FixedRatio=%dbps\n",
			r.FY.Label(), r.ProjectedRevenue, r.ProjectedTotalCost, r.ProjectedSurplus, r.FixedCostRatioBps)
	}

	// Output:
	// FY 2026-27: Rev=1100000.00 Cost=850000.00 Surplus=250000.00 FixedRatio=7412bps
	// FY 2027-28: Rev=1210000.00 Cost=903500.00 Surplus=306500.00 FixedRatio=7322bps
}

func ExampleTDSPaymentCode() {
	asOf := time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)

	cInd, _ := fintechin.TDSPaymentCode("194C", fintechin.DeducteeKindIndividualHUF, asOf)
	aOther, _ := fintechin.TDSPaymentCode("194A(OTHER)", fintechin.DeducteeKindUnspecified, asOf)
	pre2026, _ := fintechin.TDSPaymentCode("194C", fintechin.DeducteeKindOther, time.Date(2026, time.March, 31, 0, 0, 0, 0, time.UTC))

	fmt.Printf("194C Ind/HUF: %s (%s)\n", cInd.PaymentCode, cInd.ChallanCode)
	fmt.Printf("194A Non-Bank: %s (%s)\n", aOther.PaymentCode, aOther.ChallanCode)
	fmt.Printf("Pre-2026: %s (%s)\n", pre2026.Act, pre2026.Citation)

	// Output:
	// 194C Ind/HUF: 393(1)-1023 (1023)
	// 194A Non-Bank: 393(1)-1022 (1022)
	// Pre-2026: ITA_1961 (Section 194C, Income-tax Act, 1961)
}

func ExampleDeducteeKindFromPAN() {
	ind, _ := fintechin.DeducteeKindFromPAN("ABCPE1234F")
	comp, _ := fintechin.DeducteeKindFromPAN("ABCCE1234F")
	fmt.Println(ind, comp)

	// Output:
	// INDIVIDUAL_HUF OTHER
}

func ExampleTDSPaymentCodeIST() {
	// 2026-03-31 18:30:00 UTC is 2026-04-01 00:00:00 IST (ITA 2025 commencement).
	utcInstant := time.Date(2026, time.March, 31, 18, 30, 0, 0, time.UTC)
	res, _ := fintechin.TDSPaymentCodeIST("194A(BANK-SENIOR)", fintechin.DeducteeKindUnspecified, utcInstant)
	fmt.Printf("%s: %s (%s)\n", res.Act, res.PaymentCode, res.ChallanCode)

	// Output:
	// ITA_2025: 393(1)-1020 (1020)
}

func ExampleValidateCashfreeWebhookAt() {
	secret := "cf_webhook_secret"
	payload := []byte(`{"type":"PAYMENT_SUCCESS_WEBHOOK","data":{"order":{"order_amount":"499.95"}}}`)
	now := time.Date(2026, time.May, 15, 12, 0, 0, 0, time.UTC)
	ts := strconv.FormatInt(now.Unix(), 10)

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write(payload)
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	fmt.Printf("At exact boundary: %v\n", fintechin.ValidateCashfreeWebhookAt(payload, sig, ts, secret, 5*time.Minute, now.Add(5*time.Minute)) == nil)
	fmt.Printf("Past +1ns expired: %v\n", fintechin.VerifyCashfreeWebhookAt(payload, sig, ts, secret, 5*time.Minute, now.Add(5*time.Minute+time.Nanosecond)))

	// Output:
	// At exact boundary: true
	// Past +1ns expired: false
}

func ExampleFlexPaise() {
	type cfOrder struct {
		AmountNum fintechin.FlexPaise `json:"amount_num"`
		AmountStr fintechin.FlexPaise `json:"amount_str"`
	}
	var o cfOrder
	_ = json.Unmarshal([]byte(`{"amount_num":499.95,"amount_str":"500"}`), &o)
	fmt.Printf("Num=%d paise (%s), Str=%d paise (%s)\n", o.AmountNum.Paise(), o.AmountNum.Money(), o.AmountStr.Paise(), o.AmountStr.Money())

	// Output:
	// Num=49995 paise (499.95), Str=50000 paise (500.00)
}

func ExampleNewGatewayRegistry() {
	reg := fintechin.NewGatewayRegistry()
	rzp, _ := fintechin.NewRazorpayAdapter(fintechin.RazorpayConfig{
		KeyID:     "rzp_test_key",
		KeySecret: "rzp_test_secret",
	})
	cf, _ := fintechin.NewCashfreeAdapter(fintechin.CashfreeConfig{
		ClientID:     "cf_test_client",
		ClientSecret: "cf_test_secret",
	})
	_ = reg.Register(rzp)
	_ = reg.Register(cf)

	fmt.Println(reg.Providers())

	// Output:
	// [cashfree razorpay]
}

func ExampleParseINRExact() {
	m, err := fintechin.ParseINRExact("₹1,234.50")
	fmt.Println(m.Paise(), err)

	_, err = fintechin.ParseINRExact("1.005")
	fmt.Println(errors.Is(err, fintechin.ErrSubPaisa))
	// Output:
	// 123450 <nil>
	// true
}
