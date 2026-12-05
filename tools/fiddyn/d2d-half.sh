#!/bin/bash
# d2d half of the dynamic Andariel fidelity experiment (card fiddyn). Runs ON the Mac lab host (bash 3.2) or a Linux lab host.
#   tools/fiddyn/d2d-half.sh [-n WINDOWS] [-s FIRST_SEED] [-c CLASS] [-l LEVEL] [-f FRAMES] [-o OUTDIR] [-r SPOT_CELLS (default 6)] [-a ACTS (frame:slot list or none)] [-w CROWD (hostile monsters round the hero)] [-P (no potions)] [-p "verb;verb" (rehearsal probe)]
# One fresh --no-save lockstep d2d per window (cmd/fiddyn d2d does the ledgered SETUP, the run marker, the 3,000 tick window).
# Output: OUTDIR/d2d/dN.jsonl, OUTDIR/ledger.jsonl, OUTDIR/RUN.txt. Exit 75 = the host is busy (capacity check), nothing started.
# Host values come from the environment: D2D_BIN (lab engine), D2D_DATA (game data dir); defaults are the Mac lab layout.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
ML=${MACLAB_HOME:-$HOME/maclab}
export PATH=$ML/bin:$HOME/.local/go/bin:$HOME/.local/bin:/usr/bin:/bin:/usr/sbin:/sbin:$PATH
export TMPDIR=/tmp GOFLAGS=-buildvcs=false GOTOOLCHAIN=local SDL_AUDIODRIVER=dummy
n=10 seed=11 class=4 level=18 frames=3000 out= probe= pot=true rad=6 acts=900:2,1800:1 crowd=0
while getopts n:s:c:l:f:o:p:Pr:a:w: o; do case $o in w) crowd=$OPTARG ;; a) acts=$OPTARG ;; r) rad=$OPTARG ;; p) probe=$OPTARG ;; P) pot=false ;; n) n=$OPTARG ;; s) seed=$OPTARG ;; c) class=$OPTARG ;; l) level=$OPTARG ;; f) frames=$OPTARG ;; o) out=$OPTARG ;; *) sed -n 2,3p "$0" >&2; exit 2 ;; esac; done
D2D_BIN=${D2D_BIN:-$ML/engine/d2d.lab}; D2D_DATA=${D2D_DATA:-$ML/data}
[ -x "$D2D_BIN" ] || { echo "d2d-half: no lab engine at $D2D_BIN (set D2D_BIN)" >&2; exit 2; }
[ -n "$out" ] || out=$ML/runs/${LABRUN_JOB:-manual-$(date +%Y%m%d-%H%M%S)}/fiddyn
if [ -x tools/mac/capacity-mac.sh ] && [ "$(uname -s)" = Darwin ]; then tools/mac/capacity-mac.sh --add 1 || exit 75; fi
mkdir -p "$out/d2d" "$out/bin" || exit 2
go build -trimpath -o "$out/bin/fiddyn" ./cmd/fiddyn || { echo "d2d-half: build failed" >&2; exit 1; }
{ echo "kind: fiddyn d2d half"; echo "tree: $(git rev-parse --short HEAD 2>/dev/null || echo mirror)"; echo "engine: $D2D_BIN"
  echo "engine_sha256: $( (sha256sum "$D2D_BIN" 2>/dev/null || shasum -a 256 "$D2D_BIN") | cut -d' ' -f1)"; echo "windows: $n from seed $seed class $class level $level frames $frames"
  echo "started: $(date -u +%Y-%m-%dT%H:%M:%SZ)"; } > "$out/RUN.txt"
export D2CHEAT_LEDGER=$out/ledger.jsonl
i=0
while [ $i -lt "$n" ]; do
	s=$((seed + i)); i=$((i + 1)); w=d$i
	sock=$out/$w.sock; rm -f "$sock"
	nice -n 19 "$out/bin/fiddyn" d2d -bin "$D2D_BIN" -gamedir "$D2D_DATA" -sock "$sock" -class "$class" -level "$level" -seed "$s" \
		-frames "$frames" -window "$w" -out "$out/d2d/$w.jsonl" -ledger "$out/ledger.jsonl" -home "$out/home-$w" -cache "$out/tables" \
		-binary "$(basename "$D2D_BIN")" -probe "$probe" -potions="$pot" -spot-cells "$rad" -crowd "$crowd" -act "$acts" 2>> "$out/d2d.log"
	echo "$w seed $s rc=$?" >> "$out/RUN.txt"
	rm -rf "$out/home-$w"
done
echo "finished: $(date -u +%Y-%m-%dT%H:%M:%SZ)" >> "$out/RUN.txt"
