# Paladin demo build proof, 2026-11-29 (cards P0 demo-harness TASK-1221, P1 demo-paladin-scen TASK-1222)

> status: current (agent paladinproof, branch agent/paladinproof). Source: the amendment of [docs/design/combat-loadout-2026-11-28.md](../design/combat-loadout-2026-11-28.md) ("proven completely", demo build priority). Result: the demo build is NOT proven completely; no promotion rows were written (P2 not started). Tags: V = read in a run's result JSON, bot log or run ledger on the worker host (`d2d-lab/paladinproof/`), or in the repo data named; S = read in another doc; U = unverified.

## 1. The build under proof (V, read from the data)

The shipped Paladin example is the default Paladin profile of `internal/combat/classdata/profiles.json` (the entry with no `build`); the plan a fresh hero gets is `paladin-normal30-v2` (`internal/leveler/build.go`, `freshBuild`; V the bot's `class-aware start` line of every run). Delivery tuples from `data/capabilities/capabilities.json`.

| skill | role in the example | delivery (purpose, target, press, stance, driver) | learned by the plan at clvl |
|---|---|---|---|
| Attack | attack, every band (last row) | damage, unit, tap, contact, attack (generic row) | always |
| Zeal | attack, band from clvl 12 | damage, unit, repeat, contact, attack | 12 |
| Blessed Hammer | attack, band from clvl 18 (requires it) | damage, point, repeat, attack | 21 |
| Might | aura ladder | upkeep, self, aura, aura | 2 |
| Prayer | aura ladder (resting, life lines 70 and 50) | upkeep, self, aura, aura | 4 |
| Holy Fire | aura ladder (needs a crowd, fire) | upkeep, self, aura, aura | 16 |
| Concentration | band 18 aura ladder | upkeep, self, aura, aura | 23 |
| Thorns | aura ladder, after Might | upkeep, self, aura, aura | never |
| Holy Shield | buff group | upkeep, self, state, buff | never (needs clvl 24, Charge and Blessed Hammer; rows 24 to 30 are Blessed Hammer) |
| Charge | move row (gap) | move, unit, tap, contact, driver `none` | 16 |
| Sacrifice | in `avoid` (not cast by the example) | damage, unit, tap, contact | 3 (prerequisite of Zeal) |

Not cast by the example: Sacrifice (`avoid`), Smite (plan clvl 10, no band below 12 lists it), Holy Bolt and Blessed Aim (prerequisites). The layout also binds Vigor and Resist Fire, which no ladder names.

## 2. P0: the zero-write harness

- A fresh Proving Ground hero with `pre.hero_profile: banked` and no other key has no setup verb at all: `d2scenario setup loadout.paladin-example-fresh -class Paladin -seed 11` prints `verbs: null`, tag `EARNED` (V). The bot's d2d runs without `--lab-verbs`, so a gated write is refused and counted (V `cmd/d2scenario/run.go`).
- New (V unit tests `TestRunLedgerSetupBeforeMarkerAndCount`, `TestRunLedgerNoSetupAndUnknownRun`): every town-start run writes a cheat ledger at an explicit path next to its trace, `<out>/<id>_<class>_<seed>.cheats.jsonl`: the prep's SETUP verbs as `d2d-debug` entries, then the `runstart` marker (run id `<id>_<class>_<seed>`), then one failed entry per refused write. `writes after start` = refusals + successful entries after the marker; a ledger that cannot be read makes the count unknown (UNOBSERVED), never 0. The trace ends with `d2scenario: writes after start: N (refused R; check: d2cheat --ledger <path> ledger --since-run <run>)`. The explicit path avoids the slot ledger trap of the itemgen check (`d2dslot.sh` points `XDG_DATA_HOME` into the slot dir, which the next run deletes). A field start keeps verbs on and stays UNOBSERVED, as before.
- Live check (V, worker host, 2026-11-29 02:46 EST): `town.resupply` Paladin 11 (a created hero, SETUP-only tag, mechanics only): the run ledger holds the five setup verbs (level, experience, stat and skill points, purse) before the marker; `d2cheat --ledger .../town.resupply_Paladin_11.cheats.jsonl ledger --since-run town.resupply_Paladin_11` prints `writes after start: 0`, exit 0. The row itself was RED (`item_in_pack hp1`: 0 healing potions in the pack at the end; `tbk` present): not investigated, it is not a Paladin example skill (U whether the devp29 binary or the bot; image-rollout3 saw it GREEN on the integration binary, S).
- Harness fix (V `TestLogLineCapIsPerPattern`, two classes): the 500-line cap of kept `log_line` lines is now per pattern. Before, a long run's kill lines by Attack filled the one cap in the first virtual minutes and a skill learned at clvl 12 could never be counted.

## 3. P1: runs (V, worker host, 2026-11-29 02:50 to 05:12 EST)

Command (lab window, hidden lab slots 0 to 2, lockstep virtual clock, nice 19, under `tools/agentrun.sh paladinproof`):
`PG_DIR=<lab dir>/paladinproof PG_D2D_BIN=<fork bin>/d2d.devp29-b057d7dd-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=paladinproof tools/provingground/run.sh -id loadout.paladin-example-fresh -class Paladin -parallel 3 -out <lab dir>/paladinproof/out2`.
d2d sha256 `3a73eca2fd7d` (the binary of the lab night of 2026-11-28, V `prov.d2d_sha256`); bot commit `2891e5f75` of this branch (V `prov.bot_commit`; the bot code equals `551a83a6b`). Hero class: fresh, EARNED, no setup write. Table: `python3 -I docs/probes/paladinproof/attrib.py <lab dir>/paladinproof/out2` (counts of the bot's own lines over the whole log).

| seed | row status | writes after start | clvl reached | deaths | virtual min | wall s |
|---|---|---|---|---|---|---|
| 11 | RED | 0 | 17 | 0 | 1200 | 8602 |
| 12 | RED | 0 | 14 | 1 | 1200 | 8175 |
| 13 | RED | 0 | 18 | 0 | 1200 | 6980 |

`writes after start: 0` per run from both sources: the runner's state and `d2cheat --ledger <out2>/loadout.paladin-example-fresh_Paladin_<seed>.cheats.jsonl ledger --since-run loadout.paladin-example-fresh_Paladin_<seed>` (exit 0, V for all three).

| skill | delivery | seed 11 | seed 12 | seed 13 | verdict (line present and writes 0 in 2 of 3) |
|---|---|---|---|---|---|
| Attack | damage, unit, tap, contact | 6239 kills | 6244 | 4180 | GREEN 3 of 3 |
| Zeal | damage, unit, repeat, contact | 7483 kills (from clvl 12) | 7972 (12) | 9174 (12) | GREEN 3 of 3 |
| Might | upkeep, self, aura | 69 aura up (from clvl 1) | 26 (2) | 87 (1) | GREEN 3 of 3 |
| Prayer | upkeep, self, aura | 47 (from clvl 5) | 25 (5) | 55 (7) | GREEN 3 of 3 |
| Holy Fire | upkeep, self, aura | 34 (from clvl 16) | 0 (clvl 14 at the end: not learned) | 58 (15) | GREEN 2 of 3 |
| Blessed Hammer | damage, point, repeat | 0 | 0 | 0 | RED: not learned (plan clvl 21; best hero clvl 18) |
| Concentration | upkeep, self, aura | 0 | 0 | 0 | RED: not learned (plan clvl 23) |
| Thorns | upkeep, self, aura | 0 | 0 | 0 | RED: never learned by the plan; also after Might in the ladder, so never chosen while Might is known |
| Holy Shield | upkeep, self, state | 0 | 0 | 0 | RED: never learned by the plan (rows 24 to 30 are Blessed Hammer) |
| Charge | move, unit, tap, contact | 0 | 0 | 0 | RED: capability driver `none`; the gap row runs only with `combat.deliveryUpkeep` (0, dark) above 0; learned at clvl 16 |

The runner's own per-assertion verdicts agree with the table (V result JSON: the Attack, Might, Prayer and Zeal assertions pass in all three, Holy Fire in 11 and 13). What the lines mean (S `docs/logfields.md`): `combat kill last_skill=X` is the skill cast most recently before a kill, not a hit credit; `combat aura up skill=X` is the aura confirmed active after the press. So GREEN here is "the bot cast it and it was live while things died" on the shipped example with default knobs, not a damage or fidelity claim. The runs are behaviour evidence of the lab d2d (EARNED hero, rule E4: Act 1, spec from the plan table).

## 4. Verdict: the demo build is NOT proven completely

Five of ten example skills are GREEN with zero writes (Attack, Zeal, Might, Prayer, Holy Fire). Five cannot be proven on a played or clean-created hero today, so no promotion rows were written and P2 stays closed:

1. Blessed Hammer and Concentration: reachable by play (plan clvl 21 and 23), but a fresh hero reached clvl 14 to 18 in 1200 virtual minutes (about 2.3 wall hours per seed). Needs either a longer zero-write row (roughly 2000 to 2500 virtual min, U) or a lab-played save to start from, and `pre.from_save` is not wired in the runner (S `docs/process/proving-ground.md` 11).
2. (Status 2026-11-30: Thorns was removed from the Paladin aura ladders by TASK-1293 and its loadout assertion rows dropped; the text below is the record as written.) Thorns: dead in the example as data. No Paladin plan table learns it, and the ladder lists it after Might, so it is never picked while Might is known. That is a call for the example's owner (drop it from the example, or a table that learns it), not a lab gap.
3. Holy Shield: no shipped Paladin table learns it before clvl 30 (rows 24 to 30 are Blessed Hammer). Same call: change the table or the example.
4. Charge: capability row driver `none` ("not supported yet" in the loadout design), and the gap-close code runs only with `combat.deliveryUpkeep` above 0 (dark-launch knob, default 0). Not provable on the shipped defaults until the move lane ships ON.

Delivery tuples proven in the lab by this row: damage/unit/tap/contact (Attack), damage/unit/repeat/contact (Zeal), upkeep/self/aura (Might, Prayer, Holy Fire). Not proven: damage/point/repeat (Blessed Hammer), upkeep/self/state (Holy Shield), move (Charge).

## 5. Findings for other owners

- `log_line` with `min: 0` and `max: N > 0` still wants one line (V `internal/scenario/logline.go` `evalLogLine`: `lo = 1` unless `max` is 0). The level rows (`amazon|druid|...level-1-30`, `max: 6` deaths) therefore need at least one death to pass that assertion; seeds 11 and 13 here were RED on it with 0 deaths, so the death assertion was dropped from this row. Owner of `internal/scenario` (not changed here: it would move the verdict of existing rows).
- `town.resupply` Paladin 11 RED on `hp1` on the devp29 binary (section 2), not investigated.
- Dead end: the first launch (02:44) was stopped after 4 minutes to rerun with the run ledger in the binary; `out1` is not counted.
