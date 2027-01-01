#!/usr/bin/env bash
# Offline test of gocache_cap.sh: fake cache dir, stubbed go/du/pgrep on PATH.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir -p "$t/bin" "$t/cache"
cat >"$t/bin/du" <<'S'
#!/bin/sh
echo "${FAKE_SIZE:-0}	$2"
S
cat >"$t/bin/go" <<'S'
#!/bin/sh
echo "$*" >>"$FAKE_GOLOG"
S
cat >"$t/bin/pgrep" <<'S'
#!/bin/sh
[ -n "${FAKE_PGREP:-}" ]
S
chmod +x "$t/bin/"*
G=$((1024*1024*1024))
run() { # name want-pattern want-clean(0/1) [args]; env from caller
	local n=$1 want=$2 clean=$3; shift 3
	: >"$t/golog"
	out=$(PATH="$t/bin:$PATH" GOCACHE="$t/cache" FAKE_GOLOG="$t/golog" GOCACHE_CAP_GATE_LOCK="$t/gate.lock" \
		bash "$root/tools/ci/gocache_cap.sh" "$@" 2>&1); rc=$?
	case $out in *"$want"*) ;; *) echo "FAIL $n: want '$want', got: $out"; fail=1 ;; esac
	[ "$rc" = 0 ] || { echo "FAIL $n: rc=$rc"; fail=1; }
	[ "$(grep -c 'clean -cache' "$t/golog")" = "$clean" ] || { echo "FAIL $n: clean count want $clean"; fail=1; }
	[ "$(printf '%s\n' "$out" | wc -l)" = 1 ] || { echo "FAIL $n: not one log line"; fail=1; }
}
FAKE_SIZE=$((5*G)) run below "ok:" 0
FAKE_SIZE=$((40*G)) run above "cleaned:" 1
FAKE_SIZE=$((40*G)) FAKE_PGREP=1 run go-running "go build/test process" 0
mkdir "$t/gate.lock"
FAKE_SIZE=$((40*G)) run gate-lock "merge gate lock" 0
rmdir "$t/gate.lock"
FAKE_SIZE=$((40*G)) run dry "dry-run: would" 0 --dry-run
FAKE_SIZE=$((40*G)) GOCACHE_CAP_BYTES=50G run custom-cap "ok:" 0
# missing dir exits 0
out=$(PATH="$t/bin:$PATH" GOCACHE="$t/none" bash "$root/tools/ci/gocache_cap.sh" 2>&1); rc=$?
{ [ $rc = 0 ] && case $out in *"no cache dir"*) true ;; *) false ;; esac; } || { echo "FAIL missing-dir: $rc $out"; fail=1; }
# unsafe dir refused
out=$(PATH="$t/bin:$PATH" GOCACHE=/ bash "$root/tools/ci/gocache_cap.sh" 2>&1); rc=$?
{ [ $rc = 0 ] && case $out in *"unsafe"*) true ;; *) false ;; esac; } || { echo "FAIL unsafe-dir: $rc $out"; fail=1; }
[ $fail = 0 ] && echo "gocache_cap_test: ok"
exit $fail
