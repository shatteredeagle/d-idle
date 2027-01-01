#!/usr/bin/env bash
# Simulates what the merge queue does AFTER the local preflight (card preflightparity, TASK-76116): merge this branch onto the base
# in a throwaway worktree, run the queue's fold_done (ops auto_done.py fold: cards whose boxes are ticked become Done/Verify), and re-run
# the hygiene delta on that folded tree. A card the fold closes can leave another open card with a dead_dependency, or the fold
# can expose a lane_mismatch; the queue refused #4578 three times for that while preflight-local.sh was clean.
# Usage: tools/preflight-fold.sh [--base REF]   (default origin/main). Exit 0 ok or skipped (says why), 1 hygiene worse after the fold.
# Env: AUTO_DONE_PY=path overrides the ops auto_done.py (default <ops>/tools/auto_done.py, ops from tools/ops.sh path).
set -u
cd "$(dirname "$0")/.." || exit 2
base=origin/main
while [ $# -gt 0 ]; do
	case $1 in
	--base) base=$2; shift ;;
	*) echo "usage: tools/preflight-fold.sh [--base REF]" >&2; exit 2 ;;
	esac
	shift
done
ad=${AUTO_DONE_PY:-}
if [ -z "$ad" ]; then
	ops=$(sh tools/ops.sh path 2>/dev/null)
	ad=${ops:+$ops/tools/auto_done.py}
fi
if [ -z "$ad" ] || [ ! -f "$ad" ]; then
	echo "warn  fold simulation SKIPPED: ops auto_done.py not found (no ops checkout); the queue folds closed cards before its hygiene check"
	exit 0
fi
git rev-parse -q --verify "$base^{commit}" >/dev/null || { echo "warn  fold simulation SKIPPED: no $base"; exit 0; }
branch=$(git rev-parse --abbrev-ref HEAD)
tip=$(git rev-parse HEAD)
tmp=$(mktemp -d) || exit 2
trap 'git worktree remove --force "$tmp/wt" >/dev/null 2>&1; rm -rf "$tmp"' EXIT
git worktree add -q --detach "$tmp/wt" "$base" || { echo "warn  fold simulation SKIPPED: cannot create a worktree"; exit 0; }
G=(git -C "$tmp/wt" -c user.name=Claude -c user.email=noreply@anthropic.com)
if ! "${G[@]}" merge --no-ff -q -m "preflight merge" "$tip" >/dev/null 2>&1; then
	# card, generated and union files conflict here but the queue resolves them (preflight-local.sh step 2 reports real conflicts)
	echo "warn  fold simulation SKIPPED: $branch does not merge cleanly onto $base in a plain merge"
	exit 0
fi
st=$(TZ=UTC git log -1 --format=%cd --date=format-local:'%Y-%m-%d %H:%M' "$tip" 2>/dev/null)
fold=$(python3 -I "$ad" fold "$tmp/wt" "$branch" --summary "preflight" ${st:+--stamp "$st"} 2>&1 | tail -n 12)
printf '%s\n' "$fold" | sed 's/^/      /'
"${G[@]}" commit -q -m "preflight fold" >/dev/null 2>&1 || echo "info  the fold changed no card"
out=$(python3 -I "$tmp/wt/tools/backlog/hygiene.py" --repo "$tmp/wt" --check --vs "$base" 2>&1); rc=$?
if [ $rc = 0 ]; then
	echo "ok    hygiene delta on the folded tree"
	printf '%s\n' "$out" | grep -E '^(WORSE|WARN)' | sed 's/^/      /'
	exit 0
fi
echo "FAIL  hygiene delta on the folded tree (the queue runs it after fold_done)"
printf '%s\n' "$out" | grep -E '^(WORSE|backlog hygiene FAILED)' | sed 's/^/      /'
exit 1
