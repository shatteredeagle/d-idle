#!/usr/bin/env bash
# Offline test of staticcheck.sh with a fake tool: findings (tool exit 1), clean run, tool failure; exit 0 every time.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
cat >"$t/fake.sh" <<'F'
#!/usr/bin/env bash
if [ -n "${FAKE_FAIL:-}" ]; then echo "cannot load packages" >&2; exit 2; fi
[ -s "$FAKE_OUT" ] || exit 0
cat "$FAKE_OUT"; exit 1
F

run() { # name expected-substring [env...]
  local name=$1 want=$2; shift 2
  out=$(env STATICCHECK_CMD="bash $t/fake.sh" FAKE_OUT="$t/out" "$@" bash "$root/tools/ci/staticcheck.sh" 2>&1); rc=$?
  [ "$rc" -eq 0 ] || { echo "FAIL $name: exit $rc"; fail=1; }
  [[ $out == *"$want"* ]] || { echo "FAIL $name: missing '$want' in: $out"; fail=1; }
}

: >"$t/out"
run clean "0 findings"
printf 'internal/a/b.go:10:2: field stuckAt is unused (U1000)\ninternal/a/c.go:3:1: this value is never used (SA4006)\n' >"$t/out"
run findings "2 findings"
run findings-text "(U1000)"
run toolfail "tool failed (exit 2)" FAKE_FAIL=1

[ "$fail" -eq 0 ] && echo "staticcheck_test: ok"
exit "$fail"
