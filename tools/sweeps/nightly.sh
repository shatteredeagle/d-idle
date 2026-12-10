#!/bin/bash
# Standing route sweep (card sweepnight, docs/process/route-sweeps.md). Runs ON THE LAB HOST (a Proving Ground builder:
# d2d lockstep slots, tools/d2dslot.sh), niced, from a synced worktree. Builds d2scenario and d2bot, sets the same
# environment as tools/provingground/run.sh, then `d2scenario sweep run`.
#   tools/sweeps/nightly.sh [sweep run flags]        default: Act 1 and 2, first class, 20 seeds (a window by the day), -parallel 2
#   tools/sweeps/nightly.sh -n 100 -class all        the weekly set
#   tools/sweeps/nightly.sh -dry-run                 what would run
# Env (host values, never in the repo): SWEEP_ROOT (default $HOME/d2d-lab/sweeps), PG_D2D_BIN, PG_DATA, PG_DIR (as run.sh),
#   SWEEP_NICE (default 19), SWEEP_ALARM_CMD (optional command that takes the alarm text as its one argument).
# The alarm goes to the status board / needs-you line only (no phone webhook): $SWEEP_ROOT/alarm.txt plus, when
# SWEEP_ALARM_CMD is set, that command (the ops copy points it at agentstatus.py hub note).
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
export PATH=$PATH:/opt/go/bin:$HOME/.local/bin
case " $* " in *" -dry-run "*) dry=1 ;; *) dry= ;; esac
avail=$(awk '/^MemAvailable:/{print int($2/1024)}' /proc/meminfo 2>/dev/null)
if [ -z "$dry" ] && [ "${avail:-99999}" -lt "${PG_MIN_MB:-2500}" ]; then echo "sweeps: only ${avail} MB available, need ${PG_MIN_MB:-2500}" >&2; exit 75; fi
W=${PG_DIR:-$HOME/d2d-lab/provingground}; mkdir -p "$W/bin"
SWEEP_ROOT=${SWEEP_ROOT:-$HOME/d2d-lab/sweeps}; mkdir -p "$SWEEP_ROOT"
go build -o "$W/bin/d2scenario" ./cmd/d2scenario || exit 1
[ -n "$dry" ] || go build -trimpath -buildvcs=false -o "$W/bin/d2bot" ./cmd/d2bot || exit 1
[ -n "${PG_D2D_BIN:-}" ] || PG_D2D_BIN=$("$repo/tools/lib/d2dbin.sh") || exit 1
export D2D_BIN=$PG_D2D_BIN D2D_DATA=${PG_DATA:-$HOME/d2d-lab/data} D2BOT_BIN=$W/bin/d2bot
. "$repo/tools/provingground/pgenv.sh"
export PG_EVENT=${PG_EVENT:-nightly}
export D2D_HOST_ROLE=${D2D_HOST_ROLE:-builder} D2LOD_BOT_COMMIT=${D2LOD_BOT_COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || true)}
[ -z "$(git status --porcelain -- cmd internal go.mod 2>/dev/null)" ] || export D2LOD_BOT_DIRTY=1
[ -n "$D2LOD_BOT_COMMIT" ] || D2LOD_BOT_COMMIT=tree-$(find cmd internal -name "*.go" | LC_ALL=C sort | xargs sha256sum | sha256sum | cut -c1-12); export D2LOD_BOT_COMMIT
nice -n "${SWEEP_NICE:-19}" "$W/bin/d2scenario" sweep run -root "$SWEEP_ROOT" -slot "$repo/tools/d2dslot.sh" -parallel "${SWEEP_PARALLEL:-2}" "$@"
rc=$?
if [ -s "$SWEEP_ROOT/alarm.txt" ] && [ -z "$dry" ]; then
  a=$(tail -n 5 "$SWEEP_ROOT/alarm.txt")
  [ -z "${SWEEP_ALARM_CMD:-}" ] || $SWEEP_ALARM_CMD "$a"
fi
exit $rc
