#!/usr/bin/env bash
# tools/prequeue.sh: run from your own worktree, work committed, BEFORE you report done. It reproduces in minutes what the merge
# queue and CI catch (card prequeue, TASK-75924; docs/prequeue.md). Steps, independent ones in parallel, everything at nice 19:
#   preflight  tools/preflight-local.sh (owns, cardstate, leakcheck, hygiene, windows-check, gofmt, ...), its sentinel and shell-test
#              parts skipped (PREFLIGHT_SKIP) because the next two steps do them better
#   go         vet + `go test -short -p 1 (4 on the host, 8 cloud)` of the packages the diff touches PLUS their reverse dependencies, then the sentinel tests
#              (tools/preflight-sentinels.txt, plus scenario / knob / wiring checks chosen by the changed paths), all through the
#              CI-equivalent env of the merge gate (no game tables, D2_MPQ_DIR nonexistent, GOFLAGS -skip=^TestFloorsReport$)
#   tooltests  changed tool tests (tools/*_test.sh, test_*.py, ...) with a process-count guard: a test that leaves a process behind
#              fails, a test that starts agentrun sidecars without cleanup is refused
#   prove      (--prove) the changed test files must FAIL on the base tree and PASS on the branch; prints `proof: fail-before/pass-after`
# Usage: tools/prequeue.sh [--base REF] [--no-fetch] [--local|--host|--cloud] [--prove] [--no-preflight] [--plan] [--cap N]
# Exit 0 clean, 1 on any failure; the last line is `prequeue: clean` or `prequeue: FAILED (steps ...)`.
set -u
cd "$(dirname "$0")/.." || exit 2
if [ -z "${GOTMPDIR:-}" ]; then GOTMPDIR=$HOME/.cache/gotmp; mkdir -p "$GOTMPDIR" 2>/dev/null && export GOTMPDIR; fi
. tools/env.sh 2>/dev/null || true
renice -n 19 -p $$ >/dev/null 2>&1 || true

# CI-equivalent env of the merge gate: an inline copy of GATE_CI_SNIP in the ops repo's tools/gate-ci-env.sh (the snippet runs on the
# machine that executes the command, so it must be a string here; the ops file is not in the public tree). tools/prequeue_test.sh
# compares the two when the ops checkout is found (D2_OPS_DIR), so drift is a test failure.
GATE_CI_SNIP='E=$(mktemp -d) || exit 1; GOFLAGS="${GOFLAGS:+$GOFLAGS }-skip=^TestFloorsReport$" D2_TABLES_DIR=$E D2_MPQ_DIR=$E/absent env -u D2_DATA_DIR "$@"; rc=$?; rm -rf "$E"; exit $rc'

base=origin/main fetch=1 mode=auto prove=0 pre=1 plan=0 cap=${PREQUEUE_PKG_CAP:-30}
while [ $# -gt 0 ]; do
	case $1 in
	--base) base=$2; shift ;;
	--no-fetch) fetch=0 ;;
	--local|--host|--cloud) mode=${1#--} ;;
	--prove) prove=1 ;;
	--no-preflight) pre=0 ;;
	--plan) plan=1 ;;
	--cap) cap=$2; shift ;;
	*) echo "usage: tools/prequeue.sh [--base REF] [--no-fetch] [--local|--host|--cloud] [--prove] [--no-preflight] [--plan] [--cap N]" >&2; exit 2 ;;
	esac
	shift
done
[ "$fetch" = 1 ] && { git fetch -q origin 2>/dev/null || echo "warn  git fetch origin failed; using the local $base"; }
git rev-parse -q --verify "$base^{commit}" >/dev/null || { echo "prequeue: no $base" >&2; exit 2; }
mb=$(git merge-base "$base" HEAD) || { echo "prequeue: no merge base with $base" >&2; exit 2; }
changed=$(git diff --name-only "$mb" HEAD)
[ -n "$changed" ] || { echo "prequeue: nothing changed against $base"; echo "prequeue: clean"; exit 0; }

hostname_=${D2_LABRUN_HOST:-auto}
if [ "$mode" = auto ]; then if command -v labrun >/dev/null 2>&1; then mode=host; else mode=local; fi; fi
if [ "$mode" != local ] && ! command -v labrun >/dev/null 2>&1; then echo "prequeue: --$mode needs labrun on PATH" >&2; exit 2; fi
W=$(mktemp -d "${TMPDIR:-/tmp}/prequeue.XXXXXX"); trap 'cleanup' EXIT
cleanup() {
	local j; for j in $(jobs -p); do kill "$j" 2>/dev/null; done
	rm -rf "$W"
}

# ---- what the diff touches ---------------------------------------------------------------------------------------------------------
printf '%s\n' "$changed" >"$W/changed"
# affected = packages with a changed file + every package that (test-)imports one, transitively; one `go list`, no compile
affected=$(python3 -I - "$W/changed" <<'PY'
import os, subprocess, sys
changed = [l.strip() for l in open(sys.argv[1]) if l.strip()]
mod = subprocess.run(["go", "list", "-m"], capture_output=True, text=True).stdout.split()[0]
fmt = "{{.ImportPath}}\t{{.Dir}}\t{{join .Imports \" \"}} {{join .TestImports \" \"}} {{join .XTestImports \" \"}}"
out = subprocess.run(["go", "list", "-e", "-f", fmt, "./..."], capture_output=True, text=True).stdout
root = os.getcwd()
pk, rev = {}, {}
for line in out.splitlines():
    ip, d, imps = (line.split("\t") + ["", ""])[:3]
    rel = os.path.relpath(d, root)
    pk[rel] = ip
    for i in imps.split():
        if i.startswith(mod + "/") or i == mod:
            rev.setdefault(i, set()).add(ip)
by_ip = {v: k for k, v in pk.items()}
hit = set()
for f in changed:
    d = os.path.dirname(f) or "."
    if f.endswith(".go"):
        if d in pk: hit.add(pk[d])
        continue
    # an embedded or testdata file: nearest ancestor package, but only inside the Go trees (never the repo root)
    if not f.startswith(("internal/", "cmd/", "tools/")) or f.endswith(".md"): continue
    while d not in ("", ".") and d not in pk: d = os.path.dirname(d)
    if d in pk: hit.add(pk[d])
seen, todo = set(hit), list(hit)
while todo:
    for r in rev.get(todo.pop(), ()):
        if r not in seen: seen.add(r); todo.append(r)
for ip in sorted(seen):
    print("./" + by_ip[ip] if by_ip[ip] != "." else ".")
PY
)
nchanged_go=$(printf '%s\n' "$changed" | grep -cE '\.go$')
npk=$(printf '%s\n' "$affected" | grep -c .)
pkgs=$(printf '%s\n' "$affected" | grep . | tr '\n' ' ')

# sentinel tests: the preflight list when the diff touches Go, data or knobs (same trigger as preflight-local.sh), minus packages
# already tested above; plus checks chosen by path. Each row is a go-script line.
sent=""   # lines of the go script
add() { sent="$sent
$1"; }
addtest() { # addtest PKG...: whole-package tests of the packages not already in the affected list
	local p l=""; for p in "$@"; do case " $pkgs " in *" $p "*) ;; *) l="$l $p" ;; esac; done
	[ -n "$l" ] && add "t go test -short -count=1 -p $P$l"
	return 0
}
case $mode in local) P=1 ;; host) P=4 ;; cloud) P=8 ;; esac
scen='^(tools/provingground/|data/seeds/|internal/scenario/|cmd/d2scenario/|internal/plandata/|internal/combat/classdata/)'
if printf '%s\n' "$changed" | grep -qE "\.go\$|^data/|knobs|$scen" && [ -f tools/preflight-sentinels.txt ]; then
	while IFS=$'\t' read -r sp sr; do
		case $sp in ""|"#"*) continue ;; esac
		case " $pkgs " in *" $sp "*) continue ;; esac
		add "t go test -short -count=1 -p $P -run '^($sr)\$' $sp"
	done <tools/preflight-sentinels.txt
fi
if printf '%s\n' "$changed" | grep -qE "$scen"; then # doorbarb: a tiers.json row; TestTiersCoverEveryScenario is in the list above
	addtest ./internal/scenario ./cmd/d2scenario
	add "t go run ./cmd/d2scenario validate"
	add "t go run ./cmd/d2scenario setup-golden"
	add "t go run ./cmd/d2scenario smoke"
fi
if printf '%s\n' "$changed" | grep -qE '^(internal/env/|release/|cmd/effcfg/|docs/knobs\.md|internal/resource/|internal/effcfg/|tools/knobdump/|data/darklaunch)'; then
	addtest ./tools/knobdump ./internal/effcfg
	add "t go run ./cmd/effcfg --app --check"
fi
iface=$(git diff -U0 "$mb" HEAD -- '*.go' | grep -cE '^\+[^+].*[[:space:]]interface[[:space:]]*\{')
if [ "$iface" != 0 ] || printf '%s\n' "$changed" | grep -qE '^(internal/bot/|internal/combat/|cmd/d2bot/)'; then
	# the wiring slice of tools/ci/gowhole-early.sh: a type that stopped satisfying an optional interface
	add "t go vet ./cmd/d2bot ./internal/bot/... ./internal/combat/..."
	add "t go test -short -count=1 -p $P -run 'Wiring|Satisf|Adapter|Production' ./cmd/d2bot ./internal/bot/... ./internal/combat/..."
fi

# the single sh script for the go step; t prints the wall time of each command and keeps going, the exit code is the sum
go_script=""
if [ "$npk" -gt 0 ]; then
	go_script="t go vet $pkgs
t go test -short -count=1 -p $P $pkgs"
fi
go_script="t() { s=\$(date +%s); \"\$@\"; r=\$?; echo \"  [go] \$* : \$((\$(date +%s)-s))s rc=\$r\"; [ \$r = 0 ] || RC=1; return 0; }
RC=0
$go_script$sent
exit \$RC"

# changed tool tests: a changed test file, or the test next to a changed script (tools/x.sh -> tools/x_test.sh, test_x.py, ...)
tests=$(
	printf '%s\n' "$changed" | while IFS= read -r f; do
		[ -f "$f" ] || continue
		case $f in
		*_test.sh|*/test_*.sh|*/test_*.py|*_test.py) echo "$f"; continue ;;
		*.sh|*.py) ;;
		*) continue ;;
		esac
		d=$(dirname "$f"); b=$(basename "${f%.*}")
		for c in "$d/${b}_test.sh" "$d/test_${b}.sh" "$d/test_${b}.py" "$d/${b}_test.py" "$d"/"${b}"_*_test.sh "$d/tests/test_${b}.sh" "$d/tests/test_${b}.py"; do [ -f "$c" ] && echo "$c"; done
	done | sort -u
)
if printf '%s\n' "$changed" | grep -qE "$scen"; then
	for c in tools/provingground/nightcheck_test.sh tools/provingground/pgenv_test.sh tools/provingground/rowmetrics_test.sh; do [ -f "$c" ] && tests=$(printf '%s\n%s\n' "$tests" "$c" | sort -u | grep .); done
fi

if [ "$plan" = 1 ]; then
	echo "base: $base (merge base ${mb:0:9}); changed files: $(printf '%s\n' "$changed" | wc -l), Go files: $nchanged_go"
	echo "mode: $mode (host ${hostname_}), go -p $P; affected packages ($npk): $(echo $pkgs | cut -c1-300)"
	echo "go script:"; printf '%s\n' "$go_script" | sed 's/^/  /'
	echo "tool tests: $(echo $tests)"
	echo "preflight: $pre, prove: $prove"
	exit 0
fi

# ---- steps ---------------------------------------------------------------------------------------------------------------------------
# the go commands under the CI env: here (nice 19, small box: refused above the package cap), on the usual gate host, or on a cloud box.
# A whole-repo run (`go test ./...`) is not what this builds: the list is explicit. If you ever need ./... on the host, the labrun lock
# wants BLDR_ALLOW_WHOLE=1 INSIDE the sh -c string, not in front of labrun.
run_go() { # run_go DIR SCRIPT
	local d=$1 s=$2
	case $mode in
	local) (cd "$d" && sh -c "$GATE_CI_SNIP" gate-ci nice -n 19 sh -c "$s") ;;
	host) (cd "$d" && labrun "$hostname_" -- sh -c "$GATE_CI_SNIP" gate-ci nice -n 19 sh -c "$s") ;;
	cloud) (cd "$d" && labrun cloud --type "${PREQUEUE_CLOUD_TYPE:-c7i.4xlarge}" -- sh -c "$GATE_CI_SNIP" gate-ci nice -n 19 sh -c "$s") ;;
	esac
}

step_preflight() {
	echo "load before: $(cut -d' ' -f1-3 /proc/loadavg 2>/dev/null)"
	PREFLIGHT_SKIP=sentinels,shelltests tools/preflight-local.sh --no-fetch --base "$base"
}

step_go() {
	if [ "$mode" = local ] && [ $((npk + $(printf '%s\n' "$sent" | grep -c 'go test'))) -gt "$cap" ]; then
		echo "refused: $npk affected packages (+ sentinels) is over the cap of $cap on this machine (the small box must not run a whole-repo test)."
		echo "run it on the gate host: tools/prequeue.sh --host   (or --cloud, about 4 cents; or raise --cap if you know the box can take it)"
		return 1
	fi
	[ -n "$pkgs$sent" ] || { echo "no Go packages affected"; return 0; }
	echo "mode $mode: $npk affected packages, CI-equivalent env"
	run_go . "$go_script"
}

# static check: does the test text start sidecars (agentrun in the background, a wire.sh launcher, nohup) with no cleanup in sight?
starts_sidecars() { # FILE
	grep -qE 'agentrun(\.sh)?[^#]*&[[:space:]]*$|wire\.sh|nohup |setsid [^#]*&[[:space:]]*$|pprof_sidecar' "$1" || return 1
	grep -qE 'SIDECAR=0|agentreap|trap .*(kill|reap)|^[[:space:]]*wait([[:space:]]|$)' "$1" && return 1
	return 0
}
nproc_user() { ps -u "$(id -u)" -o pid= 2>/dev/null | wc -l; }
tok_leaks() { grep -slaF "PREQUEUE_TOKEN=$1" /proc/[0-9]*/environ 2>/dev/null | wc -l; }

step_tooltests() {
	local t rc=0 tok b a l n sc scbin=/nonexistent
	[ -n "$tests" ] || { echo "no changed tool tests"; return 0; }
	sc=$(bash tools/ci/shellcheck-ensure.sh 2>/dev/null </dev/null) || sc=
	if [ -n "$sc" ] && [ -x "$sc" ]; then scbin=$(mktemp -d) && ln -s "$sc" "$scbin/shellcheck"; else echo "warn  shellcheck unavailable: tests run WITHOUT it; CI will run it"; fi
	for t in $tests; do
		if starts_sidecars "$t"; then echo "REFUSED $t: it starts agentrun sidecars (or nohup / wire.sh) with no cleanup (SIDECAR=0, agentreap, a kill trap or wait). See docs/prequeue.md."; rc=1; continue; fi
		tok="pq$$-$RANDOM$RANDOM"; b=$(nproc_user)
		s0=$(date +%s)
		case $t in
		*.py) PREQUEUE_TOKEN=$tok PATH="$scbin:$PATH" timeout 300 python3 -I "$t" </dev/null >"$W/tt.out" 2>&1; n=$? ;;
		*) PREQUEUE_TOKEN=$tok PATH="$scbin:$PATH" timeout 300 bash "$t" </dev/null >"$W/tt.out" 2>&1; n=$? ;;
		esac
		l=$(tok_leaks "$tok"); a=$(nproc_user)
		for _ in 1 2 3 4 5 6; do [ "$l" = 0 ] && [ "$a" -le "$b" ] && break; sleep 0.5; l=$(tok_leaks "$tok"); a=$(nproc_user); done
		echo "  $t: rc=$n, processes before $b after $a, left behind by this test: $l, $(( $(date +%s) - s0 ))s"
		if [ "$n" != 0 ]; then rc=1; echo "FAIL  $t"; grep -E '^In |SC[0-9]{4}|FAIL' "$W/tt.out" | head -n 6; tail -n 4 "$W/tt.out"; fi
		if [ "$l" != 0 ]; then rc=1; echo "FAIL  $t left $l process(es) running (token scan of /proc)"; fi
		if [ ! -r /proc/self/environ ] && [ "$a" -gt "$b" ]; then rc=1; echo "FAIL  $t: process count grew $b -> $a"; fi
		if [ "$a" -gt $((b + ${PREQUEUE_PROC_SLACK:-20})) ]; then rc=1; echo "FAIL  $t: process count grew $b -> $a (over the slack of ${PREQUEUE_PROC_SLACK:-20})"; fi
	done
	[ "$scbin" = /nonexistent ] || rm -rf "$scbin"
	return $rc
}

# --prove: the changed test files must fail on the base tree and pass on the branch. No git stash: a throwaway worktree of the merge base,
# only the branch's changed test files copied over it.
step_prove() {
	local f d names nm bad=0 base_fail="" base_pass="" br_fail="" ptests
	ptests=$(printf '%s\n' "$changed" | while IFS= read -r f; do [ -f "$f" ] && case $f in *_test.go|*_test.sh|*/test_*.sh|*/test_*.py|*_test.py) echo "$f" ;; esac; done)
	if [ -z "$ptests" ]; then echo "proof: n/a (no changed test files; a behaviour card must add one)"; return 0; fi
	base_wt=$(mktemp -d "${HOME}/.cache/prequeue-base.XXXXXX" 2>/dev/null || mktemp -d "${TMPDIR:-/tmp}/prequeue-base.XXXXXX") || return 1
	rmdir "$base_wt"; trap 'git worktree remove --force "$base_wt" >/dev/null 2>&1; rm -rf "$base_wt"; git worktree prune 2>/dev/null' EXIT
	git worktree add --detach -q "$base_wt" "$mb" || { echo "proof: could not check out the base tree"; return 1; }
	for f in $ptests; do mkdir -p "$base_wt/$(dirname "$f")"; cp "$f" "$base_wt/$f"; done
	# Go: per package, only the Test functions this branch added (all tests of the package when it only edited bodies)
	local gopk; gopk=$(printf '%s\n' "$ptests" | grep '_test\.go$' | xargs -r -n1 dirname | sort -u)
	for d in $gopk; do
		names=$(git diff -U0 "$mb" HEAD -- "$d"/*_test.go | sed -n 's/^+func \(Test[A-Za-z0-9_]*\)(.*/\1/p' | paste -sd'|')
		nm=""; [ -n "$names" ] && nm="-run '^($names)\$'"
		local cmd="go test -short -count=1 -p $P $nm ./$d"
		if run_go "$base_wt" "$cmd" >"$W/prove.base" 2>&1; then base_pass="$base_pass $d"; else tail -n 3 "$W/prove.base" | sed 's/^/    base: /'; fi
		if ! run_go . "$cmd" >"$W/prove.br" 2>&1; then br_fail="$br_fail $d"; tail -n 6 "$W/prove.br" | sed 's/^/    branch: /'; fi
	done
	for f in $(printf '%s\n' "$ptests" | grep -v '_test\.go$'); do
		case $f in *.py) r="python3 -I" ;; *) r="bash" ;; esac
		if (cd "$base_wt" && timeout 300 $r "$f" </dev/null >/dev/null 2>&1); then base_pass="$base_pass $f"; fi
		timeout 300 $r "$f" </dev/null >/dev/null 2>&1 || br_fail="$br_fail $f"
	done
	if [ -z "$base_pass" ] && [ -z "$br_fail" ]; then echo "proof: fail-before/pass-after"; return 0; fi
	echo "proof: NOT PROVEN${base_pass:+; these PASS on the base tree (they prove nothing):$base_pass}${br_fail:+; these FAIL on the branch:$br_fail}"
	return 1
}

# ---- run: independent steps in parallel when the Go part is remote, one after the other when everything runs on this small box --------
steps=""
launch() { # launch NAME FUNC
	steps="$steps $1"
	( s=$(date +%s); "$2" >"$W/$1.out" 2>&1; echo $? >"$W/$1.rc"; echo $(( $(date +%s) - s )) >"$W/$1.secs" ) &
	[ "$mode" = local ] && wait
	return 0
}
echo "prequeue: base $base (${mb:0:9}), $nchanged_go Go file(s), $npk affected package(s), mode $mode$([ "$mode" = cloud ] && echo ' (about 4 cents per run on the 4xlarge; monthly cap is the owner'\''s)')"
t0=$(date +%s)
[ "$pre" = 1 ] && launch preflight step_preflight
launch go step_go
launch tooltests step_tooltests
[ "$prove" = 1 ] && launch prove step_prove
wait
failed=""
for n in $steps; do
	rc=$(cat "$W/$n.rc" 2>/dev/null || echo 1); secs=$(cat "$W/$n.secs" 2>/dev/null || echo "?")
	if [ "$rc" = 0 ]; then echo "ok    $n (${secs}s)"; [ "$n" = prove ] && grep '^proof:' "$W/$n.out"; else echo "FAIL  $n (${secs}s)"; failed="$failed $n"; { grep -E 'rc=[1-9]|^--- FAIL|^FAIL|^REFUSED|^refused' "$W/$n.out" | head -n 15; echo "      ..."; tail -n 25 "$W/$n.out"; } | sed 's/^/      /'; fi
	if [ "$n" = preflight ] && [ "$secs" != "?" ] && [ "$secs" -gt 540 ]; then echo "warn  preflight took ${secs}s: the queue's preflight budget is 600 s and load at the end was $(cut -d' ' -f1-3 /proc/loadavg 2>/dev/null); a slow box, not a failing branch"; fi
done
echo "total ${SECONDS}s wall ($(( $(date +%s) - t0 ))s in steps)"
[ "$prove" = 1 ] || echo "note: behaviour cards: re-run with --prove and put its 'proof:' line in the card result"
if [ -z "$failed" ]; then echo "prequeue: clean"; exit 0; fi
echo "prequeue: FAILED (steps$failed)"; exit 1
