#!/bin/bash
# The nav map corpus (card navcorpus, docs/nav-corpus.md): generate on a Mac lab host, fetch, unpack, gate.
#   tools/navcorpus.sh gen [--host m4|m1] [--slots N] [--ttl SECS] FIRST LAST   start the generator as a detached labrun job on the Mac
#        (each seed starts only when capacity-mac.sh --add 1 says OK or WARN with the job's own seeds counted); prints the job id
#   tools/navcorpus.sh status [--host H]      packs per engine on the Mac, seeds in flight, free space
#   tools/navcorpus.sh fetch [--host H]       rsync the Mac's packs to $NAVCORPUS_HOME/store (default ~/.cache/navcorpus)
#   tools/navcorpus.sh unpack [ENGINE12]      every pack of the store into $NAVCORPUS_HOME/unpacked/<engine12>/<seed> (skips done ones)
#   tools/navcorpus.sh gate [DIR] [-- go test args]   the coverage gate over a seed root (default: the newest unpacked engine);
#        NAV_COVERAGE_BASELINE (default DIR/coverage-baseline.json) holds the pairs that passed before; NAV_COVERAGE_WRITE=1 rewrites it
#   tools/navcorpus.sh sample DIR OUT SEED...  the committed CI sample: each seed of DIR as OUT/<seed>.tar.gz, record fields cut to what
#        the gate reads (internal/nav/testdata/navcorpus)
# Hosts as in tools/labmac.sh (~/.config/d2lab/labmac.env). Never on the owner's desktop; the worker host only through `gate` at nice 19.
set -u
repo=$(cd "$(dirname "$0")/.." && pwd); cd "$repo" || exit 2
if [ -f "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}" ]; then
	while IFS='=' read -r k v; do case $k in ''|\#*) continue ;; esac; eval "[ -n \"\${$k:-}\" ] || export $k=\"\$v\""; done < "${LABMAC_ENV:-$HOME/.config/d2lab/labmac.env}"
fi
NC=${NAVCORPUS_HOME:-$HOME/.cache/navcorpus}
host=m4 slots=4 ttl=43200
sel() { case $host in m4) lh=${MACLAB_M4_LABRUN:?}; ssh=${MACLAB_M4_SSH:?} ;; m1) lh=${MACLAB_M1_LABRUN:?}; ssh=${MACLAB_M1_SSH:?} ;; *) echo "navcorpus: host m4 or m1" >&2; exit 2 ;; esac; }
rssh() { ssh -o BatchMode=yes -o ConnectTimeout=8 "$ssh" "$@"; }
cmd=${1:-}; [ $# -gt 0 ] && shift
while [ $# -gt 0 ]; do
	case $1 in
	--host) host=$2; shift 2 ;;
	--slots) slots=$2; shift 2 ;;
	--ttl) ttl=$2; shift 2 ;;
	*) break ;;
	esac
done
case $cmd in
gen)
	sel; first=${1:?FIRST}; last=${2:?LAST}
	# the driver takes a slot only when capacity-mac.sh --add 1 says yes (its own seeds counted), so a busy Mac only delays it
	echo "navcorpus: $host capacity now: $(rssh 'bash -s -- --add 1' < tools/mac/capacity-mac.sh)" >&2
	inner="PATH=\$HOME/maclab/bin:\$HOME/.local/go/bin:\$PATH bash tools/macshims/agentrun-mac.sh navcorpus --ttl $ttl -- nice -n 19 bash tools/mac/navcorpus-mac.sh drive $first $last $slots"
	jid=$(labrun "$lh" --detach --no-pull -- "$inner" | tail -1) || exit 4
	echo "$jid"; echo "navcorpus: job $jid on $host; labrun watch $jid | labrun cancel $jid; tools/navcorpus.sh status|fetch" >&2 ;;
status)
	sel; rssh 'NC=$HOME/.cache/navcorpus; for d in "$NC"/store/*/; do [ -d "$d" ] && echo "engine $(basename "$d"): $(ls "$d" | grep -c "\.tar\.zst$") packs, $(du -sh "$d" | cut -f1)"; done; ls "$NC"/raw/*/ 2>/dev/null | grep -c "^[0-9]" | sed "s/^/seeds in flight: /"; df -h "$NC" | tail -1' ;;
fetch)
	sel; mkdir -p "$NC/store"; rsync -a --include='*/' --include='*.tar.zst' --exclude='*' "$ssh:.cache/navcorpus/store/" "$NC/store/" && ls "$NC"/store/*/ | grep -c 'tar.zst$' | sed 's/^/packs here: /' ;;
unpack)
	eng=${1:-$(ls -t "$NC/store" 2>/dev/null | head -1)}; [ -n "$eng" ] || { echo "navcorpus: no store under $NC/store" >&2; exit 2; }
	out=$NC/unpacked/$eng; mkdir -p "$out"; n=0
	for p in "$NC/store/$eng"/*.tar.zst; do
		[ -f "$p" ] || continue; s=$(basename "$p" .tar.zst)
		[ -f "$out/$s/MANIFEST.json" ] && continue
		zstd -dc "$p" | tar xf - -C "$out" && n=$((n + 1))
	done
	echo "navcorpus: unpacked $n new seed(s) into $out" ;;
gate)
	dir=${1:-$NC/unpacked/$(ls -t "$NC/unpacked" 2>/dev/null | head -1)}; [ $# -gt 0 ] && shift; [ "${1:-}" = -- ] && shift
	[ -d "$dir" ] || { echo "navcorpus: no seed root $dir" >&2; exit 2; }
	NAV_CORPUS=$dir NAV_COVERAGE_BASELINE=${NAV_COVERAGE_BASELINE:-$dir/coverage-baseline.json} \
		go test -count=1 -run 'TestTransitionCoverage$' -v "$@" ./internal/nav/ ;;
sample)
	src=${1:?DIR}; out=${2:?OUT}; shift 2; mkdir -p "$out"
	python3 -I tools/navcorpus_sample.py "$src" "$out" "$@" ;;
*) sed -n 2,13p "$0" >&2; exit 2 ;;
esac
