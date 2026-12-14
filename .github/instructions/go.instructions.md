---
applyTo: "**/*.go"
---

# Go Source & Test Instructions (`go-fintech-india`)

1. **Zero External Dependencies (Go `1.26.0` Pure Stdlib)**:
   - Import only Go standard library packages (and `github.com/abeta-dev/go-fintech-india` inside `examples/`).
   - Never add third-party `require` directives to `go.mod` or introduce a `go.sum`.
   - Verify with `./scripts/check_leaf_imports.sh`.

2. **Exact Integer Monetary Precision (`int64` Paise)**:
   - Use `Money` (`paise int64`) for all monetary inputs, intermediate calculations, struct fields, and outputs.
   - Never add `float32` or `float64` fields to structs or perform floating-point currency arithmetic (`scripts/module_agent_review.sh` fails on any float struct field).
   - Guard integer arithmetic against `math.MinInt64` and `math.MaxInt64` overflow.
   - Maintain Hare-Niemeyer largest-remainder exactness in `Split` and `Allocate`, zero-drift intra-state `CGST + SGST == TotalTax`, Section 206AA / ITA 2025 Section 397(2) escalation (`20%` general, `5%` for `194O`/`194Q`) for invalid/missing PAN in `CalculateTDS` / `CalculateTDSWithThreshold`, statutory gratuity/challan rules (`gratuity.go`, `challan.go`), CWE-1236 Unicode CSV formula sanitization (`payroll_epf_esic.go`, `payroll_tds24q.go`), and XML 1.0 control-char stripped overflow-proof balanced double-entry ledgers in `tally_xml.go`.

3. **Statutory Indian KYC, PII Redaction & Cryptography**:
   - **Aadhaar**: Enforce Verhoeff D5 checksum and UIDAI `XXXX-XXXX-1234` masking (`MaskAadhaar`); never log raw 12-digit Aadhaar values.
   - **GSTIN / PAN / IFSC / MICR / Mobile / Account / PII**: Preserve ISO/IEC 7064 Mod-36 checksums, valid GST state codes (`01`–`38`, `97`, `99`), offline-first `OfflineIFSCResolver` (`context.Context` honored in `HTTPResolver`), and `ScanText`/`RedactText` overlap precedence without email-domain false positives.
   - **Webhooks & UPI**: Always verify signatures over raw request bytes before JSON unmarshaling using `crypto/hmac.Equal` or `crypto/subtle.ConstantTimeCompare`, enforce replay tolerances on Cashfree, and reject CRLF/control-character injection in `upi://pay` URIs.

4. **Performance, Deprecations & Code Quality**:
   - Preserve `0 allocs/op` on hot paths (`ValidateGSTIN`, `ValidatePAN`, `ValidateAadhaar`, `ValidateIFSC`, `AppendINR`, `AppendINRSymbol`).
   - Any deprecation comment in non-test `*.go` must match `// Deprecated: Since vX.Y.Z (remove in >= vA.B.C). Use <Replacement> instead.` with `N + 2` minor releases (`./scripts/check_deprecation.sh`).
   - Format with `gofmt`, pass `go vet ./...` and `golangci-lint run ./...` (`.golangci.yml`), and add GoDoc + testable `Example*()` functions for new exports.

5. **100.0% Statement Coverage & Zero Races**:
   - Keep `100.0%` statement coverage across `.` and `./examples/checkout_verification` (`./scripts/check_coverage.sh`).
   - Run `go test -race ./...` and `(cd examples/checkout_verification && go test -race -cover ./...)` with zero race findings.
