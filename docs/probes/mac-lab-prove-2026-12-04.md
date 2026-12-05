# Mac lab proof: pallheld-style Paladin T18 Andariel row and a boss-arena cell, 2026-12-04 (card maclab)

> status: current. Tags: V = read from the run's own files this session, S = derived. Label: SETUP-EQUIPPED (clone `pal-canary-clvl20` + T18 kit, ledgered before the start, 0 writes after start per `d2scenario: writes after start: 0` of every seed), accelerated lockstep lab d2d, Proving Ground slots. Exploratory seeds 560 to 562 (NOT the held-out seeds); the row is the scratch `loadout.pallheld-t18` with `matrix.seeds` replaced. This is a same-class-verdict comparison, not a parity claim (different CPU architecture, engine build and host load). Rows stopped after the Andariel split with `D2SCEN_STOP_AFTER_SPLIT=andariel` (verdict `BLOCKED: stopped by request, not judged` by design; the kill is read from the bot log `boss run killed=true`).

## Runs
| Host | Command | Engine |
|---|---|---|
| M4 | `tools/labmac.sh run --sc ROWS --ttl 1500 --env D2SCEN_STOP_AFTER_SPLIT=andariel run -id loadout.pallheld-t18 -class Paladin -parallel 3` | native lab build, commit d7e6d7769, sha256 prefix 1b55cc76 |
| M1 (8 GB, Wi-Fi) | same, `--host m1 ... -seed 560 -parallel 1` | macOS CI engine of the installed bundle, sha256 prefix 1a224f62 |
| worker host | `run.sh -dir ROWS -id loadout.pallheld-t18 -class Paladin -parallel 3` at nice 19, same tree | Linux lab binary of the same commit |

## Result (V)
| Seed | M4 wall s | M4 Andariel split (game min, kills, deaths) | worker host wall s | worker host split | killed on both |
|---|---|---|---|---|---|
| 560 | 38 | 27, 274, 0 | 729 | 50, 639, 0 | yes (worker host: first of 9 boss tries killed) |
| 561 | 67 | 36, 445, 0 | 237 | 23, 238, 0 | yes (M4: 7 boss tries, 1 kill) |
| 562 | 101 | 16, 179, 0 | 130 | 21, 202, 0 | yes |
M1, seed 560 alone: killed, 91 s wall, split at game minute 26, 277 kills, 0 deaths.
- Same verdict class on every seed and host: Andariel killed, 0 deaths. The M4 ran all three in 101 s wall (3 slots in parallel, soak beside it); the worker host needed 933 s for the script (load average about 42, slots shared with six staged chains and other agents, so the number is a statement about a busy host, not about the CPU). Repeating the M4 run gave the same game minutes for seeds 560 and 561 (27.0, 20.9 on both) (S: the lockstep run repeats on one host).
- Memory on the M4 (V, `memory_pressure`): 39 to 40 percent free idle, 36 to 37 percent free with 3 slots (about 1 GB each); swap used stayed at about 5.7 GB (stale, not growing). The soak kept running (not touched).
- Before the `D2D_USER_DIR` fix in `internal/d2dinput` the same command ended `BLOCKED prep d2d not in game` after 3 minutes on every seed (V, first dispatcher run).

## Boss-arena cell
`tools/labmac.sh run bossarena -class Paladin -axis level -values 17 -gear T10 -merc on -attempts 8 -seed 560` on the M4, and the same `bossarena.sh` command on the worker host: both ended identically, `BLOCKED 0/8 green: selfcheck: potions` after 1 s per attempt (same assertion digest `3319a69cadf6` on both). Cause (V, setup ledger of the slot): the potions of the row are given into the pack BEFORE `debug clearinv` of the gear-tier step (commit 881f5bd3f stagefix put the clear in front of the tier gives), so only the 4 belt potions survive and the self-check floor of 18 fails. This is a defect of the tree, independent of the host; same verdict class on both hosts, so the arena path is proven mechanically (plan, 8 attempts, report) but gives no arena numbers. Owner of the fix: the arena card (potion rows after the clear); not changed here.

## Not done / U
- A parity or speed claim across CPU architectures. A nightly on a Mac. A second arena cell with a working row. The `didle/mac-lab` CI CTest failures were not diagnosed (not blocking).
