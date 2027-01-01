#!/usr/bin/env bash
# Lane session supervisor (design: docs/process/lane-supervisor.md, card lanesup).
#   tools/lanes/supervise.sh start|restart [--dry-run] <lane|coordinator>
#   tools/lanes/supervise.sh stop <lane|coordinator>
#   tools/lanes/supervise.sh status [<lane|coordinator>]       read-only
#   tools/lanes/supervise.sh reset <lane|coordinator>          clear the launch counter and stale pid/stop state (refuses while the loop runs)
#   tools/lanes/supervise.sh run <lane|coordinator>            the respawn loop itself, FOREGROUND (what start launches)
#   tools/lanes/supervise.sh tag [--dry-run] <lane|coordinator> [card=<id>] [waiting=<text>]   set labels lane.card / lane.waiting on the lane's
#       claude terminal (hc label; value - or empty clears); the lane lead runs it, the owner's column reads the labels (card lanetag)
#   tools/lanes/supervise.sh worker [--dry-run] <lane> <card>   open a tab named <card> in the lane's app space, folder = the card's worktree
#       (app tab.new); refuses past LANESUP_MAX_WORKERS (3) open worker tabs per lane (card laneworker)
#   tools/lanes/supervise.sh worker-done <lane> <card>   settle that tab (app tab.settle): out of the lists, still running
# start has two hosts for the loop. App mode (LANESUP_APP_BIN set): a space named lane-<lane> (coordinator: `coordinator`) in the
# owner's terminal-workspace app, the loop as its terminal program, so the app's lane sidebar sees the session. Multiplexer mode
# (LANESUP_MUX_BIN set, hosts without the app): a detached workspace. Both binaries are host values (environment or local.env).
# Each session is an interactive `claude -n <session>` in a detached multiplexer workspace, started at its worktree root and kept
# alive by a respawn loop (internal mode `run`). The loop owns the clock: at LANESUP_MAX_SECS (default 23 h, below the 24 h
# hard stop) or on a restart request file it sends /exit through the multiplexer, waits, then TERMs and KILLs its own claude child and
# relaunches. claude runs on the pane's tty (no setsid, no agentrun, stdin kept). At most LANESUP_MAX_RESTARTS restarts per rolling hour, then the loop stops and writes the reason to the handoff.
# Restart means a fresh claude process; the handoff file is the continuity. This script never sets a permission mode:
# the owner passes flags in CLAUDE_ARGS (whitespace separated). It never uses pkill, killall or kill on foreign pids.
# Environment (all optional): LANESUP_WT_BASE, LANESUP_COORD_DIR, LANESUP_TICK_DIR, LANESUP_STATE_DIR, CLAUDE_BIN, CLAUDE_ARGS,
# LANESUP_NO_RC=1 skips the automatic coordinator-only --remote-control flag. LANESUP_APP_BIN, LANESUP_MUX_BIN, LANESUP_MAX_SECS, LANESUP_GRACE_SECS, LANESUP_POLL_SECS, LANESUP_MAX_RESTARTS, LANESUP_COORD_SESSION.
# Exit: 0 ok, 1 error or refusal, 2 usage.
set -uo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
ROOT=$(cd "$HERE/../.." && pwd)
SELF=$HERE/supervise.sh
# host values (the multiplexer binary) come from the environment or the gitignored local.env
# shellcheck source=/dev/null
. "$ROOT/tools/env.sh"

WT_BASE=${LANESUP_WT_BASE:-$HOME/code/d2lod-wt}
COORD_DIR=${LANESUP_COORD_DIR:-$WT_BASE/coordinator} # a linked worktree: the sidebar nests a space by its first terminal's cwd, so the main checkout here would put the coordinator outside d.idle
COORD_SESSION=${LANESUP_COORD_SESSION:-didle-coordinator}
TICK=${LANESUP_TICK_DIR:-$HOME/.cache/tick}
STATE=${LANESUP_STATE_DIR:-$TICK/lanesup}
CLAUDE_BIN=${CLAUDE_BIN:-claude}
MUX=${LANESUP_MUX_BIN:-}
APP=${LANESUP_APP_BIN:-}
# A fresh worktree has no local.env (gitignored); the long-lived checkout's does. Order: environment (the d2-lanewatch unit sets it),
# this tree's local.env (via env.sh above), then the coordinator checkout's local.env.
if [ -z "$APP" ] && [ -f "$COORD_DIR/local.env" ]; then
	APP=$(sed -n 's/^LANESUP_APP_BIN=//p' "$COORD_DIR/local.env" | tail -n 1)
fi
AGENTRUN=${LANESUP_AGENTRUN:-$ROOT/tools/agentrun.sh}
AGENTREAP=${LANESUP_AGENTREAP:-$ROOT/tools/agentreap.sh}
MAX_SECS=${LANESUP_MAX_SECS:-82800}
GRACE=${LANESUP_GRACE_SECS:-60}
POLL=${LANESUP_POLL_SECS:-20}
MAX_RESTARTS=${LANESUP_MAX_RESTARTS:-3}

die() { echo "supervise: $*" >&2; exit 1; }
say() { echo "supervise: $*"; }
usage() { sed -n 2,6p "$0" >&2; exit 2; }
num() { case ${2:-} in ''|*[!0-9]*) die "$1 must be a whole number" ;; esac; }
num LANESUP_MAX_SECS "$MAX_SECS"; num LANESUP_GRACE_SECS "$GRACE"; num LANESUP_MAX_RESTARTS "$MAX_RESTARTS"
case $POLL in ''|*[!0-9.]*) die "LANESUP_POLL_SECS must be a number" ;; esac

# --- names and paths -------------------------------------------------------------------------------------------------------
set_target() { # NAME: sets NAME DIR SESSION HANDOFF AGENT and the state file paths
	NAME=$1
	case $NAME in ''|*[!a-z0-9-]*) die "bad lane name '$NAME' (lowercase letters, digits, dash)" ;; esac
	if [ "$NAME" = coordinator ]; then
		DIR=$COORD_DIR SESSION=$COORD_SESSION HANDOFF=$TICK/coordinator-handoff.md
	else
		DIR=$WT_BASE/lane-$NAME SESSION=lane-$NAME HANDOFF=$TICK/lane-$NAME-handoff.md
	fi
	AGENT=lanesup-$NAME
	PIDF=$STATE/$NAME.pid; WSF=$STATE/$NAME.ws; PANEF=$STATE/$NAME.pane; LAUNCHES=$STATE/$NAME.launches
	STOPF=$STATE/$NAME.stop; RESTARTF=$TICK/$NAME.restart; BOOTF=$STATE/$NAME.boot.txt
}
# Coordinator only: --remote-control <session> is prepended unless CLAUDE_ARGS has one; LANESUP_NO_RC=1 opts out (owner 2026-12-17). Other lanes: any --remote-control in CLAUDE_ARGS is removed (card remotectl 2026-12-22).
effective_args() {
	local a=${CLAUDE_ARGS:-}
	if [ "$NAME" = coordinator ] && [ "${LANESUP_NO_RC:-0}" != 1 ]; then
		case " $a " in *" --remote-control"*) ;; *) a="--remote-control $SESSION${a:+ $a}" ;; esac
	elif [ "$NAME" != coordinator ]; then
		# every other lane drops an inherited --remote-control <session> (or --remote-control=<session>): only the coordinator owns that session name
		local t out="" skip=0
		for t in $a; do
			if [ $skip = 1 ]; then skip=0; continue; fi
			case "$t" in --remote-control) skip=1; continue ;; --remote-control=*) continue ;; esac
			out="${out:+$out }$t"
		done
		a=$out
	fi
	printf '%s' "$a"
}
loop_alive() { # pid file holds a live process whose command line is our loop
	local p; p=$(cat "$PIDF" 2>/dev/null) || return 1
	[ -n "$p" ] && kill -0 "$p" 2>/dev/null && tr '\0' ' ' <"/proc/$p/cmdline" 2>/dev/null | grep -q 'supervise.sh run'
}
note_handoff() { # one dated line appended to the handoff
	mkdir -p "$TICK"
	printf '%s supervisor(%s): %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$NAME" "$1" >>"$HANDOFF"
}

boot_prompt() {
	if [ "$NAME" = coordinator ]; then
		cat <<P
You were started (or restarted) by the lane supervisor. Read $HANDOFF and the board (backlog task list --plain, docs/plan/STATUS.md generated block). Recreate the tick and the weekly crons (they die with the session). Then continue the coordinator loop as the handoff says. Write the handoff before you hit the turn or time cap.
P
	else
		cat <<P
You were started (or restarted) by the lane supervisor. Read $HANDOFF and the board (backlog task list -l lane-$NAME -s "To Do" --ready --plain), then start /loop (self-paced) with the prompt in $TICK/lane-$NAME-loop-prompt.md if that file exists, else per lanes/$NAME/CLAUDE.md. Write the handoff before you hit the turn or time cap.
P
	fi
}

# --- tag: labels on the lane's terminal (card lanetag). HC is the terminal-workspace CLI (a host value, like APP). ------------------------
HC=${LANESUP_HC_BIN:-${APP:-hc}}
lane_terminal() { # address of the first live claude-code terminal whose cwd is the lane dir; empty when none
	"$HC" ls --json 2>/dev/null | grep -o '{"address"[^}]*}' | grep '"agent":"claude-code"' | grep "\"cwd\":\"$DIR\"" | grep '"state":"live"' \
		| head -1 | json_field address
}
cmd_tag() { # DRY then the k=v words
	local dry=$1 term kv vals=() v; shift
	[ -d "$DIR" ] || die "unknown lane '$NAME' (no worktree at $DIR)"
	for kv in "$@"; do
		case $kv in
		card=*|waiting=*) v=${kv#*=}; [ "$v" != - ] || v=; vals+=("lane.${kv%%=*}=$v") ;;
		*) die "tag takes card=<id> and/or waiting=<text> (waiting=- clears), got '$kv'" ;;
		esac
	done
	[ ${#vals[@]} -gt 0 ] || die "tag needs card=<id> and/or waiting=<text>"
	term=$(lane_terminal); [ -n "$term" ] || die "no live claude terminal for lane '$NAME' (cwd $DIR)"
	if [ "$dry" -eq 1 ]; then printf '%s label %s' "$HC" "$term"; printf ' %q' "${vals[@]}"; echo; return 0; fi
	"$HC" label "$term" "${vals[@]}" >/dev/null || die "hc label failed on $term"
	say "tagged $NAME ($term): ${vals[*]}"
}

# --- worker tabs: a card's worker as a tab of the lane space (card laneworker). App mode only (tab.new / tab.settle). ---------------------
MAX_WORKERS=${LANESUP_MAX_WORKERS:-3}
num LANESUP_MAX_WORKERS "$MAX_WORKERS"
app_tabs() { # lines "id<TAB>name<TAB>settled(0|1)" of the tabs of the space named $SESSION; empty when none
	"$APP" ls 2>/dev/null | python3 -I -c '
import json, sys
try: d = json.load(sys.stdin)
except Exception: sys.exit(0)
for s in d.get("spaces", []):
    if s.get("name") == sys.argv[1]:
        for t in s.get("tabs", []):
            print("%s\t%s\t%d" % (t.get("id", ""), t.get("name", ""), 1 if t.get("settled") else 0))
' "$APP_SPACE"
}
worker_check() { # shared argument checks; sets WTDIR
	[ -n "$APP" ] || die "worker tabs need LANESUP_APP_BIN (the terminal-workspace app)"
	[ "$NAME" != coordinator ] || die "worker tabs are per lane, not for the coordinator"
	APP_SPACE=$SESSION
	case $CARD in ''|*[!A-Za-z0-9._-]*) die "bad card name '$CARD'" ;; esac
	case $CARD in *[!0-9]*) ;; *) die "card name '$CARD' is all digits (the app numbers unnamed tabs)" ;; esac
	WTDIR=$WT_BASE/$CARD
}
cmd_worker() { # DRY
	local dry=$1 id n name settled open=0 tabs sid
	worker_check; [ -d "$WTDIR" ] || die "no worktree for card '$CARD' at $WTDIR"
	tabs=$(app_tabs); sid=$(app_space_id); [ -n "$sid" ] || die "no app space '$APP_SPACE' (start the lane first)"
	while IFS=$'\t' read -r id name settled; do
		[ -n "$id" ] || continue
		case $name in ''|*[!0-9]*) ;; *) continue ;; esac # numbered tabs are the lane's own
		[ "$settled" = 0 ] || continue
		[ "$name" != "$CARD" ] || { say "worker $CARD is already open in $APP_SPACE (tab $id)"; return 0; }
		open=$((open + 1))
	done <<<"$tabs"
	[ "$open" -lt "$MAX_WORKERS" ] || die "lane '$NAME' already has $open open worker tabs (max $MAX_WORKERS); run worker-done for a finished one"
	if [ "$dry" -eq 1 ]; then echo "$APP do tab.new {name:$CARD, space:$sid, folder:$WTDIR, focus:false} ($open of $MAX_WORKERS open)"; return 0; fi
	"$APP" "do" tab.new "{\"name\":\"$(json_str "$CARD")\",\"space\":\"$sid\",\"folder\":\"$(json_str "$WTDIR")\",\"focus\":false}" >/dev/null 2>&1 || die "tab.new failed"
	say "opened worker tab $CARD in $APP_SPACE"
}
cmd_worker_done() {
	local id name settled found=
	worker_check
	while IFS=$'\t' read -r id name settled; do
		[ "$name" = "$CARD" ] && [ "$settled" = 0 ] && found=$id
	done <<<"$(app_tabs)"
	[ -n "$found" ] || die "no open worker tab '$CARD' in $APP_SPACE"
	"$APP" "do" tab.settle "{\"id\":\"$(json_str "$found")\"}" >/dev/null 2>&1 || die "tab.settle failed"
	say "settled worker tab $CARD ($found); it keeps running"
}

# --- multiplexer layer (every call goes through these; ids and key names are U, see the doc) ------------------------------------------
json_field() { sed -n "s/.*\"$1\"[[:space:]]*:[[:space:]]*\"\\([^\"]*\\)\".*/\\1/p" | head -1; }
mux_send() { # TEXT: type TEXT and Enter into the session pane (best effort)
	local pane; pane=$(cat "$PANEF" 2>/dev/null) || return 1
	[ -n "$pane" ] && [ -n "$MUX" ] || return 1
	"$MUX" pane send-text "$pane" "$1" >/dev/null 2>&1 && "$MUX" pane send-keys "$pane" Enter >/dev/null 2>&1
}

# --- loop (runs inside the multiplexer pane or app terminal, on its tty) ----------------------------------------------------------------------------
launches_recent() { # prune to the last hour, print how many remain
	local now keep=() t; now=$(date +%s)
	while read -r t; do [ -n "$t" ] && [ $((now - t)) -lt 3600 ] && keep+=("$t"); done <"$LAUNCHES" 2>/dev/null
	if [ ${#keep[@]} -gt 0 ]; then printf '%s\n' "${keep[@]}" >"$LAUNCHES"; else : >"$LAUNCHES"; fi
	echo "${#keep[@]}"
}
nap() { { sleep "$1"; } 2>/dev/null; } # a TERM-killed foreground sleep makes bash print "Terminated  sleep ..." into the pane; the group redirect swallows that notice
end_claude() { # PID: ask for /exit, wait GRACE, then TERM, then KILL (our own child only; never a foreign pid)
	local i=0
	if mux_send /exit; then # no pane to type into in app mode: claude gets TERM right away
		while kill -0 "$1" 2>/dev/null && [ "$i" -lt "$GRACE" ]; do nap 1; i=$((i + 1)); done
	fi
	if kill -0 "$1" 2>/dev/null; then
		kill -TERM "$1" 2>/dev/null; i=0
		while kill -0 "$1" 2>/dev/null && [ "$i" -lt 10 ]; do nap 0.5; i=$((i + 1)); done
		kill -0 "$1" 2>/dev/null && kill -KILL "$1" 2>/dev/null
	fi
	return 0
}
run_loop() {
	mkdir -p "$STATE" "$TICK"
	echo $$ >"$PIDF"; : >>"$LAUNCHES"
	cpid=
	trap '[ -z "$cpid" ] || end_claude "$cpid"; rm -f "$PIDF"' EXIT
	trap 'exit 143' TERM INT HUP
	local args=() reason first=1 n started now
	read -r -a args <<<"$(effective_args)"
	while :; do
		[ ! -e "$STOPF" ] || { note_handoff "stopped on request"; break; }
		n=$(launches_recent)
		if [ "$n" -gt "$MAX_RESTARTS" ]; then
			note_handoff "STOPPED: $n launches in the last hour (limit $MAX_RESTARTS restarts per hour); look at why it keeps exiting, then run: tools/lanes/supervise.sh reset $NAME, and start it again"
			break
		fi
		[ "$first" -eq 1 ] && reason="start" || reason="restart (${reason:-exited})"
		first=0
		date +%s >>"$LAUNCHES"; started=$(date +%s)
		note_handoff "$reason; fresh $SESSION in $DIR"
		rm -f "$RESTARTF"
		# claude is interactive: it needs the pane's pty as stdin and controlling terminal, so no agentrun (setsid) and an explicit
		# <&0 (a plain `&` in a non-interactive shell would give it /dev/null). It stays in the loop's process group; the loop
		# signals only this pid. 2026-12-16 trial: claude exited at once with "stdin is not a terminal".
		(cd "$DIR" && exec "$CLAUDE_BIN" -n "$SESSION" "${args[@]}" "$(cat "$BOOTF")") <&0 &
		cpid=$!
		reason="exited"
		while kill -0 "$cpid" 2>/dev/null; do
			nap "$POLL"
			now=$(date +%s)
			if [ -e "$STOPF" ]; then reason="stop"; end_claude "$cpid"; break; fi
			if [ -e "$RESTARTF" ]; then reason="restart file"; end_claude "$cpid"; break; fi
			if [ $((now - started)) -ge "$MAX_SECS" ]; then reason="time cap ${MAX_SECS}s"; end_claude "$cpid"; break; fi
		done
		wait "$cpid" 2>/dev/null
		nap "$POLL"
	done
}

# --- commands ----------------------------------------------------------------------------------------------------------------
pass_env() { # NAME=value words for the pane command, only variables that are set
	local v
	for v in LANESUP_WT_BASE LANESUP_COORD_DIR LANESUP_COORD_SESSION LANESUP_TICK_DIR LANESUP_STATE_DIR CLAUDE_BIN CLAUDE_ARGS LANESUP_MUX_BIN \
		LANESUP_MAX_SECS LANESUP_GRACE_SECS LANESUP_POLL_SECS LANESUP_MAX_RESTARTS LANESUP_AGENTRUN LANESUP_AGENTREAP D2D_PROCS_DIR; do
		[ -z "${!v:-}" ] || printf '%s=%q ' "$v" "${!v}"
	done
}
json_str() { printf '%s' "$1" | sed 's/\\/\\\\/g; s/"/\\"/g'; }
app_argv() { # JSON array: env NAME=value ... bash SELF run NAME (the app has no env parameter, so the values travel in argv)
	local v out='["env"' x
	for v in LANESUP_WT_BASE LANESUP_COORD_DIR LANESUP_COORD_SESSION LANESUP_TICK_DIR LANESUP_STATE_DIR CLAUDE_BIN CLAUDE_ARGS \
		LANESUP_MAX_SECS LANESUP_GRACE_SECS LANESUP_POLL_SECS LANESUP_MAX_RESTARTS LANESUP_AGENTRUN LANESUP_AGENTREAP D2D_PROCS_DIR; do
		[ -z "${!v:-}" ] || { x="$v=${!v}"; case $x in *$'\n'*) die "$v holds a newline" ;; esac; out="$out,\"$(json_str "$x")\""; }
	done
	printf '%s,"bash","%s","run","%s"]' "$out" "$(json_str "$SELF")" "$NAME"
}
app_space_id() { # id of the space named $SESSION (read-only `ls`), empty when none
	"$APP" ls 2>/dev/null | grep -B1 "\"name\": \"$APP_SPACE\"" | json_field id
}
# The d.idle anchor shell must stay in the main checkout: starting a lane after `cd <linked worktree>` flattens the sidebar lane rows.
anchor_note() {
	local g c
	g=$(git rev-parse --git-dir 2>/dev/null) && c=$(git rev-parse --git-common-dir 2>/dev/null) || return 0
	[ "$(cd "$g" && pwd -P)" = "$(cd "$c" && pwd -P)" ] || say "note: run from a linked worktree ($PWD); the d.idle anchor shell must stay in the main checkout (~/code/d2lod-bot): start lanes by path or in a subshell, never cd in the anchor shell"
}
cmd_start() {
	local dry=$1 loopcmd ws pane out sid
	APP_SPACE=$SESSION; [ "$NAME" != coordinator ] || APP_SPACE=coordinator
	[ -n "$APP" ] || [ -n "$MUX" ] || die "set LANESUP_APP_BIN (the terminal-workspace app) or LANESUP_MUX_BIN (a multiplexer) in the environment or local.env"
	[ -d "$DIR" ] || die "no worktree at $DIR (create it first, see the doc)"
	anchor_note
	if loop_alive; then say "$NAME already running (pid $(cat "$PIDF"))"; return 0; fi
	loopcmd="env $(pass_env)bash $SELF run $NAME" # no agentrun: setsid would take the pane tty away from claude
	if [ "$dry" -eq 1 ]; then
		say "plan for $NAME (dry run, nothing changed)"
		echo "  dir:       $DIR"
		echo "  session:   claude -n $SESSION $(effective_args)"
		echo "  handoff:   $HANDOFF"
		if [ -n "$APP" ]; then
			echo "  app:       $APP do space.new {name:$APP_SPACE, folder:$DIR, tab:1, argv:<run loop>, focus:false} (reuse: tab.new when the space exists)"
			echo "  argv:      $(app_argv)"
		else
			echo "  multiplexer: $MUX workspace create --cwd $DIR --label $SESSION --no-focus"
			echo "  multiplexer: $MUX pane run <pane> <loop command>"
			echo "  loop:      $loopcmd"
		fi
		echo "  limits:    time cap ${MAX_SECS}s, grace ${GRACE}s, at most $MAX_RESTARTS restarts per hour"
		echo "  boot prompt:"; boot_prompt | sed 's/^/    /'
		return 0
	fi
	mkdir -p "$STATE" "$TICK"
	rm -f "$STOPF"
	boot_prompt >"$BOOTF"
	if [ -n "$APP" ]; then
		sid=$(app_space_id)
		if [ -z "$sid" ]; then
			"$APP" "do" space.new "{\"name\":\"$(json_str "$APP_SPACE")\",\"folder\":\"$(json_str "$DIR")\",\"tab\":\"1\",\"argv\":$(app_argv),\"focus\":false}" >/dev/null 2>&1 || die "space.new failed"
			sid=$(app_space_id)
		else
			"$APP" "do" tab.new "{\"space\":\"$sid\",\"folder\":\"$(json_str "$DIR")\",\"argv\":$(app_argv),\"focus\":false}" >/dev/null 2>&1 || die "tab.new failed"
		fi
		echo "${sid:-unknown}" >"$WSF"; rm -f "$PANEF"
		say "started $NAME in app space $APP_SPACE (${sid:-id not read})"
		return 0
	fi
	out=$("$MUX" workspace create --cwd "$DIR" --label "$SESSION" --no-focus 2>&1) || die "workspace create failed: $out"
	ws=$(printf '%s' "$out" | json_field workspace_id)
	pane=$(printf '%s' "$out" | json_field pane_id)
	if [ -z "$pane" ] && [ -n "$ws" ]; then pane=$("$MUX" pane list --workspace "$ws" 2>/dev/null | json_field pane_id); fi
	[ -n "$ws" ] && [ -n "$pane" ] || die "could not read workspace/pane id from the multiplexer output: $out"
	echo "$ws" >"$WSF"; echo "$pane" >"$PANEF"
	"$MUX" pane run "$pane" "$loopcmd" >/dev/null 2>&1 || die "pane run failed"
	say "started $NAME (workspace $ws); attach with: $MUX"
}
cmd_stop() {
	local i=0 limit=$((GRACE * 2 + 15))
	if ! loop_alive && [ ! -e "$WSF" ]; then say "$NAME is not running"; return 0; fi
	mkdir -p "$STATE"; : >"$STOPF"
	while loop_alive && [ "$i" -lt "$limit" ]; do nap 1; i=$((i + 1)); done
	"$AGENTREAP" "$AGENT-claude" >/dev/null 2>&1
	"$AGENTREAP" "$AGENT" >/dev/null 2>&1
	if [ -s "$WSF" ] && [ -n "$APP" ]; then "$APP" "do" space.close "{\"id\":\"$(cat "$WSF")\",\"confirmed\":true}" >/dev/null 2>&1 || true
	elif [ -s "$WSF" ] && [ -n "$MUX" ]; then "$MUX" workspace close "$(cat "$WSF")" >/dev/null 2>&1 || true; fi
	rm -f "$PIDF" "$WSF" "$PANEF" "$RESTARTF"
	say "stopped $NAME"
}
cmd_reset() {
	if loop_alive; then die "$NAME is running (loop pid $(cat "$PIDF")); stop it first"; fi
	rm -f "$LAUNCHES" "$PIDF" "$STOPF" "$RESTARTF"
	note_handoff "reset: launch counter and stale pid/stop state cleared"
	say "reset $NAME (launch counter cleared; start it with: $0 start $NAME)"
}
cmd_status() {
	local n; n=0
	[ ! -s "$LAUNCHES" ] || n=$(launches_recent)
	if loop_alive; then echo "$NAME: running (loop pid $(cat "$PIDF"), launches in last hour: $n, workspace $(cat "$WSF" 2>/dev/null || echo '?'))"
	else echo "$NAME: not running (launches in last hour: $n)"; fi
	if [ -f "$HANDOFF" ]; then echo "  last handoff line from the supervisor:"; { grep ' supervisor(' "$HANDOFF" | tail -1 | sed 's/^/    /'; } || true; fi
	loop_alive # exit status: 0 running, 1 not (labctl reads it); nothing above may change it
}

[ $# -ge 1 ] || usage
cmd=$1; shift
if [ "$cmd" = tag ]; then # words are k=v, so they bypass the target parsing below
	tdry=0; tw=()
	for a in "$@"; do if [ "$a" = --dry-run ]; then tdry=1; else tw+=("$a"); fi; done
	[ ${#tw[@]} -ge 2 ] || usage
	set_target "${tw[0]}"; cmd_tag "$tdry" "${tw[@]:1}"; exit $?
fi
if [ "$cmd" = worker ] || [ "$cmd" = worker-done ]; then
	wdry=0; ww=()
	for a in "$@"; do if [ "$a" = --dry-run ]; then wdry=1; else ww+=("$a"); fi; done
	[ ${#ww[@]} -eq 2 ] || usage
	[ "$cmd" = worker ] || [ "$wdry" -eq 0 ] || usage
	set_target "${ww[0]}"; CARD=${ww[1]}
	if [ "$cmd" = worker ]; then cmd_worker "$wdry"; else cmd_worker_done; fi; exit $?
fi
dry=0; targets=()
for a in "$@"; do case $a in --dry-run) dry=1 ;; -*) usage ;; *) targets+=("$a") ;; esac; done
case $cmd in
status) [ ${#targets[@]} -le 1 ] || usage
	if [ ${#targets[@]} -eq 0 ]; then
		found=0
		for f in "$STATE"/*.pid; do [ -e "$f" ] || continue; found=1; n=$(basename "$f" .pid); set_target "$n"; cmd_status || true; done
		[ "$found" -eq 1 ] || say "no supervised sessions recorded"
		exit 0
	else set_target "${targets[0]}"; cmd_status; fi ;;
start|stop|restart|run|reset)
	[ ${#targets[@]} -eq 1 ] || usage
	set_target "${targets[0]}"
	case $cmd in
	start) cmd_start "$dry" ;;
	stop) [ "$dry" -eq 0 ] || { say "would stop $NAME (dry run)"; exit 0; }; cmd_stop ;;
	restart)
		if [ "$dry" -eq 1 ]; then say "would: touch $RESTARTF (running loop restarts the session), or start it when not running"; exit 0; fi
		if loop_alive; then mkdir -p "$TICK"; : >"$RESTARTF"; say "restart requested for $NAME (the loop acts within ${POLL}s)"
		else cmd_start 0; fi ;;
	run) run_loop ;;
	reset) [ "$dry" -eq 0 ] || { say "would reset $NAME (dry run)"; exit 0; }; cmd_reset ;;
	esac ;;
*) usage ;;
esac
