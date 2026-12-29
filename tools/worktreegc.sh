#!/bin/bash
# REPORT-ONLY worktree garbage report (card worktreegc). Lists the git worktrees of the d2lod-bot repo and the ops repo that are
# merged into origin/main (or origin/master), clean and idle, with sizes, and prints the `git worktree remove` commands as TEXT.
# It never deletes, removes or prunes anything: there is no code path that does.
#   tools/worktreegc.sh [--repo DIR]... [--du-timeout SECS] [--min-idle-days N]
# Defaults: --repo ~/code/d2lod-bot --repo ~/code/d2lod-ops (D2LOD_WTGC_REPOS, colon separated, overrides the defaults).
# Verdicts, per worktree:
#   candidate  HEAD is an ancestor of origin/main (master), `git status --porcelain` is empty, no process has its cwd or an argument under it
#   keep (why) unmerged | dirty | busy (pid ..) | missing dir | main checkout | recent (last commit younger than --min-idle-days, default 0)
#   protected  lane-* and lanesup worktrees (by path or branch name): never judged
set -u
du_timeout=20
min_idle=0
repos=()
while [ $# -gt 0 ]; do
	case "$1" in
	--repo) repos+=("$2"); shift 2 ;;
	--du-timeout) du_timeout=$2; shift 2 ;;
	--min-idle-days) min_idle=$2; shift 2 ;;
	-h | --help) sed -n '2,12p' "$0"; exit 0 ;;
	*) echo "worktreegc: unknown argument $1" >&2; exit 2 ;;
	esac
done
if [ ${#repos[@]} -eq 0 ]; then
	if [ -n "${D2LOD_WTGC_REPOS:-}" ]; then IFS=: read -r -a repos <<< "$D2LOD_WTGC_REPOS"; else repos=("$HOME/code/d2lod-bot" "$HOME/code/d2lod-ops"); fi
fi

snap=$(mktemp) ; trap 'rm -f "$snap" "$snap.rows"' EXIT
# process snapshot: "pid<TAB>cwd<TAB>args"; our own script and its subshells are left out
ps -eo pid=,args= 2>/dev/null | while read -r pid args; do
	case "$args" in *worktreegc*) continue ;; esac
	[ "$pid" = "$$" ] && continue
	printf '%s\t%s\t%s\n' "$pid" "$(readlink "/proc/$pid/cwd" 2>/dev/null)" "$args"
done > "$snap"

esc() { printf '%s' "$1" | sed 's/[][\.*^$()+?{|]/\\&/g'; }
busy_pid() { # path -> first pid with cwd under path or an argument naming it
	local p e; e=$(esc "$1")
	awk -F'\t' -v p="$1" 'index($2, p) == 1 { c = substr($2, length(p) + 1); if (c == "" || substr(c, 1, 1) == "/") { print $1; exit } }' "$snap" | head -1 | grep . && return 0
	grep -E -- "(^|[^A-Za-z0-9_./-])$e(/|[[:space:]]|\$)" "$snap" 2>/dev/null | cut -f1 | head -1 | grep .
}

: > "$snap.rows"
now=$(date +%s)
for repo in "${repos[@]}"; do
	if ! git -C "$repo" rev-parse --git-dir > /dev/null 2>&1; then echo "worktreegc: $repo is not a git repo, skipped" >&2; continue; fi
	base=""
	for b in origin/main origin/master; do git -C "$repo" rev-parse --verify -q "$b" > /dev/null && { base=$b; break; }; done
	[ -n "$base" ] || { echo "worktreegc: $repo has no origin/main or origin/master, skipped" >&2; continue; }
	first=1; path=""; head=""; branch=""
	flush() {
		[ -n "$path" ] || return 0
		local verdict why size age pid
		size=0; age=-1
		if [ ! -d "$path" ]; then verdict=keep; why="missing dir"
		else
			size=$(timeout "$du_timeout" du -sm "$path" 2> /dev/null | cut -f1); size=${size:-0}
			t=$(git -C "$path" log -1 --format=%ct "$head" 2> /dev/null || echo 0); age=$(((now - ${t:-0}) / 86400))
			case "$path $branch" in
			*lane-* | *lanesup*) verdict=protected; why="lane worktree" ;;
			*)
				if [ "$first" = 1 ]; then verdict=keep; why="main checkout"
				elif ! git -C "$repo" merge-base --is-ancestor "$head" "$base" 2> /dev/null; then verdict=keep; why="unmerged into $base"
				elif [ -n "$(git -C "$path" status --porcelain 2> /dev/null)" ]; then verdict=keep; why="dirty"
				elif pid=$(busy_pid "$path"); then verdict=keep; why="busy (pid $pid)"
				elif [ "$age" -lt "$min_idle" ]; then verdict=keep; why="recent ($age d)"
				else verdict=candidate; why="merged, clean, idle"; fi ;;
			esac
		fi
		printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$size" "$verdict" "$why" "$age" "${branch:-detached}" "$path" "$repo" >> "$snap.rows"
		first=0; path=""; head=""; branch=""
	}
	while IFS= read -r line; do
		case "$line" in
		"worktree "*) flush; path=${line#worktree } ;;
		"HEAD "*) head=${line#HEAD } ;;
		"branch "*) branch=${line#branch refs/heads/} ;;
		esac
	done < <(git -C "$repo" worktree list --porcelain)
	flush
done

total=$(wc -l < "$snap.rows")
printf 'worktreegc: REPORT ONLY, nothing is deleted. %s worktrees in %s repo(s).\n\n' "$total" "${#repos[@]}"
printf '%8s  %-10s %-24s %5s  %-28s %s\n' "SIZE_MB" "VERDICT" "REASON" "AGE_D" "BRANCH" "PATH"
sort -t$'\t' -k1,1nr "$snap.rows" | while IFS=$'\t' read -r size verdict why age branch path repo; do
	printf '%8s  %-10s %-24s %5s  %-28s %s\n' "$size" "$verdict" "$why" "$age" "${branch:0:28}" "$path"
done
echo
cand=$(awk -F'\t' '$2 == "candidate"' "$snap.rows")
ncand=$(printf '%s' "$cand" | grep -c . )
sum=$(printf '%s\n' "$cand" | awk -F'\t' '{ s += $1 } END { print s + 0 }')
echo "== removal candidates: $ncand, ${sum} MB (merged, clean, idle) =="
echo "$cand" | sort -t$'\t' -k1,1nr | while IFS=$'\t' read -r size verdict why age branch path repo; do
	[ -n "$path" ] && printf '  %6s MB  %s\n' "$size" "$path"
done
echo
echo "== keep: $(awk -F'\t' '$2 == "keep"' "$snap.rows" | grep -c .), protected: $(awk -F'\t' '$2 == "protected"' "$snap.rows" | grep -c .) (see the table: the REASON column says why) =="
echo
echo "== commands to review and run yourself (printed as text, never run here) =="
echo "$cand" | sort -t$'\t' -k1,1nr | while IFS=$'\t' read -r size verdict why age branch path repo; do
	[ -n "$path" ] && printf 'git -C %q worktree remove %q\n' "$repo" "$path"
done
exit 0
