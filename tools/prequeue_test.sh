#!/usr/bin/env bash
# Offline test of tools/prequeue.sh (card prequeue, TASK-75924): a scratch repo with a tiny real Go module (no network, no game),
# a stub labrun, and tool tests that leak a process on purpose. Process-count clean: everything it starts it kills.
# The named real misses it guards (2026-12-26): doorbarb (a tiers.json row the queue's whole run caught: the scenario trigger),
# the drain-test process leak (cases 8, 9), gate-ci vs CI env (TestFloorsReport: case 3 and the snippet check), owns/cardstate
# failures (preflight step, skipped here and covered by tools/ci/tests/preflight_local_test.sh), preflight 600 s budget (warn line).
set -u
src=$(cd "$(dirname "$0")/.." && pwd)
t=$(mktemp -d); pids=""
trap 'for p in $pids; do kill "$p" 2>/dev/null; done; rm -rf "$t"' EXIT
pass=0 failn=0
ok() { pass=$((pass + 1)); }
bad() { echo "FAIL: $1"; [ -n "${2:-}" ] && echo "$2" | sed 's/^/    /'; failn=$((failn + 1)); }
has() { echo "$2" | grep -qE -- "$1"; } # has REGEX TEXT
G="git -c user.name=t -c user.email=t@t"
before=$(ps -u "$(id -u)" -o pid= | wc -l)
export PQT_TOKEN=pqt$$-$RANDOM # every process this test starts carries it, so a leftover is found without counting other agents' processes

git init -q --bare -b main "$t/o.git"; git clone -q "$t/o.git" "$t/r" 2>/dev/null; cd "$t/r" || exit 1
git checkout -q -b main
mkdir -p a b c tools "$t/bin"
printf 'module pqt\n\ngo 1.20\n' >go.mod
printf 'package a\n\nfunc A() int { return 1 }\n' >a/a.go
printf 'package b\n\nimport "pqt/a"\n\nfunc B() int { return a.A() }\n' >b/b.go
printf 'package c\n\nfunc C() int { return 3 }\n' >c/c.go
# the CI env test: no game tables dir, D2_MPQ_DIR points nowhere, D2_TABLES_DIR is an empty temp dir (tools/gate-ci-env.sh)
cat >a/env_test.go <<'G2'
package a

import ("os"; "testing")

func TestCIEnv(t *testing.T) {
	if os.Getenv("D2_DATA_DIR") != "" { t.Fatal("D2_DATA_DIR set") }
	if _, err := os.Stat(os.Getenv("D2_MPQ_DIR")); err == nil { t.Fatal("D2_MPQ_DIR exists") }
	if e, err := os.ReadDir(os.Getenv("D2_TABLES_DIR")); err != nil || len(e) != 0 { t.Fatal("D2_TABLES_DIR not an empty dir") }
}
G2
cp "$src/tools/prequeue.sh" tools/prequeue.sh; chmod +x tools/prequeue.sh
$G add -A && $G commit -qm base && git push -q origin main
export D2_LABRUN_HOST=testhost
# a stub labrun: records its argv, runs the command after `--` here
cat >"$t/bin/labrun" <<'S'
#!/bin/sh
echo "$*" >>"$LABRUN_LOG"
while [ "$1" != -- ]; do shift; done; shift; exec "$@"
S
chmod +x "$t/bin/labrun"; export LABRUN_LOG="$t/labrun.log"
PQ="tools/prequeue.sh --no-fetch --base main --no-preflight"

git checkout -q -b agent/x
printf 'package a\n\nfunc A() int { return 2 }\n' >a/a.go; $G commit -qam "touch a"

# 1. the plan: a and its reverse dependency b, not c; the go step is one script
out=$($PQ --local --plan 2>&1)
if has 'affected packages \(2\): ./a ./b' "$out" && ! has '\./c' "$out"; then ok; else bad "plan: a and b affected, c not" "$out"; fi

# 2. a clean run, local mode, exit 0, last line, per-step time
out=$($PQ --local 2>&1); rc=$?
if [ $rc = 0 ] && [ "$(echo "$out" | tail -n1)" = "prequeue: clean" ] && has 'ok    go \([0-9]+s\)' "$out"; then ok; else bad "clean run ($rc)" "$out"; fi

# 3. the CI env reaches the tests: TestCIEnv ran and passed (it fails when D2_MPQ_DIR exists or tables dir is not empty)
out=$(D2_DATA_DIR=/tmp D2_MPQ_DIR=/tmp $PQ --local 2>&1); rc=$?
if [ $rc = 0 ]; then ok; else bad "CI env must override D2_DATA_DIR / D2_MPQ_DIR ($rc)" "$out"; fi

# 4. the snippet agrees with the ops repo's gate-ci-env.sh when that checkout is found
ops=${D2_OPS_DIR:-$HOME/code/d2lod-ops}
if [ -f "$ops/tools/gate-ci-env.sh" ]; then
	a=$(grep -m1 '^GATE_CI_SNIP=' "$ops/tools/gate-ci-env.sh"); b=$(grep -m1 '^GATE_CI_SNIP=' "$src/tools/prequeue.sh")
	if [ -n "$a" ] && [ "$a" = "$b" ]; then ok; else bad "GATE_CI_SNIP differs from the ops gate-ci-env.sh" "ops: $a
here: $b"; fi
fi

# 5. host and cloud modes call labrun with the right shape (host name, `cloud --type`), the command still runs under the CI env
: >"$LABRUN_LOG"
out=$(PATH="$t/bin:$PATH" $PQ --host 2>&1); rc=$?
if [ $rc = 0 ] && grep -q '^testhost -- sh -c ' "$LABRUN_LOG"; then ok; else bad "--host: labrun testhost -- sh -c ($rc)" "$(cat "$LABRUN_LOG")
$out"; fi
: >"$LABRUN_LOG"
out=$(PATH="$t/bin:$PATH" $PQ --cloud 2>&1); rc=$?
if [ $rc = 0 ] && grep -q '^cloud --type c7i.4xlarge -- sh -c ' "$LABRUN_LOG" && has '4 cents' "$out"; then ok; else bad "--cloud: labrun cloud --type" "$(cat "$LABRUN_LOG")
$out"; fi

# 6. the package cap: refused on this machine above the cap, with the way out
out=$($PQ --local --cap 1 2>&1); rc=$?
if [ $rc = 1 ] && has 'over the cap of 1' "$out" && has 'prequeue: FAILED \(steps go\)' "$out"; then ok; else bad "cap refusal ($rc)" "$out"; fi

# 7. a failing test: exit 1, names the step
printf 'package b\n\nimport "testing"\n\nfunc TestBroken(t *testing.T) { t.Fatal("no") }\n' >b/broken_test.go; $G add -A; $G commit -qm broken
out=$($PQ --local 2>&1); rc=$?
if [ $rc = 1 ] && [ "$(echo "$out" | tail -n1)" = "prequeue: FAILED (steps go)" ] && has 'TestBroken' "$out"; then ok; else bad "failing test must fail the run ($rc)" "$out"; fi
git rm -q b/broken_test.go; $G commit -qm unbroken

# 8. tool tests: a clean test passes with before/after counts; a test that leaves a process behind FAILS (the drain-test leak)
printf '#!/bin/bash\necho tool\n' >tools/good.sh; printf '#!/bin/bash\nexit 0\n' >tools/good_test.sh
printf '#!/bin/bash\necho tool\n' >tools/leaky.sh
printf '#!/bin/bash\nsleep 31 &\necho $! >"%s/leakpid"\nexit 0\n' "$t" >tools/leaky_test.sh
$G add -A; $G commit -qm tools
out=$($PQ --local 2>&1); rc=$?
[ -f "$t/leakpid" ] && pids="$pids $(cat "$t/leakpid")"
if [ $rc = 1 ] && has 'tools/good_test.sh: rc=0, processes before [0-9]+ after [0-9]+, left behind by this test: 0' "$out" \
	&& has 'FAIL  tools/leaky_test.sh left 1 process' "$out" && has 'prequeue: FAILED \(steps tooltests\)' "$out"; then ok; else bad "process-count guard ($rc)" "$out"; fi
[ -f "$t/leakpid" ] && kill "$(cat "$t/leakpid")" 2>/dev/null

# 9. a test that starts sidecars (nohup / agentrun in the background) with no cleanup is REFUSED, not run; with cleanup it runs
git rm -q tools/leaky.sh tools/leaky_test.sh; printf '#!/bin/bash\necho x\n' >tools/side.sh
printf '#!/bin/bash\ntouch "%s/ran"\ntools/agentrun.sh sidecar --ttl 40000 -- sleep 99 &\n' "$t" >tools/side_test.sh
$G add -A; $G commit -qm side
out=$($PQ --local 2>&1); rc=$?
if [ $rc = 1 ] && has 'REFUSED tools/side_test.sh' "$out" && [ ! -e "$t/ran" ]; then ok; else bad "sidecar test must be refused without running ($rc)" "$out"; fi
printf '#!/bin/bash\nexport SIDECAR=0\ntools/agentrun.sh sidecar --ttl 40000 -- true &\nwait\n' >tools/side_test.sh; $G commit -qam side2
out=$($PQ --local 2>&1)
if ! has 'REFUSED' "$out"; then ok; else bad "a sidecar test with SIDECAR=0 and wait is not refused" "$out"; fi
git rm -q tools/side.sh tools/side_test.sh tools/good.sh tools/good_test.sh; $G commit -qm nosidecar

# 10. --prove: a new test that needs new code fails on the base and passes here; a test that already passes on the base is NOT proven
printf 'package a\n\nfunc New() int { return 7 }\n' >a/new.go
printf 'package a\n\nimport "testing"\n\nfunc TestNew(t *testing.T) { if New() != 7 { t.Fatal("x") } }\n' >a/new_test.go
$G add -A; $G commit -qm "new behaviour with a test"
out=$($PQ --local --prove 2>&1); rc=$?
if [ $rc = 0 ] && has '^proof: fail-before/pass-after' "$out"; then ok; else bad "prove: fail-before/pass-after ($rc)" "$out"; fi
printf 'package b\n\nimport "testing"\n\nfunc TestAlwaysGreen(t *testing.T) { if B() == 0 { t.Fatal("x") } }\n' >b/green_test.go; $G add -A; $G commit -qm green
out=$($PQ --local --prove 2>&1); rc=$?
if [ $rc = 1 ] && has 'proof: NOT PROVEN.*PASS on the base tree.*b' "$out"; then ok; else bad "prove: a test green on the base is not proof ($rc)" "$out"; fi
n=$(git worktree list | wc -l); if [ "$n" = 1 ]; then ok; else bad "prove must remove its throwaway worktree" "$(git worktree list)"; fi

# nothing this test started may still run (the leaky test's sleep is killed by its pid first)
for p in $pids; do kill "$p" 2>/dev/null; done; sleep 0.5
left=0; for f in $(grep -slaF "PQT_TOKEN=$PQT_TOKEN" /proc/[0-9]*/environ 2>/dev/null); do p=${f#/proc/}; p=${p%/environ}; [ "$p" = $$ ] && continue; [ "$(cut -d' ' -f4 "/proc/$p/stat" 2>/dev/null)" = $$ ] && continue; left=$((left + 1)); done
if [ "$left" = 0 ]; then ok; else bad "this test left $left process(es) behind (user process count $before -> $(ps -u "$(id -u)" -o pid= | wc -l))"; fi
if [ "$failn" = 0 ]; then echo "prequeue_test: all $pass checks ok"; exit 0; fi
echo "prequeue_test: $failn failed, $pass ok"; exit 1
