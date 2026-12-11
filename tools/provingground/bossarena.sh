#!/bin/bash
# Boss Testing Ground sweep (card bossarena, docs/process/boss-arena.md). ONE parameter varies per sweep; cells run one
# after the other (never in parallel), N attempts each (`run -repeat N`, a fresh game at the boss per attempt).
#   labrun BUILDER --lane long --detach --notify --pull provingground-out -- \
#     tools/provingground/bossarena.sh -class Paladin -axis level -values 15,17,19 -gear T10 -merc on -attempts 3
# Every flag of `d2scenario bossarena plan` is accepted; -seeds 501,502,.. runs one fresh game per seed (independent samples; -attempts with one seed is a lockstep replay). Needs the host-side env of tools/provingground/run.sh.
# The runs are CHEATED/IMPOSSIBLE-setup: mechanics only. Heavy runs belong to the 00:00 to 08:30 EST window, hidden instance.
set -u
here=$(cd "$(dirname "$0")" && pwd); repo=$(cd "$here/../.." && pwd); cd "$repo" || exit 2
out=provingground-out/bossarena-$(date +%Y%m%d-%H%M%S)
args=("$@"); attempts=3; class=Paladin; seed=11; seeds=""
for ((i = 0; i < ${#args[@]}; i++)); do
	case "${args[i]}" in
	-attempts) attempts=${args[i + 1]} ;;
	-class) class=${args[i + 1]} ;;
	-seed) seed=${args[i + 1]} ;;
	-seeds) seeds=${args[i + 1]} ;; # independent seeds, one run each per cell (card arenagates); the matrix of the row holds them, run.sh gets no -seed/-repeat
	-out) out=${args[i + 1]} ;;
	esac
done
go run ./cmd/d2scenario bossarena plan "$@" -out "$out" > "$out.cells" || exit 1
rc=0
while IFS=$'\t' read -r id _; do
	echo "== cell $id"
	if [ -n "$seeds" ]; then
		"$here/run.sh" -dir "$out/scenarios" -id "$id" -class "$class" -parallel "${ARENA_PARALLEL:-1}" -out "$out/$id" || rc=$?
	else
		"$here/run.sh" -dir "$out/scenarios" -id "$id" -class "$class" -seed "$seed" -repeat "$attempts" -parallel 1 -out "$out/$id" || rc=$?
	fi
done < "$out.cells"
go run ./cmd/d2scenario bossarena report "$out"
go run ./cmd/d2scenario bossarena report -json "$out" > "$out/report.json"
exit $rc
