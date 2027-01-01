#!/usr/bin/env bash
# Test of tools/preflight-fold.sh (card preflightparity): a branch whose card the fold closes while another open card depends on it
# must FAIL with the metric name and the card id; a clean branch passes; without the ops auto_done.py it is skipped with a warning.
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
ad=${AUTO_DONE_PY:-$(sh "$here/tools/ops.sh" path 2>/dev/null)/tools/auto_done.py}
[ -f "$ad" ] || { echo "SKIP preflight-fold_test: ops auto_done.py not present"; exit 0; }
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
fails=0
ok() { echo "ok    $1"; }
bad() { echo "FAIL  $1"; fails=1; }
r=$t/r; mkdir -p "$r/tools" "$r/backlog/tasks"
cp -r "$here/tools/backlog" "$here/tools/lanes" "$r/tools/"; cp "$here/tools/preflight-fold.sh" "$here/tools/ops.sh" "$r/tools/"
rm -rf "$r/tools/backlog/__pycache__"
card() { # card N STATUS BOXMARK DEPS(yaml line) BRANCH
	cat >"$r/backlog/tasks/task-$1 - c$1.md" <<EOF
---
id: TASK-$1
title: 'c$1: thing $1'
status: $2
created_date: '2026-12-20 10:00'
updated_date: '2026-12-20 10:00'
labels:
  - lane-ops
$4
card: "c$1"
lane: next
owns:
  - "tools/x$1.py"
branch: $5
result: "done offline, not verified live"
evidence: "bash tools/preflight-fold_test.sh"
verified: U
---

## Acceptance Criteria
<!-- AC:BEGIN -->
- [$3] #1 it works
<!-- AC:END -->
EOF
}
G() { git -C "$r" -c user.name=t -c user.email=t@t "$@"; }
G init -q -b main
card 1 "To Do" " " "dependencies: []" agent/one
card 2 "To Do" " " "$(printf 'dependencies:\n  - TASK-1')" agent/two
G add -A; G commit -q -m base; G update-ref refs/remotes/origin/main HEAD
run() { (cd "$r" && AUTO_DONE_PY="$ad" HYGIENE_CLOCK=0 bash tools/preflight-fold.sh --base origin/main 2>&1); }
# 1. clean branch: card 3 with no dependents and unticked boxes
G checkout -q -b agent/three; card 3 "To Do" " " "dependencies: []" agent/three; G add -A; G commit -q -m c3
out=$(run); rc=$?
[ $rc = 0 ] && ok "clean branch passes" || { bad "clean branch should pass (rc=$rc)"; echo "$out"; }
# 2. the branch ticks the box of card 1: the fold closes it, card 2 (open) now depends on a Done card
G checkout -q -b agent/one origin/main; card 1 "To Do" "x" "dependencies: []" agent/one; G add -A; G commit -q -m c1
out=$(HYGIENE_STRICT=1 run); rc=$?
# the ops fold now drops the dependency on the card it closes, so nothing dangles: exit 0 (was a dead_dependency FAIL before that ops change)
if [ $rc = 0 ] && printf '%s' "$out" | grep -q 'dropped dependencies TASK-1'; then ok "fold drops the dependency on the closed card, no dead_dependency"; else bad "expected exit 0 and 'dropped dependencies TASK-1' (rc=$rc)"; echo "$out"; fi
# 2b. lane_mismatch: a card labelled lane-ui that owns tools/ files
G checkout -q -b agent/lm origin/main; card 4 "To Do" " " "dependencies: []" agent/lm
sed -i 's/lane-ops/lane-ui/' "$r/backlog/tasks/task-4 - c4.md"; G add -A; G commit -q -m c4
out=$(run); rc=$?
# default (warn-only): exit 0, the WARN and WORSE lines are shown
if [ $rc = 0 ] && printf '%s' "$out" | grep -q 'WORSE hygiene lane_mismatch' && printf '%s' "$out" | grep -q 'WARN backlog hygiene'; then ok "lane_mismatch warns (exit 0) by default"; else bad "expected exit 0 with WARN and WORSE lines (rc=$rc)"; echo "$out"; fi
out=$(HYGIENE_STRICT=1 run); rc=$?
if [ $rc = 1 ] && printf '%s' "$out" | grep -q 'lane_mismatch' && printf '%s' "$out" | grep -q 'TASK-4'; then ok "lane_mismatch fails with metric and card id"; else bad "expected FAIL naming lane_mismatch and TASK-4 (rc=$rc)"; echo "$out"; fi
# 3. no ops auto_done.py: skipped with a warning, exit 0
out=$(cd "$r" && AUTO_DONE_PY="" D2_OPS_DIR="$t/none" bash tools/preflight-fold.sh --base origin/main 2>&1); rc=$?
[ $rc = 0 ] && printf '%s' "$out" | grep -q 'SKIPPED' && ok "skipped without ops" || { bad "expected a SKIPPED warning, exit 0 (rc=$rc)"; echo "$out"; }
exit $fails
