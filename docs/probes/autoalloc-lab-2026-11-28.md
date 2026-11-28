# agency.autoAlloc: the five points.autoalloc-* scenarios on the lab, 2026-11-28

> status: current (lab operator autoalloc, no task card; docs and one scenario-fix card only, hidden lab slots, no live game, nothing flipped). Consumer: the owner row `agency.autoAlloc` (`data/darklaunch/agency.autoAlloc.json`, review by 2026-12-09) and the card autoallocfix (TASK-1147) opened here.

Tags: V = read in a `results.json`-style result, bot log or ledger under `provingground-out/` of this worktree (run directories named below; deleted after this summary), or in the code or data named; U = unverified.

Setup and bot: `tools/provingground/run.sh -id <ids> -parallel 2` under `tools/agentrun.sh autoalloc`, nice 19, `D2D_SLOTS=2`, lab d2d from the featuresoak build, bot built from main `ef2bfb262` (V `prov.bot_commit`). Every setup is CHEATED (`pre.hero_profile banked`, level and points by debug verbs): mechanics evidence only, never balance or parity. `writes after start: 0` in every run (V, the `no_writes` assert). The matrix of each scenario fixes class and seed: Paladin 11 (two), Sorceress 3, Necromancer 5 and 6 (the third build; no other class is in these files).

## Table

| scenario | class/seed | budget | result | class | evidence |
|---|---|---|---|---|---|
| points.autoalloc-follows-build | Paladin 11 | 10 virtual min (shipped) | RED | b, c | `skillpts 10` left, 0 Might: lock logged at clvl 11 but the 34 s wall run ended first; `20261128-091015` |
| points.autoalloc-follows-build-sorc-fire | Sorceress 3 | 10 (shipped) | RED | b, c | `skillpts 8`, Fire Bolt 3; `20261128-091015` |
| points.autoalloc-refuses-locked-switch | Paladin 11 | 10 (shipped) | BLOCKED | c | replies 0 and 1 as wanted (200 ok; 409 `locked`), replies 2 and 3 never sent: the run ended at 36 s wall before the 40 s and 50 s triggers; `20261128-091015` |
| points.autoalloc-necro-clvl4 | Necromancer 5 | 10 (shipped) | GREEN | - | Raise Skeleton 2 at clvl 4, trace line present, no writes; `20261128-091202` |
| points.autoalloc-handoff | Necromancer 6 | 10 (shipped) | GREEN | - | `auto-alloc: handoff normal30 -> endgame90 at clvl 30` and a skill/stat line at clvl 3x; `20261128-091202` |
| follows-build, rerun with the budget raised to 60 (local edit, reverted, not committed) | Paladin 11 | 60 | RED | b | `skillpts 0` (all spent: 10 skill points as Might 7, Sacrifice, Prayer, Smite, then stats), but the assert wants Might 8; `20261128-091253` |
| sorc-fire, same rerun | Sorceress 3 | 60 | RED | c | `skillpts 7`, Fire Bolt 4: only 3 `auto-alloc` lines, all in the first 13 s, then none; hostile 13 near the hero (0 potions, 0 gold); the run ended after 75 s wall; same dir |
| refuses-locked-switch, same rerun | Paladin 11 | 60 | GREEN | - | all four replies: 200 ok, 409 `locked` ("locked to paladin-normal30-v2 since level 6 ..."), 200 `already true`, 400 `unknown_build`; 231 s wall; same dir |

## Reading of the non-green rows

1. Wall-clock ticker versus lockstep (class c, V). `runAutoAlloc` asks the desk once per real 3 s (`cmd/d2bot/autoallocwire.go`) and the scenario's `api.after_s` triggers are real seconds too, while the budget is virtual minutes at pace 13 to 48. A 10 virtual minute run is 34 to 46 s wall: about 10 ticks, and only at calm moments. So "every banked point is spent" and the replies at 40 s and 50 s cannot be observed at the shipped budget. In real play (pace 1) 10 minutes are 200 ticks. Necro rows are green because they bank only 1 to 4 points.
2. Paladin expectation off by one (class b, V). `skill_points skill 98 min 8` counts the Might point of the Den of Evil quest row (`internal/plandata/build-paladin-normal30-v2.json`, clvl 5, `quest: den_of_evil`); the banked hero has 10 level points and no Den quest, so the right outcome is Might 7, Sacrifice 1, Prayer 1, Smite 1 (V, the 60 min run: exactly that, then `+1 str`, `+1 vit`). The product behaved as the table says. The sorc twin (`min 9` Fire Bolt) probably has the same arithmetic (U).
3. Sorceress at 60 min (class c, U): the allocator spent 3 points in 13 s and then nothing for 40 s with hostiles around the hero (gold 0, potions 0, a hero that keeps fighting). That fits the docs rule "spends at a calm moment" (`docs/autoalloc.md` section 1), but U whether a real, calm hero would get the rest; the Paladin run did get all points in 160 s wall.

No product bug found: nothing here shows the allocator spending a wrong point, spending outside the lock, or writing (V `no_writes`). Class a: none.

## Enable criteria (`Owner go; build-lock drill green`)

- Owner go: not mine; it is the owner's.
- Build-lock drill green: the lock itself (refuse a second build with 409 `locked`, `already true` for the same build, 400 for an unknown one) is GREEN in one run (`20261128-091253`, `points.autoalloc-refuses-locked-switch`) but only with a budget raised to 60 virtual min in a local edit. The scenario as shipped is BLOCKED (`20261128-091015`). So the row's text is NOT met by a cited green run of the shipped scenario; it is met in substance by one GREEN run of the drill with a changed budget. After the card autoallocfix lands, one clean rerun of the shipped file makes the citation exact. The two Necromancer rows are GREEN as shipped (allocation by table, handoff at clvl 30). The follows-build rows (Paladin, Sorceress) are RED for the reasons above and are not part of the written criterion.

Nothing is flipped; `data/darklaunch/agency.autoAlloc.json` is unchanged.

## Rerun after the scenario fix (card autoallocfix, TASK-1147; branch agent/autoalloc2)

Same recipe (`tools/provingground/run.sh` on the worker host under `tools/agentrun.sh`, nice 19, `D2D_SLOTS=2`, `-parallel 2`, hidden slots, lab d2d of the featuresoak build), bot from the head of this branch. All setups CHEATED (banked hero): mechanics evidence only. `writes after start: 0` in every run (V, `no_writes` assert). The scenario data changed in `tools/provingground/scenarios/autoalloc.json` only; no product code.

What changed (V, diff of that file):
- follows-build and refuses-locked-switch: budget 10 to 60 virtual min (the 3 s wall ticker and the wall-second `api` triggers need about 230 s wall).
- follows-build: `Might 8` to `Might 7` (the table's 8 counts the Den of Evil quest point the banked hero does not have; product behaviour was right).
- sorc-fire: `Fire Bolt 9` to `8` (same arithmetic), goal `campaign` to `reach:11` (already met at level 11, so the hero stays calm in town and the desk is not busy; with `campaign` fights kept it busy and 3 of 10 points were spent), budget 150 (the idle hero runs at about 75 virtual min per 45 s wall, so 60 gave only 8 of 10 points: run `20261128-092757`, RED `skillpts 2`).
- The `idle` goal cannot be used: it needs minutes the `--goals` spec cannot give (V: `idle needs minutes or a schedule window`, BLOCKED in `20261128-092257`).

| scenario | class/seed | budget | result | run dir (under `provingground-out/`, deleted after this summary) |
|---|---|---|---|---|
| points.autoalloc-follows-build | Paladin 11 | 60 | GREEN (Might 7, Sacrifice, Prayer, Smite, skillpts 0) | `20261128-092257`, and `20261128-093719` alone after one harness cut (class c: "bot run cut before its virtual budget", BLOCKED in the five-at-once run) |
| points.autoalloc-follows-build-sorc-fire | Sorceress 3 | 150 | GREEN | `20261128-092902`, `20261128-093100` |
| points.autoalloc-refuses-locked-switch | Paladin 11 | 60 | GREEN (200 ok, 409 `locked`, 200 `already`, 400 `unknown_build`) | `20261128-092257`, `20261128-093100` |
| points.autoalloc-necro-clvl4 | Necromancer 5 | 10 | GREEN | `20261128-093100` |
| points.autoalloc-handoff | Necromancer 6 | 10 | GREEN | `20261128-093100` |

All five scenarios are GREEN as shipped on this branch. So the enable criterion `build-lock drill green` is now met by a cited green run of the shipped drill (`points.autoalloc-refuses-locked-switch`, `20261128-093100`); `Owner go` is the owner's. Class c note: the sorceress needs a calm moment (`runner.FightOn` gates the desk), which the scenario now provides by its goal; in a real game a hero in a long fight waits, as `docs/autoalloc.md` section 1 says. No product bug found; nothing flipped.
