#!/bin/bash
# Offline test of tools/queue-feeder.sh with a fake mergeq and a throwaway git repo (never touches the real queue or ops repo).
set -u
here=$(cd "$(dirname "$0")" && pwd); F=$here/queue-feeder.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
G="git -c user.name=t -c user.email=t@t"
R=$T/repo; mkdir -p "$R/tools"; cp "$F" "$R/tools/"; cd "$R" && git init -q -b main . && $G commit -q --allow-empty -m init
for n in good dirty badpre tapsafe lost; do $G worktree add -q "$T/wt-$n" -b "agent/$n" main; done
echo x > "$T/wt-dirty/f"; (cd "$T/wt-dirty" && git add f && $G commit -q -m f && echo y >> f)
for n in good badpre tapsafe; do (cd "$T/wt-$n" && $G commit -q --allow-empty -m w); done
(cd "$T/wt-lost" && $G commit -q --allow-empty -m w); rm -rf "$T/wt-lost"; git worktree prune
cat > "$T/mergeq" <<'M'
#!/bin/bash
# fake mergeq: add -> "queued #N"; list --all -> the statuses of $FAKE_STATUS (merged|failed|running)
echo "$*" >> "$FAKE_DIR/calls"
case $1 in
add) [ "${FAKE_ADD_RC:-0}" = 0 ] || { echo "mergeq: refused" >&2; exit 1; }; echo "queued #77 $2" ;;
list) echo "#77  ${FAKE_STATUS:-merged}  agent/good p5 now" ;;
esac
M
cat > "$T/pre" <<'M'
#!/bin/bash
[ "$(basename "$PWD")" = wt-badpre ] && { echo "preflight: 1 failure"; exit 1; }
echo "$PWD" >> "$FAKE_DIR/precalls"
echo "preflight clean"
M
chmod +x "$T/mergeq" "$T/pre"
export FAKE_DIR=$T MERGEQ="$T/mergeq" QF_PREFLIGHT="$T/pre" QF_DIR=$T/qf
printf '# comment\nagent/tapsafe\nagent/dirty\nagent/badpre\nagent/lost\nagent/good # trailing\n' > "$T/list"
run() { (cd "$R" && "$R/tools/queue-feeder.sh" --list "$T/list" --skip "$T/skip" --state "$T/state" --log "$T/log" --list-poll 1 "$@"); }
touch "$T/skip"

run --dry-run >/dev/null; [ ! -s "$T/calls" ] && ok "dry run adds nothing" || bad "dry run called mergeq"
[ ! -s "$T/precalls" ] && ok "dry run does not run the preflight" || bad "dry run called QF_PREFLIGHT"
grep -q "DRY-RUN would add agent/good" "$T/log" && ok "dry run names the branch" || bad "dry run line"
grep -q "HOLD agent/dirty: worktree .* is dirty" "$T/log" && ok "dirty worktree held" || bad "dirty not held"
grep -q "HOLD agent/lost: no worktree" "$T/log" && ok "missing worktree held" || bad "lost"
grep -q tapsafe "$T/log" && bad "tapsafe was touched" || ok "builtin skip list honoured"

run --once >/dev/null; rc=$?
grep -q "HOLD agent/badpre: preflight not clean" "$T/log" && ok "real mode holds a failed preflight" || bad "preflight not held"
[ -s "$T/precalls" ] && ok "real mode runs the preflight" || bad "real mode skipped the preflight"
[ "$rc" = 0 ] && [ "$(grep -c '^add ' "$T/calls")" = 1 ] && grep -q '^add agent/good' "$T/calls" && ok "--once adds exactly the first clean branch" || bad "once: rc $rc, calls: $(cat "$T/calls")"
grep -q "agent/good	merged" "$T/state" && ok "merged recorded in the state file" || bad "state: $(cat "$T/state")"
: > "$T/calls"; run >/dev/null; [ ! -s "$T/calls" ] && ok "merged branch is not added again" || bad "re-added"

: > "$T/state"; : > "$T/calls"; printf 'good\n' > "$T/skip"
run >/dev/null; [ ! -s "$T/calls" ] && ok "skip file glob honoured" || bad "skip file ignored"
: > "$T/skip"

FAKE_STATUS=failed run --once >/dev/null; grep -q "agent/good	failed" "$T/state" && ok "failed entry recorded" || bad "failed: $(cat "$T/state")"
: > "$T/state"; : > "$T/calls"
FAKE_ADD_RC=1 run --once >/dev/null; grep -q "agent/good	failed	add rc 1" "$T/state" && ok "refused add recorded as failed" || bad "add rc: $(cat "$T/state")"
: > "$T/state"
FAKE_STATUS=running run --once --wait-max 2 >/dev/null; rc=$?
[ "$rc" = 3 ] && ! grep -q "agent/good" "$T/state" && ok "wait timeout exits 3 and records nothing" || bad "timeout rc $rc"

[ "$fails" = 0 ] && echo "queue-feeder_test: all ok" || { echo "queue-feeder_test: $fails failed"; exit 1; }
