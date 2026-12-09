# CodeGraph & Exported Symbol Index — `go-fintech-india` (v0.7.0)

> **Step 5 of the Mandatory Grounding Order** (`AGENTS.md` -> `docs/ARCHITECTURE.md` -> `docs/FLOWS.md` -> `skills/*/SKILL.md` -> **`docs/CODEGRAPH.md`** -> targeted source reads only for verification).

This deterministic AST index maps every production package, internal/external dependency edge, and exported symbol with exact `file:line` coordinates for `github.com/abeta-dev/go-fintech-india` (`v0.7.0`, Go `1.26.0`). Use it to jump directly to verified targets instead of scanning entire source trees.

## 1. Graph Summary

| Metric | Measured Value |
| :--- | :--- |
| **Module** | `github.com/abeta-dev/go-fintech-india` (`v0.7.0`) |
| **Indexed Go Packages** | `1` (`1` Depth-0 internal leaf packages) |
| **Exported AST Symbols** | `270` (types, interfaces, structs, functions, methods, consts, vars) |
| **Distinct External Packages Imported** | `0` |
| **Local Semantic Graph (Optional)** | `graphify-out/GRAPH_REPORT.md` & `graphify-out/graph.json` (gitignored local cache) |

## 2. Package Dependency Graph (DAG)

Zero third-party imports across the root package (`100%` Go standard library; verified by `./scripts/check_leaf_imports.sh`).

| Package | DAG Depth | Internal Imports | External Imports | Stdlib Imports | Exported Symbols |
| :--- | :---: | :--- | :--- | :---: | :---: |
| `.` | 0 | _none_ | _stdlib only_ | 24 | 270 |

## 3. Exported Symbol Coordinates (`file:line`)

Use these exact `file:line` coordinates in **Step 6** to verify signatures and edge cases without broad directory scans.

### `aadhaar.go` (9 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidAadhaarLength` | var | `aadhaar.go:10` |
| `ErrInvalidAadhaarFormat` | var | `aadhaar.go:12` |
| `ErrAadhaarStartsWithZeroOrOne` | var | `aadhaar.go:14` |
| `ErrInvalidAadhaarChecksum` | var | `aadhaar.go:16` |
| `CalculateVerhoeffCheckDigit` | func | `aadhaar.go:50` |
| `ValidateAadhaar` | func | `aadhaar.go:72` |
| `IsValidAadhaar` | func | `aadhaar.go:125` |
| `MaskAadhaar` | func | `aadhaar.go:131` |
| `FormatAadhaar` | func | `aadhaar.go:150` |

### `account.go` (6 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidBankAccountLength` | var | `account.go:10` |
| `ErrInvalidBankAccountFormat` | var | `account.go:12` |
| `ErrInvalidBankAccountAllZeros` | var | `account.go:14` |
| `ValidateBankAccount` | func | `account.go:22` |
| `IsValidBankAccount` | func | `account.go:48` |
| `MaskBankAccount` | func | `account.go:54` |

### `aging.go` (18 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `AgingBucket` | type | `aging.go:8` |
| `Bucket0To30` | const | `aging.go:11` |
| `Bucket31To60` | const | `aging.go:12` |
| `Bucket61To90` | const | `aging.go:13` |
| `Bucket91To180` | const | `aging.go:14` |
| `BucketAbove180` | const | `aging.go:15` |
| `AllAgingBuckets` | var | `aging.go:19` |
| `AgingBucket.String` | method | `aging.go:28` |
| `CategorizeAging` | func | `aging.go:35` |
| `AgingItem` | struct | `aging.go:55` |
| `AgingReport` | struct | `aging.go:63` |
| `NewAgingReport` | func | `aging.go:75` |
| `*AgingReport.Add` | method | `aging.go:83` |
| `*AgingReport.AddInvoice` | method | `aging.go:88` |
| `*AgingReport.BucketAmount` | method | `aging.go:112` |
| `*AgingReport.TotalAmount` | method | `aging.go:130` |
| `*AgingReport.Count` | method | `aging.go:135` |
| `*AgingReport.Percentage` | method | `aging.go:140` |

### `currency.go` (5 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `AppendINR` | func | `currency.go:13` |
| `FormatINR` | func | `currency.go:65` |
| `AppendINRSymbol` | func | `currency.go:73` |
| `FormatINRSymbol` | func | `currency.go:129` |
| `ParseINR` | func | `currency.go:138` |

### `fy.go` (14 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `FinancialYear` | struct | `fy.go:13` |
| `FinancialYear.Label` | method | `fy.go:18` |
| `FinancialYear.AssessmentYear` | method | `fy.go:24` |
| `FinancialYear.StartDate` | method | `fy.go:31` |
| `FinancialYear.EndDate` | method | `fy.go:36` |
| `FinancialYear.Quarter` | method | `fy.go:42` |
| `FinancialYear.Contains` | method | `fy.go:47` |
| `FinancialYear.AdvanceTaxDueDates` | method | `fy.go:55` |
| `Quarter` | func | `fy.go:61` |
| `FYFromDate` | func | `fy.go:75` |
| `CurrentFY` | func | `fy.go:84` |
| `ParseFY` | func | `fy.go:90` |
| `AdvanceTaxInstallment` | struct | `fy.go:158` |
| `AdvanceTaxDueDates` | func | `fy.go:170` |

### `gst_tax.go` (14 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `SupplyType` | type | `gst_tax.go:6` |
| `SupplyIntraState` | const | `gst_tax.go:10` |
| `SupplyInterState` | const | `gst_tax.go:12` |
| `GSTSlab0` | const | `gst_tax.go:17` |
| `GSTSlab5` | const | `gst_tax.go:18` |
| `GSTSlab12` | const | `gst_tax.go:19` |
| `GSTSlab18` | const | `gst_tax.go:20` |
| `GSTSlab28` | const | `gst_tax.go:21` |
| `ErrInvalidGSTRate` | var | `gst_tax.go:26` |
| `ErrNegativeTaxableAmount` | var | `gst_tax.go:28` |
| `GSTBreakdown` | struct | `gst_tax.go:33` |
| `IsValidGSTStateCode` | func | `gst_tax.go:47` |
| `CalculateGSTByState` | func | `gst_tax.go:58` |
| `CalculateGST` | func | `gst_tax.go:103` |

### `gstin.go` (10 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidGSTINLength` | var | `gstin.go:9` |
| `ErrInvalidGSTINFormat` | var | `gstin.go:11` |
| `ErrInvalidStateCode` | var | `gstin.go:13` |
| `ErrInvalidGSTINChecksum` | var | `gstin.go:15` |
| `StateName` | func | `gstin.go:63` |
| `StateCode` | func | `gstin.go:72` |
| `ExtractPAN` | func | `gstin.go:81` |
| `CalculateGSTINChecksum` | func | `gstin.go:95` |
| `ValidateGSTIN` | func | `gstin.go:139` |
| `IsValidGSTIN` | func | `gstin.go:177` |

### `ifsc.go` (9 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidIFSCLength` | var | `ifsc.go:9` |
| `ErrInvalidIFSCBankCode` | var | `ifsc.go:11` |
| `ErrInvalidIFSCFifthChar` | var | `ifsc.go:13` |
| `ErrInvalidIFSCBranchCode` | var | `ifsc.go:15` |
| `ValidateIFSC` | func | `ifsc.go:69` |
| `IsValidIFSC` | func | `ifsc.go:99` |
| `BankCode` | func | `ifsc.go:104` |
| `BranchCode` | func | `ifsc.go:112` |
| `BankNameFromIFSC` | func | `ifsc.go:120` |

### `ifsc_resolver.go` (15 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrBranchNotFound` | var | `ifsc_resolver.go:18` |
| `BankBranch` | struct | `ifsc_resolver.go:22` |
| `IFSCResolver` | interface | `ifsc_resolver.go:38` |
| `OfflineIFSCResolver` | struct | `ifsc_resolver.go:50` |
| `NewOfflineIFSCResolver` | func | `ifsc_resolver.go:53` |
| `*OfflineIFSCResolver.Resolve` | method | `ifsc_resolver.go:76` |
| `HTTPResolver` | struct | `ifsc_resolver.go:97` |
| `HTTPResolverOption` | type | `ifsc_resolver.go:103` |
| `WithHTTPClient` | func | `ifsc_resolver.go:106` |
| `WithBaseURL` | func | `ifsc_resolver.go:115` |
| `NewHTTPResolver` | func | `ifsc_resolver.go:124` |
| `*HTTPResolver.Resolve` | method | `ifsc_resolver.go:159` |
| `FallbackResolver` | struct | `ifsc_resolver.go:232` |
| `NewFallbackResolver` | func | `ifsc_resolver.go:238` |
| `*FallbackResolver.Resolve` | method | `ifsc_resolver.go:247` |

### `micr.go` (8 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidMICRLength` | var | `micr.go:9` |
| `ErrInvalidMICRFormat` | var | `micr.go:11` |
| `ErrInvalidMICRAllZeros` | var | `micr.go:13` |
| `ValidateMICR` | func | `micr.go:23` |
| `IsValidMICR` | func | `micr.go:47` |
| `MICRCityCode` | func | `micr.go:52` |
| `MICRBankCode` | func | `micr.go:60` |
| `MICRBranchCode` | func | `micr.go:68` |

### `money.go` (24 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `Money` | struct | `money.go:15` |
| `NewMoney` | func | `money.go:20` |
| `NewMoneyFromRupees` | func | `money.go:25` |
| `NewMoneyFromFloat` | func | `money.go:31` |
| `Money.Paise` | method | `money.go:36` |
| `Money.Rupees` | method | `money.go:41` |
| `Money.Float64` | method | `money.go:46` |
| `Money.IsZero` | method | `money.go:51` |
| `Money.IsPositive` | method | `money.go:56` |
| `Money.IsNegative` | method | `money.go:61` |
| `Money.Abs` | method | `money.go:66` |
| `Money.Negate` | method | `money.go:74` |
| `Money.Add` | method | `money.go:79` |
| `Money.Sub` | method | `money.go:84` |
| `Money.Mul` | method | `money.go:89` |
| `Money.Split` | method | `money.go:95` |
| `Money.Allocate` | method | `money.go:123` |
| `Money.String` | method | `money.go:185` |
| `Money.Value` | method | `money.go:196` |
| `*Money.Scan` | method | `money.go:201` |
| `Money.MarshalJSON` | method | `money.go:240` |
| `*Money.UnmarshalJSON` | method | `money.go:251` |
| `Money.MarshalText` | method | `money.go:323` |
| `*Money.UnmarshalText` | method | `money.go:328` |

### `pan.go` (30 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidPANLength` | var | `pan.go:12` |
| `ErrInvalidPANFormat` | var | `pan.go:14` |
| `ErrInvalidPANEntityType` | var | `pan.go:16` |
| `PANEntityType` | type | `pan.go:20` |
| `EntityTypeIndividual` | const | `pan.go:23` |
| `EntityTypeCompany` | const | `pan.go:24` |
| `EntityTypeHUF` | const | `pan.go:25` |
| `EntityTypeFirm` | const | `pan.go:26` |
| `EntityTypeAOP` | const | `pan.go:27` |
| `EntityTypeTrust` | const | `pan.go:28` |
| `EntityTypeBOI` | const | `pan.go:29` |
| `EntityTypeLocalAuthority` | const | `pan.go:30` |
| `EntityTypeArtificialJuridicalPerson` | const | `pan.go:31` |
| `EntityTypeGovernmentAgency` | const | `pan.go:32` |
| `EntityIndividual` | const | `pan.go:35` |
| `EntityCompany` | const | `pan.go:36` |
| `EntityHUF` | const | `pan.go:37` |
| `EntityFirm` | const | `pan.go:38` |
| `EntityAOP` | const | `pan.go:39` |
| `EntityTrust` | const | `pan.go:40` |
| `EntityBOI` | const | `pan.go:41` |
| `EntityLocalAuthority` | const | `pan.go:42` |
| `EntityArtificialJuridicalPerson` | const | `pan.go:43` |
| `EntityGovernmentAgency` | const | `pan.go:44` |
| `ValidatePAN` | func | `pan.go:50` |
| `IsValidPAN` | func | `pan.go:80` |
| `EntityType` | func | `pan.go:95` |
| `EntityTypeFromPAN` | func | `pan.go:127` |
| `MatchesSurname` | func | `pan.go:133` |
| `MaskPAN` | func | `pan.go:147` |

### `payroll_epf_esic.go` (11 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `EPFWageCeilingPaise` | const | `payroll_epf_esic.go:15` |
| `EPSMonthlyCapPaise` | const | `payroll_epf_esic.go:17` |
| `ESICWageCeilingPaise` | const | `payroll_epf_esic.go:19` |
| `EPFBreakdown` | struct | `payroll_epf_esic.go:31` |
| `ESICBreakdown` | struct | `payroll_epf_esic.go:45` |
| `PayrollStatutoryRow` | struct | `payroll_epf_esic.go:55` |
| `CalculateEPF` | func | `payroll_epf_esic.go:72` |
| `CalculateESIC` | func | `payroll_epf_esic.go:102` |
| `RenderEPFECR` | func | `payroll_epf_esic.go:134` |
| `WriteESICCSV` | func | `payroll_epf_esic.go:170` |
| `RenderESICCSV` | func | `payroll_epf_esic.go:203` |

### `payroll_tds24q.go` (8 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `NewRegimeStandardDeductionPaise` | const | `payroll_tds24q.go:15` |
| `NewRegimeRebate87ALimitPaise` | const | `payroll_tds24q.go:18` |
| `HealthEducationCessRateBps` | const | `payroll_tds24q.go:20` |
| `TDS24QEstimate` | struct | `payroll_tds24q.go:42` |
| `TDS24QRow` | struct | `payroll_tds24q.go:57` |
| `CalculateMonthlyTDS24Q` | func | `payroll_tds24q.go:98` |
| `WriteTDS24QCSV` | func | `payroll_tds24q.go:147` |
| `RenderTDS24QCSV` | func | `payroll_tds24q.go:182` |

### `phone.go` (7 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidMobileLength` | var | `phone.go:10` |
| `ErrInvalidMobileFormat` | var | `phone.go:12` |
| `ErrInvalidMobileStartDigit` | var | `phone.go:14` |
| `NormalizeMobile` | func | `phone.go:19` |
| `ValidateMobile` | func | `phone.go:83` |
| `IsValidMobile` | func | `phone.go:89` |
| `FormatE164` | func | `phone.go:95` |

### `pii.go` (25 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `PIIType` | type | `pii.go:14` |
| `PIITypeGSTIN` | const | `pii.go:18` |
| `PIITypePAN` | const | `pii.go:20` |
| `PIITypeAadhaar` | const | `pii.go:22` |
| `PIITypeIFSC` | const | `pii.go:24` |
| `PIITypePhone` | const | `pii.go:26` |
| `PIITypeUPI` | const | `pii.go:28` |
| `PIITypeOTP` | const | `pii.go:30` |
| `RedactionMode` | type | `pii.go:34` |
| `RedactPlaceholder` | const | `pii.go:38` |
| `RedactMask` | const | `pii.go:41` |
| `RedactHash` | const | `pii.go:44` |
| `PIIMatch` | struct | `pii.go:48` |
| `PIIOption` | type | `pii.go:57` |
| `AllPIITypes` | func | `pii.go:120` |
| `WithPIITypes` | func | `pii.go:133` |
| `WithRedactionMode` | func | `pii.go:145` |
| `WithRedactionSalt` | func | `pii.go:153` |
| `WithAllowlist` | func | `pii.go:161` |
| `WithDefaultTestAllowlist` | func | `pii.go:172` |
| `WithRequireKnownIFSCBank` | func | `pii.go:177` |
| `WithRequireKnownUPIHandle` | func | `pii.go:185` |
| `WithCustomRedactor` | func | `pii.go:192` |
| `ScanText` | func | `pii.go:211` |
| `RedactText` | func | `pii.go:265` |

### `tally_xml.go` (17 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TallyVoucherType` | type | `tally_xml.go:15` |
| `TallyVoucherReceipt` | const | `tally_xml.go:19` |
| `TallyVoucherPayment` | const | `tally_xml.go:21` |
| `TallyVoucherJournal` | const | `tally_xml.go:23` |
| `TallyVoucherContra` | const | `tally_xml.go:25` |
| `TallyVoucherSales` | const | `tally_xml.go:27` |
| `ErrEmptyTallyCompanyName` | var | `tally_xml.go:32` |
| `ErrUnsupportedTallyVoucher` | var | `tally_xml.go:34` |
| `ErrInvalidTallyVoucherDate` | var | `tally_xml.go:36` |
| `ErrEmptyTallyLedgerEntries` | var | `tally_xml.go:38` |
| `ErrEmptyTallyLedgerName` | var | `tally_xml.go:40` |
| `ErrInvalidTallyEntryAmount` | var | `tally_xml.go:42` |
| `ErrUnbalancedTallyVoucher` | var | `tally_xml.go:44` |
| `TallyLedgerEntry` | struct | `tally_xml.go:50` |
| `TallyVoucher` | struct | `tally_xml.go:56` |
| `WriteTallyVouchersXML` | func | `tally_xml.go:215` |
| `RenderTallyVouchersXML` | func | `tally_xml.go:235` |

### `tds.go` (16 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TDSSection` | type | `tds.go:6` |
| `TDSSection194CIndividual` | const | `tds.go:10` |
| `TDSSection194COther` | const | `tds.go:12` |
| `TDSSection194JTechnical` | const | `tds.go:14` |
| `TDSSection194JProfessional` | const | `tds.go:16` |
| `TDSSection194HCommission` | const | `tds.go:18` |
| `TDSSection194IPlant` | const | `tds.go:20` |
| `TDSSection194ILandBuilding` | const | `tds.go:22` |
| `TDSSection194QPurchase` | const | `tds.go:24` |
| `TDSSection194OECommerce` | const | `tds.go:26` |
| `Section206AARateBps` | const | `tds.go:31` |
| `ErrUnsupportedTDSSection` | var | `tds.go:35` |
| `ErrNegativeTDSAmount` | var | `tds.go:37` |
| `TDSBreakdown` | struct | `tds.go:41` |
| `TDSRateBps` | func | `tds.go:52` |
| `CalculateTDS` | func | `tds.go:69` |

### `upi.go` (13 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidUPIFormat` | var | `upi.go:12` |
| `ErrInvalidUPIUsername` | var | `upi.go:14` |
| `ErrInvalidUPIHandle` | var | `upi.go:16` |
| `ErrInvalidUPIScheme` | var | `upi.go:18` |
| `ErrInvalidUPIMissingPayee` | var | `upi.go:20` |
| `ErrInvalidUPICRLF` | var | `upi.go:22` |
| `ErrInvalidUPIAmount` | var | `upi.go:24` |
| `UPIParams` | struct | `upi.go:72` |
| `ValidateUPI` | func | `upi.go:89` |
| `IsValidUPI` | func | `upi.go:151` |
| `IsKnownPSPHandle` | func | `upi.go:156` |
| `GenerateUPIURI` | func | `upi.go:169` |
| `ParseUPIURI` | func | `upi.go:231` |

### `webhook.go` (9 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidSignature` | var | `webhook.go:19` |
| `ErrExpiredWebhook` | var | `webhook.go:21` |
| `ErrMalformedWebhook` | var | `webhook.go:23` |
| `VerifyRazorpayWebhook` | func | `webhook.go:30` |
| `ValidateRazorpayWebhook` | func | `webhook.go:36` |
| `VerifyCashfreeWebhook` | func | `webhook.go:57` |
| `ValidateCashfreeWebhook` | func | `webhook.go:64` |
| `VerifyPhonePeWebhook` | func | `webhook.go:112` |
| `ValidatePhonePeWebhook` | func | `webhook.go:119` |

### `words.go` (2 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `NumberToIndianWords` | func | `words.go:34` |
| `InWords` | func | `words.go:87` |

## 4. Verification Lookup Commands

Before reading full source files, verify a symbol signature directly with `go doc`:

```bash
go doc github.com/abeta-dev/go-fintech-india.<SymbolName>
```
