#!/usr/bin/env bash
# Advisory dead-code report (docs/process/dead-code-report.md). Runs the pinned deadcode with tests
# as roots, normalises to `path: func` and prints the diff against tools/ci/deadcode-allow.txt.
# Always exits 0: it reports, it does not gate.
# Env: DEADCODE_CMD (replaces the tool command, for tests), DEADCODE_ALLOW (allow-list path).
set -u
cd "$(dirname "$0")/../.." || exit 0
tool=golang.org/x/tools/cmd/deadcode"@"v0.54.0 # pin; see the register in docs/process/dependencies.md
allow=${DEADCODE_ALLOW:-tools/ci/deadcode-allow.txt}
tmp=$(mktemp -d) || exit 0
trap 'rm -rf "$tmp"' EXIT

if [ -n "${DEADCODE_CMD:-}" ]; then
  # shellcheck disable=SC2086
  $DEADCODE_CMD >"$tmp/raw" 2>"$tmp/err"
else
  GOTELEMETRY=off GOTOOLCHAIN=local go run "$tool" -test ./... >"$tmp/raw" 2>"$tmp/err"
fi
rc=$?
if [ "$rc" -ne 0 ]; then
  echo "deadcode: tool failed (exit $rc), no report (advisory)"
  head -20 "$tmp/err"
  exit 0
fi

sed -nE 's/^([^:]+):[0-9]+:[0-9]+: unreachable func: (.*)$/\1: \2/p' "$tmp/raw" | LC_ALL=C sort -u >"$tmp/now"
if [ -f "$allow" ]; then
  sed -E 's/[[:space:]]+#.*$//; /^[[:space:]]*(#|$)/d' "$allow" | LC_ALL=C sort -u >"$tmp/allow"
else
  : >"$tmp/allow"
fi

LC_ALL=C comm -23 "$tmp/now" "$tmp/allow" >"$tmp/new"
LC_ALL=C comm -13 "$tmp/now" "$tmp/allow" >"$tmp/gone"
echo "deadcode: $(wc -l <"$tmp/now") reported, $(wc -l <"$tmp/allow") allowed, $(wc -l <"$tmp/new") NEW, $(wc -l <"$tmp/gone") GONE (advisory)"
sed 's/^/NEW  /' "$tmp/new"
sed 's/^/GONE /' "$tmp/gone"
exit 0
