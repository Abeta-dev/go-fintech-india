## Summary
<!-- Provide a concise summary of the statutory, financial, or engineering changes introduced by this PR. -->

## Related Issue
<!-- Fixes #(issue) or Relates to #(issue) -->

## Type of Change
- [ ] `feat`: New Indian statutory/fintech primitive or verification helper
- [ ] `fix`: Arithmetic, checksum, or boundary-condition fix
- [ ] `perf`: Zero-allocation hot-path optimization with benchmark evidence
- [ ] `docs` / `skills`: Documentation, `docs/index.html`, `llms.txt`, or `skills/*/SKILL.md` update
- [ ] `ci` / `chore`: Workflow, security gate, or release automation update

## Domain Pillar(s) Affected
- [ ] **Money & INR Formatting**: `money.go` (`int64` paise arithmetic, `Allocate`, `Split`) · `flex_paise.go` (`FlexPaise` exact-paise JSON rupee unmarshaler) · `currency.go` (Lakhs/Crores, `AppendINR`) · `words.go` (`InWords` cheque printing)
- [ ] **GST, Direct Tax, Payroll & Accounting**: `gst_tax.go` (CGST/SGST/IGST) · `tds.go` / `tds_threshold.go` (Sections `194A`–`194R`, FY & `194I` Monthly Thresholds, ITA 2025 Sec `393(1)` & 206AA/397(2)) · `taxref.go` (ITA 1961 ↔ ITA 2025 section/form concordance) · `donation80g.go` (Section 80G / Section 133 ₹2,000 cash cap) · `runway.go` (exact-paise cash runway & FY cashflow projections) · `payroll_epf_esic.go` (EPF/EPS/EDLI/ESIC + ECR/CSV) · `payroll_tds24q.go` (Form 24Q) · `gratuity.go` · `challan.go` · `tally_xml.go` (Tally Prime XML)
- [ ] **Statutory KYC, Banking Checksums & PII Airlock**: `aadhaar.go` (UIDAI Verhoeff D5) · `pan.go` · `gstin.go` (Mod-36, 38 State/UT/GSTN codes & abbreviations) · `ifsc.go` / `ifsc_resolver.go` · `micr.go` · `account.go` · `phone.go` · `pii.go` (`ScanText`/`RedactText`)
- [ ] **UPI, Payment Gateway Adapters & Webhooks**: `upi.go` (NPCI UPI intent URI/QR, VPA) · `webhook.go` (Razorpay, Cashfree incl. `ValidateCashfreeWebhookAt`, PhonePe HMAC-SHA256 verification) · `gateway.go` / `gateway_razorpay.go` / `gateway_cashfree.go` (pure-stdlib Razorpay & Cashfree adapters + `GatewayRegistry`)
- [ ] **Fiscal Calendar & Aging**: `fy.go` (Indian FY, Advance Tax quarters) · `aging.go` (MCA Schedule III buckets)
- [ ] **Reference Example, Docs & CI**: `examples/checkout_verification` · `docs/index.html` · `llms.txt` · `skills/` · `.github/workflows/`

## Mandatory Quality, Statutory & Security Gates
- [ ] **Zero External Dependencies**: `go.mod` strictly contains zero third-party runtime dependencies (100% Go standard library).
- [ ] `./scripts/check_secrets.sh` passed with **0 leaked credentials or verified TruffleHog findings**.
- [ ] `./scripts/check_coverage.sh` passed with **100.0% statement coverage** across both the root module and `examples/checkout_verification`.
- [ ] `./scripts/check_version.sh` and `./scripts/test_verify_release.sh` passed (`CHANGELOG.md`, `README.md`, `docs/index.html`, `gofmt`, and exported symbol inventory synchronized).
- [ ] `go test -race ./...` and `(cd examples/checkout_verification && go test -race -cover ./...)` passed with **0 data races**.
- [ ] `golangci-lint run ./...` passed with **0 issues**.
- [ ] **Statutory & Boundary Rigor**: Covered `math.MinInt64`/`math.MaxInt64` overflow edges, invalid checksums, and constant-time HMAC comparisons; added Godoc and `Example*()` tests for new exports.
- [ ] `./scripts/check_docs_guardrails.sh` passed (`llms.txt` ↔ `docs/llms.txt` byte parity, 31-domain-file & `docs/CODEGRAPH.md` parity, and 0 hardcoded local paths).
- [ ] **Documentation & AI Context Sync**: Updated `README.md`, `CHANGELOG.md`, `docs/index.html`, `docs/llms.txt` (`llms.txt`), `docs/CODEGRAPH.md`, `docs/FLOWS.md`, `AGENTS.md`, and `skills/*/SKILL.md` where applicable.
