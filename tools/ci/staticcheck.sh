#!/usr/bin/env bash
# Advisory staticcheck report: SA checks plus U1000 (unused) on the product packages
# (docs/process/dead-code-report.md). Prints the findings and always exits 0.
# Env: STATICCHECK_CMD (replaces the tool command, for tests).
set -u
cd "$(dirname "$0")/../.." || exit 0
tool=honnef.co/go/tools/cmd/staticcheck"@"v0.8.2 # pin; see the register in docs/process/dependencies.md
tmp=$(mktemp -d) || exit 0
trap 'rm -rf "$tmp"' EXIT

if [ -n "${STATICCHECK_CMD:-}" ]; then
  # shellcheck disable=SC2086
  $STATICCHECK_CMD >"$tmp/out" 2>"$tmp/err"
else
  GOTELEMETRY=off GOTOOLCHAIN=local go run "$tool" -checks 'SA*,U1000' ./internal/... ./cmd/... >"$tmp/out" 2>"$tmp/err"
fi
rc=$?
# staticcheck exits 1 when it has findings; only a run that printed nothing on stdout and failed is a tool failure.
if [ "$rc" -ne 0 ] && [ ! -s "$tmp/out" ] && [ -s "$tmp/err" ]; then
  echo "staticcheck: tool failed (exit $rc), no report (advisory)"
  head -20 "$tmp/err"
  exit 0
fi
n=$(grep -c . "$tmp/out")
echo "staticcheck: $n findings (advisory)"
cat "$tmp/out"
exit 0
