#!/bin/bash
# Offline test of tools/codegraph-count.sh on a fake tree.
set -u
here=$(cd "$(dirname "$0")" && pwd); S=$here/codegraph-count.sh
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT; fails=0
ok() { echo "ok   $1"; }; bad() { echo "FAIL $1"; fails=$((fails+1)); }
mkdir -p "$T/backlog/tasks" "$T/docs/probes"
echo 'result: x. codegraph: who calls Foo -> 3 callers -> matched grep? y' > "$T/backlog/tasks/a.md"
printf 'codegraph: Bar impls -> 2 -> matched grep? n\ncodegraph: Baz -> 1 -> matched grep? y\n' > "$T/docs/probes/b.md"
echo 'codegraph: incomplete line' > "$T/docs/probes/c.md"
out=$("$S" "$T"); rc=$?
[ $rc = 0 ] && echo "$out" | grep -q 'total 3, matched y 2, matched n 1' && ok "counts" || bad "counts: $out"
echo "$out" | grep -q 'backlog/tasks/a.md' && echo "$out" | grep -q 'docs/probes/b.md' && ! echo "$out" | grep -q 'c.md' && ok "file list" || bad "list: $out"
out=$("$S" "$T/none"); [ $? = 0 ] && echo "$out" | grep -q 'total 0' && ok "empty tree exits 0" || bad "empty: $out"
[ "$fails" = 0 ] && echo "codegraph-count_test: all ok" || { echo "codegraph-count_test: $fails failed"; exit 1; }
