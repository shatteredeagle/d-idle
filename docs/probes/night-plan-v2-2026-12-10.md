# Night plan v2, worker-host window 2026-12-11 00:00 to 08:30 EST (docs only, nothing started)

> status: current; replaces the schedule of `docs/probes/night-plan-2026-12-10.md` (its 23:00 to 07:00, 3-slot window is superseded, its row catalogue and commands stay valid). Author: agent nightv2. Tags: V = read in the cited file or checked by a dry run today, S = secondary, U = estimate or unverified.

Owner decision 2026-12-10: unlimited runs on the worker host from 00:00 to 08:30 EST (510 min). Cost model (V `d2lod-ops/docs/process/worker-compute.md`, "Scaling"): about 1.2 cores per run, knee near 8 concurrent runs (speed 79 percent of the K=4..8 baseline of 6.2 virtual s per wall s), K=10 collapses to 23-40 percent; there is no clean K=6 reading, so tonight takes one. Rule of the host: load1 per core above 1.5 is WARN, above 2.0 is NO.

## 0. Prerequisites (before 23:30)
1. Shipped engine build: `andyrecert.sh` refuses any `PG_D2D_BIN` whose name lacks the first 8 characters of the pin in `release/fork-pins.json` (`e882f88b`). `$LABFORK/bin` held only the `e1c33aac` build on 2026-12-10 (V night-plan-2026-12-10 section 0). The build exists (V, coordinator: `d2d.line20261209-e882f88b-linuxbuild` under the lab fork's `bin`); `andyrecert.sh` finds it under `$LABFORK/bin` when `LABFORK` is set (in `local.env` or the shell), so `PG_D2D_BIN` need not be set. The soak does not need the engine.
2. The scheduled nightly (`tools/provingground/nightly.sh`, window 23:00 to 07:00, `-parallel 2`, up to 3 jobs, V file header) must NOT run tonight: it would add up to 6 runs on top of this plan. Pause its timer in the ops repo (not in this tree; `nightly.json` still says 23:00 to 07:00, left unchanged because `internal/scenario/nightly.go` and its tests pin it, U).
3. Clean worktree on a commit of origin/main on the worker host that holds this branch's `andyrecert.sh` (Earned needs a clean main tree). Soak prep: `PREP_ONLY=1 ~/.cache/linuxsoak5/launch.sh` (V: launcher edited today, `bash -n` ok).
4. Environment for every command below:
```
export PG_D2D_BIN=$LABFORK/bin/d2d.<line>-e882f88b-linuxbuild PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO   # from tools/env.sh
tools/provingground/andyrecert.sh drain --dry      # V today: prints which entries the slots would take and the minutes left
```

## 1. Load check (use before every start and at each decision point below)
`tools/capacity.sh` hangs at times: try it with a bound and fall back to top and loadavg.
```
labrun <worker host> -- sh -c 'timeout 20 tools/capacity.sh --add 1 || { top -bn2 -d1 | grep "^%Cpu" | tail -1; }; echo "load1 per core: $(awk "{print \$1}" /proc/loadavg) / $(nproc)"'
```
Rule: idle plus nice at least 25 percent (user rule), load1/nproc at most 1.5 before ADDING a run. Above 1.5: add nothing. Above 2.0: stop the most recently added work with `tools/agentreap.sh <agent>` (agents `andyrecert2`, `nightv2`; never the Sorceress drain or the soak), recheck 10 min later. A reaped Paladin run leaves no `rc` line, so it is not a try.

## 2. Schedule (EST; up to 8 concurrent, never more)
| time | slots | what |
|---|---|---|
| 23:30 | 0 | prerequisites, `drain --dry`, load check |
| 00:00 | 5 | soak E (1) + Sorceress drain, 4 slots (seeds 6110-6113). Both are armed earlier and wait for 00:00 themselves |
| 00:00 to 00:20 | 5 | nothing else may start a Sorceress after 00:20 (start-by rule, section 3) |
| 01:00 | 5 | SPEED READING (section 4) and the add-more decision |
| 01:00 (if go) | 8 | +2 Paladin drain slots (`andyrecert2`), +1 flex slot: placerlive (20 min), then red triage |
| about 05:20 to 08:10 | falls | Sorceress runs end (318-490 min at 6 virtual s per wall s); a freed Sorceress slot starts a Paladin only if 96 min remain (last start 06:54) |
| 08:10 | | soak ttl ends it |
| 08:30 | 0 | drain's `timeout` ends anything still running; `agentreap`, `--list` empty |

Why 4 Sorceress and not 6: coordinator rule after the cloud recheck (docs/research/cloud-lab-recheck-2026-12-10.md): night 1 is 5 concurrent (4 Sorceress plus the soak), K=8 gives 79 percent speed and a Sorceress would then take about 500 min and be censored. Six Sorceress at 00:00 is the fallback only if the first reading of a later night is clean.

## 3. Andariel recert drain (G1)
Arm at 22:00 or later (the drain waits for 00:00 itself; ttl covers the wait):
```
cd <worktree>
ANDY_SLOTS=4 tools/agentrun.sh andyrecert --ttl 86400 -- tools/provingground/andyrecert.sh drain
```
Defaults now: window 00:00 to 08:30 EST (`ANDY_WIN_START`, `ANDY_WIN_END`), `ANDY_SLOTS` 6, start-by rule Sorceress 490 min (`ANDY_NEED_SORC`), Paladin 96 (`ANDY_NEED_PAL`); the engine-name guard is unchanged (V `bash -n`, dry runs on the new window; not run for real).

Start-by arithmetic (V): the window is 510 min, a Sorceress needs 490 left, so a Sorceress can start only before 00:20. All four Sorceress take their entries at 00:00 sharp; later a Sorceress is never started tonight. A run still going at 08:30 is killed by `timeout` inside the drain; `RUN.txt` gets `ttl window end, not a try` and no `rc` line, so `drain` the next night picks the same seed again (delete nothing; if you want the spare instead, leave the folder and say so in the table). Those runs are never counted as a miss against G1.

How much fits (U, from the 80-98 slot-hour total of the recheck and the ledger ranges):
- Sorceress: 4 of 10 tonight (6110 to 6113); the other 6 on night 2 with 6 slots (00:00 start), or 6 more nights are not needed.
- Paladin: with 2 extra slots from 01:00 and 96 min worst case, starts at 01:00, 02:36, 04:12, 05:48 per slot, 4 each = 8; at the typical 80 min five each = up to 10 (plus slots that freed from early Sorceress finishes). Expect 8 to 10 of 10 Paladin tonight if the speed reading is clean, 0 if it is not (section 4).
- G1 needs 10 valid runs per class: realistic end state is night 2. Spares (6120-6123, 6130-6133) replace VOIDs only.

## 4. Speed reading at 01:00 and the add-more rule
The lockstep speed factor is `virtual / wall` from the bot's `pace` log lines (one per 60 s, fields `wall` and `virtual` in ns, cumulative). The early cumulative ratio is inflated (12 to 29 in the first minutes), so take the slope of the last 30 minutes per running run:
```
labrun <worker host> -- sh -c 'for f in $(find ~/.cache/andyrecert/sum -name "*.bot.log" -newermt "-10 minutes"); do grep "\"msg\":\"pace\"" "$f" | tail -31 | python3 -I -c "
import sys,json
L=[json.loads(x) for x in sys.stdin]
a,b=L[0],L[-1]; print(round((b[\"virtual\"]-a[\"virtual\"])/(b[\"wall\"]-a[\"wall\"]),2) if len(L)>1 else \"few\")"; done'
```
(U: log path pattern; if empty, `find` for `*.bot.log` under `$LABWORK` or the run's `PG_DIR`.) Reference: baseline 6.2, so the threshold is 0.9 x 6.2 = 5.6 virtual s per wall s (V arithmetic on the V baseline). A Sorceress needs 1860 to 3010 game min in 318 to 490 wall min, which is the same 6 s per wall s, so below 5.6 the run misses 490 and is censored at 08:30.
- Mean of the 4 Sorceress readings at least 5.6 and load1 per core at most 1.5: GO. Start `ANDY_SLOTS=2 tools/agentrun.sh andyrecert2 --ttl 30000 -- tools/provingground/andyrecert.sh drain` (claims are mkdir files, so it joins the running drain and takes only Paladin because Sorceress no longer fit), then the flex slot (section 5). Take a second reading 30 min later; if it fell below 5.6, `tools/agentreap.sh andyrecert2` and `nightv2` and stay at 5.
- Below 5.6: add nothing; write the reading into the result and move night 2's plan to 5 Sorceress.
- Between 5.6 and 6.2 with load at 1.5 to 2.0: add only the 2 Paladin slots, no flex slot.

## 5. Flex slot: placerlive, then red triage (from 01:00, only on GO)
Seeds, rows and meaning are in `docs/probes/placer-live-2026-12-10.md` and section 1 of `night-plan-2026-12-10.md` (the `run()` helper there, agent name `nightv2`, ttl 28000 becomes `--ttl 25000`). One at a time:
```
run() { W=$LABWORK/night2/$1-$2-$3; mkdir -p $W/out; PG_DIR=$W/pg PG_D2D_BIN=$LABFORK/bin/d2d.current PG_DATA=$LABDATA PG_HERO_CORPUS=$LABHERO \
  D2D_AGENT=nightv2 D2SCEN_SNAP_ROOT=$W/snaps PG_JOB=nv2-$1-$3 tools/agentrun.sh nightv2 --ttl 25000 -- nice -n 19 \
  tools/provingground/run.sh -id $1 -class $2 -seed $3 -parallel 1 -out $W/out; }
for c in "Paladin 11" "Sorceress 3" "Paladin 3" "Sorceress 11"; do set -- $c; run vault.placer-player-chain $1 $2; done   # about 5 min each, 20 min total, CHEATED setup: mechanics only
run board.sm.stop-idempotent Paladin 11
run drill.act2.duriel.stepexec Paladin 11
run drill.act2.summoner.stepexec Paladin 3
```
Then the other red families (`combat.*`, `drill.act2.cube.stepexec` Sorceress 3, `drill.act2.assemble.stepexec` Sorceress 3) while the slot lasts. Each is minutes (U). Before each, the load check of section 1.

## 6. After 08:30
`tools/agentreap.sh andyrecert; tools/agentreap.sh andyrecert2; tools/agentreap.sh nightv2; tools/agentreap.sh linuxsoak5e; tools/agentreap.sh --list` (must be empty); `tools/game.sh stop` for any instance of yours; soak verdict `tools/macsoak.sh --verdict-only ~/.cache/linuxsoak5/run-E/out`; recert judge `python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl>`. A soak started after 00:20 must be given a shorter ttl by hand (the launcher uses a fixed 29400 s, about 08:10 only for a 00:00 start).

## 7. Soak E
`~/.cache/linuxsoak5/launch.sh` (outside the repo, edited directly today, V `bash -n`): waits for 00:00 EST (`START_AT`, default 00:00), starts at once when launched between 00:00 and 07:59, ttl 29400 s (8 h 10 min, ends about 08:10 for a 00:00 start; `--hours 8` plus settle fits). Arm: `cd ~/code/d2lod-wt/soakh4 && tools/agentrun.sh linuxsoak5w --ttl 86400 -- ~/.cache/linuxsoak5/launch.sh` (the waiter ttl was 40000 s; 86400 so that arming in the morning still reaches 00:00).
