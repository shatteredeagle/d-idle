#!/bin/sh
# Public CI-equivalent environment (card ciwrap, Fable review M3). Runs a command the way the merge gate runs `go test`, so a
# test that needs game tables fails on your machine instead of ten minutes into the queue.
#   tools/ci-env.sh go test -short ./internal/gear/...        (run mode)
#   . tools/ci-env.sh; labrun HOST -- "${CI_ENV[@]}" go test ...   (source mode: argv prefix, the temp dir is made where the command runs)
# What it sets (same text as GATE_CI_SNIP in tools/prequeue.sh and in the private gate-ci-env.sh; tools/prequeue_test.sh compares them):
#   D2_DATA_DIR unset; D2_MPQ_DIR a nonexistent path (a dir that exists on a dev host, e.g. /tmp/d2mpq, would run table tests CI skips);
#   D2_TABLES_DIR an empty temp dir (blocks the default-tables fallback), removed afterwards; exit code passed through;
#   -skip=^TestFloorsReport$ appended to GOFLAGS (known debt, docs/process/ci-env-wrapper-2026-12-27.md).
# CI_ENV_SNIP is exported for scripts that must pass it through `sh -c`.
CI_ENV_SNIP='E=$(mktemp -d) || exit 1; GOFLAGS="${GOFLAGS:+$GOFLAGS }-skip=^TestFloorsReport$" D2_TABLES_DIR=$E D2_MPQ_DIR=$E/absent env -u D2_DATA_DIR "$@"; rc=$?; rm -rf "$E"; exit $rc'
if [ "${0##*/}" = ci-env.sh ]; then
	[ $# -gt 0 ] || { echo "usage: tools/ci-env.sh <command> [args...]" >&2; exit 2; }
	exec sh -c "$CI_ENV_SNIP" ci-env "$@"
fi
# shellcheck disable=SC2034
CI_ENV=(sh -c "$CI_ENV_SNIP" ci-env)
