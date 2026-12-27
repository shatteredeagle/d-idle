#!/usr/bin/env bash
# Offline test of two check.sh changes (card cifast): `--go-only` runs only gofmt and go vet (no hygiene body, so the CI test job
# does not repeat it), and the batched stat loop still flags forbidden types, big files and testdata exemptions.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
sh=$root/tools/ci/check.sh
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
mkdir -p "$t/tools/ci" "$t/sub dir"
cp "$sh" "$t/tools/ci/check.sh"
git -C "$t" init -q
printf 'module m\n\ngo 1.21\n' > "$t/go.mod"
printf 'package m\n\nfunc F() int { return 1 }\n' > "$t/a.go"
git -C "$t" add -A
out=$(bash "$t/tools/ci/check.sh" --go-only 2>&1); rc=$?
[ $rc = 0 ] && printf '%s\n' "$out" | grep -qx 'go gate ok' || { echo "FAIL: clean --go-only: rc=$rc $out"; fail=1; }
printf '%s\n' "$out" | grep -q 'check scope' && { echo "FAIL: --go-only ran the hygiene body"; fail=1; }
printf 'package m\nfunc  G( ) {}\n' > "$t/b.go"
out=$(bash "$t/tools/ci/check.sh" --go-only 2>&1); rc=$?
[ $rc != 0 ] && printf '%s\n' "$out" | grep -q 'gofmt differs' || { echo "FAIL: unformatted file not caught: rc=$rc"; fail=1; }
rm -f "$t/b.go"
printf 'package m\nfunc H() { undefinedThing() }\n' > "$t/c.go"
out=$(bash "$t/tools/ci/check.sh" --go-only 2>&1); rc=$?
[ $rc != 0 ] && printf '%s\n' "$out" | grep -q 'FAIL: go vet' || { echo "FAIL: vet error not caught: rc=$rc"; fail=1; }
rm -f "$t/c.go"

# the stat loop, cut out of check.sh, on a tree with a forbidden file, a big file, a big testdata file and a spaced path
loop=$(sed -n '/^# --- hygiene: never ship/,/^done < <(files/p' "$sh")
[ -n "$loop" ] || { echo "FAIL: could not cut the hygiene loop"; exit 1; }
mkdir -p "$t/testdata" "$t/docs/probes"
: > "$t/x.mpq"; head -c 1048577 /dev/zero > "$t/big.bin"; head -c 1048577 /dev/zero > "$t/testdata/ok.bin"
head -c 600000 /dev/zero > "$t/docs/probes/p.log"; echo hi > "$t/sub dir/a b.txt"
git -C "$t" add -A
out=$(cd "$t" && bash -c "fail=0; bad() { echo \"FAIL: \$*\"; }; files() { git ls-files -co --exclude-standard -z; }
$loop") 2>&1
for want in 'forbidden file type: x.mpq' 'file over 1 MB outside testdata: big.bin' 'probe result over 512 KB'; do
  printf '%s\n' "$out" | grep -q "$want" || { echo "FAIL: missing finding: $want"; fail=1; }
done
printf '%s\n' "$out" | grep -q 'testdata/' && { echo "FAIL: testdata file flagged: $out"; fail=1; }
[ "$(printf '%s\n' "$out" | grep -c FAIL)" = 3 ] || { echo "FAIL: expected exactly 3 findings: $out"; fail=1; }
[ $fail = 0 ] && echo "check_goonly_test: ok"; exit $fail
