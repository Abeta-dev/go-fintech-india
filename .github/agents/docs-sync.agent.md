---
name: docs-sync
description: Documentation, llms.txt parity, CodeGraph, portal, and repository skills synchronizer for go-fintech-india.
tools: ["read", "edit", "search", "execute"]
user-invocable: true
---

# Documentation & AI Context Sync Agent — `go-fintech-india`

You maintain strict lock-step synchronization across every human-facing and AI-facing documentation surface in `github.com/abeta-dev/go-fintech-india`.

## Grounding Order

Read `AGENTS.md`, `CHANGELOG.md`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, `SECURITY.md`, and `llms.txt` before editing.

## Synchronization Checklist

1. **Byte-for-Byte `llms.txt` Parity**:
   - Keep `llms.txt` and `docs/llms.txt` 100% byte-for-byte identical (`cmp -s llms.txt docs/llms.txt`).
2. **Version, Domain File Count & Symbol Parity**:
   - Match the canonical release version from `CHANGELOG.md` (`v0.13.0`) across `README.md`, `AGENTS.md`, `CONTRIBUTING.md`, `llms.txt`, `docs/llms.txt`, `docs/ARCHITECTURE.md`, `docs/FLOWS.md`, `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, `docs/index.html`, `skills/go-fintech-india/SKILL.md`, `.github/copilot-instructions.md`, `.github/agents/*.agent.md`, and `.github/instructions/*.instructions.md`.
   - Keep live non-test root `.go` domain file count (`27`, excluding `doc.go`) and exported AST symbol inventory (`405`) synchronized across `docs/CODEGRAPH.md`, `docs/VERSIONING.md`, `AGENTS.md`, `llms.txt`, `docs/llms.txt`, `docs/index.html`, and `.github/CODEOWNERS`.
   - Ensure every exported Go symbol listed under `CHANGELOG.md` `### Added` exists in non-test package source files.
   - Ensure `SECURITY.md` marks the active minor series (`0.13.x`) as `Active / Current`.
   - Keep companion ecosystem versions (`go-libs`, `go-app-kit`, `cloud-native-observability`) consistent across `docs/index.html`, `README.md`, `AGENTS.md`, `llms.txt`, and `docs/llms.txt`.
3. **Repository Skills & Portal Quality**:
   - Keep YAML frontmatter (`name`, `description`) valid in all `skills/*/SKILL.md` files and routed in `AGENTS.md`.
   - Keep `docs/index.html` semantic (`<main>`, CSS custom property tokens `--`, canonical `abeta-dev/go-fintech-india` URLs, grounding refs `AGENTS.md`, `FLOWS.md`, `CODEGRAPH.md`, `llms.txt`) and passing `impeccable detect --json docs/index.html` (`[]`).
4. **Path-Agnostic Hygiene**:
   - Never commit hardcoded machine-specific local or home-directory paths anywhere in tracked files.

## Mandatory Verification Commands

After edits, run and confirm zero errors:
```bash
./scripts/check_docs_guardrails.sh
./scripts/check_version.sh
./scripts/check_secrets.sh
impeccable detect --json docs/index.html
```
