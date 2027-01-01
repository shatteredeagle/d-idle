#!/usr/bin/env bash
# Shell test for ui-gates.sh --check-workflow: today's ci.yml, the ci.yml after the patch chain, and a ci.yml with neither scope shape.
set -euo pipefail
HERE=$(cd "$(dirname "$0")" && pwd); ROOT=$(cd "$HERE/../.." && pwd)
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
fail() { echo "FAIL: $*"; exit 1; }
REF=HEAD
mkfix() { rm -rf "$1"; mkdir -p "$1"; git -C "$ROOT" archive "$REF" .github docs/process tools go.mod | tar -x -C "$1"; git -C "$1" init -q -b main; git -C "$1" add -A; git -C "$1" -c user.name=t -c user.email=t@t commit -q -m base; }
check() { (cd "$1" && bash tools/ci/ui-gates.sh --check-workflow 2>&1); }

# 1. today's ci.yml (working tree copy of the script under test)
mkfix "$T/a"; cp "$ROOT/tools/ci/ui-gates.sh" "$T/a/tools/ci/ui-gates.sh"
out=$(check "$T/a") || fail "today's ci.yml rejected: $out"
case $out in *"ui job check: ok"*) ;; *) fail "no ok line: $out";; esac

# 2. patch chain applied
cp -r "$T/a" "$T/b"
for p in leakimpl-nightly leakimpl-checks citestsplit ciscope ciscope-nightly; do
  if [ -f "$T/b/docs/process/$p-workflow.patch" ]; then (cd "$T/b" && git apply "docs/process/$p-workflow.patch") || fail "patch $p"; fi
done
if grep -q 'tools/ci/ciscope.py' "$T/b/.github/workflows/ci.yml"; then
  out=$(check "$T/b") || fail "patched ci.yml rejected: $out"
else echo "note: ciscope patch absent, case 2 skipped"; fi

# 3. neither shape: the regex removed and no ciscope.py anywhere
cp -r "$T/a" "$T/c"
sed -i 's#\^(docs/|backlog/|ui/|experiments/|#^(zzz/|#; s#tools/ci/ciscope.py#tools/ci/other.py#g' "$T/c/.github/workflows/ci.yml"
if out=$(check "$T/c"); then fail "ci.yml with no scope shape accepted: $out"; fi
case $out in *"test job scope"*) ;; *) fail "wrong failure message: $out";; esac
echo "ui-gates_test: ok"
