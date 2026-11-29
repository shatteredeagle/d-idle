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

## 3. P1: runs

RESULTS PENDING
