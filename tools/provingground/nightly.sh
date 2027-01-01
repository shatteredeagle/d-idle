#!/bin/bash
# The nightly Proving Ground job (card pgnightly, ADR 0027 item 4): runs the day's set from tools/provingground/nightly.json,
# at most 3 jobs, niced, lab slots only (hidden), never the sandbox container. Open all day since 2027-01-01 (owner, winopen):
# no clock gate here; the game/desktop stop (a Steam game running, the owner at the desktop) is the scheduler's (private ops repo).
#   nightly.sh            print the plan and the commands (dry run, the default)
#   nightly.sh --exec     run them, at any hour (PG_NIGHTLY_FORCE is accepted and ignored)
# Env: PG_NIGHTLY_DAY (YYYY-MM-DD, default today EST), PG_QUARANTINED (id,id), D2SCENARIO (a built d2scenario), PG_RUN (run.sh, tests).
# The scheduler timer that calls this, and the after-push smoke stage, live in the private ops repo (docs/process/pg-ops-pgnightly.md).
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
if [ -n "${D2SCENARIO:-}" ]; then ds=("$D2SCENARIO"); else ds=(go run ./cmd/d2scenario); fi
day=${PG_NIGHTLY_DAY:-$(TZ=EST5 date +%Y-%m-%d)}
flags=(-day "$day" -quarantined "${PG_QUARANTINED:-}")
"${ds[@]}" nightly check "${flags[@]}" || exit 2
cmds=$("${ds[@]}" nightly plan "${flags[@]}" -format cmds) || exit 2
if [ "${1:-}" != --exec ]; then
  "${ds[@]}" nightly plan "${flags[@]}" -format text
  echo "--- commands (job, then run.sh arguments)"; echo "$cmds"; exit 0
fi
export PG_EVENT=nightly
# The nightly runs origin/main of the worker host's mirror (a worktree under a scratch name, so pgenv.sh cannot derive it);
# a ledger line with no branch is dropped by the status doc's main filter (all 894 nightly lines, 2026-12-03..10, were).
export PG_BRANCH=${PG_BRANCH:-main}
rc=0
while IFS= read -r line; do
  [ -n "$line" ] || continue
  job=${line%% *}; args=${line#* }
  # the job's wall cap comes from the plan file (never repeated here)
  cap=$(sed -n "s/.*\"name\": \"$job\", \"max_wall_min\": \([0-9]*\).*/\1/p" tools/provingground/nightly.json)
  : "${cap:=120}"
  PG_JOB_NAME=$job nice -n 19 timeout "$((cap * 60))" "${PG_RUN:-$here/run.sh}" $args -parallel "${PG_NIGHTLY_PARALLEL:-2}" || { echo "nightly: job $job exit $?" >&2; rc=1; }
done <<<"$cmds"
exit $rc
