#!/bin/bash
# Official (certifying) rows on a Mac mini (card officialtool). Runs ON the Mac from a clean clone at a commit of origin/main,
# started by `tools/labmac.sh official` (never from the labrun mirror: it has no .git, so every result would be EXPLORATORY).
#   official-mac.sh facts                          print ENGINE_COMMIT and DATA_VERSION read from the engine record and the data folder (exit 3 when either is missing)
#   official-mac.sh drive JOB ROW SEED...          one attempt per seed, -parallel 1, results in ~/maclab/runs/JOB/seed-N/ (out/, RUN.txt, driver.log)
# Bash 3.2, BSD tools. Values are read, never invented: no engine commit or no Patch_D2.mpq means exit 3 and nothing runs.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd)
ML=${MACLAB_HOME:-$HOME/maclab}

facts() { # prints two lines: ENGINE_COMMIT=<40 hex> and DATA_VERSION=<text>; the engine record names the fork commit as "commit <sha>"
	local rec=$ML/engine/ENGINE.txt ec mpq sum
	[ -f "$rec" ] || { echo "official-mac: no engine record $rec" >&2; return 3; }
	ec=$(grep -Eo 'commit [0-9a-f]{40}' "$rec" | head -1 | cut -d' ' -f2)
	[ -n "$ec" ] || { echo "official-mac: $rec names no 40-hex engine commit (only a short or no commit: not certifiable)" >&2; return 3; }
	mpq=$ML/data/Patch_D2.mpq
	[ -f "$mpq" ] || { echo "official-mac: no $mpq (the lab data folder): no game data version to record" >&2; return 3; }
	sum=$(shasum -a 256 "$mpq" | cut -d' ' -f1)
	[ ${#sum} = 64 ] || { echo "official-mac: could not hash $mpq" >&2; return 3; }
	echo "ENGINE_COMMIT=$ec"
	echo "DATA_VERSION=1.14d Patch_D2.mpq sha256:$sum"
}

drive() {
	local job=$1 row=$2; shift 2
	local f ec dv out=$ML/runs/$job
	f=$(facts) || return 3
	ec=$(echo "$f" | sed -n 's/^ENGINE_COMMIT=//p'); dv=$(echo "$f" | sed -n 's/^DATA_VERSION=//p')
	mkdir -p "$out"
	{ echo "job: $job"; echo "row: $row"; echo "seeds: $*"; echo "clone: $repo"; echo "head: $(git -C "$repo" rev-parse HEAD)"
	  echo "origin/main: $(git -C "$repo" rev-parse refs/remotes/origin/main)"; echo "engine_commit: $ec"; echo "data_version: $dv"; } > "$out/OFFICIAL.txt"
	local s try rc
	for s in "$@"; do
		for try in 1 2 3 4 5 6 7 8 9 10 11 12; do
			LABRUN_JOB=$job-s$s-t$try "$here/pg-mac.sh" --ttl "${OFFICIAL_TTL:-7200}" --env "D2D_ENGINE_COMMIT=$ec" --env "D2D_DATA_VERSION=$dv" \
				run -id "$row" -dir "$repo/tools/provingground/scenarios" -seed "$s" -parallel 1 > "$out/seed-$s.try$try.log" 2>&1
			rc=$?
			[ $rc = 75 ] && { sleep "${OFFICIAL_BUSY_SLEEP:-120}"; continue; } # host busy, nothing started: same seed again
			mkdir -p "$out/seed-$s"; cp -R "$ML/runs/$job-s$s-t$try/out" "$out/seed-$s/out" 2>/dev/null
			cp "$ML/runs/$job-s$s-t$try/RUN.txt" "$out/seed-$s/RUN.txt" 2>/dev/null
			echo "seed $s rc=$rc try=$try" >> "$out/driver.log"; break
		done
		[ -d "$out/seed-$s" ] || echo "seed $s NOT RUN: host busy through all tries" >> "$out/driver.log"
	done
	echo "done" >> "$out/driver.log"
	case $repo in "$ML"/official/*) rm -rf "$repo" ;; esac # the clone served this job only
}

cmd=${1:-}; [ $# -gt 0 ] && shift
case $cmd in
facts) facts ;;
drive) [ $# -ge 3 ] || { sed -n 2,6p "$0" >&2; exit 2; }; drive "$@" ;;
*) sed -n 2,6p "$0" >&2; exit 2 ;;
esac
