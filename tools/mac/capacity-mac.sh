#!/bin/bash
# Lab capacity check for the Mac minis (card maclab; the Linux counterpart is the private capacity.sh). bash 3.2, BSD tools, read-only.
#   tools/mac/capacity-mac.sh [--add N] [--quiet]     exit 0 OK or WARN, exit 75 NO (busy), one verdict line on stdout
# NO when: memory free percentage (memory_pressure) is below MAC_MIN_FREE_PCT (25) or would fall below MAC_MIN_AFTER_PCT (15)
# after N more slots of MAC_SLOT_GB (1 GB); swap used grew by more than MAC_SWAP_GROW_MB (512) within 10 min (old resident swap
# that does not grow is ignored: coordinator measurement 2026-12-04); load1 per core above 2.0; running lockstep slots + N above the cap
# (MAC_SLOT_CAP; default 4 with 16 GB or more, else 1: the M4 4, the 8 GB M1 1). WARN: load1 per core above 1.5.
# Also NO when the data volume has less than MAC_MIN_FREE_GB (15) free; it first runs the prune below (MAC_PRUNE_HOURS, default 6) and checks again.
#   tools/mac/capacity-mac.sh --prune-only [--hours N] [--keep ID,ID...]     remove finished run dirs under $MACLAB_HOME/runs (~/maclab) older than N hours
# (default 6); never a dir whose job id (the dir name, or the name without a trailing -sN of an official seed) appears in a running process or in --keep, and
# never one touched (dir, log, RUN.txt) within N hours; prints what it removed and the free space. Runs over `bash -s` too (no sibling files needed).
# Test hooks (offline): MAC_FREE_PCT MAC_SWAP_MB MAC_LOAD1 MAC_CORES MAC_MEMGB MAC_RUNNING MAC_STATE MAC_FREE_GB MAC_PS_FILE.
set -u
add=1 quiet= prune_only= hours= keep=
while [ $# -gt 0 ]; do
	case $1 in
	--add) add=${2:-1}; shift 2 ;;
	--quiet) quiet=1; shift ;;
	--prune-only) prune_only=1; shift ;;
	--hours) hours=${2:-}; shift 2 ;;
	--keep) keep=${2:-}; shift 2 ;;
	*) sed -n 2,3p "$0" >&2; exit 2 ;;
	esac
done
ML=${MACLAB_HOME:-$HOME/maclab}
free_gb() { # whole GB available on the volume of the data dir (POSIX df, 1 KB blocks)
	if [ -n "${MAC_FREE_GB:-}" ]; then echo "$MAC_FREE_GB"; return; fi
	mkdir -p "$ML" 2>/dev/null
	df -Pk "$ML" 2>/dev/null | awk 'NR==2{print int($4/1048576)}'
}
prune_runs() { # prune_runs HOURS KEEPCSV
	local h=$1 k=$2 d name base ps m kb n=0
	case $h in ''|*[!0-9]*) echo "capacity-mac: bad --hours" >&2; return 2 ;; esac
	m=$((h * 60))
	ps=$(if [ -n "${MAC_PS_FILE:-}" ]; then cat "$MAC_PS_FILE"; else ps -axo command= 2>/dev/null; fi)
	for d in "$ML"/runs/*/; do
		[ -d "$d" ] || continue
		d=${d%/}; name=${d##*/}; base=$(printf '%s' "$name" | sed 's/-s[0-9][0-9]*$//')
		case ",$k," in *",$name,"*|*",$base,"*) continue ;; esac
		if [ -n "$name" ] && printf '%s\n' "$ps" | grep -F -q -e "$name" -e "$base"; then continue; fi
		[ -z "$(find "$d" "$d/log" "$d/RUN.txt" -maxdepth 0 -mmin -"$m" 2>/dev/null)" ] || continue
		kb=$(du -sk "$d" 2>/dev/null | awk '{print $1}')
		rm -rf "$d" && { echo "pruned $name (${kb:-0} KB)"; n=$((n + 1)); }
	done
	echo "prune: removed $n run dir(s) older than ${h}h; free $(free_gb) GB"
}
if [ -n "$prune_only" ]; then prune_runs "${hours:-6}" "$keep"; exit $?; fi
case $add in ''|*[!0-9]*) echo "capacity-mac: bad --add" >&2; exit 2 ;; esac
memgb=${MAC_MEMGB:-$(( $(sysctl -n hw.memsize 2>/dev/null || echo 0) / 1073741824 ))}
cores=${MAC_CORES:-$(sysctl -n hw.ncpu 2>/dev/null || echo 4)}
free=${MAC_FREE_PCT:-$(memory_pressure 2>/dev/null | sed -n 's/.*free percentage: *\([0-9]*\)%.*/\1/p' | head -1)}
swap=${MAC_SWAP_MB:-$(sysctl -n vm.swapusage 2>/dev/null | sed -n 's/.*used = *\([0-9]*\).*/\1/p')}
load1=${MAC_LOAD1:-$(sysctl -n vm.loadavg 2>/dev/null | tr -d '{}' | awk '{print $1}')}
running=${MAC_RUNNING:-$(ps -axo command= 2>/dev/null | grep -c '[d]2d.* --lockstep')}
cap=${MAC_SLOT_CAP:-$([ "${memgb:-0}" -ge 16 ] && echo 4 || echo 1)}
slotgb=${MAC_SLOT_GB:-1}
: "${free:=0}" "${swap:=0}" "${load1:=0}"
r=
fg=$(free_gb); fg=${fg:-0}
if [ "$fg" -lt "${MAC_MIN_FREE_GB:-15}" ]; then
	prune_runs "${MAC_PRUNE_HOURS:-6}" "" >/dev/null; fg=$(free_gb); fg=${fg:-0}
	[ "$fg" -ge "${MAC_MIN_FREE_GB:-15}" ] || r="$r disk free ${fg} GB < ${MAC_MIN_FREE_GB:-15} GB after prune;"
fi
[ "$free" -ge "${MAC_MIN_FREE_PCT:-25}" ] || r="$r memory free ${free}% < ${MAC_MIN_FREE_PCT:-25}%;"
if [ "${memgb:-0}" -gt 0 ]; then
	after=$(( free - add * slotgb * 100 / memgb ))
	[ "$after" -ge "${MAC_MIN_AFTER_PCT:-15}" ] || r="$r memory free after +$add slot ${after}% < ${MAC_MIN_AFTER_PCT:-15}%;"
fi
[ $((running + add)) -le "$cap" ] || r="$r slots running $running + $add > cap $cap;"
st=${MAC_STATE:-$HOME/.cache/maclab-swap}; mkdir -p "$(dirname "$st")" 2>/dev/null
now=$(date +%s); old_t= old_s=
[ -r "$st" ] && read -r old_t old_s < "$st"
if [ -n "$old_t" ] && [ $((now - old_t)) -le 600 ] && [ $((swap - old_s)) -gt "${MAC_SWAP_GROW_MB:-512}" ]; then
	r="$r swap grew $((swap - old_s)) MB in $((now - old_t)) s;"
fi
# keep the oldest sample inside the 10 min window as the baseline; refresh it when it is stale
if [ -z "$old_t" ] || [ $((now - old_t)) -gt 600 ]; then echo "$now $swap" > "$st" 2>/dev/null; fi
over=$(awk -v l="$load1" -v c="$cores" 'BEGIN{x=l/c; print (x>2.0)?"no":((x>1.5)?"warn":"ok")}')
[ "$over" != no ] || r="$r load1 $load1 per $cores cores > 2.0;"
line="disk_free=${fg}GB mem_free=${free}% swap_used=${swap}MB load1=$load1/$cores slots=$running/$cap mem=${memgb}GB"
if [ -n "$r" ]; then echo "NO:$r $line"; exit 75; fi
[ -n "$quiet" ] || echo "$([ "$over" = warn ] && echo WARN || echo OK): $line"
exit 0
