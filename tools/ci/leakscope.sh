#!/usr/bin/env bash
# Decides how CI scans for leaks: prints `diff <base>` (leakcheck -base <base>, changed files only) or `full <reason>`.
# usage: tools/ci/leakscope.sh [BASE]   (BASE: the PR base sha or the pre-push head; empty, all zeros or unknown = full)
# Full when a rule input changed (leakcheck source, allow list, manifest, release manifests, workflows, go.mod, this script):
# a changed rule can turn an old file into a hit, and a changed allow list is the real leak vector.
# Proposal: docs/process/leakcheck-incremental-proposal-2026-12-27.md; plan: docs/process/leakimpl-2026-12-27.md.
set -u
RULES='^(cmd/leakcheck/|docs/process/leakcheck-allow\.txt$|docs/process/public-manifest\.json$|tools/leakcheck\.sh$|tools/ci/leakscope\.sh$|go\.mod$|release/[^/]+\.json$|\.github/)'
base=${1:-}
case $base in ""|0000000000000000000000000000000000000000) echo "full no base"; exit 0 ;; esac
git cat-file -e "$base^{commit}" 2>/dev/null || { echo "full base ${base:0:9} not in the history"; exit 0; }
files=$(git diff --name-only "$base...HEAD" 2>/dev/null) || { echo "full no merge base with ${base:0:9}"; exit 0; }
hit=$(printf '%s\n' "$files" | grep -E "$RULES" | head -1)
[ -n "$hit" ] && { echo "full rule input changed ($hit)"; exit 0; }
echo "diff $base"
