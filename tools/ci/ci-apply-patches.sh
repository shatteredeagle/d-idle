#!/usr/bin/env bash
# ONE owner-run script: apply the ci.yml / ci-nightly.yml patch chain in ONE PR, merge it, watch the first main run, print
# per-job times and dispatch ci-nightly. Not run by agents (.github/ is owner-applied). Doc: docs/process/ci-rollout-2026-12-27.md
#
# usage: ci-apply-patches.sh [--check-only --from DIR] [--only a,b] [--until N] [--yes] [--repo OWNER/NAME]
#   --check-only  no network, no PR: clone DIR (a local git repo whose main branch plays origin/main), classify and apply the
#                 chain in a temp clone, verify, print the plan, exit 0 (ok) or 1 (refused). Used by tools/ci/ci-apply-patches_test.sh.
#   --from DIR    local repo to clone instead of `gh repo clone` (check-only needs it)
#   --only a,b    only these patch names (default: the whole chain, in this order)
#   --until N     stop after step N (1 clone+apply 2 verify 3 commit+PR 4 merge 5 watch main run 6 nightly), clean exit
#   --yes         do not ask before the merge (step 4)
#   --repo SLUG   repo to act on; default: `gh repo view` of the current directory (nothing is hard-coded)
# Every step stops at the first failure (set -e). Undo: git revert of the merge commit (workflow files only).
set -euo pipefail

CHAIN="leakimpl-nightly-workflow leakimpl-checks-workflow citestsplit-workflow ciscope-workflow ciscope-nightly-workflow"
# tools a patch calls; they must be on main before the patch (path, or path:grep-text the file must contain)
needs() {
  case "$1" in
    leakimpl-checks-workflow) echo "tools/ci/leakscope.sh" ;;
    citestsplit-workflow) echo "tools/ci/shard.py tools/ci/shard-weights.tsv tools/ci/test.sh:SHARD" ;;
    ciscope-workflow) echo "tools/ci/ciscope.py tools/ci/check.sh:PKGS" ;;
    ciscope-nightly-workflow) echo "tools/ci/test.sh" ;;
    *) echo "" ;;
  esac
}

CHECK_ONLY=0 FROM="" ONLY="" UNTIL=6 YES=0 REPO="${REPO:-}"
while [ $# -gt 0 ]; do
  case "$1" in
    --check-only) CHECK_ONLY=1 ;;
    --from) FROM="$2"; shift ;;
    --only) ONLY="$2"; shift ;;
    --until) UNTIL="$2"; shift ;;
    --yes) YES=1 ;;
    --repo) REPO="$2"; shift ;;
    -h|--help) sed -n '2,13p' "$0"; exit 0 ;;
    *) echo "unknown argument: $1" >&2; exit 2 ;;
  esac
  shift
done
[ -n "$ONLY" ] && CHAIN="${ONLY//,/ }"
stop_after() { [ "$UNTIL" -le "$1" ] && { echo "== stopped after step $1 (--until $UNTIL)"; exit 0; }; return 0; }

[ "$CHECK_ONLY" = 1 ] && [ -z "$FROM" ] && { echo "--check-only needs --from DIR (no network is used)" >&2; exit 2; }
if [ "$CHECK_ONLY" = 0 ] && [ -z "$FROM" ] && [ -z "$REPO" ]; then
  REPO=$(gh repo view --json nameWithOwner -q .nameWithOwner) || { echo "cannot read the repo slug: run inside a clone or pass --repo OWNER/NAME" >&2; exit 2; }
fi

WORK=$(mktemp -d); cd "$WORK"
echo "== 1/6 clone, classify and apply (work dir: $WORK)"
if [ -n "$FROM" ]; then git clone --quiet "$FROM" repo; else gh repo clone "$REPO" repo -- --quiet; fi
cd repo
git fetch --quiet origin main
git switch -c ci-rollout-2026-12-27 origin/main 2>/dev/null || git switch -c ci-rollout-2026-12-27

on_main() { git cat-file -e "origin/main:$1" 2>/dev/null; }

# pass 1: classify against the untouched tree, refuse before changing anything
PENDING="" APPLIED=""
for p in $CHAIN; do
  f=docs/process/$p.patch
  on_main "$f" || { echo "REFUSED: $f is not on origin/main yet (merge its branch first)"; exit 1; }
  git show "origin/main:$f" > "$WORK/$p.patch"
  if git apply --check "$WORK/$p.patch" 2>/dev/null; then
    for n in $(needs "$p"); do
      path=${n%%:*}; txt=""; [ "$n" != "$path" ] && txt=${n#*:}
      on_main "$path" || { echo "REFUSED: $p needs $path on origin/main and it is not there (merge the branch that adds it first)"; exit 1; }
      if [ -n "$txt" ]; then git show "origin/main:$path" | grep -q -- "$txt" || { echo "REFUSED: $p needs $path to mention '$txt' (the tool change is not on main yet)"; exit 1; }; fi
    done
    PENDING="$PENDING $p"
  elif git apply --check -R -C0 "$WORK/$p.patch" 2>/dev/null; then
    echo "skip $p: already applied"; APPLIED="$APPLIED $p"
  else
    # may only apply on top of an earlier patch of the chain; pass 2 decides
    PENDING="$PENDING $p"
  fi
done
[ -z "$PENDING" ] && { echo "== nothing to do: every patch of the chain is already applied"; exit 0; }

# pass 2: apply in order, each checked first
for p in $PENDING; do
  for n in $(needs "$p"); do
    path=${n%%:*}; on_main "$path" || { echo "REFUSED: $p needs $path on origin/main and it is not there"; exit 1; }
  done
  git apply --check "$WORK/$p.patch" || { echo "REFUSED: $p does not apply here (conflict or an earlier patch is missing)"; exit 1; }
  git apply "$WORK/$p.patch"; echo "applied $p"
done

# only the files the applied patches name may be modified
EXPECT=$(for p in $PENDING; do grep -E '^\+\+\+ b/' "$WORK/$p.patch" | sed 's#^+++ b/##'; done | sort -u | tr '\n' ' ')
GOT=$(git status --porcelain | awk '{print $2}' | sort | tr '\n' ' ')
echo "expected: $EXPECT"; echo "changed:  $GOT"
[ "$EXPECT" = "$GOT" ] || { echo "REFUSED: unexpected files changed"; git status --short; exit 1; }
stop_after 1

echo "== 2/6 verify"
for y in $GOT; do
  if python3 -c 'import yaml' 2>/dev/null; then python3 -c "import sys,yaml;yaml.safe_load(open(sys.argv[1]))" "$y" || { echo "YAML broken: $y"; exit 1; }
  else echo "warn: python yaml missing, $y not parsed"; fi
done
[ -x tools/ci/ui-gates.sh ] && tools/ci/ui-gates.sh --check-workflow
git diff --stat
if [ "$CHECK_ONLY" = 1 ]; then echo "== check-only: plan ok, would apply:$PENDING"; stop_after 2; exit 0; fi
stop_after 2

echo "== 3/6 commit, push, PR"
git add .github
git commit --quiet -m "ci: apply the patch chain (docs/process/ci-rollout-2026-12-27.md):$PENDING"
git push --quiet -u origin ci-rollout-2026-12-27
if [ -n "$REPO" ]; then GHR=(--repo "$REPO"); else GHR=(); fi
gh pr create "${GHR[@]}" --fill --base main --head ci-rollout-2026-12-27
stop_after 3

echo "== 4/6 merge (admin)"
if [ "$YES" = 0 ]; then read -r -p "merge now? [y/N] " a; [ "$a" = y ] || { echo "not merged; the PR stays open"; exit 0; }; fi
gh pr merge ci-rollout-2026-12-27 "${GHR[@]}" --squash --admin --delete-branch
git fetch --quiet origin main
MERGED=$(git rev-parse origin/main); echo "merged commit: $MERGED"
stop_after 4

echo "== 5/6 first main run"
RUN=""
for _ in 1 2 3 4 5 6 7 8 9 10 11 12; do
  RUN=$(gh run list "${GHR[@]}" --workflow ci.yml --branch main --commit "$MERGED" --limit 1 --json databaseId -q '.[0].databaseId' || true)
  [ -n "$RUN" ] && break; sleep "${CIROLLOUT_SLEEP:-10}"
done
[ -n "$RUN" ] || { echo "no ci.yml run for $MERGED yet: look at the Actions page"; exit 1; }
gh run watch "$RUN" "${GHR[@]}" --exit-status || echo "RUN RED OR CANCELLED: tell the coordinator; undo = revert the merge commit"
echo "per-job seconds (name, conclusion, seconds):"
gh run view "$RUN" "${GHR[@]}" --json jobs --jq '.jobs[]|[.name,.conclusion,((.completedAt|fromdateiso8601)-(.startedAt|fromdateiso8601))]|@tsv'
stop_after 5

echo "== 6/6 dispatch ci-nightly"
gh workflow run ci-nightly.yml "${GHR[@]}"
echo "== done. Read the per-job times above against docs/process/ci-rollout-2026-12-27.md and tell the coordinator the run ids ($RUN, and the nightly)."
