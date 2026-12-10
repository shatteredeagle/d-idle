# Phase 2 next arms: what is built, what is gated, what lacks a mechanic (2026-12-08)

> status: current (card phase2arms, TASK-25200). Docs plus data: no Go, no knob changed, no run launched. Source: section 3 and the ADOPT-PRIOR-ART rows of [gates-synthesis-2026-12-08.md](gates-synthesis-2026-12-08.md); prior-art rules from [priorart-sololeveling-gates-2026-12-08.md](priorart-sololeveling-gates-2026-12-08.md). Tags: V = read in this worktree, S = from the synthesis, U = inference.

## 1. The ten changes

| # | change | state | where |
|---|---|---|---|
| P1 | caster life floor off | built (V) | `route.roadFloorsOff`, rows `-nofloor` (gatefloors) |
| P2 | melee floor off | built (V) | same switch |
| P3 | Andariel act gate 18 to 11 | NOT built, owner decision B09 (18 stays): do not touch | n/a |
| P4 | chicken 10, drink 75 etc. | built (V) | `combat.chickenPct` range, rows `-chicken` (chickenprior) |
| P5 | belt-empty trip trigger | built (V) | `town.beltTrigger`, rows `-potion` (potiontrig) |
| P6 | Den at clvl 1 / 8 | built (V) | `campaign.denMinLevel*`, rows `-den1`, `-den8` (denpair, hardknobs) |
| P7 | Forgotten Tower floors | built (V) | same switch as P1 |
| P8 | Smith and Imbue to SP clvl 7 | not built: Barracks 11 is a user number (`route.barracksMinLevel`, needs user go); `campaign.imbueMinLevel` alone cannot start the walk earlier, so an arm without the Barracks knob tests nothing | owner go first |
| P9 | drop staff from radament | not built: the cross term is in quest data (`internal/quest/act2.go`), not behind a switch; needs a Go/data switch plus a questboard loader test (U: small) | next card |
| P10 | `respec.driver` 1 for the SL tables | not built: the respec row of `sololeveling_paladin_start` has `enabled: false` in plan data, so the knob alone does nothing; needs a switch that enables the row for a scenario (data/Go) and owner go (respec driver is owner-gated, `data/darklaunch/respec.driver.json`) | next card |

## 2. Other ADOPT-PRIOR-ART rows

Built in this card (existing knobs only, so no new knob and no ledger row; defaults unchanged), paired with `level.fresh-andariel-b` and `-sorc-b`, six fresh seeds each (3700 to 3723, `data/seeds/heldout.d/earned17.json`), `expect_label Earned`:

| id | rows | knobs set by the row | synthesis row |
|---|---|---|---|
| T1 keep line | `-keep` | `town.stashGoldBase` 0, `town.stashGoldPerLvl` 100 (SL: clvl x 100 carried; ours 300 + 50 x clvl; SP is 10 times higher) | T1 |
| C67/R2 merc revive | `-mercrev` | `merc.reviveMaxPerHour` 12, `merc.stopDeathsPerHour` 12 (no cap, no death stop; both sources revive whenever gold allows) | C67, R2 |

Not buildable without a mechanic (what is missing):

| rows | idea | missing |
|---|---|---|
| A17, C16 | one 35 % town trip line (SL = SP) | `combat.crowdPortalPct` range is 40..90 (V docs/knobs.md) and the crowd/far-crowd lines are separate rules; a range change plus a decision which of the 70/65/55 lines the single line replaces |
| low gold: field town trip, drops a difficulty (SL) | go to town or farm an easier difficulty when poor | no "drop a difficulty" mechanic in the bot; the SL rule is not in our two registers as a gate, only the poor-hero farm (T10), which `loot.vaultPoorPickup` already does (V) |
| teleport gold gate (SL: 10 000 / 50 000 / 100 000 gold or mana under 20 %) | Teleport only when affordable | the Sorceress gets Teleport at clvl 18 at the earliest, after the Andariel row's window; no consumer in a Normal run. Needs a teleport use-site gate in the nav code (new mechanic) |
| potion pickup by difficulty (SL Globals: minor only in Normal, rejuv only below Hell) | pickit filter | no per-difficulty potion grade filter in the loot rules (`docs/lootrules.md`); a data row plus a small Go hook; also an economy question (potions are the bot's income in Normal, U) |
| resist-gate double penalty (B31, G10) | gate on resist after the next penalty vs reported | Nightmare only; unreachable before Andariel, and the open question (does the stat read include the penalty) needs one live read on a Nightmare character (SL doc, open question 1) |
| A36, R4 merc hire floor | SP formula ((clvl-1)^2/2) x 7.5 gold | `merc.hireGoldMult` is a flat multiple of the quote (1..10); the formula is a new rule |
| C27, C11 caster rest vs mana drink | drink at 55/65 instead of resting | the drink line is `combat.drinkManaPct` (range 5..60, Sorceress 65 is out of range); the rest-to-60 % rule has no off switch I found (U) |
| B30, B31, B43 NM/Hell entry, B32, B25, A39 acts 2-5 | difficulty and Act 2-5 floors | not reachable by a run that stops at Andariel; ride P9 once Act 1 lands |
| A41/B28, B09, A25/A26, A20/B38, G1, D1, R1, C61 | owner-gated rows | user go before any change |

## 3. Next card

P9 (Act 2 order without the staff cross term): data only, offline-checkable by the questboard loader test, one row `level.fresh-act2` seed 2800 already registered.
