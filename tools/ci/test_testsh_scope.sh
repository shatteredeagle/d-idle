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
[ $fail = 0 ] && echo "test_testsh_scope ok"
exit $fail
