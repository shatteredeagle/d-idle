#!/usr/bin/env bash
# Fast card checks for the branch you are on (about 5 s): the checks the merge queue runs late, so you see them in your own session.
#   - backlog check on the cards this branch changes (result/evidence/verified/controls/keys); bad cards it does not touch only warn
#   - cardstate: `result:` filled and boxes ticked (or partial: true) for the cards whose branch: is this branch (agent/* only)
#   - ownscheck: changed files inside the card's owns:, ADR/decisions/GLOSSARY only with allow-adr
#   - leakcheck on the diff against the base (private hosts, home paths, names)
# Usage: tools/precommit-cards.sh [--base REF] [--staged]   (default base origin/main; --staged: leakcheck the index only, for the hook)
# Install as a git hook: tools/install-hooks.sh. Exit 0 clean, 1 on a finding. Skip once with SKIP_CARD_CHECKS=1.
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)" || exit 2
[ "${SKIP_CARD_CHECKS:-}" = 1 ] && { echo "precommit-cards: skipped (SKIP_CARD_CHECKS=1)"; exit 0; }
base=origin/main staged=0
while [ $# -gt 0 ]; do
	case $1 in
	--base) base=$2; shift ;;
	--staged) staged=1 ;;
	*) echo "usage: tools/precommit-cards.sh [--base REF] [--staged]" >&2; exit 2 ;;
	esac
	shift
done
git rev-parse -q --verify "$base^{commit}" >/dev/null || { echo "precommit-cards: no $base, nothing to compare (git fetch origin)"; exit 0; }
branch=$(git rev-parse --abbrev-ref HEAD)
fail=0
run() { # run NAME CMD...: prints the output only on failure
	local n=$1 out; shift
	if out=$("$@" 2>&1); then echo "ok    $n"; else echo "FAIL  $n"; printf '%s\n' "$out" | grep -v '^WARN' | tail -n 12 | sed 's/^/      /'; fail=1; fi
}
run "backlog check (changed cards)" env CHECK_BASE="$base" python3 -I tools/backlog/check.py
case $branch in
agent/*)
	# the hook (--staged) only warns about unticked boxes: they are normal mid-work; preflight-local.sh and the queue enforce them
	if [ $staged = 1 ]; then python3 -I tools/backlog/cardstate.py --branch "$branch" | sed 's/^/      /' | head -n 6
	else run "cardstate (result, boxes)" env CARDSTATE_STRICT=1 python3 -I tools/backlog/cardstate.py --branch "$branch"; fi
	run "ownscheck" python3 -I tools/ci/ownscheck.py --base "$base" --branch "$branch" ;;
*) echo "skip  cardstate, ownscheck (branch $branch is not agent/*)" ;;
esac
if [ $staged = 1 ]; then
	run "leakcheck (staged)" go run ./cmd/leakcheck -mode fail -staged
else
	run "leakcheck (diff against $base)" go run ./cmd/leakcheck -mode fail -staged -range "$base..HEAD"
fi
exit $fail
