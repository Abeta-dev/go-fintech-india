# CodeGraph & Exported Symbol Index — `go-fintech-india` (v0.18.0)

> **Step 5 of the Mandatory Grounding Order** (`AGENTS.md` -> `docs/ARCHITECTURE.md` -> `docs/FLOWS.md` -> `skills/*/SKILL.md` -> **`docs/CODEGRAPH.md`** -> targeted source reads only for verification).

This deterministic AST index maps every production package, internal/external dependency edge, and exported symbol with exact `file:line` coordinates for `github.com/abeta-dev/go-fintech-india` (`v0.18.0`, Go `1.26.0`). Use it to jump directly to verified targets instead of scanning entire source trees.

## 1. Graph Summary

| Metric | Measured Value |
| :--- | :--- |
| **Module** | `github.com/abeta-dev/go-fintech-india` (`v0.18.0`) |
| **Indexed Go Packages** | `1` (`1` Depth-0 internal leaf packages) |
| **Domain Source Files** | `31` |
| **Exported AST Symbols** | `479` (types, interfaces, structs, functions, methods, consts, vars) |
| **Distinct External Packages Imported** | `0` |
| **Local Semantic Graph (Optional)** | `graphify-out/GRAPH_REPORT.md` & `graphify-out/graph.json` (gitignored local cache) |

## 2. Package Dependency Graph (DAG)

Zero third-party imports across the root package (`100%` Go standard library; verified by `./scripts/check_leaf_imports.sh`).

| Package | DAG Depth | Internal Imports | External Imports | Stdlib Imports | Exported Symbols |
| :--- | :---: | :--- | :--- | :---: | :---: |
| `.` | 0 | _none_ | _stdlib only_ | 28 | 479 |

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

### `aging.go` (19 symbols)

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
| `*AgingReport.AddInvoiceChecked` | method | `aging.go:90` |
| `*AgingReport.AddInvoice` | method | `aging.go:130` |
| `*AgingReport.BucketAmount` | method | `aging.go:144` |
| `*AgingReport.TotalAmount` | method | `aging.go:162` |
| `*AgingReport.Count` | method | `aging.go:167` |
| `*AgingReport.Percentage` | method | `aging.go:172` |

### `challan.go` (13 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `StatutoryChallanType` | type | `challan.go:13` |
| `ChallanTypeEPF` | const | `challan.go:17` |
| `ChallanTypeESIC` | const | `challan.go:19` |
| `ChallanTypeTDS192` | const | `challan.go:22` |
| `EPFInterestRateAnnualBps` | const | `challan.go:27` |
| `ESICInterestRateAnnualBps` | const | `challan.go:29` |
| `TDS201LateDepositMonthlyRateBps` | const | `challan.go:32` |
| `ErrUnsupportedChallanType` | var | `challan.go:37` |
| `ErrInvalidWagePeriod` | var | `challan.go:39` |
| `StatutoryChallanDueDate` | func | `challan.go:47` |
| `CalculateSimpleAnnualInterest` | func | `challan.go:106` |
| `CalculateTDS201Interest` | func | `challan.go:137` |
| `CalculateTDS201InterestRule119A` | func | `challan.go:147` |

### `currency.go` (7 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `AppendINR` | func | `currency.go:13` |
| `FormatINR` | func | `currency.go:65` |
| `AppendINRSymbol` | func | `currency.go:73` |
| `FormatINRSymbol` | func | `currency.go:129` |
| `ErrSubPaisa` | var | `currency.go:140` |
| `ParseINRExact` | func | `currency.go:147` |
| `ParseINR` | func | `currency.go:159` |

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
| `IsCashDonationOver80GCap` | func | `donation80g.go:121` |
| `EvaluateDonation80G` | func | `donation80g.go:141` |

### `flex_paise.go` (9 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidFlexPaise` | var | `flex_paise.go:16` |
| `FlexPaise` | type | `flex_paise.go:33` |
| `NewFlexPaise` | func | `flex_paise.go:36` |
| `FlexPaise.Money` | method | `flex_paise.go:41` |
| `FlexPaise.Int64` | method | `flex_paise.go:46` |
| `FlexPaise.Paise` | method | `flex_paise.go:51` |
| `FlexPaise.String` | method | `flex_paise.go:56` |
| `FlexPaise.MarshalJSON` | method | `flex_paise.go:64` |
| `*FlexPaise.UnmarshalJSON` | method | `flex_paise.go:98` |

### `fy.go` (16 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `FinancialYear` | struct | `fy.go:18` |
| `FinancialYear.Label` | method | `fy.go:23` |
| `FinancialYear.AssessmentYear` | method | `fy.go:29` |
| `FinancialYear.StartDate` | method | `fy.go:36` |
| `FinancialYear.EndDate` | method | `fy.go:41` |
| `FinancialYear.BoundsUTCIST` | method | `fy.go:65` |
| `FinancialYear.Quarter` | method | `fy.go:76` |
| `FinancialYear.Contains` | method | `fy.go:81` |
| `FinancialYear.AdvanceTaxDueDates` | method | `fy.go:89` |
| `Quarter` | func | `fy.go:95` |
| `FYFromDate` | func | `fy.go:110` |
| `FYFromDateIST` | func | `fy.go:120` |
| `CurrentFY` | func | `fy.go:125` |
| `ParseFY` | func | `fy.go:131` |
| `AdvanceTaxInstallment` | struct | `fy.go:199` |
| `AdvanceTaxDueDates` | func | `fy.go:211` |

### `gateway.go` (25 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `PaymentGatewayProvider` | type | `gateway.go:25` |
| `ProviderRazorpay` | const | `gateway.go:29` |
| `ProviderCashfree` | const | `gateway.go:31` |
| `ErrInvalidGatewayConfig` | var | `gateway.go:40` |
| `ErrInvalidGatewayRequest` | var | `gateway.go:42` |
| `ErrGatewayProviderNotFound` | var | `gateway.go:44` |
| `ErrGatewayAPI` | var | `gateway.go:46` |
| `ErrGatewayRedirectBlocked` | var | `gateway.go:48` |
| `GatewayAPIError` | struct | `gateway.go:53` |
| `*GatewayAPIError.Error` | method | `gateway.go:60` |
| `*GatewayAPIError.Unwrap` | method | `gateway.go:68` |
| `GatewayCapabilities` | struct | `gateway.go:73` |
| `GatewayCustomer` | struct | `gateway.go:82` |
| `CreateOrderRequest` | struct | `gateway.go:93` |
| `CreateOrderResponse` | struct | `gateway.go:106` |
| `CreatePaymentLinkRequest` | struct | `gateway.go:123` |
| `CreatePaymentLinkResponse` | struct | `gateway.go:141` |
| `GatewayWebhookEvent` | struct | `gateway.go:152` |
| `PaymentGatewayAdapter` | interface | `gateway.go:168` |
| `GatewayRegistry` | struct | `gateway.go:178` |
| `NewGatewayRegistry` | func | `gateway.go:184` |
| `*GatewayRegistry.Register` | method | `gateway.go:192` |
| `*GatewayRegistry.Get` | method | `gateway.go:211` |
| `*GatewayRegistry.Unregister` | method | `gateway.go:222` |
| `*GatewayRegistry.Providers` | method | `gateway.go:233` |

### `gateway_cashfree.go` (16 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `DefaultCashfreeBaseURL` | const | `gateway_cashfree.go:16` |
| `CashfreeSandboxBaseURL` | const | `gateway_cashfree.go:18` |
| `DefaultCashfreeAPIVersion` | const | `gateway_cashfree.go:20` |
| `DefaultCashfreeWebhookTolerance` | const | `gateway_cashfree.go:22` |
| `CashfreeConfig` | struct | `gateway_cashfree.go:29` |
| `CashfreeConfig.String` | method | `gateway_cashfree.go:41` |
| `CashfreeConfig.GoString` | method | `gateway_cashfree.go:49` |
| `CashfreeAdapter` | struct | `gateway_cashfree.go:56` |
| `CashfreeAdapter.String` | method | `gateway_cashfree.go:68` |
| `CashfreeAdapter.GoString` | method | `gateway_cashfree.go:76` |
| `NewCashfreeAdapter` | func | `gateway_cashfree.go:99` |
| `*CashfreeAdapter.Provider` | method | `gateway_cashfree.go:148` |
| `*CashfreeAdapter.Capabilities` | method | `gateway_cashfree.go:153` |
| `*CashfreeAdapter.CreateOrder` | method | `gateway_cashfree.go:207` |
| `*CashfreeAdapter.CreatePaymentLink` | method | `gateway_cashfree.go:311` |
| `*CashfreeAdapter.VerifyWebhook` | method | `gateway_cashfree.go:504` |

### `gateway_razorpay.go` (13 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `DefaultRazorpayBaseURL` | const | `gateway_razorpay.go:16` |
| `RazorpayConfig` | struct | `gateway_razorpay.go:21` |
| `RazorpayConfig.String` | method | `gateway_razorpay.go:30` |
| `RazorpayConfig.GoString` | method | `gateway_razorpay.go:38` |
| `RazorpayAdapter` | struct | `gateway_razorpay.go:44` |
| `RazorpayAdapter.String` | method | `gateway_razorpay.go:54` |
| `RazorpayAdapter.GoString` | method | `gateway_razorpay.go:62` |
| `NewRazorpayAdapter` | func | `gateway_razorpay.go:81` |
| `*RazorpayAdapter.Provider` | method | `gateway_razorpay.go:112` |
| `*RazorpayAdapter.Capabilities` | method | `gateway_razorpay.go:117` |
| `*RazorpayAdapter.CreateOrder` | method | `gateway_razorpay.go:147` |
| `*RazorpayAdapter.CreatePaymentLink` | method | `gateway_razorpay.go:231` |
| `*RazorpayAdapter.VerifyWebhook` | method | `gateway_razorpay.go:338` |

### `gratuity.go` (4 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `GratuityCeilingPaise` | const | `gratuity.go:12` |
| `GratuityInput` | struct | `gratuity.go:22` |
| `GratuityBreakdown` | struct | `gratuity.go:33` |
| `CalculateGratuity` | func | `gratuity.go:76` |

### `gst_tax.go` (23 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `SupplyType` | type | `gst_tax.go:9` |
| `SupplyIntraState` | const | `gst_tax.go:13` |
| `SupplyInterState` | const | `gst_tax.go:15` |
| `GSTSlab0` | const | `gst_tax.go:24` |
| `GSTSlab025` | const | `gst_tax.go:25` |
| `GSTSlab3` | const | `gst_tax.go:26` |
| `GSTSlab5` | const | `gst_tax.go:27` |
| `GSTSlab12` | const | `gst_tax.go:28` |
| `GSTSlab18` | const | `gst_tax.go:29` |
| `GSTSlab28` | const | `gst_tax.go:30` |
| `GSTSlab40` | const | `gst_tax.go:31` |
| `ErrInvalidGSTRate` | var | `gst_tax.go:38` |
| `ErrNegativeTaxableAmount` | var | `gst_tax.go:40` |
| `ErrGSTAmountOverflow` | var | `gst_tax.go:42` |
| `GSTBreakdown` | struct | `gst_tax.go:47` |
| `IsValidGSTStateCode` | func | `gst_tax.go:61` |
| `CalculateGSTAmount` | func | `gst_tax.go:72` |
| `CalculateTaxableFromInclusive` | func | `gst_tax.go:89` |
| `RoundToNearestRupee` | func | `gst_tax.go:106` |
| `CalculateGSTByState` | func | `gst_tax.go:187` |
| `CalculateGSTFromInclusiveByState` | func | `gst_tax.go:219` |
| `CalculateGST` | func | `gst_tax.go:237` |
| `CalculateGSTFromInclusive` | func | `gst_tax.go:247` |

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

### `money.go` (29 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `Money` | struct | `money.go:17` |
| `NewMoney` | func | `money.go:22` |
| `ErrMoneyOverflow` | var | `money.go:28` |
| `NewMoneyFromRupees` | func | `money.go:34` |
| `NewMoneyFromRupeesChecked` | func | `money.go:40` |
| `NewMoneyFromFloat` | func | `money.go:53` |
| `Money.Paise` | method | `money.go:106` |
| `Money.Rupees` | method | `money.go:111` |
| `Money.Float64` | method | `money.go:116` |
| `Money.IsZero` | method | `money.go:121` |
| `Money.IsPositive` | method | `money.go:126` |
| `Money.IsNegative` | method | `money.go:131` |
| `Money.Abs` | method | `money.go:138` |
| `Money.Negate` | method | `money.go:148` |
| `Money.Add` | method | `money.go:154` |
| `Money.Sub` | method | `money.go:160` |
| `Money.Mul` | method | `money.go:166` |
| `Money.AddChecked` | method | `money.go:171` |
| `Money.SubChecked` | method | `money.go:180` |
| `Money.MulChecked` | method | `money.go:189` |
| `Money.Split` | method | `money.go:205` |
| `Money.Allocate` | method | `money.go:270` |
| `Money.String` | method | `money.go:344` |
| `Money.Value` | method | `money.go:357` |
| `*Money.Scan` | method | `money.go:364` |
| `Money.MarshalJSON` | method | `money.go:407` |
| `*Money.UnmarshalJSON` | method | `money.go:421` |
| `Money.MarshalText` | method | `money.go:496` |
| `*Money.UnmarshalText` | method | `money.go:501` |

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
| `ValidatePAN` | func | `pan.go:51` |
| `IsValidPAN` | func | `pan.go:88` |
| `EntityType` | func | `pan.go:103` |
| `EntityTypeFromPAN` | func | `pan.go:133` |
| `MatchesSurname` | func | `pan.go:139` |
| `MaskPAN` | func | `pan.go:153` |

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
| `TaxRegime` | type | `payroll_tds24q.go:14` |
| `TaxRegimeNew` | const | `payroll_tds24q.go:18` |
| `TaxRegimeOld` | const | `payroll_tds24q.go:20` |
| `AgeBracket` | type | `payroll_tds24q.go:24` |
| `AgeBelow60` | const | `payroll_tds24q.go:28` |
| `AgeSenior60` | const | `payroll_tds24q.go:30` |
| `AgeSuperSenior` | const | `payroll_tds24q.go:32` |
| `NewRegimeStandardDeductionPaise` | const | `payroll_tds24q.go:38` |
| `NewRegimeRebate87ALimitPaise` | const | `payroll_tds24q.go:41` |
| `OldRegimeStandardDeductionPaise` | const | `payroll_tds24q.go:44` |
| `OldRegimeRebate87ALimitPaise` | const | `payroll_tds24q.go:47` |
| `OldRegimeRebate87AMaxPaise` | const | `payroll_tds24q.go:50` |
| `HealthEducationCessRateBps` | const | `payroll_tds24q.go:52` |
| `TDS24QInput` | struct | `payroll_tds24q.go:101` |
| `TDS24QEstimate` | struct | `payroll_tds24q.go:115` |
| `TDS24QRow` | struct | `payroll_tds24q.go:134` |
| `CalculateTDS24Q` | func | `payroll_tds24q.go:361` |
| `CalculateMonthlyTDS24Q` | func | `payroll_tds24q.go:369` |
| `WriteTDS24QCSV` | func | `payroll_tds24q.go:381` |
| `RenderTDS24QCSV` | func | `payroll_tds24q.go:416` |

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
| `PIIType` | type | `pii.go:15` |
| `PIITypeGSTIN` | const | `pii.go:19` |
| `PIITypePAN` | const | `pii.go:21` |
| `PIITypeAadhaar` | const | `pii.go:23` |
| `PIITypeIFSC` | const | `pii.go:25` |
| `PIITypePhone` | const | `pii.go:27` |
| `PIITypeUPI` | const | `pii.go:29` |
| `PIITypeOTP` | const | `pii.go:31` |
| `RedactionMode` | type | `pii.go:35` |
| `RedactPlaceholder` | const | `pii.go:39` |
| `RedactMask` | const | `pii.go:42` |
| `RedactHash` | const | `pii.go:45` |
| `PIIMatch` | struct | `pii.go:49` |
| `PIIOption` | type | `pii.go:58` |
| `AllPIITypes` | func | `pii.go:121` |
| `WithPIITypes` | func | `pii.go:134` |
| `WithRedactionMode` | func | `pii.go:146` |
| `WithRedactionSalt` | func | `pii.go:154` |
| `WithAllowlist` | func | `pii.go:162` |
| `WithDefaultTestAllowlist` | func | `pii.go:173` |
| `WithRequireKnownIFSCBank` | func | `pii.go:178` |
| `WithRequireKnownUPIHandle` | func | `pii.go:186` |
| `WithCustomRedactor` | func | `pii.go:193` |
| `ScanText` | func | `pii.go:212` |
| `RedactText` | func | `pii.go:266` |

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

### `taxref.go` (27 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TaxActVersion` | type | `taxref.go:11` |
| `TaxAct1961` | const | `taxref.go:15` |
| `TaxAct2025` | const | `taxref.go:17` |
| `IncomeTaxAct2025EffectiveDate` | var | `taxref.go:35` |
| `TaxRefKey` | type | `taxref.go:39` |
| `TaxRefTDS192` | const | `taxref.go:43` |
| `TaxRefTDS194A` | const | `taxref.go:48` |
| `TaxRefTDS194C` | const | `taxref.go:52` |
| `TaxRefTDS194H` | const | `taxref.go:54` |
| `TaxRefTDS194I` | const | `taxref.go:56` |
| `TaxRefTDS194J` | const | `taxref.go:58` |
| `TaxRefTDS194O` | const | `taxref.go:60` |
| `TaxRefTDS194Q` | const | `taxref.go:62` |
| `TaxRefTDS194R` | const | `taxref.go:64` |
| `TaxRefSection80G` | const | `taxref.go:66` |
| `TaxRefSection11` | const | `taxref.go:68` |
| `TaxRefSection12AB` | const | `taxref.go:70` |
| `TaxRefForm24Q` | const | `taxref.go:72` |
| `TaxRefForm26Q` | const | `taxref.go:74` |
| `TaxRefForm10BD` | const | `taxref.go:76` |
| `TaxRefForm10BE` | const | `taxref.go:78` |
| `TaxReference` | struct | `taxref.go:83` |
| `ErrUnknownTaxRefKey` | var | `taxref.go:97` |
| `ActiveTaxAct` | func | `taxref.go:225` |
| `ActiveTaxActIST` | func | `taxref.go:235` |
| `ResolveTaxReference` | func | `taxref.go:244` |
| `ListTaxReferences` | func | `taxref.go:276` |

### `tds.go` (36 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TDSSection` | type | `tds.go:10` |
| `TDSSection194CIndividual` | const | `tds.go:16` |
| `TDSSection194COther` | const | `tds.go:20` |
| `TDSSection194JTechnical` | const | `tds.go:22` |
| `TDSSection194JProfessional` | const | `tds.go:24` |
| `TDSSection194HCommission` | const | `tds.go:26` |
| `TDSSection194IPlant` | const | `tds.go:28` |
| `TDSSection194ILandBuilding` | const | `tds.go:30` |
| `TDSSection194QPurchase` | const | `tds.go:32` |
| `TDSSection194OECommerce` | const | `tds.go:34` |
| `TDSSection194RBenefit` | const | `tds.go:36` |
| `Section206AARateBps` | const | `tds.go:43` |
| `Section206AA194OQRateBps` | const | `tds.go:48` |
| `ErrUnsupportedTDSSection` | var | `tds.go:53` |
| `ErrNegativeTDSAmount` | var | `tds.go:55` |
| `ErrTDSAmountOverflow` | var | `tds.go:57` |
| `ErrInvalidFinancialYear` | var | `tds.go:59` |
| `ErrInvalidTDSRate` | var | `tds.go:61` |
| `TDSBreakdown` | struct | `tds.go:65` |
| `CalculateBaseTDS` | func | `tds.go:241` |
| `TDSRateBps` | func | `tds.go:254` |
| `CalculateTDS` | func | `tds.go:268` |
| `DeducteeKind` | type | `tds.go:303` |
| `DeducteeKindUnspecified` | const | `tds.go:307` |
| `DeducteeKindIndividualHUF` | const | `tds.go:309` |
| `DeducteeKindOther` | const | `tds.go:311` |
| `ErrUnknownTDSPaymentSection` | var | `tds.go:320` |
| `ErrAmbiguousTDSSection` | var | `tds.go:324` |
| `ErrUnknownDeducteeKind` | var | `tds.go:326` |
| `ErrDeducteeKindRequired` | var | `tds.go:329` |
| `ErrConflictingDeducteeKind` | var | `tds.go:332` |
| `ErrInvalidDate` | var | `tds.go:334` |
| `TDSPaymentCodeResult` | struct | `tds.go:342` |
| `DeducteeKindFromPAN` | func | `tds.go:471` |
| `TDSPaymentCode` | func | `tds.go:498` |
| `TDSPaymentCodeIST` | func | `tds.go:545` |

### `tds_threshold.go` (6 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `TDSThresholdRule` | struct | `tds_threshold.go:12` |
| `TDSThresholdInput` | struct | `tds_threshold.go:35` |
| `TDSThresholdBreakdown` | struct | `tds_threshold.go:51` |
| `TDSThreshold` | func | `tds_threshold.go:91` |
| `CalculateTDSWithAggregates` | func | `tds_threshold.go:214` |
| `CalculateTDSWithThreshold` | func | `tds_threshold.go:292` |

### `upi.go` (14 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidUPIFormat` | var | `upi.go:12` |
| `ErrInvalidUPIUsername` | var | `upi.go:14` |
| `ErrInvalidUPIHandle` | var | `upi.go:16` |
| `ErrInvalidUPIScheme` | var | `upi.go:18` |
| `ErrInvalidUPIMissingPayee` | var | `upi.go:20` |
| `ErrInvalidUPICRLF` | var | `upi.go:22` |
| `ErrInvalidUPIAmount` | var | `upi.go:24` |
| `ErrInvalidUPIURL` | var | `upi.go:26` |
| `UPIParams` | struct | `upi.go:74` |
| `ValidateUPI` | func | `upi.go:91` |
| `IsValidUPI` | func | `upi.go:153` |
| `IsKnownPSPHandle` | func | `upi.go:158` |
| `GenerateUPIURI` | func | `upi.go:259` |
| `ParseUPIURI` | func | `upi.go:315` |

### `webhook.go` (11 symbols)

| Symbol | Kind | Coordinate |
| :--- | :--- | :--- |
| `ErrInvalidSignature` | var | `webhook.go:19` |
| `ErrExpiredWebhook` | var | `webhook.go:21` |
| `ErrMalformedWebhook` | var | `webhook.go:23` |
| `VerifyRazorpayWebhook` | func | `webhook.go:64` |
| `ValidateRazorpayWebhook` | func | `webhook.go:70` |
| `VerifyCashfreeWebhook` | func | `webhook.go:99` |
| `ValidateCashfreeWebhook` | func | `webhook.go:108` |
| `VerifyCashfreeWebhookAt` | func | `webhook.go:116` |
| `ValidateCashfreeWebhookAt` | func | `webhook.go:138` |
| `VerifyPhonePeWebhook` | func | `webhook.go:179` |
| `ValidatePhonePeWebhook` | func | `webhook.go:186` |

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
