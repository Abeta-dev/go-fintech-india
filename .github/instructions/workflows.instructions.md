---
applyTo: ".github/workflows/**"
---

# GitHub Actions Workflow Security & Hygiene Instructions

1. **Supply-Chain Pinning & Node 24 Runtime**:
   - Every workflow file in `.github/workflows/` must define top-level `env: FORCE_JAVASCRIPT_ACTIONS_TO_NODE24: true` (enforced by `./scripts/module_agent_review.sh`).
   - Pin every external `uses:` action to an immutable 40-character commit SHA with a version comment (e.g., `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`).
   - Always pass `persist-credentials: false` on `actions/checkout` unless pushing commits or tags is explicitly required.

2. **Least-Privilege Permissions**:
   - Declare top-level `permissions: contents: read` (or stricter) and grant additional write scopes strictly at the job level only where required.

3. **Script Injection & Fork-Safety Hardening (CVE-2026-54316 / CodeQL / OpenSSF Scorecard)**:
   - Never interpolate `${{ github.event.* }}`, `${{ github.head_ref }}`, or untrusted `${{ inputs.* }}` directly inside `run:` shell scripts. Always bind untrusted values through `env:` and validate them before use.
   - In `issue_comment` or `pull_request_target` workflows, never check out or execute untrusted PR or fork code. Check out trusted `main` only (`ref: main`), fetch PR diffs/metadata read-only via `gh api`, and verify collaborator `admin`/`write` permissions before invoking privileged steps or secrets.
   - Wrap any untrusted PR metadata or diff passed to an LLM in explicit `<UNTRUSTED_PR_DATA>...</UNTRUSTED_PR_DATA>` delimiters with prompt-injection defenses, cap diff size, and never allow AI review workflows to approve or merge PRs.

4. **Verification**:
   - Parse every edited workflow YAML with Python `yaml.safe_load`.
   - Confirm zero `${{ github.event.` or `${{ github.head_ref` expressions appear inside any `run:` block.
   - Run `./scripts/check_secrets.sh` and `./scripts/module_agent_review.sh --base origin/main --head HEAD --config .github/module-agents.json`.
