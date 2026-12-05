#!/bin/bash
# One game.exe window of the fidelity experiment on instance i5 (card fiddyn): fresh game of the throwaway Fiddy, walk to
# Catacombs 4 under the logged god-mode SETUP cheat, life 8000 + run marker + 3,000 frame window in one process.
#   tools/fiddyn/game-window.sh WINDOW_ID [DIST]      run from the worktree on the dev host; result: ~/d2d-lab/fiddyn/game/WINDOW_ID.jsonl
# Needs the game up on i5 with Fiddy at the menu or in a game (this script leaves and re-enters). Never touches another instance.
set -u
cd "$(cd "$(dirname "$0")/../.." && pwd)" || exit 2
export D2_INSTANCE=i5
w=${1:?window id}; dist=${2:-15}
L() { timeout 200 tools/live.sh fiddyn "$@" 2>&1; }
L oog leave | tail -1
L d2cheat --actor fiddyn --reason "fiddyn SETUP: back to the town of act 1 for a fresh game ($w)" save Fiddy startat=1 | tail -1
L oog "start Fiddy" | tail -1
L d2cheat --actor fiddyn --reason "fiddyn SETUP: max life back to 57 so god mode accepts it during the walk ($w)" restore maxlife=57 | tail -1
out=$HOME/d2lod-fiddyn/game/$w.jsonl  # on the worker host
job=$(timeout 100 tools/live.sh --bg --max 900 fiddyn fiddyn arrive -noyield -tele -clear 0 -allow-near -dist "$dist" -timeout 13m \
  -god "fiddyn SETUP: invincible during the walk to Catacombs 4, throwaway Fiddy, ends before the measured window $w" \
  -then-window -act none -frame-addr 0x007a0498 -run "fid-$w" -window "$w" -char Fiddy -out "$out" \
  -setup "clvl18 no gear, life 8000 by setstat before the marker, no potion actions, dist $dist" 2>&1 | grep -oE 'fiddyn/[0-9-]+-fiddyn' | head -1)
echo "job $job"
[ -n "$job" ] || exit 3
for i in $(seq 1 90); do
	if tools/jobs.sh tail "$job" 2>&1 | grep -qE "fiddyn game:|did not reach|panic|fiddyn: "; then break; fi
	sleep 10
done
tools/jobs.sh tail "$job" 2>&1 | grep -E "fiddyn game:|^arrive:|did not reach|panic" | tail -3
tools/jobs.sh kill "$job" >/dev/null 2>&1
mkdir -p ~/d2d-lab/fiddyn/game
timeout 100 labrun "${FIDDYN_WORKER:-worker}" -- cat "$out" 2>/dev/null | grep '^{' > ~/d2d-lab/fiddyn/game/$w.jsonl
timeout 100 labrun "${FIDDYN_WORKER:-worker}" -- sh -c "cat ~/.local/share/d2bot/ledger/cheats.jsonl | grep -c fid-$w" 2>/dev/null | tail -1
wc -l ~/d2d-lab/fiddyn/game/$w.jsonl
