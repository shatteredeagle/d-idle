#!/bin/bash
# Feed finished agent/* branches to the merge queue one at a time (card queuefeeder, TASK-75395).
#   tools/agentrun.sh queuefeeder --ttl 28800 -- tools/queue-feeder.sh --watch
#   tools/queue-feeder.sh [--list F] [--skip F] [--state F] [--log F] [--once] [--dry-run] [--watch]
# List file: one agent/<name> per line, # comments. Skip file: one name or glob per line (built-in: tapsafe, catanav).
# Per pass the first branch that is not merged, not in the state file (merged|failed), not skipped and not held is taken:
#   1. its worktree must be clean (git status --porcelain) and, on a real add only, its preflight must pass (default tools/preflight-local.sh, run inside the
#      worktree); otherwise the branch is HELD for this run only (logged) and the next one is tried.
#   2. $MERGEQ add BRANCH (default: tools/ops.sh run mergeq.sh; can take minutes: run in background, bounded by --add-timeout).
#   3. poll $MERGEQ list --all until that entry is merged (state merged) or failed/dropped (state failed); --wait-max bounds the wait
#      (exit 3, nothing else is added). A failed or timed-out entry stops nothing but is never retried by the feeder.
# --once: handle one branch and exit. --dry-run: log what would be added or skipped, add nothing, run NO preflight (cheap: list, skip, state and dirty checks only), exit after one pass.
# Without --watch the feeder exits when no eligible branch is left; --watch re-reads the files every --poll seconds (agentrun --ttl bounds it).
# Exit: 0 done, 2 usage, 3 wait timeout.  Env: MERGEQ, QF_PREFLIGHT (command run in the worktree), QF_MAIN (default main).
set -u
here=$(cd "$(dirname "$0")/.." && pwd)
dir=${QF_DIR:-$HOME/.cache/d2-queuefeeder}
list=$dir/list.txt skip=$dir/skip.txt state=$dir/state.tsv log=$dir/feeder.log
once=0 dry=0 watch=0 poll=60 addto=900 waitmax=7200 lpoll=20
usage() { sed -n 2,4p "$0" >&2; exit 2; }
num() { case $2 in ''|*[!0-9]*) echo "queue-feeder: $1 needs a number" >&2; exit 2 ;; esac; }
while [ $# -gt 0 ]; do
	case $1 in
	--list) list=${2:-}; shift 2 || usage ;;
	--skip) skip=${2:-}; shift 2 || usage ;;
	--state) state=${2:-}; shift 2 || usage ;;
	--log) log=${2:-}; shift 2 || usage ;;
	--once) once=1; shift ;;
	--dry-run) dry=1; shift ;;
	--watch) watch=1; shift ;;
	--poll) poll=${2:-}; num --poll "$poll"; shift 2 ;;
	--add-timeout) addto=${2:-}; num --add-timeout "$addto"; shift 2 ;;
	--wait-max) waitmax=${2:-}; num --wait-max "$waitmax"; shift 2 ;;
	--list-poll) lpoll=${2:-}; num --list-poll "$lpoll"; shift 2 ;;
	*) usage ;;
	esac
done
[ -f "$list" ] || { echo "queue-feeder: list file $list not found" >&2; exit 2; }
mkdir -p "$dir" "$(dirname "$state")" "$(dirname "$log")"; touch "$state"
MERGEQ=${MERGEQ:-$here/tools/ops.sh run mergeq.sh}
PRE=${QF_PREFLIGHT:-tools/preflight-local.sh}
MAIN=${QF_MAIN:-main}
say() { printf '%s %s\n' "$(date '+%F %T')" "$*" | tee -a "$log"; }
held=" "

listed() { sed -e 's/#.*//' -e 's/[[:space:]]//g' "$list" | grep -v '^$'; }
skipped() { # builtin names plus the skip file's globs
	local pat
	for pat in tapsafe catanav $(sed -e 's/#.*//' -e 's/[[:space:]]//g' "$skip" 2>/dev/null); do
		case ${1#agent/} in $pat) return 0 ;; esac
	done
	return 1
}
in_state() { grep -q -F "$(printf '\t%s\t' "$1")" "$state"; }
record() { printf '%s\t%s\t%s\t%s\n' "$(date +%s)" "$1" "$2" "$3" >> "$state"; } # ts, branch, status, note
worktree_of() { git -C "$here" worktree list --porcelain | awk -v b="refs/heads/$1" '/^worktree /{w=substr($0,10)} $1=="branch"&&$2==b{print w}'; }

pick() { # first eligible branch on stdout
	local b w
	for b in $(listed); do
		case $held in *" $b "*) continue ;; esac
		in_state "$b" && continue
		if skipped "$b"; then continue; fi
		git -C "$here" rev-parse -q --verify "refs/heads/$b" >/dev/null || { [ -n "${_warned_missing:-}" ] || say "no such branch $b: ignored"; continue; }
		if git -C "$here" merge-base --is-ancestor "$b" "$MAIN" 2>/dev/null; then record "$b" merged "already in $MAIN"; say "$b already in $MAIN"; continue; fi
		echo "$b"; return 0
	done
	return 1
}

entry_status() { # $1 = id; prints the status word or nothing
	$MERGEQ list --all 2>/dev/null | awk -v id="#$1" '$1==id{print $2; exit}'
}

feed() { # $1 = branch; return 0 handled (state recorded), 1 held, 3 wait timeout
	local b=$1 w out rc id st t0 pid
	w=$(worktree_of "$b")
	[ -n "$w" ] || { say "HOLD $b: no worktree"; held="$held$b "; return 1; }
	if [ -n "$(git -C "$w" status --porcelain 2>&1)" ]; then say "HOLD $b: worktree $w is dirty"; held="$held$b "; return 1; fi
	if [ "$dry" = 1 ]; then say "DRY-RUN would add $b (preflight not run)"; held="$held$b "; return 0; fi
	if ! (cd "$w" && $PRE) >"$dir/pre.out" 2>&1; then
		say "HOLD $b: preflight not clean: $(tail -n 1 "$dir/pre.out" | cut -c1-160)"; held="$held$b "; return 1
	fi
	say "ADD $b"
	( cd "$here" && exec $MERGEQ add "$b" ) >"$dir/add.out" 2>&1 &
	pid=$!; t0=$(date +%s)
	while kill -0 "$pid" 2>/dev/null; do
		if [ $(( $(date +%s) - t0 )) -ge "$addto" ]; then
			kill "$pid" 2>/dev/null; wait "$pid" 2>/dev/null
			say "FAIL $b: mergeq add timed out after ${addto}s"; record "$b" failed "add timeout"; return 0
		fi
		sleep 1
	done
	wait "$pid"; rc=$?
	if [ "$rc" != 0 ]; then say "FAIL $b: mergeq add rc $rc: $(tail -n 1 "$dir/add.out" | cut -c1-160)"; record "$b" failed "add rc $rc"; return 0; fi
	id=$(sed -n 's/^queued #\([0-9][0-9]*\).*/\1/p' "$dir/add.out" | head -n 1)
	[ -n "$id" ] || { say "FAIL $b: no queue id in mergeq output"; record "$b" failed "no id"; return 0; }
	say "queued $b as #$id; waiting"
	t0=$(date +%s)
	while :; do
		st=$(entry_status "$id")
		case $st in
		merged) say "MERGED $b (#$id)"; record "$b" merged "#$id"; return 0 ;;
		failed|dropped) say "FAILED $b (#$id): $st"; record "$b" failed "#$id $st"; return 0 ;;
		esac
		if [ $(( $(date +%s) - t0 )) -ge "$waitmax" ]; then say "TIMEOUT waiting for #$id $b (status '${st:-?}'): stopping, nothing more is added"; return 3; fi
		sleep "$lpoll"
	done
}

say "start list=$list once=$once dry=$dry watch=$watch"
while :; do
	b=$(pick) || b=
	if [ -z "$b" ]; then
		[ "$watch" = 1 ] && [ "$dry" = 0 ] && { sleep "$poll"; continue; }
		say "nothing eligible: done"; exit 0
	fi
	feed "$b"; rc=$?
	[ "$rc" = 3 ] && exit 3
	[ "$rc" = 0 ] && [ "$once" = 1 ] && { say "once: done"; exit 0; }
done
