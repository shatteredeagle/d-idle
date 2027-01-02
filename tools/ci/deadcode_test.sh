#!/usr/bin/env bash
# Offline test of deadcode.sh with a fake tool: new entry, gone entry, clean run, tool failure; exit 0 every time.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
cat >"$t/fake.sh" <<'F'
#!/usr/bin/env bash
[ -n "${FAKE_FAIL:-}" ] && { echo "boom" >&2; exit 3; }
cat "$FAKE_OUT"
F
cat >"$t/raw" <<'R'
cmd/a/x.go:12:6: unreachable func: oldFn
internal/b/y.go:40:18: unreachable func: Feed.PNG
R
printf '# comment\ncmd/a/x.go: oldFn   # kept for a later source\ninternal/b/y.go: Feed.PNG\n\n' >"$t/allow"

run() { # name expected-substring unexpected-substring [env...]
  local name=$1 want=$2 nowant=$3; shift 3
  out=$(env DEADCODE_CMD="bash $t/fake.sh" DEADCODE_ALLOW="$t/allow" FAKE_OUT="$t/raw" "$@" bash "$root/tools/ci/deadcode.sh" 2>&1); rc=$?
  [ "$rc" -eq 0 ] || { echo "FAIL $name: exit $rc"; fail=1; }
  [[ $out == *"$want"* ]] || { echo "FAIL $name: missing '$want' in: $out"; fail=1; }
  if [ -n "$nowant" ] && [[ $out == *"$nowant"* ]]; then echo "FAIL $name: unexpected '$nowant' in: $out"; fail=1; fi
}

run clean "0 NEW, 0 GONE" "NEW  "
echo 'cmd/c/z.go:5:6: unreachable func: freshFn' >>"$t/raw"
run new "NEW  cmd/c/z.go: freshFn" "GONE cmd"
sed -i '/oldFn/d' "$t/raw"
run gone "GONE cmd/a/x.go: oldFn" ""
run toolfail "tool failed (exit 3)" "NEW  " FAKE_FAIL=1

[ "$fail" -eq 0 ] && echo "deadcode_test: ok"
exit "$fail"
