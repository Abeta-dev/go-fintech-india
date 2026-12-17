# CodeGraph & Exported Symbol Index — `go-fintech-india` (v0.11.0)

> **Step 5 of the Mandatory Grounding Order** (`AGENTS.md` -> `docs/ARCHITECTURE.md` -> `docs/FLOWS.md` -> `skills/*/SKILL.md` -> **`docs/CODEGRAPH.md`** -> targeted source reads only for verification).

This deterministic AST index maps every production package, internal/external dependency edge, and exported symbol with exact `file:line` coordinates for `github.com/abeta-dev/go-fintech-india` (`v0.11.0`, Go `1.26.0`). Use it to jump directly to verified targets instead of scanning entire source trees.

## 1. Graph Summary

| Metric | Measured Value |
| :--- | :--- |
| **Module** | `github.com/abeta-dev/go-fintech-india` (`v0.11.0`) |
| **Indexed Go Packages** | `1` (`1` Depth-0 internal leaf packages) |
| **Domain Source Files** | `26` |
| **Exported AST Symbols** | `382` (types, interfaces, structs, functions, methods, consts, vars) |
| **Distinct External Packages Imported** | `0` |
| **Local Semantic Graph (Optional)** | `graphify-out/GRAPH_REPORT.md` & `graphify-out/graph.json` (gitignored local cache) |

## 2. Package Dependency Graph (DAG)

Zero third-party imports across the root package (`100%` Go standard library; verified by `./scripts/check_leaf_imports.sh`).

| Package | DAG Depth | Internal Imports | External Imports | Stdlib Imports | Exported Symbols |
| :--- | :---: | :--- | :--- | :---: | :---: |
| `.` | 0 | _none_ | _stdlib only_ | 26 | 382 |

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

### `challan.go` (12 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `StatutoryChallanType` | type | `challan.go:11` |
| `ChallanTypeEPF` | const | `challan.go:15` |
| `ChallanTypeESIC` | const | `challan.go:17` |
| `ChallanTypeTDS192` | const | `challan.go:20` |
| `EPFInterestRateAnnualBps` | const | `challan.go:25` |
| `ESICInterestRateAnnualBps` | const | `challan.go:27` |
| `TDS201LateDepositMonthlyRateBps` | const | `challan.go:30` |
| `ErrUnsupportedChallanType` | var | `challan.go:35` |
| `ErrInvalidWagePeriod` | var | `challan.go:37` |
| `StatutoryChallanDueDate` | func | `challan.go:45` |
| `CalculateSimpleAnnualInterest` | func | `challan.go:73` |
| `CalculateTDS201Interest` | func | `challan.go:92` |

### `currency.go` (5 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `AppendINR` | func | `currency.go:13` |
| `FormatINR` | func | `currency.go:65` |
| `AppendINRSymbol` | func | `currency.go:73` |
| `FormatINRSymbol` | func | `currency.go:129` |
| `ParseINR` | func | `currency.go:138` |

### `donation80g.go` (20 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `CashDonation80GLimit` | var | `donation80g.go:21` |
| `DonationPaymentMode` | type | `donation80g.go:24` |
| `DonationModeCash` | const | `donation80g.go:28` |
| `DonationModeUPI` | const | `donation80g.go:30` |
| `DonationModeNEFT` | const | `donation80g.go:32` |
| `DonationModeRTGS` | const | `donation80g.go:34` |
| `DonationModeIMPS` | const | `donation80g.go:36` |
| `DonationModeCheque` | const | `donation80g.go:38` |
| `DonationModeDD` | const | `donation80g.go:40` |
| `DonationModeCard` | const | `donation80g.go:42` |
| `DonationModeBankTransfer` | const | `donation80g.go:44` |
| `Donation80GInput` | struct | `donation80g.go:49` |
| `Donation80GResult` | struct | `donation80g.go:60` |
| `ErrInvalidDonationAmount` | var | `donation80g.go:73` |
| `ErrInvalidDonationMode` | var | `donation80g.go:75` |
| `ErrInvalidDonationDate` | var | `donation80g.go:77` |
| `ErrInvalidDoneeURN` | var | `donation80g.go:79` |
| `ErrInvalidDeductionRate` | var | `donation80g.go:81` |
| `IsCashDonationOver80GCap` | func | `donation80g.go:120` |
| `EvaluateDonation80G` | func | `donation80g.go:139` |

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

### `gratuity.go` (4 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `GratuityCeilingPaise` | const | `gratuity.go:12` |
| `GratuityInput` | struct | `gratuity.go:22` |
| `GratuityBreakdown` | struct | `gratuity.go:33` |
| `CalculateGratuity` | func | `gratuity.go:76` |

### `gst_tax.go` (21 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `SupplyType` | type | `gst_tax.go:9` |
| `SupplyIntraState` | const | `gst_tax.go:13` |
| `SupplyInterState` | const | `gst_tax.go:15` |
| `GSTSlab0` | const | `gst_tax.go:20` |
| `GSTSlab025` | const | `gst_tax.go:21` |
| `GSTSlab3` | const | `gst_tax.go:22` |
| `GSTSlab5` | const | `gst_tax.go:23` |
| `GSTSlab12` | const | `gst_tax.go:24` |
| `GSTSlab18` | const | `gst_tax.go:25` |
| `GSTSlab28` | const | `gst_tax.go:26` |
| `ErrInvalidGSTRate` | var | `gst_tax.go:31` |
| `ErrNegativeTaxableAmount` | var | `gst_tax.go:33` |
| `ErrGSTAmountOverflow` | var | `gst_tax.go:35` |
| `GSTBreakdown` | struct | `gst_tax.go:40` |
| `IsValidGSTStateCode` | func | `gst_tax.go:54` |
| `CalculateGSTAmount` | func | `gst_tax.go:65` |
| `CalculateTaxableFromInclusive` | func | `gst_tax.go:82` |
| `CalculateGSTByState` | func | `gst_tax.go:142` |
| `CalculateGSTFromInclusiveByState` | func | `gst_tax.go:164` |
| `CalculateGST` | func | `gst_tax.go:178` |
| `CalculateGSTFromInclusive` | func | `gst_tax.go:188` |

### `gstin.go` (11 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidGSTINLength` | var | `gstin.go:10` |
| `ErrInvalidGSTINFormat` | var | `gstin.go:12` |
| `ErrInvalidStateCode` | var | `gstin.go:14` |
| `ErrInvalidGSTINChecksum` | var | `gstin.go:16` |
| `StateCodeFromAbbrev` | func | `gstin.go:121` |
| `StateName` | func | `gstin.go:131` |
| `StateCode` | func | `gstin.go:140` |
| `ExtractPAN` | func | `gstin.go:149` |
| `CalculateGSTINChecksum` | func | `gstin.go:163` |
| `ValidateGSTIN` | func | `gstin.go:207` |
| `IsValidGSTIN` | func | `gstin.go:245` |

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
| `Money` | struct | `money.go:16` |
| `NewMoney` | func | `money.go:21` |
| `NewMoneyFromRupees` | func | `money.go:28` |
| `NewMoneyFromFloat` | func | `money.go:34` |
| `Money.Paise` | method | `money.go:39` |
| `Money.Rupees` | method | `money.go:44` |
| `Money.Float64` | method | `money.go:49` |
| `Money.IsZero` | method | `money.go:54` |
| `Money.IsPositive` | method | `money.go:59` |
| `Money.IsNegative` | method | `money.go:64` |
| `Money.Abs` | method | `money.go:69` |
| `Money.Negate` | method | `money.go:77` |
| `Money.Add` | method | `money.go:82` |
| `Money.Sub` | method | `money.go:87` |
| `Money.Mul` | method | `money.go:92` |
| `Money.Split` | method | `money.go:98` |
| `Money.Allocate` | method | `money.go:163` |
| `Money.String` | method | `money.go:236` |
| `Money.Value` | method | `money.go:247` |
| `*Money.Scan` | method | `money.go:252` |
| `Money.MarshalJSON` | method | `money.go:291` |
| `*Money.UnmarshalJSON` | method | `money.go:302` |
| `Money.MarshalText` | method | `money.go:374` |
| `*Money.UnmarshalText` | method | `money.go:379` |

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

### `payroll_epf_esic.go` (19 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `EPFWageCeilingPaise` | const | `payroll_epf_esic.go:16` |
| `EPSMonthlyCapPaise` | const | `payroll_epf_esic.go:18` |
| `ESICWageCeilingPaise` | const | `payroll_epf_esic.go:20` |
| `ESICPwDWageCeilingPaise` | const | `payroll_epf_esic.go:22` |
| `EPFEDLIRateBps` | const | `payroll_epf_esic.go:24` |
| `EPFAdminChargeRateBps` | const | `payroll_epf_esic.go:26` |
| `EPFWagesInput` | struct | `payroll_epf_esic.go:40` |
| `EPFOptions` | struct | `payroll_epf_esic.go:49` |
| `EPFBreakdown` | struct | `payroll_epf_esic.go:63` |
| `ESICOptions` | struct | `payroll_epf_esic.go:79` |
| `ESICBreakdown` | struct | `payroll_epf_esic.go:90` |
| `PayrollStatutoryRow` | struct | `payroll_epf_esic.go:100` |
| `CalculateEPFWithOptions` | func | `payroll_epf_esic.go:211` |
| `CalculateEPF` | func | `payroll_epf_esic.go:269` |
| `CalculateESICWithOptions` | func | `payroll_epf_esic.go:276` |
| `CalculateESIC` | func | `payroll_epf_esic.go:307` |
| `RenderEPFECR` | func | `payroll_epf_esic.go:324` |
| `WriteESICCSV` | func | `payroll_epf_esic.go:361` |
| `RenderESICCSV` | func | `payroll_epf_esic.go:394` |

### `payroll_tds24q.go` (20 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TaxRegime` | type | `payroll_tds24q.go:13` |
| `TaxRegimeNew` | const | `payroll_tds24q.go:17` |
| `TaxRegimeOld` | const | `payroll_tds24q.go:19` |
| `AgeBracket` | type | `payroll_tds24q.go:23` |
| `AgeBelow60` | const | `payroll_tds24q.go:27` |
| `AgeSenior60` | const | `payroll_tds24q.go:29` |
| `AgeSuperSenior` | const | `payroll_tds24q.go:31` |
| `NewRegimeStandardDeductionPaise` | const | `payroll_tds24q.go:37` |
| `NewRegimeRebate87ALimitPaise` | const | `payroll_tds24q.go:40` |
| `OldRegimeStandardDeductionPaise` | const | `payroll_tds24q.go:43` |
| `OldRegimeRebate87ALimitPaise` | const | `payroll_tds24q.go:46` |
| `OldRegimeRebate87AMaxPaise` | const | `payroll_tds24q.go:49` |
| `HealthEducationCessRateBps` | const | `payroll_tds24q.go:51` |
| `TDS24QInput` | struct | `payroll_tds24q.go:100` |
| `TDS24QEstimate` | struct | `payroll_tds24q.go:114` |
| `TDS24QRow` | struct | `payroll_tds24q.go:133` |
| `CalculateTDS24Q` | func | `payroll_tds24q.go:339` |
| `CalculateMonthlyTDS24Q` | func | `payroll_tds24q.go:347` |
| `WriteTDS24QCSV` | func | `payroll_tds24q.go:359` |
| `RenderTDS24QCSV` | func | `payroll_tds24q.go:394` |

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

### `runway.go` (10 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `CashRunwayInput` | struct | `runway.go:23` |
| `CashRunwayReport` | struct | `runway.go:35` |
| `CashRunwayReport.RunwayMonths` | method | `runway.go:47` |
| `CashflowScenarioInput` | struct | `runway.go:53` |
| `CashflowYearProjection` | struct | `runway.go:66` |
| `ErrInvalidRunwayInput` | var | `runway.go:79` |
| `ErrInvalidHorizon` | var | `runway.go:81` |
| `ErrProjectionOverflow` | var | `runway.go:83` |
| `CalculateCashRunway` | func | `runway.go:137` |
| `ProjectCashflow` | func | `runway.go:194` |

### `tally_xml.go` (20 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TallyVoucherType` | type | `tally_xml.go:15` |
| `TallyVoucherReceipt` | const | `tally_xml.go:19` |
| `TallyVoucherPayment` | const | `tally_xml.go:21` |
| `TallyVoucherJournal` | const | `tally_xml.go:23` |
| `TallyVoucherContra` | const | `tally_xml.go:25` |
| `TallyVoucherSales` | const | `tally_xml.go:27` |
| `TallyVoucherPurchase` | const | `tally_xml.go:29` |
| `TallyVoucherCreditNote` | const | `tally_xml.go:31` |
| `TallyVoucherDebitNote` | const | `tally_xml.go:33` |
| `ErrEmptyTallyCompanyName` | var | `tally_xml.go:38` |
| `ErrUnsupportedTallyVoucher` | var | `tally_xml.go:40` |
| `ErrInvalidTallyVoucherDate` | var | `tally_xml.go:42` |
| `ErrEmptyTallyLedgerEntries` | var | `tally_xml.go:44` |
| `ErrEmptyTallyLedgerName` | var | `tally_xml.go:46` |
| `ErrInvalidTallyEntryAmount` | var | `tally_xml.go:48` |
| `ErrUnbalancedTallyVoucher` | var | `tally_xml.go:50` |
| `TallyLedgerEntry` | struct | `tally_xml.go:56` |
| `TallyVoucher` | struct | `tally_xml.go:62` |
| `WriteTallyVouchersXML` | func | `tally_xml.go:248` |
| `RenderTallyVouchersXML` | func | `tally_xml.go:269` |

### `taxref.go` (25 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TaxActVersion` | type | `taxref.go:11` |
| `TaxAct1961` | const | `taxref.go:15` |
| `TaxAct2025` | const | `taxref.go:17` |
| `IncomeTaxAct2025EffectiveDate` | var | `taxref.go:34` |
| `TaxRefKey` | type | `taxref.go:38` |
| `TaxRefTDS192` | const | `taxref.go:42` |
| `TaxRefTDS194C` | const | `taxref.go:46` |
| `TaxRefTDS194H` | const | `taxref.go:48` |
| `TaxRefTDS194I` | const | `taxref.go:50` |
| `TaxRefTDS194J` | const | `taxref.go:52` |
| `TaxRefTDS194O` | const | `taxref.go:54` |
| `TaxRefTDS194Q` | const | `taxref.go:56` |
| `TaxRefTDS194R` | const | `taxref.go:58` |
| `TaxRefSection80G` | const | `taxref.go:60` |
| `TaxRefSection11` | const | `taxref.go:62` |
| `TaxRefSection12AB` | const | `taxref.go:64` |
| `TaxRefForm24Q` | const | `taxref.go:66` |
| `TaxRefForm26Q` | const | `taxref.go:68` |
| `TaxRefForm10BD` | const | `taxref.go:70` |
| `TaxRefForm10BE` | const | `taxref.go:72` |
| `TaxReference` | struct | `taxref.go:77` |
| `ErrUnknownTaxRefKey` | var | `taxref.go:91` |
| `ActiveTaxAct` | func | `taxref.go:211` |
| `ResolveTaxReference` | func | `taxref.go:223` |
| `ListTaxReferences` | func | `taxref.go:255` |

### `tds.go` (26 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TDSSection` | type | `tds.go:9` |
| `TDSSection194CIndividual` | const | `tds.go:15` |
| `TDSSection194COther` | const | `tds.go:19` |
| `TDSSection194JTechnical` | const | `tds.go:21` |
| `TDSSection194JProfessional` | const | `tds.go:23` |
| `TDSSection194HCommission` | const | `tds.go:25` |
| `TDSSection194IPlant` | const | `tds.go:27` |
| `TDSSection194ILandBuilding` | const | `tds.go:29` |
| `TDSSection194QPurchase` | const | `tds.go:31` |
| `TDSSection194OECommerce` | const | `tds.go:33` |
| `TDSSection194RBenefit` | const | `tds.go:35` |
| `Section206AARateBps` | const | `tds.go:42` |
| `Section206AA194OQRateBps` | const | `tds.go:47` |
| `ErrUnsupportedTDSSection` | var | `tds.go:52` |
| `ErrNegativeTDSAmount` | var | `tds.go:54` |
| `ErrTDSAmountOverflow` | var | `tds.go:56` |
| `ErrInvalidFinancialYear` | var | `tds.go:58` |
| `ErrInvalidTDSRate` | var | `tds.go:60` |
| `TDSBreakdown` | struct | `tds.go:64` |
| `TDSThresholdRule` | struct | `tds.go:77` |
| `TDSThresholdBreakdown` | struct | `tds.go:86` |
| `CalculateBaseTDS` | func | `tds.go:254` |
| `TDSRateBps` | func | `tds.go:267` |
| `TDSThreshold` | func | `tds.go:293` |
| `CalculateTDS` | func | `tds.go:310` |
| `CalculateTDSWithThreshold` | func | `tds.go:378` |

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
