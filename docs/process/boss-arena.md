# Boss Testing Ground (card bossarena)

> status: current; since 2026-12-04 (card arenagates) the faithful-hero rule below decides what an arena result may set. First sweeps ran 2026-12-03 on the lab d2d (docs/probes/bossarena-sweep-2026-12-03.md). Setup and driver changed by card arenarun (section "Row shape since arenarun"). Idea: user, 2026-12-03 (iterate boss tactics in minutes instead of 3-hour levelling runs). Built on the Proving Ground (docs/process/proving-ground.md), the gear tiers (ADR 0033) and the `boss_killed` assert of agent/actmetrics.

Tags: V = checked offline by a test or a command run in this card, S = another doc, U = unverified until a live run.

## What it is and what it proves

A row starts the hero AT the boss: `pre.start: field`, `pre.area` = the boss's area (Andariel: 37, Catacombs Level 4, V `internal/boss/encounters.json`), then the declared state by the existing ledgered SETUP verbs only: `pre.level`, `pre.gear_tier` (`<class>/T<n>` from `data/gearTiers`), belt and potions, antidotes, an optional Rogue merc (`pre.merc`, `pre.merc_level` = hero level). The bot's goal is `boss:<name>`; the level floors and the hold of the campaign are knobbed off (`boss.andarielMinLevel`, `boss.andarielMinLevelMerc`, `boss.andarielHold`) so the row tests the fight, not the readiness gate.

**Arena setups are generated (impossible when the realism check fails)** (owner 2027-01-01, CHEATED split; provenance rule, docs/process/test-heroes.md section 3): the level, the position and the gear tier are setup writes, no played hero reaches that state. The results header and the JSON `header` say so. A faithful hero with n >= 8 may set a readiness level per the owner rule of 2026-12-04 below; every other result is direction only. A kill rate here says "this tactic can win from this state", never what a played hero survives, never pace or survival evidence. (Superseded 2027-01-01: the old "CHEATED/IMPOSSIBLE and MECHANICS ONLY for every run" wording.) `ledger` lines carry the setup class the runner gives (generated, or impossible when the realism check fails); do not report them as solid.

## Parts

- `d2scenario bossarena plan` (cmd/d2scenario/bossarena.go): builds the cells of ONE sweep, validates each scenario and each gear tier against the class and the level (a tier above the hero's level is refused, the same check as the runner, V), writes `DIR/scenarios/arena.json` (plus the cross-file `behaviours.json`, `tiers.json`), `DIR/cells.json`. Axes (one per sweep): `level`, `gear`, `merc`, `retreat`, `chicken`; the others come from `-level -gear -merc -retreat -chicken -belt`. `-build NAME` puts a leveler table into `trigger.build` of every cell (for example the opt-in `sorceress_normal30_atk`; empty keeps the class default; a table of another class is refused by the scenario check).
- `tools/provingground/bossarena.sh`: plan, then one cell at a time `run.sh ... -repeat N` (one attempt = one fresh game at the boss, so a kill or a death restarts at the boss by construction; the budget-restart mechanism of `restart.go` is not needed), then the report.
- `d2scenario bossarena report [-json] DIR`: reads the bot log of every attempt.

## Per attempt and per cell

Per attempt: kill, died, `end` (killed, died, safety-portal, leave-game, timeout, other), time to kill in virtual seconds (the `boss run` `elapsed`, U that it is the virtual clock), lowest life percent (the minute line's `hpMinPct`, minute resolution), potions drunk (difference of `potionsUsed`), antidotes (not logged separately: -1, U), retreat trips (`retreat`/`stage-retreat` phases), merc alive (no `merc: died` line), hits taken (the minute line's `hitsTaken`, ALL attackers in the arena area, not the boss alone, U).

One game run can make several boss tries (the 2026-12-02 Paladin run made 12 `boss run` lines: 11 cancelled by the safety town portal, 1 left the game, none died). So the cell table also counts tries and the **safety cancel rate** = tries ended by `boss: escaped to town` (the bot's own safety town portal) over all tries. Read it next to the kill rate: a low kill rate with a high cancel rate is the bot bailing out, not the boss winning. Columns: kills and kill rate over attempts, deaths, median ttk, lowest life, mean potions, mean trips, tries, safety cancel, the `ends` histogram, merc alive.

## Commands

```
go run ./cmd/d2scenario bossarena plan -class Paladin -axis level -values 15,17,19 -gear T10 -merc on -attempts 3 -out OUT
labrun BUILDER --lane long --detach --notify --pull provingground-out -- tools/provingground/bossarena.sh -class Paladin -axis level -values 15,17,19 -gear T10 -merc on -attempts 3
go run ./cmd/d2scenario bossarena report OUT        # or -json
```
Rules for running: one cell at a time, hidden instance, nice 19, `agentrun.sh --ttl`, any hour (owner 2027-01-01, docs/decisions.md section 2027-01-01; the earlier 23:00 to 07:00 window is superseded).

## Limits and decisions

- Gear and level interlock (V, `scenario.CheckGearLevel`): T10 needs clvl 10, T18 clvl 18, T24 clvl 24, T30 clvl 30. So the brief's "T18, levels 15, 17, 19" is refused by the tool; a level sweep uses T10 (levels below 18) or T18 with levels 18 and up (Paladin 14 to 20 and Sorceress 16 to 22 stay inside T10), and a gear sweep needs a level of at least the highest tier (24).
- Retreat on/off: the staging encounter row is inert until the adapter (agent/bossadapter, not merged) exists and there is no knob for it. `plan` refuses `retreat on` unless `boss.retreat` is in docs/knobs.md (name is a proposal, U), and writes no retreat knob otherwise (off = today's behaviour).
- The chicken axis is `combat.chickenPct` (range 15 to 45, V docs/knobs.md); the boss row's own chicken line (`encounters.json` chickenPct) is read by the runner only with the adapter.
- U until a live run: that `goal boss:<name>` from a field start at the landing fights the boss without a walk (the bot may first explore), that the setup verbs (`debug goto 37`, merc level) work for this row, and the 20 virtual minute budget.
- Not wired: Duriel, Mephisto, Diablo (their staging rows are stubs, positions U); add a row to `arenaBosses` when their area and staging are read live. Class and build stay data (gear tier files, belt flag), no class check in Go.

## Row shape since arenarun (V: smoke runs 2026-12-03, docs/probes/bossarena-sweep-2026-12-03.md)

The first lab runs found the original row (`goal boss:<name>` from a field start) could not fight: the goal only farms the boss's area and never calls the boss script. The row now is:
- the quest board path: goal `reach:45`, driver `board-taps` on `sisters_to_the_slaughter` chunk `andariel`, board on, the Act 1 quest records of the questdrill rows, every waypoint, 4 antidotes; the tapper also presses the owner's "Try anyway" (`trigger.tap_try`) because the board refuses a clvl 15 to 21 hero as too hard (the sweep tests the fight, not the readiness gate);
- `pre.full_life` (life written to the maximum, `debug stat 6`): the level and gear verbs leave the old level's life, the hero started at 30 percent;
- `pre.clear_spare` (`debug kill spare andariel`): the rest of the level is killed so the row is a duel; without it the hero died in seconds at the landing;
- bug found and fixed in `internal/combat/target.go`: a monster whose unit id equals the player's id (ids are per unit type; Andariel was id 1 and so was the hero) was dropped from the targets, so every attack ended "combat: target not found".
- `boss.retreat` (knob, default 0, dark-launch) switches the staged retreat of agent/bossadapter; `bossarena plan` accepts `retreat on` now that the knob exists in docs/knobs.md.

## Default Sorceress table (2026-12-04)
- The fresh Sorceress now plays `sorceress_normal30_atk` (Fire Ball); the cold table is `-build sorceress_normal30`. Arena cells with no `-build` use the Fire Ball table from this date; earlier cells with no `-build` used the cold one. The earned Sorceress track runs (agent/earnedsorc, seeds 401-403) used the old default: re-run on new seeds.

## Owner rule: what an arena result may set (2026-12-04, card arenagates)
The retreat rule and the damage plan are generic combat mechanics: the arena is fine for mechanics and for choosing between two arms of the same cell. A READINESS LEVEL (`internal/plandata/actgates.json`, `boss_levels.go`) may be set from arena results only when ALL hold; otherwise the result is direction only:
1. the arena hero is FAITHFUL: the same fixed kit as the staged runs (tier from `data/gearTiers`, per level, `-gear auto`), the stats and skills the build plan gives at that level (the leveler spends the written points by the plan table, V `docs/probes/arena-gates-2026-12-04.md` section 1), the Strength the tier needs by the tier's own move (no raw stat write), the gate's six healing potions (belt plus tier kit plus `pre.kit_extra`), the purse of an earned hero (`arenaGold`), a Rogue merc or none as the gate row says; every remaining difference is a named, bounded residual in the probe doc;
2. n >= 8 independent seeds per cell (`bossarena plan -seeds`, one fresh game per seed; the same seed again is a lockstep replay and counts once);
3. the verdict is the runner's (`plan` writes `judge: runner`; `report` reads each run's result file: `boss_killed`, `no_writes`, the worn set at the start); a run without a boss decision is VOID, not a fail, and is rerun unchanged;
4. the seeds and the pass rule were registered before the run (`data/seeds/heldout.json` `arena_gates`), the level is derived by the registered rule (lowest level with at least 7 of 8 kills at it and at every higher tested level) and is reported with its 95 percent Clopper-Pearson interval;
5. the record names the bot commit, the engine build and the leveler table by name (never "default").

## Row shape since arenagates (V: docs/probes/arena-gates-2026-12-04.md)
- `-gear auto` takes, per level, the highest tier of the class table at or below the level; the Sorceress T10 is rev 2 (the T18 item list, kit and the Energy to Strength move, so a clvl 10 to 17 caster wears Greyform like the staged one).
- Potions and scrolls given as plain items before the tier are wiped by the tier's `debug clearinv` (the first sweeps' Items never reached the hero): the healing count is `pre.kit_extra`, given after the tier's kit.
- Purse 3000 (the earned Paladin held 3,231 at clvl 20), not 5000; no raw `debug stat 0 20`.
- `-seeds 501,..` plans one run per seed (the row's matrix holds the seeds); `tools/provingground/bossarena.sh -seeds ...` runs them without `-repeat`.
