# Hardcore variables: what exists, what is missing (2026-12-10)

> status: research, docs only. Rule: [ADR 0035](../adr/0035-one-system-mode-keyed-variables.md) (one system, mode-keyed variables; the owner's "same system, own variables"), [ADR 0036](../adr/0036-idle-vs-play-balance.md) (hardcore counts double). Design note with the starting values: [mode-keyed-variables-2026-12-07](../design/mode-keyed-variables-2026-12-07.md). Tags: V = read in the repo at origin/main 2026-12-10, S = inferred starting value (the repo's own tag), U = not read or not measured. Nothing here is measured in a hardcore run.

## 1. Where a hardcore-specific variable exists today

| Place | What it holds | Hardcore value | Status |
|---|---|---|---|
| `data/modevars/hardcore.json`, loader `internal/modevars`, `docs/modevars.md` | 12 knob rows: `combat.chickenPct` 45, `combat.chickenHellPct` 50, `combat.crowdPortalPct` 80, `combat.crowdFarPct` 70, `combat.townPotionMin` 4, `town.tripMinHPPotions` 4, `bot.resupplyPotions` 4, `resource.minEngageLifePct` 55, `resource.retreatBelt` 2, `bot.portalLifePct` 30, `boss.brPotions` 6, `bot.zoneDial` 0 | all present | V (file read); every row tagged S, none measured |
| `bot.StartOverlay`, `ResolveMode`, `NewModeApply` (`internal/bot/mode.go`) | mode from the game's own hardcore bit at character load, class rows re-applied, `/knobs` shows source `overlay` | wired | V (docs/modevars.md) |
| Boss rows `internal/boss/encounters.json` `modes.hardcore` (`Encounter.ForMode`) | override of `retreatPct`, `chickenPct`, `drinkPct`, `pullMinPct`, `crowdN`, `crowdRetreatPct`, `pullMinPotions` | mechanism only, no values filled; callers still read the plain rows | V (docs/modevars.md) |
| Class `safety` blocks `internal/combat/classdata/profiles.json` `modes.hardcore` (`SafetyRule.ForMode`) | `crowdN`, `crowdPortalPct` | mechanism only, none filled, not wired to callers | V |
| Death consequence branch `internal/bot/death.go`, `goldsweep.go` | no corpse run, no gold sweep (`return false, "hardcore: no corpse policy yet"`) | allowed by ADR 0035 item 4 | V |
| Death log `internal/bot/deathlog.go` | writes `mode hardcore`, fate "hero lost" | done | V |
| Mode guard test `internal/bot/modeguard_test.go` | fails on a flag read outside the allowlist | done | V (listed in cards, file exists) |
| Unlock weight `data/unlocks/automations.json` `hardcore_weight` 2 (`internal/automation`: `Points`, `DefaultHardcoreWeight`) | a hardcore hero counts 2 toward the account scope N, softcore 1 | done | V |
| Decision key `hc` field `internal/decide/context.go` | forced constant; `hcparity_test.go` keeps hardcore deciding like softcore | by ADR 0035 item 5 | V |
| Character list `internal/charsel` (`header.go` flag 0x04, `rules.go` `HardcoreBuilt = false`, `manager.go` `dead_hardcore` 409, create `hardcore_unbuilt`) | the flag is listed; create refused; switching to a dead hardcore hero refused | gate | V |
| Pact flag `internal/pact/away.go` `ErrHardcoreInactive`, docs/pact-away.md | separate consent flag, activation always refused | stub | V |
| `legit` H2 `internal/legit/validate.go` | hardcore hero is `unsupported` (not judged) | out of scope until later | V |
| Hall `internal/currency/ledger.go` `KindHallDeath`; docs/hall-of-fame.md | `HallFacts.Permanent` always false in the process | no permanent-death signal wired | V |
| `watch/sim.go` hardcore Paladin build | hero data only, no effect on decisions | n/a | V |
| `bot.Config.Hardcore` (operator override), `--hc`, `launch.CharSpec{Hardcore}` | lab-only way to start a hardcore run | lab | V |

Not hardcore-aware today (V by grep, no hit): the play-time cap (`data/playcap/playcap.json`, 60 min, one value), the app preset (`internal/apppreset`), class traits, route data, mercenary code (`internal/bot` merc files, `merc.reviveReserve*` knobs, docs/ab-merc.md).

## 2. What each should be under "same system, own variables"

| Area | Should be | Today |
|---|---|---|
| Chicken, drink, crowd, engage, potion floors, portal versus leave, zone dial | knob rows in the overlay (ADR 0035 item 2) | present (section 1 table); also missing rows below |
| Drink lines `combat.drinkLifePct` 55, `drinkRejuvPct` 35, `packDrinkPct`, `potionEmergencyPct` 30 | overlay rows: drink earlier, rejuv earlier (U, nothing proposed in the design note) | no hardcore row |
| `combat.curseRetreatPct`, `combat.kiteLifePct`, `resource.fleeLifePct`, `resource.engageLifePct` | overlay rows (flee and engage lines are the same family as `minEngageLifePct`) | no row |
| Boss rows 3, 4 and 9 of the design note (chicken 25, retreat +15, pull minimums) | `modes.hardcore` on each encounter row | mechanism, no values, not wired |
| Boss script literals `ChickenPct 12`, `EscapePct 30`, `DrinkPct 50` in `internal/boss/act1.go` to `act5.go` | data first (card bossliterals), then a hardcore row | U whether bossliterals merged; check before sizing |
| Play-time cap | a value per mode only if the owner wants one; a hardcore hero that parks in town at the cap is safe, so softcore's value is probably right (U, owner call) | single value |
| Unlock weight | `hardcore_weight` 2 (owner 2026-12-09) | done |

## 3. Gaps: what a hardcore hero needs that is missing

1. **Values are unmeasured.** All 12 rows are S. The hcarena card (TASK-21700, in Verify) built the arena row; no A/A or treatment cell has run (U). ADR 0036 and the 2026-12-08 decision say hardcore is the likely first row where the old rules die, so it is also where `combat.dangerScore` could finally be judged (docs/decisions.md 2026-12-08).
2. **Boss and class mode rows are empty and unwired.** `ForMode` exists but the boss and combat callers read the plain rows (docs/modevars.md, V). Until wired, boss chicken lines stay softcore in hardcore: the highest-risk fights are the ones not covered.
3. **No no-risk route rule.** Routes are assigned by the player under the usual chores and the play cap (ADR 0036 item 4: any reachable place may be a route). For hardcore the same system needs variables, not a second system: a readiness margin per route (`bot.zoneDial` is the only dial, set to 0 for hardcore), and an area danger floor (immunities, curses, fire-enchanted or similar packs) that the quest board and route picker compare against the hero's resists. No such data or variable exists (U; not searched beyond the files above). Open: does the owner want a hard refuse or only the dial?
4. **Mercenary rules.** Merc code reads softcore knobs (`merc.reviveReserve*`). In hardcore the merc is still a survival tool (aura, damage soak) and its death costs gold only; the missing variables are whether to revive before a boss, hire a better merc earlier, and merc potion feeding (U, SME question).
5. **Death = hero retired, in the app and ledger.** Today: charsel marks `died`, refuses switch (`dead_hardcore`), `deathlog` writes "hero lost". Missing (V that none exists, from section 1): a permanent-death signal into `HallFacts.Permanent`, the Hall row and legacy outcome, the account feat ledger rule (`account-feats.jsonl`: feats the hero earned before death still count, doc says a deleted hero still counts; hardcore weight on a dead hero is U), what the watch screen and the return screen say, the archive of the save (the d2s stays as a corpse-less record, U), and the create flow once `HardcoreBuilt` flips (confirm by typing the hero's name per F12, and a Pact flag that says what is lost).
6. **Away and idle play.** `pact/away` has the second-consent Hardcore stub; the away life floor and safe minutes are not mode-keyed (U). A hardcore hero left alone is the case ADR 0036's play cap exists for.
7. **Judging.** `legit` H2 treats hardcore as unsupported; fine until a hardcore hero is created in the app.
8. **Leave-game versus portal.** `bot.portalLifePct` 30 makes the guard leave the game more often; in hardcore a left game must not strand the hero outside town (U; check the rejoin path on the d2d backend).

## 4. Card proposal (sizes in agent-hours, S; ids by the coordinator, none created)

| Card | What | Owns (proposed) | Size | Needs |
|---|---|---|---|---|
| hcwire | wire `Encounter.ForMode` and `SafetyRule.ForMode` into the boss and combat callers with the resolved mode, test on two classes | `internal/boss`, `internal/combat` | 3 | none |
| hcrows0 | extend the overlay file with drink, curse, kite, flee and engage rows (S) and the boss rows 3, 4, 9 of the design note | `data/modevars/`, `internal/boss/encounters.json` | 2 | hcwire, bossliterals state |
| hcmeasure | A/A cell then treatment cell for rows 1 to 3 and 8 (design note 6), one night window each | probe doc, seeds | 3 plus 2 windows | hcarena merged, worker host |
| hcdeath | permanent-death signal to Hall and ledger, `HallFacts.Permanent`, charsel and watch wording, feat rule for a dead hardcore hero | `internal/currency`, `internal/charsel`, `internal/watch` | 4 | owner ruling on feats of a dead hero |
| hcroute | area danger floor variable and dial row for hardcore, quest board and route picker read it | `internal/questboard`, data | 4 | owner ruling (hard refuse or dial) |
| hcmerc | merc revive and heal rows per mode | `internal/bot` merc knobs, overlay | 2 | SME advice |
| hcflip | flip `HardcoreBuilt`, create flow with typed-name confirm, pact stub activation, legit row | `internal/charsel`, `internal/pact` | 3 | T4 acceptance and all of the above |

Order: hcwire, hcrows0, hcmeasure, then hcdeath, hcroute, hcmerc in parallel, hcflip last (docs/decisions.md: hardcore stays unbuilt until T4).
