#!/usr/bin/env bash
# Offline test of leakscope.sh in a throwaway repo: prose change = diff; each rule input = full; bad base = full.
set -u
root=$(cd "$(dirname "$0")/../.." && pwd); fail=0
t=$(mktemp -d); trap 'rm -rf "$t"' EXIT
g() { git -C "$t" -c user.name=t -c user.email=t@t "$@"; }
g init -q . 2>/dev/null || git init -q "$t"
mkdir -p "$t/docs/process" "$t/cmd/leakcheck" "$t/release" "$t/.github/workflows"
echo a >"$t/README.md"; g add -A; g commit -qm base; base=$(g rev-parse HEAD)
chk() { # name want-prefix base
	got=$(cd "$t" && bash "$root/tools/ci/leakscope.sh" "$3")
	case $got in "$2"*) ;; *) echo "FAIL $1: want $2, got: $got"; fail=1 ;; esac
}
chk empty-base full ""
chk zero-base full 0000000000000000000000000000000000000000
chk unknown-base full deadbeefdeadbeefdeadbeefdeadbeefdeadbeef
echo b >>"$t/README.md"; g commit -qam prose
chk prose diff "$base"
for f in cmd/leakcheck/scan.go docs/process/leakcheck-allow.txt docs/process/public-manifest.json tools/leakcheck.sh release/release.json .github/workflows/ci.yml go.mod; do
	mkdir -p "$t/$(dirname "$f")"; echo x >"$t/$f"; g add -A; g commit -qm "touch $f"
	chk "rule:$f" full "$base"
	g reset -q --hard "$base"; echo b >>"$t/README.md"; g commit -qam prose
done
chk "release non-json" diff "$base"
[ $fail = 0 ] && echo "leakscope_test: ok"
exit $fail
