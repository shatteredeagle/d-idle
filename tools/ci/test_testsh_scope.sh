#!/usr/bin/env bash
# test.sh and check.sh --go-only honour PKGS (the ciscope scope) and retry only quarantined tests inside it. A stub `go` records its arguments.
set -u
cd "$(dirname "$0")/../.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
printf '#!/bin/sh\necho "$@" >> "%s/calls"\n' "$tmp" > "$tmp/go"; chmod +x "$tmp/go"
fail=0
ok() { grep -q -- "$1" "$tmp/calls" || { echo "FAIL: no call matching $1"; cat "$tmp/calls"; fail=1; }; }
no() { ! grep -q -- "$1" "$tmp/calls" || { echo "FAIL: unexpected call matching $1"; fail=1; }; }
PATH="$tmp:$PATH" PKGS="./internal/a ./internal/b" PAR=1 bash tools/ci/test.sh >/dev/null
ok "go test\|test -short -count=1 -p 1 ./internal/a ./internal/b"
no "\./\.\.\."
: > "$tmp/calls"
PATH="$tmp:$PATH" PKGS="./internal/a" bash tools/ci/check.sh --go-only >/dev/null 2>&1
ok "vet ./internal/a"
no "vet ./\.\.\."
# scope first, then shard: in a tiny module, PKGS=./a ./b with SHARD=1/2 and 2/2 together run exactly those two packages once; a third shard is empty and exits 0
t=$(mktemp -d); trap 'rm -rf "$tmp" "$t"' EXIT
mkdir -p "$t/tools/ci"; cp tools/ci/shard.py tools/ci/test.sh "$t/tools/ci/"
printf '# n\tp\n' > "$t/tools/ci/flaky.txt"; printf 'module m\n\ngo 1.21\n' > "$t/go.mod"
for p in a b c; do mkdir -p "$t/$p"; printf 'package %s\n' $p > "$t/$p/x.go"; printf 'package %s\n\nimport "testing"\n\nfunc TestX(t *testing.T) {}\n' $p > "$t/$p/x_test.go"; done
n=0
for sh in 1/3 2/3 3/3; do
  o=$(cd "$t" && SHARD=$sh PKGS="./a ./b" PAR=1 bash tools/ci/test.sh 2>&1) || { echo "FAIL: shard $sh rc: $o"; fail=1; }
  n=$((n + $(printf '%s\n' "$o" | grep -c '^ok')))
  printf '%s\n' "$o" | grep -q 'm/c' && { echo "FAIL: out-of-scope package ran"; fail=1; }
done
[ $n = 2 ] || { echo "FAIL: scoped shards ran $n packages, want 2"; fail=1; }
[ $fail = 0 ] && echo "test_testsh_scope ok"
exit $fail
