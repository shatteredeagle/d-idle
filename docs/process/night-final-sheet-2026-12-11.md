# Night final sheet, 2026-12-11 (window Sat 2026-12-12 00:00 to 08:30 EST)

> status: FINAL, docs only, nothing here was run. Replaces the command list of `night-2026-12-11-commands.md` (older sheet; its Mac step and load rule are dead, see "Older sheet: stale"). Tags: V = read in the named tool on origin/main today, U = not resolvable from reading. Run from `cd ~/code/d2lod-wt/nightrun`; `T=tools`. The worker host is the box every `PC_*` and `NIGHT_*` default below is the tool's own.

## Owner rules (decisions, not tool defaults)
The worker host at `nice 19`; start only with load1 under 8 and no game running; the owner also games on it, so STOP if they play. 3 Sorceress slots (seeds 6110, 6111, 6112) plus the Linux stand-in soak. Arms: 6110 and 6111 default tapskip (skip after 2 parks), 6112 `ANDY_TAPSKIP=0`. Timers `d2-nightly-race` (23:10) and `d2-pg-nightly` (23:40) stopped at the 22:52 tick. Play containers stay stopped. No Mac soak tonight. Imbue oracle rerun and Linux `-race` only after 08:30 and only if the owner is not gaming.

## Go / no-go (decide at 23:05 and again at 23:50)
`PC_LOAD_MAX=8 T/night-precheck.sh` (V: the tool's own limit is 8 before 23:45 and 6 after; the owner's rule is 8, so pass 8). Prints one row per check and `VERDICT: GO (n checks)` (exit 0) or `VERDICT: NO-GO (k of n checks)` (exit 1). NO-GO rows (V): origin/main unresolvable; night worktree not at origin/main (a WARN "PIN DUE" before 23:30 is expected); config hash not `bfaf8094fdc6`; roamloop `4173c0238`, soakfreeze `244196ce3` + `tools/soakvclock.sh`, stallwatch or night tooling missing from main; a nightly timer `active`; load1 over the limit; any process matching `steamapps|Pixels|Wow|PathOfExile|Diablo` on the worker host; any `d2play*` container running; any live agent except mergeq; under 20 GB free or `/tmp` at 80 percent; engine pin not `e882f88b`; `pin --dry`, `soak --dry` or `drain --dry` failing (drain must show 3 slots, seeds inside 6110-6112); a stale `run-night-2026-12-12` or `andyrecert/night-2026-12-12` folder (precheck prints the `mv`); `morning.sh` missing its "no night state" line. WARN only: gaming-mode flag present (`T/gaming-mode off`).
SKIP THE NIGHT (start nothing) when: the owner is gaming or a game process shows; load1 >= 8; precheck NO-GO that you cannot clear before 00:20 (a Sorceress slot needs 490 min and `night.sh drain` refuses after 00:20 EST). A NO-GO on a fix row (roamloop, soakfreeze) means the pin is wrong: do not start.
Also check the tapswitch branch is on main (see 23:05): without it `ANDY_TAPSKIP` is ignored and all 3 seeds run the default arm.

## Commands in time order (EST)
| Time | Command | Success / failure |
|---|---|---|
| 22:52 | `systemctl --user stop d2-pg-nightly.timer d2-nightly-race.timer; systemctl --user is-active d2-pg-nightly.timer d2-nightly-race.timer; systemctl --user list-units --state=running 'd2-*'` | success: `inactive` twice. A service already running is NOT stopped by the timer stop (V): wait or ask. |
| 23:05 | `git -C ~/code/d2lod-bot fetch -q origin; for c in eaecc7f01 4173c0238 244196ce3 f89a3e3a3; do git -C ~/code/d2lod-bot merge-base --is-ancestor $c origin/main && echo "$c merged" \|\| echo "$c NOT merged"; done` then `~/code/d2lod-ops/tools/mergeq.sh list` and `labrun hosts` | tapswitch `f89a3e3a3` was `running` in mergeq (#2985) at 16:51: if NOT merged at 23:30, run the 3-slot night without arms and say so (all rows default arm); do not hand-edit `andyrecert.sh`. |
| 23:05 | `PC_LOAD_MAX=8 T/night-precheck.sh` | VERDICT line, see above. |
| 23:30 | `T/night.sh pin --dry; T/night.sh pin` | `night: config hash bfaf8094fdc6: ok` and `wrote ~/.cache/tick/night-engine-commit.txt`; failure: `REFUSED: load1/core above 2`, `macsoakfix is not on origin/main`, `config hash is not ...` (STOP). |
| 23:40 | `T/night.sh flip --dry` | `already on the shipped build` (V). Not that: `ln -sfn` line printed, run `flip --go`; rollback line is printed. |
| 23:45 | `PC_LOAD_MAX=8 T/night-precheck.sh --quiet` | only non-GO rows and the verdict; must be GO now (pin current). |
| 23:48 | `START_AT=00:00 T/night.sh soak --go` | prints `run night-2026-12-12 ... start 2026-12-12 00:00 EST, end 08:00 EST, window end 08:30 EST`, then waits inside `agentrun linuxsoak5w` (ttl 86400). Refusals (V): HEAD differs from `night-engine-commit.txt`, `linuxsoak5w already registered`, bundle sha mismatch, `out/` not empty (prints `mv`). Writes `NIGHT_ID` and `NIGHT_SOAK_OUT` to `~/.cache/tick/night-state.env`. |
| 23:50 | `ANDY_SLOTS=2 T/night.sh drain --go` | 2 slots (6110, 6111, default arm); it runs its own `drain --dry` first, then `agentrun andyrecert --ttl <s to 08:35>`; waits for 00:00 itself. Refusals: after 00:20, folder non-empty, ttl under 3600 s. `ANDY_TAPSKIP` must be UNSET in this shell (`env \| grep TAPSKIP` prints nothing). Do NOT pass `ANDY_SLOTS=3`. |
| 00:02 | the 6112 arm, see block below | start only after both claims exist: `ls ~/.cache/andyrecert/night-2026-12-12 \| grep claim` shows two `.claim` dirs. |
| 00:10 | `T/night.sh status` | load, agents `andyrecert` (x2 groups) and `linuxsoak5e` alive. `Mac soak tail: ... skipped` is correct tonight. |
| 00:30, 02:00, 05:00 | `T/night.sh status`; `cat ~/.cache/linuxsoak5/run-night-2026-12-12/out/samples.log \| tail -3` | load under 8 and no owner game; samples every 10 min (48 expected). Soak gate checkpoints h1, h4, h6, h8: `docs/process/soak-gates.md`. |

### 00:02: the 6112 arm (ANDY_TAPSKIP=0)
`night.sh` cannot set one env per slot (V: one `andyrecert.sh drain` process, one environment). Use a second drain with one slot; it takes the next unclaimed Sorceress seed, which is 6112 (queue order 6110, 6111, 6112; V `andyrecert.sh slot()`):

    cd ~/code/d2lod-wt/nightrun
    LAB=$HOME/d2d-lab ENG=d2d.line20261209-e882f88b-linuxbuild
    ANDY_OUT=$HOME/.cache/andyrecert/night-2026-12-12 ANDY_SLOTS=1 ANDY_TAPSKIP=0 LABFORK=$LAB/fork \
      PG_D2D_BIN=$LAB/fork/bin/$ENG PG_DATA=$LAB/data PG_HERO_CORPUS=$LAB/hero-corpus \
      tools/agentrun.sh andyrecert --ttl $(( $(TZ=America/New_York date -d '2026-12-12 08:35' +%s) - $(date +%s) )) -- tools/provingground/andyrecert.sh drain

(The paths mirror what `night.sh drain` exports: `LABFORK=~/d2d-lab/fork`, `PG_DATA=~/d2d-lab/data`, `PG_HERO_CORPUS=~/d2d-lab/hero-corpus`; V in `night.sh`.) Success: `slot 1: level.fresh-andariel-sorc-b-recert Sorceress 6112`, and that folder's `RUN.txt` has the line `tapskip 0`; the other two have `tapskip default(2)` (V: only after `agent/tapswitch` is merged and pinned). Failure: `ANDY_TAPSKIP must be a whole number` (exit 2), `PG_D2D_BIN must name a build of e882f88b`, `REFUSED ... needs 490 min` (started after 00:20). Same agent name `andyrecert` is deliberate (registry is per pid, V `agentrun.sh`), so `slots alive` in morning.sh and `agentreap.sh andyrecert` cover both drains. U: not rehearsed end to end; run the command with `--dry` appended after `drain` at 23:50 to see `slot 1 would run ... 6110` (a dry slot does not claim, so it shows 6110 not 6112: expected).

## If a slot stalls (exit 75)
V (`stallwatch.sh`, `andyrecert.sh`): a row whose virtual clock is unchanged for `ANDY_STALL_MIN` (10 min wall) gets `STALLED:` and `INVALID-STALLED` in its RUN.txt, its run is TERMed, exit 75, slot freed. It is neither a try nor a pass; the seed stays spent (`done_p` treats `INVALID-STALLED` as done). The slot then looks for the next seed that still fits: after about 00:10 nothing fits (490 min), so it just ends. Do nothing in the night. Morning prints `STALLED ROWS` with the virtual second. Do not rerun it into tonight's G1 table without the owner: a rerun is a spare seed (6130 to 6133, `data/seeds/heldout.d/andyrecert.json`), not tonight's window.

## Load rises mid-night: pause
No pause command exists (V: `agentrun.sh` and `agentreap.sh` offer only run, TTL, `--list`, TERM then KILL by registered record; `night.sh` has pin, soak, flip, drain, status). A `kill -STOP` is not a tool and is U: it freezes the virtual clock so `stallwatch` would TERM the row after 10 min wall, the wall timeout and agent ttl keep running, and the rules forbid `kill` on pids you did not start. So: (1) load only slightly over 8 with no game: let it run, it is `nice 19` (check the OWNER's session is smooth, not the number); (2) owner starts a game: stop at once, `tools/agentreap.sh andyrecert` (both drains: all rows void, no `rc`/`ttl` line, morning.sh shows them as `running`; the `.claim` dirs stay, so `rmdir ~/.cache/andyrecert/night-2026-12-12/*.claim` and `mv` the folder before any rerun) and, if needed, `tools/agentreap.sh linuxsoak5w; tools/agentreap.sh linuxsoak5e`. Killing the one drain stops ALL its slots (slots are background jobs of one group). Nothing is resumable: a killed 8 h row restarts from clvl 1. Say the cost to the owner before reaping if it is only load.

## 08:30: morning read order
1. `T/morning.sh` (no Mac vars: the Mac line says `skipped`): night id `2026-12-12`; one line per seed (`finished rc 0`, `killed at window end (not a try)`, `running`); `STALLED ROWS` banner; `slots alive` must reach 0; soak `n/48 samples`, `TRIPWIRE` line; mergeq failed; both timers (`inactive` until the owner agrees); the "next" line.
2. `python3 -I T/provingground/rowmetrics.py --json ~/.cache/andyrecert/night-2026-12-12` (path also printed per seed by morning.sh): per hero clvl, area minutes, picker, potions, deaths. Read RUN.txt `tapskip` per seed first: 6112 is the no-skip arm, so compare XP per virtual minute between arms, never pool them without saying so (docs/probes/tapskip-xp-sign-2026-12-11.md).
3. `python3 -I T/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-12.md` (repeat `--ledger` per seed). PARTIAL G1 (3 Sorceress rows) is accepted by the owner.
4. `T/linuxsoak-gate-evidence.sh ~/.cache/linuxsoak5/run-night-2026-12-12`: last line `GATE G2: MET (...)` or `GATE G2: PARTIAL (reasons)` (`10-vclock=FAIL` is the freeze check).
5. Cleanup, only with `slots alive` 0: `T/agentreap.sh --list` empty. Timers stay stopped until the owner says so (`systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer`). Play containers stay stopped.
6. Heavy jobs (Linux `-race`, imbue oracle) only if the owner is away: `labrun hosts` load under 8 and no game process; one at a time, `nice -n 19`, per `morning-after-2026-12-12.md` section 3.

## Older sheet: stale or wrong (diff of `night-2026-12-11-commands.md` against the tools)
- Mac soak step (23:55), `MAC_*` exports and "one Mac soak": owner says NOT tonight; skip, leave `MAC_LABRUN_HOST` unset.
- "Arm the drain with `night.sh drain --go`" gives 3 slots on ONE arm: it has no ANDY_TAPSKIP arms at all (the tapper paragraph exists only on branch `agent/tapswitch`, not on main today; the run folder has no `tapskip` line without it).
- `tools/mergeq.sh list` (23:05): not in this repo (V: no such file); it lives in the ops checkout, `~/code/d2lod-ops/tools/mergeq.sh`.
- Timer stop 22:55 vs owner's 22:52 tick (harmless).
- "A 4th slot only if load1 under 24" contradicts the owner's load under 8 and "stop if they play": no 4th slot.
- Gate list names only `eaecc7f01` (w-brcount); the precheck also demands roamloop `4173c0238` and soakfreeze `244196ce3` (both merged, V ancestor of origin/main). The older sheet has no precheck, no `PC_LOAD_MAX`, no gaming-mode check.
- `night.sh status` closing line says "next: pin then soak at 22:00" between 08:30 and 22:00 (V, stale text; this sheet's times win).
- "Nothing in this sheet kills a run": the stall watchdog does (exit 75, its own run only).
- Old morning step used `MAC_LABRUN_HOST=<mac> MAC_SOAK_OUT=<path> tools/morning.sh`: leave both unset tonight.
- `rowmetrics.py` and `stallwatch.sh` are not in the older sheet.

## Gaps (U)
- The 00:02 second drain (6112 arm) is composed from reading the tools, not rehearsed; if the first drain's slots have not claimed by 00:02 the arms swap seeds. Check the `.claim` count first.
- Whether `night.sh status` counts the second `andyrecert` group correctly is not read; `agentreap.sh --list` shows both.
- `ANDY_TAPSKIP` effect on the Earned label: `run-labels.md` has no line on harness config (flagged by the tapswitch branch for the coordinator).
- `morning.sh` `finished` text for a row killed by agentreap: shows `running`, not `killed`.
