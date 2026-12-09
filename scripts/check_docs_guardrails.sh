#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# Automated PR Documentation, llms.txt, CodeGraph & Path-Agnostic Guardrails
#
# Enforced automatically on every PR via scripts/check_version.sh (CI,
# Module Code-Owner Agent Review, and Release workflows).
# Strictly Bash 3.2 compatible.
# ==============================================================================

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "${ROOT_DIR}"

FAILED=0
fail_guard() {
  echo "❌ [PR Guardrail] $*" >&2
  FAILED=1
}

echo "========================================================"
echo "🛡️ Verifying PR Docs, llms.txt, CodeGraph & Path Guardrails"
echo "========================================================"

# 1. Extract canonical release version from CHANGELOG.md
SEMVER_PATTERN='[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?'
EXPECTED_VER="$(sed -n -E "s/^## \[(${SEMVER_PATTERN})\].*/\1/p" CHANGELOG.md | head -n1)"
if [ -z "${EXPECTED_VER}" ]; then
  fail_guard "Could not determine release version from CHANGELOG.md"
  exit 1
fi
echo "   - Canonical version: v${EXPECTED_VER}"

# 2. Byte-for-byte llms.txt <-> docs/llms.txt parity
if [ ! -s "llms.txt" ] || [ ! -s "docs/llms.txt" ]; then
  fail_guard "Both llms.txt and docs/llms.txt must exist and be non-empty"
elif ! cmp -s "llms.txt" "docs/llms.txt"; then
  fail_guard "llms.txt and docs/llms.txt have drifted! Keep them byte-for-byte identical."
else
  echo "   - llms.txt <-> docs/llms.txt parity: identical ✅"
fi

# 3. Zero machine-specific / hardcoded local paths across all tracked files
LOCAL_PATH_REGEX='(/Users/[A-Za-z0-9._-]+/|/home/[A-Za-z0-9._-]+/|C:[\\/]Users[\\/]|~/Documents|~/Downloads)'
LOCAL_PATH_HITS=""
while IFS= read -r tracked_file; do
  [ -f "${tracked_file}" ] || continue
  case "${tracked_file}" in
    scripts/check_version.sh|scripts/check_docs_guardrails.sh|*.png|*.jpg|*.jpeg|*.gif|*.ico|*.woff2|*.pdf|*.zip|*.tar.gz)
      continue
      ;;
  esac
  file_hits="$(grep -nE "${LOCAL_PATH_REGEX}" "${tracked_file}" 2>/dev/null || true)"
  if [ -n "${file_hits}" ]; then
    LOCAL_PATH_HITS="${LOCAL_PATH_HITS}${tracked_file}:
${file_hits}
"
  fi
done < <(git ls-files)

if [ -n "${LOCAL_PATH_HITS}" ]; then
  fail_guard "Hardcoded local/machine-specific path(s) detected in tracked files:"
  printf '%b' "${LOCAL_PATH_HITS}" >&2
else
  echo "   - Local-path-agnostic hygiene (all tracked files): 0 violations ✅"
fi

# 4. Docs portal grounding links check (docs/index.html)
if [ -s "docs/index.html" ]; then
  for link_ref in "AGENTS.md" "FLOWS.md" "CODEGRAPH.md" "llms.txt"; do
    if ! grep -Fq "${link_ref}" docs/index.html; then
      fail_guard "docs/index.html is missing grounding reference '${link_ref}'"
    fi
  done
  echo "   - docs/index.html grounding references: verified ✅"
else
  fail_guard "docs/index.html is missing or empty"
fi

# 5. Mandatory 6-step grounding artifacts & version parity across all canonical docs
REQUIRED_DOCS=(
  "AGENTS.md"
  "README.md"
  "docs/ARCHITECTURE.md"
  "docs/FLOWS.md"
  "docs/CODEGRAPH.md"
  "docs/VERSIONING.md"
  "docs/index.html"
  "llms.txt"
  "docs/llms.txt"
  "skills/go-fintech-india/SKILL.md"
)
for doc in "${REQUIRED_DOCS[@]}"; do
  if [ ! -s "${doc}" ]; then
    fail_guard "Required grounding/doc file missing or empty: ${doc}"
  fi
done

VERSION_SYNC_FILES=(
  "README.md"
  "AGENTS.md"
  "llms.txt"
  "docs/llms.txt"
  "docs/index.html"
  "docs/ARCHITECTURE.md"
  "docs/CODEGRAPH.md"
  "docs/FLOWS.md"
  "docs/VERSIONING.md"
  "skills/go-fintech-india/SKILL.md"
)
for vf in "${VERSION_SYNC_FILES[@]}"; do
  if [ -f "${vf}" ] && ! grep -Fq "${EXPECTED_VER}" "${vf}"; then
    fail_guard "${vf} does not reference current release version ${EXPECTED_VER}"
  fi
done
echo "   - Release version v${EXPECTED_VER} parity across canonical docs & umbrella skill: verified ✅"

# 6. Live domain file inventory parity across docs, CodeGraph, VERSIONING & CODEOWNERS
DOMAIN_FILES="$(find . -maxdepth 1 -name '*.go' ! -name '*_test.go' ! -name 'doc.go' -exec basename {} \; | sort)"
DOMAIN_COUNT="$(printf '%s\n' "${DOMAIN_FILES}" | wc -l | tr -d ' ')"

COUNT_FILES=(
  "AGENTS.md"
  "docs/ARCHITECTURE.md"
  "docs/VERSIONING.md"
  "llms.txt"
  "docs/llms.txt"
  "docs/index.html"
)
for cf in "${COUNT_FILES[@]}"; do
  if [ -f "${cf}" ] && ! grep -Eq "\b${DOMAIN_COUNT}\b" "${cf}"; then
    fail_guard "${cf} does not match measured domain file count (${DOMAIN_COUNT})"
  fi
done

MISSING_FILES=""
while IFS= read -r df; do
  [ -z "${df}" ] && continue
  if ! grep -Fq "${df}" docs/CODEGRAPH.md; then
    MISSING_FILES="${MISSING_FILES} CODEGRAPH:${df}"
  fi
  if ! grep -Fq "${df}" docs/VERSIONING.md; then
    MISSING_FILES="${MISSING_FILES} VERSIONING:${df}"
  fi
  if ! grep -Fq "${df}" .github/CODEOWNERS; then
    MISSING_FILES="${MISSING_FILES} CODEOWNERS:${df}"
  fi
done <<< "${DOMAIN_FILES}"

if [ -n "${MISSING_FILES}" ]; then
  fail_guard "Domain file(s) missing from governance/CodeGraph docs:${MISSING_FILES}"
else
  echo "   - Live domain file count (${DOMAIN_COUNT}) & CODEGRAPH/VERSIONING/CODEOWNERS parity: verified ✅"
fi

echo "========================================================"
if [ "${FAILED}" -ne 0 ]; then
  echo "❌ PR documentation, llms.txt, CodeGraph & path guardrails failed!" >&2
  exit 1
fi
echo "✅ All PR documentation, llms.txt, CodeGraph & path-agnostic guardrails passed!"
echo "========================================================"
