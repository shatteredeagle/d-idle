#!/bin/bash
# usage: SIDECAR_BASE=DIR wire.sh ARM
# The hook an arm launcher (andyrecert.sh run_one) calls right after it creates the arm dir: starts the pprof sidecar for ARM
# through start.sh (agentrun-registered, exits with the arm). On by default; SIDECAR=0 turns it off (exit 0, nothing started).
# SIDECAR_BASE (required, the dir holding the arm dirs) unset is refused with exit 2. Creates $SIDECAR_BASE/ARM/pprof so the
# sidecar's run-dir guard can rotate it to pprof-rN on a re-run. SIDECAR_START overrides start.sh (tests).
set -u
here=$(cd "$(dirname "$0")" && pwd)
[ "${SIDECAR:-1}" = 0 ] && exit 0
[ -n "${SIDECAR_BASE:-}" ] || { echo "wire.sh: SIDECAR_BASE is not set" >&2; exit 2; }
[ $# -eq 1 ] || { echo "usage: SIDECAR_BASE=DIR wire.sh ARM" >&2; exit 2; }
mkdir -p "$SIDECAR_BASE/$1/pprof" || exit 2
exec "${SIDECAR_START:-$here/start.sh}" "$1"
