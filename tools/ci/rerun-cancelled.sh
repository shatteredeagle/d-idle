#!/usr/bin/env bash
# Ops helper (card cifast H5, NOT wired into any workflow): re-run main CI runs that a hosted-runner hang cut off.
# A cancelled run WITH jobs was executing when the job timeout hit (checkout hangs, 2026-12-27: runs 52145341921, 52129639895); a
# cancelled run with NO jobs was only superseded by a newer push and is left alone. A run is also left alone when a newer run of
# the same workflow already succeeded (its head is covered).
# Usage: tools/ci/rerun-cancelled.sh [--apply] [--limit N]     default: list what would be re-run, change nothing.
# Env: GH (the gh binary, tests), CI_WORKFLOW (default ci.yml), CI_BRANCH (default main). Needs gh and jq.
set -u
apply=0; limit=30
while [ $# -gt 0 ]; do
  case "$1" in
    --apply) apply=1 ;;
    --limit) shift; limit=${1:-30} ;;
    *) echo "usage: $0 [--apply] [--limit N]" >&2; exit 2 ;;
  esac
  shift
done
gh=${GH:-gh}; wf=${CI_WORKFLOW:-ci.yml}; br=${CI_BRANCH:-main}
runs=$("$gh" run list --workflow "$wf" --branch "$br" --limit "$limit" --json databaseId,conclusion,createdAt,headSha 2>/dev/null) || { echo "gh run list failed" >&2; exit 1; }
# newest first; a run counts as covered when a NEWER run succeeded
ids=$(printf '%s' "$runs" | jq -r 'sort_by(.createdAt) | reverse | . as $all | to_entries[] | select(.value.conclusion=="cancelled") | select(([$all[0:.key][] | select(.conclusion=="success")] | length)==0) | .value.databaseId')
n=0
for id in $ids; do
  jobs=$("$gh" run view "$id" --json jobs --jq '.jobs | length' 2>/dev/null) || { echo "run $id: gh run view failed, skipped"; continue; }
  if [ "${jobs:-0}" -eq 0 ]; then echo "run $id: cancelled with no jobs (superseded), left alone"; continue; fi
  n=$((n + 1))
  if [ $apply = 1 ]; then echo "run $id: cancelled with $jobs jobs, re-running"; "$gh" run rerun "$id" || echo "run $id: rerun failed"
  else echo "run $id: cancelled with $jobs jobs, would re-run (pass --apply)"; fi
done
echo "rerun-cancelled: $n candidate(s)"
