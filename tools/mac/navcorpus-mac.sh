#!/bin/bash
# Mac side of the nav map corpus generator (card navcorpus, docs/nav-corpus.md). Runs in the labrun mirror of the repo on the
# Mac (bash 3.2, BSD tools). Started by tools/navcorpus.sh gen; never by hand on the owner's desktop.
#   tools/mac/navcorpus-mac.sh drive FIRST LAST SLOTS
#     builds cmd/navinfer, then runs `navinfer collect -lite` for every seed FIRST..LAST, SLOTS at a time, each under nice 19,
#     each seed into $NAVCORPUS_HOME/raw/<engine12>/<seed>, packed when it finishes into $NAVCORPUS_HOME/store/<engine12>/<seed>.tar.zst
#     (plain files, zstd -19; the dir is removed after a good pack). Stops starting new seeds when the data volume has less than
#     NAVCORPUS_MIN_FREE_GB (15) free; before each seed it waits until tools/mac/capacity-mac.sh --add 1 says OK or WARN, with
#     our own seeds in flight counted as slots (cap 4 on the M4, shared with the Proving Ground). A packed seed is skipped (resume).
#   tools/mac/navcorpus-mac.sh one SEED     one seed (the worker of drive)
# Env: NAVCORPUS_HOME (default ~/.cache/navcorpus), MACLAB_HOME (~/maclab: the engine and the MPQ dir as installed by labmac setup).
set -u
repo=$(cd "$(dirname "$0")/../.." && pwd); cd "$repo" || exit 2
NC=${NAVCORPUS_HOME:-$HOME/.cache/navcorpus}
ML=${MACLAB_HOME:-$HOME/maclab}
ENGINE=${NAVCORPUS_ENGINE:-$ML/engine/d2d.lab}
DATA=${NAVCORPUS_DATA:-$ML/data}
export PATH="$HOME/.local/go/bin:/opt/homebrew/bin:$repo/tools/macshims:$PATH"
export TMPDIR=${TMPDIR:-/tmp}
eng12=$(shasum -a 256 "$ENGINE" 2>/dev/null | cut -c1-12)
[ -n "$eng12" ] || { echo "navcorpus-mac: no engine at $ENGINE" >&2; exit 3; }
raw=$NC/raw/$eng12; store=$NC/store/$eng12; bin=$NC/bin/navinfer
mkdir -p "$raw" "$store" "$NC/bin" "$NC/logs"
free_gb() { df -Pk "$NC" | awk 'NR==2{print int($4/1048576)}'; }

one() {
	local s=$1
	[ -f "$store/$s.tar.zst" ] && { echo "seed $s: packed already"; return 0; }
	"$bin" collect -lite -engine "$ENGINE" -data "$DATA" -out "$raw" -seed "$s" > "$NC/logs/$s.log" 2>&1
	local rc=$?
	if [ $rc -ne 0 ] || [ ! -f "$raw/$s/MANIFEST.json" ]; then echo "seed $s: collect rc $rc, no manifest (log $NC/logs/$s.log)"; return 1; fi
	# plain files in the pack: the per-file gzip of collect is undone so zstd sees the whole seed (about 0.45 MB a seed)
	local tmp; tmp=$(mktemp -d "$NC/pack.XXXXXX") || return 1
	mkdir "$tmp/$s"
	for f in "$raw/$s"/*; do
		case $f in *.gz) gunzip -c "$f" > "$tmp/$s/$(basename "${f%.gz}")" ;; *) cp "$f" "$tmp/$s/" ;; esac
	done
	if (cd "$tmp" && tar cf - "$s" | zstd -19 -q -c > "$store/$s.tar.zst.part") && mv "$store/$s.tar.zst.part" "$store/$s.tar.zst"; then
		rm -rf "$raw/$s"; echo "seed $s: packed $(wc -c < "$store/$s.tar.zst") bytes"
	else
		echo "seed $s: pack failed"; rm -f "$store/$s.tar.zst.part"
	fi
	rm -rf "$tmp"
}

case ${1:-} in
one) one "$2" ;;
drive)
	first=$2 last=$3 slots=${4:-4}
	go build -o "$bin" ./cmd/navinfer || exit 4
	echo "navcorpus-mac: engine $eng12, seeds $first..$last, $slots slots, store $store"
	s=$first
	while [ "$s" -le "$last" ]; do
		fg=$(free_gb)
		if [ "$fg" -lt "${NAVCORPUS_MIN_FREE_GB:-15}" ]; then echo "navcorpus-mac: $fg GB free, stopping before seed $s"; break; fi
		while [ "$(jobs -rp | wc -l)" -ge "$slots" ]; do sleep 5; done
		# the shared cap: the lab's lockstep slots plus our own seeds in flight (ours run without --lockstep, so the check
		# would not see them); wait while the Mac says NO, the job's TTL bounds the wait
		while :; do
			mine=$(jobs -rp | wc -l | tr -d ' ')
			lab=$(ps -axo command= | grep -c '[d]2d.* --lockstep')
			MAC_RUNNING=$((lab + mine)) bash tools/mac/capacity-mac.sh --add 1 --quiet >/dev/null && break
			sleep 60
		done
		one "$s" &
		s=$((s + 1))
	done
	wait
	echo "navcorpus-mac: done, $(ls "$store" | grep -c '\.tar\.zst$') packs in $store" ;;
*) sed -n 2,11p "$0" >&2; exit 2 ;;
esac
