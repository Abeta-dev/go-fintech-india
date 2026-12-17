---
applyTo: "{README.md,AGENTS.md,CHANGELOG.md,SECURITY.md,llms.txt,docs/**}"
---

# Documentation, Portal & AI Context Instructions (`go-fintech-india`)

1. **Byte-for-Byte `llms.txt` Parity**:
   - `llms.txt` and `docs/llms.txt` must always remain byte-for-byte identical (`cmp -s llms.txt docs/llms.txt`).

2. **Version, Count & Symbol Synchronization**:
   - Keep the canonical release version from `CHANGELOG.md` (`v0.11.0`) synchronized across `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `llms.txt`, `docs/llms.txt`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, `docs/index.html`, `skills/go-fintech-india/SKILL.md`, `.github/copilot-instructions.md`, `.github/agents/*.agent.md`, and `.github/instructions/*.instructions.md`.
   - Keep the measured domain file count (`26`) and exported symbol inventory (`382`) synchronized across `AGENTS.md`, `docs/ARCHITECTURE.md`, `docs/VERSIONING.md`, `docs/CODEGRAPH.md`, `llms.txt`, `docs/llms.txt`, `docs/index.html`, and `.github/CODEOWNERS`.
   - Every exported Go symbol cited in `CHANGELOG.md` under `### Added` must exist in non-test package `.go` source files (`./scripts/check_version.sh`).
   - Keep `SECURITY.md` marking the active minor series (`0.11.x`) as `Active / Current`.
   - Keep companion repository versions (`go-libs`, `go-app-kit`, `cloud-native-observability`) consistent across `docs/index.html`, `README.md`, `AGENTS.md`, `llms.txt`, and `docs/llms.txt`.

3. **Portal Design & `/impeccable` Compliance (`docs/index.html`)**:
   - Preserve semantic `<main>` landmarks, CSS custom property design tokens (`--`), canonical `github.com/abeta-dev/go-fintech-india` URLs, and grounding links (`AGENTS.md`, `FLOWS.md`, `CODEGRAPH.md`, `llms.txt`).
   - Verify `impeccable detect --json docs/index.html` returns `[]` (zero anti-pattern findings).

4. **Strict Path-Agnostic Hygiene**:
   - Never commit hardcoded machine-specific home or user-directory paths in any tracked file.
   - Always validate documentation changes with `./scripts/check_docs_guardrails.sh` and `./scripts/check_version.sh`.
