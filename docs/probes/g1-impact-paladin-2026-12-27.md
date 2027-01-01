# G1 impact note: Paladin carry-forward test, 2026-12-27

> status: verdict: must be re-run; confirmation by lane-hero and lane-bot pending.

Card impactpal. The owner's principle (confirmed 2026-12-27): earlier evidence carries forward unless there are signs it may be cleared. This note states the signs for the Paladin. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned. Read-only work; nothing was run on the game.

## Evidence

- 10 of 10 earned Paladin Andariel kills (V: [g1-paladin-current-tip-2026-12.md](g1-paladin-current-tip-2026-12.md)).
- Row `level.fresh-andariel-b-recert`, seeds 6120 to 6123 and 6140 to 6145.
- Pin `cf5d8010d9` (2026-12-22), effective-config hash `4eb96e13de5b`.
- Arms took 166 to 282 virtual minutes, about 10 to 17 wall minutes each (V, same doc).

## Touched paths since the pin

- 1728 non-merge commits on main since the pin (V, count at drafting, main at `72405e3dbe`).
- 438 files, +20.3k/-1.2k lines.
- 127 non-test files changed under `internal/combat`, `internal/town`, `internal/bot`, `internal/resource`, plandata, `cmd/d2bot` and `data`.
- Files per directory (tests included): combat 54, town 43, bot 57, plandata 13, scenario 21, `cmd/d2bot` 21, data 35, nav 0, hero 0.

## Effective-config diff of the Paladin row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-b-recert --class Paladin` at each commit. Hash `4eb96e13de5b` at the pin, `a94a3ce144fc` at main of 2026-12-27 around 10:30.

The G1 pin `d07a200e9c` gives `0f60cad55c76` in scenario mode, without the arm knob `bot.deathPauseResumeMin=30`. It differs from the main hash above because retreatline and decisionlog merged in between.

Seven default-on value changes:

| knob | old | new | effect |
|---|---|---|---|
| `bot.portalCastMs` | 3000 | 2000 | cast guard exposure |
| `bot.portalWalkMs` | 3000 | 2000 | cast guard exposure |
| `route.roadFloorsOff` | 0 | 1 | road floors |
| `town.healBelowLifePct` | 70 | 99 | healer visits |
| `town.healBelowManaPct` | 30 | 99 | healer visits |
| `town.stashGoldBase` | 300 | 0 | stash deposit |
| `town.stashGoldPerLvl` | 50 | 100 | stash deposit |

- 11 new knobs, all default 0 (no effect unless enabled): `boss.barbDoor`, `boss.pullMinPotions`, `bot.portalNoWait`, `combat.buffByLevel`, `darkMarks`, `noPotionHomePct`, `runsByAI`, `items.oneHand2h`, `town.ammoFirst`, `beltStripClick`, `classSupply`.
- 3 knobs removed: `combat.lowManaWaitMs`, `resource.futileStep`, `resource.potionTripMinGold`.
- Plan section: tables hash `61b61ebe5dd3` to `8cefe080d1c6` (plan data tables changed).
- Env, engine and mode sections are equal (engine `e882f88b` both).

## Paladin-relevant merged cards

Commit counts where known (V): slpaldrink 3 (Paladin drink tiers), portalstale 3, manasupply 3, barracksexit 3 (Barracks door, the Andariel approach), slshop 2, beltstrip 2, beltskip 2, baregold 2.

Single or uncounted: slchoreorder, slandgate (act gate), slroadfloors (the `roadFloorsOff` default), slbuildsdata, portalms (guard ms), portalnow, townnpcretry, tripcancel, savepointforget, returnfieldwalk, potionpackbelt, malusgold, kolbotbuffs, manapoints, stalldump2, stallhot.

Class-specific cards that should not touch the Paladin (J): slsorcdefault, necroslstart, the amazon cards, necroband, quiver, ammo, sorcdodge.

## Verdict

Must be re-run (J on code-path relevance; V on the diff). Signs that the 12-22 evidence may not describe this code:

- Seven default-on behaviour defaults on the Paladin row changed (healer visits at 99 percent, guard exposure 3000 to 2000, road floors, stash rules).
- The plan tables changed.
- A Paladin-specific drink card (slpaldrink) and the Barracks door card (barracksexit) merged.

Cost is small: ten arms are about 2.3 arm-hours, so a full ten-arm attempt is cheaper than arguing for a partial confirmation.

## Plan

- Full 10-arm Paladin attempt at the G1 pin `d07a200e9c`, row `level.fresh-andariel-b-recert`, seeds from the lab pool.
- Stop-loss: stop at 3 arms without a kill. Earned label required on every arm.
- The 12-22 10/10 stays as prior and mechanics evidence.

## Confirmation

lane-hero and lane-bot have not yet confirmed the path-level read. Pending.
