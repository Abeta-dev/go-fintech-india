# AGENTS.md — `go-fintech-india` (`github.com/abeta-dev/go-fintech-india`)

Zero-dependency, zero-allocation-hot-path Go library (`v0.17.0`, `Go 1.26.0`) for Indian FinTech, B2B ERP, GST invoicing, statutory TDS withholding, ITA 1961/2025 statutory concordance, Section 80G/133 cash donation compliance, treasury cash runway & FY cashflow projections, EPF/EPS/ESIC/Gratuity/Challan & Form 24Q payroll compliance, Tally Prime XML export, KYC validation, bulk Indian PII scanning/redaction, exact-paise JSON rupee decoding (`FlexPaise`), constant-time payment gateway webhook verification (including injectable-clock Cashfree replay defense), and opt-in pure-stdlib Razorpay & Cashfree gateway adapters.

## Mandatory Grounding Before Generation (Fixed Analysis Order)

Before generating, modifying, or reviewing any code in this repository, **follow this exact 6-step analysis order**:

1. **`AGENTS.md`** *(this file)* — Identify the matching domain subskill, Module Code-Owner Agent, zero-dependency invariants, and verification gates.
2. **Architecture Docs** — Read [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) and [`docs/VERSIONING.md`](docs/VERSIONING.md) to verify domain boundaries, integer paise math rules, and `N + 2` deprecation contracts.
3. **Flow Docs** — Read [`docs/FLOWS.md`](docs/FLOWS.md) to trace GST/TDS calculation, bulk PII airlock precedence/redaction, offline IFSC lookup, UPI/webhook HMAC verification, and FY/aging flows.
4. **Pattern Docs (Domain Subskills)** — Load the narrowest matching `skills/<domain>/SKILL.md` from the Skill Routing Table below (single source of truth for idiomatic patterns and compliance guardrails).
5. **CodeGraph & Symbol Index** — Consult [`docs/CODEGRAPH.md`](docs/CODEGRAPH.md) (AST exported symbol table with `file:line` coordinates across all 31 domain files) and [`llms.txt`](llms.txt) — plus local `graphify-out/GRAPH_REPORT.md` when available — to locate exact symbols.
6. **Source Reads Only for Verification** — Open raw `.go` files **only** to verify exact signatures, edge cases, and tests for the specific targets identified in Steps 1–5 before editing.

## Skill Routing Table

Load the smallest subskill that matches your task:

| Skill | Path | When to Load |
| :--- | :--- | :--- |
| **`go-fintech-india` (Umbrella)** | [`skills/go-fintech-india/SKILL.md`](skills/go-fintech-india/SKILL.md) | Overview of all 479 exported symbols across 31 domain files, module conventions, and truth-gate verification. |
| **`go-fintech-india-money-tax`** | [`skills/go-fintech-india-money-tax/SKILL.md`](skills/go-fintech-india-money-tax/SKILL.md) | Exact `Money` (`int64` paise) arithmetic, `FlexPaise` exact integer-paise JSON rupee unmarshaler (`NewFlexPaise`, `ErrInvalidFlexPaise`), `Split`, overflow-safe `Allocate`, GST tax-split, stateless/inclusive helpers & CGST Section 170 rounding (`CalculateGST`, `CalculateGSTByState`, `CalculateGSTAmount`, `CalculateTaxableFromInclusive`, `CalculateGSTFromInclusive`, `CalculateGSTFromInclusiveByState`, `RoundToNearestRupee`, `GSTSlab025`, `GSTSlab3`, `GSTSlab40`), statutory TDS calculator, stateless base TDS, FY & Section `194I` monthly aggregate thresholds & zero-alloc date-aware payment-code resolution (`CalculateBaseTDS`, `CalculateTDS`, `CalculateTDSWithThreshold`, `CalculateTDSWithAggregates`, `TDSThresholdInput`, `TDSThreshold`, `TDSRateBps`, `TDSPaymentCode`, `TDSPaymentCodeIST`, `DeducteeKindFromPAN`, Section `194R`, Finance Act 2025 / ITA 2025 Section `393(1)`), ITA 1961 ↔ ITA 2025 statutory concordance (`ActiveTaxAct`, `ResolveTaxReference`, `ListTaxReferences`, `TaxRefTDS194A`), Section 80G / Section 133 ₹2,000 cash donation cap & deduction validator (`IsCashDonationOver80GCap`, `EvaluateDonation80G`), exact-paise cash runway & multi-FY cashflow projector (`CalculateCashRunway`, `ProjectCashflow`), Indian Lakh/Crore formatting & parsing (`FormatINR`, `AppendINR`, `InWords`, `ParseINR`, `ParseINRExact`, `ErrSubPaisa`), Indian FY/Quarter/Advance Tax calendars (`FYFromDateIST`, `FinancialYear.BoundsUTCIST`), AR/AP `AgingReport` (overflow-checked `AddInvoiceChecked`), EPF/EPS/EDLI/ESIC (`CalculateEPF`, `CalculateEPFWithOptions`, `CalculateESIC`, `CalculateESICWithOptions`, `RenderEPFECR`, `WriteESICCSV`), Form 24Q salary TDS (`CalculateTDS24Q`, `CalculateMonthlyTDS24Q`, `WriteTDS24QCSV`), statutory gratuity (`CalculateGratuity`), challan due dates & interest (`StatutoryChallanDueDate`, `CalculateSimpleAnnualInterest`, `CalculateTDS201Interest`, `CalculateTDS201InterestRule119A`), and Tally Prime XML vouchers (`WriteTallyVouchersXML`). |
| **`go-fintech-india-kyc-statutory`** | [`skills/go-fintech-india-kyc-statutory/SKILL.md`](skills/go-fintech-india-kyc-statutory/SKILL.md) | Bulk unstructured-text Indian PII scanning & redaction (`ScanText`, `RedactText`), GSTIN mod-36 validation & PAN/state/abbreviation lookup (`StateCodeFromAbbrev`), PAN & entity/surname checks, Aadhaar Verhoeff D5 & masking, IFSC validation + offline RBI bank resolver, MICR, Indian mobile, and bank account validation. |
| **`go-fintech-india-payments-upi`** | [`skills/go-fintech-india-payments-upi/SKILL.md`](skills/go-fintech-india-payments-upi/SKILL.md) | NPCI UPI VPA validation, PSP handle lookup, `upi://pay` URI generation/parsing, constant-time HMAC webhook verification for Razorpay, Cashfree (including injectable-clock `ValidateCashfreeWebhookAt`/`VerifyCashfreeWebhookAt`), and PhonePe, plus opt-in pure-stdlib Razorpay & Cashfree gateway adapters and concurrency-safe `GatewayRegistry`. |

## Module Code-Owner Agents & Automated PR Review

Every file in `go-fintech-india` is mapped to a specialized **Module Code-Owner Agent** in [`.github/CODEOWNERS`](.github/CODEOWNERS) and [`.github/module-agents.json`](.github/module-agents.json), paired with its companion skill in `skills/*/SKILL.md` and enforced on every pull request by [`.github/workflows/module-agent-review.yml`](.github/workflows/module-agent-review.yml) and [`./scripts/module_agent_review.sh`](scripts/module_agent_review.sh):

| Module Code-Owner Agent | Companion Skill | Owned Domain Files |
| :--- | :--- | :--- |
| **`@go-fintech-india-kyc-statutory-agent`** | [`skills/go-fintech-india-kyc-statutory/SKILL.md`](skills/go-fintech-india-kyc-statutory/SKILL.md) | `pan.go`, `gstin.go`, `aadhaar.go`, `ifsc.go`, `ifsc_resolver.go`, `micr.go`, `phone.go`, `account.go`, `pii.go` (+ `*_test.go`) |
| **`@go-fintech-india-money-tax-agent`** | [`skills/go-fintech-india-money-tax/SKILL.md`](skills/go-fintech-india-money-tax/SKILL.md) | `money.go`, `flex_paise.go`, `currency.go`, `words.go`, `gst_tax.go`, `tds.go`, `tds_threshold.go`, `taxref.go`, `donation80g.go`, `runway.go`, `fy.go`, `aging.go`, `payroll_epf_esic.go`, `payroll_tds24q.go`, `gratuity.go`, `challan.go`, `tally_xml.go`, `tds_paymentcode_test.go`, `golden_vectors_test.go`, `testdata/` (+ `*_test.go`) |
| **`@go-fintech-india-payments-upi-agent`** | [`skills/go-fintech-india-payments-upi/SKILL.md`](skills/go-fintech-india-payments-upi/SKILL.md) | `upi.go`, `webhook.go`, `gateway.go`, `gateway_razorpay.go`, `gateway_cashfree.go`, `examples/` (+ `*_test.go`) |
| **`@go-fintech-india-platform-governance-agent`** | [`skills/go-fintech-india/SKILL.md`](skills/go-fintech-india/SKILL.md) | `doc.go`, `example_test.go`, `fuzz_test.go`, `.github/`, `scripts/`, `docs/`, `skills/`, `AGENTS.md`, `README.md`, `CHANGELOG.md`, `llms.txt`, `go.mod`, `.golangci.yml`, `Makefile` |

### GitHub Copilot Custom Agents & Fork-Safe Automation

- **Repo & Scoped Copilot Instructions**: [`.github/copilot-instructions.md`](.github/copilot-instructions.md) and path-scoped [`.github/instructions/`](.github/instructions/) (`go.instructions.md`, `docs.instructions.md`, `workflows.instructions.md`) encode the 6-step grounding order, integer paise precision, Indian PII/statutory invariants, and workflow hardening rules.
- **Custom GitHub Agents ([`.github/agents/`](.github/agents/))**:
  - `pr-reviewer` (`read`, `search`) — read-only code, concurrency, statutory, and docs-parity reviewer.
  - `security-auditor` (`read`, `search`) — read-only Indian PII/Aadhaar/PAN redaction, financial rounding/overflow, constant-time HMAC, and supply-chain auditor.
  - `docs-sync` (`read`, `edit`, `search`, `execute`) — keeps `llms.txt` ↔ `docs/llms.txt`, `docs/CODEGRAPH.md`, `docs/index.html`, and `skills/*/SKILL.md` synchronized.
  - `go-module-engineer` (`read`, `edit`, `search`, `execute`) — Go `1.26.0` implementation and `100.0%`-coverage test engineer.
- **Copilot Setup Steps ([`.github/workflows/copilot-setup-steps.yml`](.github/workflows/copilot-setup-steps.yml))**: Pre-provisions Go `1.26.0`, `golangci-lint`, `govulncheck`, and SHA-256-verified `impeccable`.
- **Fork-Safe Advisory `/ai-review` ([`.github/workflows/ai-pr-review.yml`](.github/workflows/ai-pr-review.yml))**: Maintainers with `admin`/`write` collaborator access can comment `/ai-review` on any PR (or run `workflow_dispatch`) to post/update an advisory sticky comment (`<!-- abeta-ai-pr-review -->`). Checks out trusted `main` only (never executes untrusted PR/fork code), fetches PR metadata/diff read-only via `gh api` (24 KiB cap) wrapped in `<UNTRUSTED_PR_DATA>`, auto-detects `ANTHROPIC_API_KEY` / `GEMINI_API_KEY` / `OPENAI_API_KEY`, and never approves or merges PRs.
- **Deterministic Zero-Secret Issue Triage ([`.github/workflows/issue-triage.yml`](.github/workflows/issue-triage.yml))**: Applies matching existing repository labels and posts a sticky grounding comment (`<!-- abeta-issue-triage -->`) linking `AGENTS.md`, `llms.txt`, `docs/ARCHITECTURE.md`, and `SECURITY.md` with zero external actions or secrets.

## Mandatory Verification Gates

Before committing or opening a PR in this repository, always run:

```bash
./scripts/module_agent_review.sh --base origin/main --head HEAD
./scripts/check_secrets.sh
./scripts/check_leaf_imports.sh
./scripts/check_deprecation.sh
./scripts/check_coverage.sh
./scripts/check_version.sh
./scripts/check_docs_guardrails.sh
./scripts/test_verify_release.sh
go test -race ./...
(cd examples/checkout_verification && go test -race -cover ./...)
```

- **Secret & Credential Leak Gate**: `./scripts/check_secrets.sh` runs TruffleHog verified git-history secret scanning (`trufflehog git file://. --only-verified --fail --no-update`) plus high-confidence credential, private key, token, and DSN leak detection.
- **Day-1 Pure Stdlib Leaf-Import Isolation Gate**: `./scripts/check_leaf_imports.sh` verifies via `go list` and an isolated temporary consumer `go.mod` sandbox (`mktemp -d`) that `go-fintech-india` imports only Go standard library packages and generates no `go.sum` (zero transitive third-party dependencies).
- **Strict `N + 2` Minor-Release Deprecation Window Gate**: `./scripts/check_deprecation.sh` enforces `// Deprecated: Since vX.Y.Z (remove in >= vA.B.C). Use <Replacement> instead.` with a minimum 2-minor-release deprecation window (`docs/VERSIONING.md`) and prevents premature symbol removal against previous git release tags.
- **100.0% Statement Coverage Gate**: `./scripts/check_coverage.sh` enforces statement coverage (`100.0%` achieved across root package and `examples/checkout_verification`) and generates `.github/badges/coverage.json`.
- **Zero External Dependencies Gate**: `go.mod` must have **zero** `require` blocks (100% Go standard library).
- **100% Exported Symbol Changelog Gate**: `./scripts/check_version.sh` verifies every exported type, function, method, constant, and variable listed in `CHANGELOG.md` under `### Added` exists in package source files.
- **PR Docs, `llms.txt`, CodeGraph & Path-Agnostic Guardrails (`./scripts/check_docs_guardrails.sh`)**: Automatically invoked by `check_version.sh` on every PR to enforce byte-for-byte `llms.txt` ↔ `docs/llms.txt` parity, `vX.Y.Z` lock-step across all canonical docs/skills/portal, live 31-domain-file sync across `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, and `.github/CODEOWNERS`, and zero hardcoded local or home-directory paths across all tracked files.
- **Version Parity Gate**: All `@v` version references in `README.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `docs/VERSIONING.md`, and `docs/index.html` must match `@v0.17.0`.
- **Mandatory End-to-End PR Protocol (Every PR)**: For every PR, run full code/security/lint review (`golangci-lint`, `-race`, `100.0%` coverage), `/impeccable` (`impeccable detect --json docs/index.html` = `[]`), synchronize all relative `.md` docs, `SECURITY.md`, `llms.txt` ↔ `docs/llms.txt`, `docs/CODEGRAPH.md`, `docs/index.html`, and `skills/*/SKILL.md`, apply SemVer bump when shipping features/fixes/dependency updates, verify Release/Pages/proxy after merge, sync companion docs & GitHub About metadata, and rebuild local path-agnostic `graphify-out/` knowledge graphs.

### Ruthless PR Review & Go 1.26 Addon Skills

- **Core Ruthless PR Review Harness**: [`skills/abeta-ruthless-pr-review/SKILL.md`](skills/abeta-ruthless-pr-review/SKILL.md) — zero-leniency self-PR & external-PR audit across Architecture/Flow, SOLID, DRY, Cohesion, Footprint, Performance, Security, and Truth Gates.
- **Go 1.26 Stack Addon**: [`skills/abeta-review-addon-go/SKILL.md`](skills/abeta-review-addon-go/SKILL.md) — zero-alloc hot paths, context-cancelable locks, Depth-0 leaf isolation, `omitzero`, `100.0%` coverage, and strict `.golangci.yml` enforcement.
