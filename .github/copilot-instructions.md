# GitHub Copilot Instructions — `go-fintech-india`

Repository: `github.com/abeta-dev/go-fintech-india` (`v0.14.0`, `Go 1.26.0`, `package fintechin`, `27` domain files, `406` exported symbols, `0` external dependencies, `100.0%` statement coverage).

## Mandatory 6-Step Grounding Order

Before generating, modifying, or reviewing any code or documentation, read in this exact order:

1. `AGENTS.md` — skill routing table, Module Code-Owner Agents, and verification gates.
2. `docs/ARCHITECTURE.md` (and `docs/VERSIONING.md`) — domain boundaries, integer paise invariants, and `N + 2` deprecation contract.
3. `docs/FLOWS.md` — GST/TDS (incl. Section 194R & FY/ITA 2025 thresholds), bulk Indian PII airlock, offline IFSC resolution, UPI/webhook HMAC, FY/aging, EPF/ESIC/24Q/gratuity/challan payroll, and Tally XML flows.
4. `skills/<domain>/SKILL.md` — load the narrowest matching domain subskill from `AGENTS.md`.
5. `docs/CODEGRAPH.md` & `llms.txt` — exact AST `file:line` exported symbol coordinates across all 27 domain files (`406` symbols) and canonical LLM discovery index (must remain byte-for-byte identical to `docs/llms.txt`).
6. Target `.go` source and `*_test.go` files — read only for targeted verification before editing.

## Non-Negotiable Domain & Engineering Invariants

- **Exact Integer Paise Precision (`int64`)**: Represent all currency amounts as `Money` (`paise int64`, `1 INR = 100 paise`). Never introduce `float64` or `float32` currency arithmetic or struct fields. Preserve Hare-Niemeyer largest-remainder `Split`/`Allocate` sum exactness (`sum(parts) == total`), zero-drift intra-state `CGST + SGST == TotalTax`, FY-aware statutory TDS thresholds (Sections `194C`–`194R`, Finance Act 2025 & ITA 2025 Section `393(1)` codes) with Section 206AA / Section 397(2) escalation (`20%` general, `5%` for `194O`/`194Q`) on invalid/missing PAN, statutory EPF/ESIC/Form 24Q/Gratuity/Challan rules with CWE-1236 Unicode CSV formula sanitization, XML 1.0 control-char stripped overflow-proof balanced double-entry Tally XML vouchers, and `math.MinInt64`/`math.MaxInt64` overflow safety.
- **Indian Statutory KYC & PII Redaction Safety**:
  - **Aadhaar**: Enforce Verhoeff Dihedral D5 checksum (`ValidateAadhaar`) and UIDAI masking (`MaskAadhaar` -> `XXXX-XXXX-1234`). Never log or expose raw 12-digit Aadhaar numbers.
  - **PAN / GSTIN / IFSC / MICR / Phone / Account**: Preserve ISO/IEC 7064 Mod-36 GSTIN checksum & state registry (`01`–`38`, `97`, `99`), PAN entity/masking rules, offline-first `OfflineIFSCResolver`, and constant-time raw-body HMAC verification (`crypto/hmac.Equal` / `crypto/subtle.ConstantTimeCompare`) for Razorpay, Cashfree (with replay window), and PhonePe webhooks plus NPCI UPI CRLF/control-character injection checks.
  - **Bulk PII Airlock (`pii.go`)**: Preserve `ScanText`/`RedactText` overlap precedence (15-char GSTIN wins over embedded 10-char PAN), zero email-domain UPI false positives, OTP context anchoring, and placeholder/mask/salted-hash redaction modes.
- **Go `1.26.0` Pure Stdlib Leaf-Import Invariant**: `go.mod` must have zero `require` blocks and no `go.sum`. Every package in `.` and `./examples/checkout_verification` must import only the Go standard library (`./scripts/check_leaf_imports.sh`).
- **100.0% Coverage & Race Safety**: Maintain `100.0%` statement coverage (`./scripts/check_coverage.sh`) and zero data races (`go test -race ./...` and `(cd examples/checkout_verification && go test -race -cover ./...)`).
- **Strict `N + 2` Deprecation Policy**: Every `// Deprecated:` comment must strictly match `// Deprecated: Since vX.Y.Z (remove in >= vA.B.C). Use <Replacement> instead.` with a minimum 2-minor-release removal window (`./scripts/check_deprecation.sh`).
- **Linting, Hygiene & Docs Parity**:
  - Pass `gofmt`, `go vet ./...`, and `golangci-lint run ./...` (`.golangci.yml`).
  - Pass `./scripts/check_secrets.sh`, `./scripts/check_version.sh`, `./scripts/check_docs_guardrails.sh`, and `./scripts/module_agent_review.sh --base origin/main --head HEAD`.
  - Keep `llms.txt` and `docs/llms.txt` byte-for-byte identical, keep `docs/index.html` clean under `impeccable detect --json docs/index.html` (`[]`), and never commit machine-specific local filesystem paths.

## Scoped Instructions & Custom Agents

- Path-scoped instructions live in `.github/instructions/` (`go.instructions.md`, `docs.instructions.md`, `workflows.instructions.md`).
- Specialized GitHub Custom Agents live in `.github/agents/`:
  - `pr-reviewer` — read-only code, statutory, concurrency, and governance reviewer.
  - `security-auditor` — read-only Indian PII/Aadhaar/PAN, financial rounding, HMAC, and workflow supply-chain auditor.
  - `docs-sync` — documentation, `llms.txt` parity, `docs/CODEGRAPH.md`, `docs/index.html`, and skill synchronizer.
  - `go-module-engineer` — `package fintechin` implementation and 100.0%-coverage test engineer.
- Maintainers can invoke advisory fork-safe AI review on any PR by commenting `/ai-review` (`.github/workflows/ai-pr-review.yml`).
