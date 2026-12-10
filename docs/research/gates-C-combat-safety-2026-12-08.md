# Gate register C: combat, safety, retreat, chicken, potions, danger, death (2026-12-08)

> status: inventory, docs only (card TASK-20503, `gatesC`). User directive 2026-12-08: re-evaluate every progression gate against prior art and trust the prior art (SoloLeveling, SoloPlay) until a measured failure in OUR lab under their rule proves it false. This is Register C of four (A roads/campaign/leveler, B bosses/areas/kits/plan, D town/economy/gear/respec/allocation). No code, no live game. The column "prior-art equivalent" is empty on purpose: other agents fill it from the deep SoloLeveling and SoloPlay read. Verdicts are first guesses.

Tags: V = read from code or logs I opened this run (path or command named), S = secondary (a doc of ours that cites a source I did not re-open), U = guess or unknown. Target classic 1.14d; nothing here is D2R.

## Summary

- About 65 rows in 14 sections. Almost every number in the fight ladder is a hand-set knob from the first public snapshot (2026-10-30, squashed history: `git log -S` stops at `b030e4fbf`, so blame cannot date them). Their stated origin is a planning doc or an SME comparison, not a measurement. Only a handful have a lab measurement behind them (C12 staged potion order, C18 and C31 portal cast guards, C54 gear gate, C60 and C61 spiral and repeat-site shapes, C63 idle break; the Barbarian `safety` block C17 is a U-tagged SME lever whose A/B was inside noise).
- The one A/B on a drink line (`boss.drinkPct` 50/70/80, 8 seeds a cell, 2026-12-05) found no arm better than the A/A spread (V `docs/probes/drink-thresholds-2026-12-05.md` section 3). That is evidence that the Normal drink line is not the binding gate; it is not evidence that 55 beats the prior-art value.
- Earned-run evidence (V, counted from the M4 copies, section 13): over 8 Paladin runs (2620-2627, label Earned, 0 deaths) the field ladder fired chicken 6 to 30 times, crowd-step 19 to 47, with no death and no area ban. Over 4 Sorceress logs (2720 twice, 2721, 2722, label Unverified) chicken fired 38 to 50 times a log and the 2722 log has 6 deaths, 34 `area banned` lines and 15 repeat-site lines.
- The costliest gate I found in this scope that is not a safety line: the caster road guard `minMaxLife` 100 (admission) stalled Sorceress 2722 for about 1800 game minutes (V `docs/probes/sorc-b-slow-2026-12-08.md`). That is a measured failure of a gate in our lab (a stall), so it already meets the "proven false" bar for that value; it belongs to Register A/B, flagged here as C70.
- Hardcore overlay `data/modevars/hardcore.json` (12 knobs) is all S/inferred, none measured (section 11). Default (softcore) values must follow prior art; the hardcore file is already the right shape.
- No row has been proven false by a death, stall or missed kill in our lab under a prior-art value, because no prior-art value has been run against ours. That is the experiment gap, not a verdict.

## How to read the rows

Columns: id; where (file:line or data key; knob keys are `docs/knobs.md` rows, defaults copied for orientation only, that table owns them); value; what it blocks or triggers and what the bot does; origin; evidence it fired; verdict; test that would prove it false. Prior-art column omitted per the brief (empty). Verdict: KEEP, REMOVE, REPLACE (swap value or rule for the prior-art one), UNKNOWN.

A "prove false" test in this register means an arena or earned cell with the prior-art value in one arm and ours in the other, 8 seeds, deaths per seed and chickens per kill as metrics, A/A first (pattern: `docs/probes/arena-gates-2026-12-04.md`, `docs/probes/drink-thresholds-2026-12-05.md`). Short form below: "A/B n=8 deaths+chicken".

## 1. Survival ladder: drink and chicken (internal/combat/safety.go `decideBase`)

| id | where | value | what it does | origin | evidence it fired | verdict | test |
|---|---|---|---|---|---|---|---|
| C01 | `combat.chickenPct` (`internal/env/tuning_combat.go:138`; read `safety.go` decideBase) | 25, range 15..45 | life at or below: drink rejuvenation if ready, else leave the game (Save and Exit); a healing potion is not tried out of fear it is too slow, except out of a fight or staged boss | S: `docs/plan/data/potions-belt.json` `chicken_below_pct` 25; SME compares to Kolbot 30 (`docs/sme/play-safety.md` s8, S) | Paladin 6 to 30 chicken exits per run, Sorceress 38 to 50 (section 13, V) | REPLACE candidate (prior-art value higher; ours is lower than the S-quoted Kolbot 30) | A/B n=8 deaths+chicken, chicken 25 vs prior-art value, Normal arena and one earned cell |
| C02 | `combat.chickenHellPct` (same file) | 30, 20..50 | same, Hell | S: potions-belt.json `hell_chicken_below_pct` 30 | none (Normal only runs) | UNKNOWN | needs a Hell cell; not testable until Hell is reachable |
| C03 | `internal/resource/hell.go:9` `hellChickenFloor` | 25 (literal) | never chicken below 25 percent life in Hell | S: docs/difficulty.md item 24 (cited by the comment) | none | UNKNOWN | Hell cell only; literal should become data |
| C04 | `combat.drinkLifePct` (`tuning_combat.go:132`) | 55, 35..80 | life below: healing potion; with no potion open a town portal; quiet and short of potions: town portal | S: potions-belt.json; SME says Kolbot drinks at 75 (play-safety s8) | `guard: reflex drank healing` 101 to 301 per run (V counts) | REPLACE candidate (SME already notes a late drink is the likelier death, U) | A/B n=8 drink 55 vs prior-art; the existing `boss.drinkPct` A/B had no clear winner for the boss row |
| C05 | `combat.drinkRejuvPct` | 35, 20..60 | rejuvenation below; best tier | same origin | 9 `drank rejuvenation` (clearing) in Paladin 2620 | UNKNOWN | same cell |
| C06 | `combat.drinkRejuvBossPct` | 50, 0..70 | danger 1+ (champion, unique, boss): rejuv line | S: SME advice tagged EXP in the knob text | not counted | UNKNOWN | cell with champions |
| C07 | `combat.championEarlyPct` | 10 pp, 0..25 | adds to the heal and rejuv lines while champions are in range, Normal, below clvl 15 | U: card `champ` (commit bbd1304a3, 2026-10-31), reasoning "champions have about 3x life" | not counted | UNKNOWN | champion pack seed, with and without |
| C08 | `combat.packDrinkPct` | 55, 0..80 | belt empty: drink from the pack (panel open, ~1 s) below this | V: card beltfix (`docs/beltfix.md`), fixes a measured pack-drink gap | `potion pack` lines not counted | KEEP (mechanical, covers an empty belt) | n/a |
| C09 | `combat.potionGapMs`, `potionEmergencyPct` (30), `rejuvGapMs` | 1000, 30, 300 | minimum time between potions; below 30 percent a second same-tier healing potion is allowed | S: game potion cooldown (Kolbot 1 s, 0.3 s rejuv, cited in death-avoidance-prior-art s2) | n/a | KEEP (mirrors the game rule) | n/a |
| C10 | `potion: not drinking because chose chicken first` (log, `safety.go` ordering) | n/a | at or below chicken, no potion tried if not staged and in a fight | V code | 4 to 40 chicken-first lines vs 4 to 51 chicken exits: the two counts track each other (section 13) | UNKNOWN | trace one with potions in belt: pair `chicken` with belt contents |
| C11 | `combat.drinkManaPct` | 25 | mana potion below | S | `skip code=mp` loot lines 1311 over three runs (that is the loot filter, not the drink) | UNKNOWN | n/a |
| C12 | staged boss: potion before chicken (`safety.go` `in.Staged`) | rule | a ready potion first while the staging portal is open | V: card bossbehaviour, clips 2026-12-04 "chose chicken first with 4 potions in the belt" then died | Paladin boss runs | KEEP (measured failure of the chicken-first order) | n/a |

## 2. Crowd and far-crowd (internal/combat/crowd.go)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C15 | `combat.crowdN` | 8 (0=off) | hostiles within 8 subtiles make a crowd; below it only drink and chicken apply | V: SME decision EXP after Soaky died three times with 22 near (crowd.go header, `docs/combat.md`) | `crowd: stepping away` 19 to 99 per run | KEEP value, UNKNOWN threshold | A/B crowdN 8 vs prior-art; the Barbarian block (C17) already tried 4 |
| C16 | `combat.crowdPortalPct`, `crowdDrinkPct`, `crowdFarPct` | 70, 65, 55 | crowd: portal at or below 70 (if cast not blocked), drink below 65, far-crowd leave at 55 | S: SME, the portal line chosen above the drink line (U) | portal cast refused 0 to 23 per run; crowd-retreat-first 0 to 56 | UNKNOWN | A/B n=8 on a crowd cell; hardcore row S is 80/70 |
| C17 | `profiles.json` `safety` block, Barbarian x4 profiles (`internal/combat/safetyrule.go`) | crowdN 4, crowdPortalPct 45 | portal first for melee crowds below the global 8 | U: card barbsme (SME review, 19 of 23 chickens at 16 to 28 percent, no portal tried) | arena A/B n 6 to 10: no clear win, chickens 14 vs 15 and 19 (V `docs/probes/barbarian-levers-2026-12-06.md`) | UNKNOWN (was a U lever, no measured gain); keep until A/A shows harm | n=16 per arm, A/A first; the doc itself says noise swamps n 6 |
| C18 | `combat.crowdAdjacent` and `resource.CastAdjacentMax` | 8 subtiles, 3 | three or more adjacent make a portal cast a non-escape (drink else leave) | V: docs/fixcrowd.md and card fixportalmelee, soak 2 death with the scroll spent (safety.go comment) | portal refused 17 to 23 in Sorceress runs | KEEP (a measured death) | n/a |
| C19 | `combat.crowdAbandonN`, `crowdAbandonQuestN` | 15, 40 | on a travel walk 15 hostiles near: abandon, retreat 20+, open portal; quest chunk the player started: 40 | V: soak deaths at crowds (deathspiral.md); quest value 40 from card playerquests (U) | `crowd: walk abandoned` 0 to 2 per run | KEEP value, UNKNOWN 40 | quest chunk seed with 40 vs 15 |
| C20 | `combat.crowdFailSec`, `crowdStepSec`, `crowdFarN`, `crowdFarRadius` | 5, 3, 5, 14 | retreat step cut off, cooldown after fail, far-crowd counts | U: tuned in cards fixcrowd and retreatfix by offline tests | not counted | UNKNOWN | combine with C16 |
| C21 | `arrival` rows (`internal/combat/arrival.go`, data: `internal/plandata/admission.json` key `arrival`) | window after area change, crowdN, life | crowd on arrival in a listed area: leave at once | V: card act2temple, Claw Viper Temple stand-in killed 1 s after arrival (lab, CHEATED) | not counted | KEEP | n/a (mechanics) |

## 3. Pre-engage, rest, abort, flee (internal/resource)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C25 | `resource.engageLifePct` | 65, 40..90 | below: fix life (rest, drink, town heal) before a pack | U: ladder T0 parity grids (commit 333245c25), source not stated | `combat resting before the pack` 1 to 2439 per run (Sorceress 2722: 2439) | UNKNOWN; 2722 shows the rest gate firing thousands of times | n=8 with 50 vs 65, metric rests per kill and minutes |
| C26 | `resource.minEngageLifePct` | 40, 25..70 | below: pack not engaged at all (avoid or town) | U | `retreating to rest` 0 to 1707 | UNKNOWN | same cell |
| C27 | `resource.restStartManaPct`, `restMaxSec` (45), `castsPerMonster` | 60, 45, 3 | casters rest until mana 60 percent or the cast budget; rest cap 45 s | U: SME 'veteran play', card resource | 2722: 2439 rests before the pack, 1707 retreat-rests (V) | UNKNOWN (lots of time sunk in Sorceress logs) | caster A/B: rest line 40 vs 60, xp per minute |
| C28 | `resource.fleeLifePct` | 50 | no potion and no portal: break away | U | not counted | UNKNOWN | edge case, synthetic |
| C29 | `resource.retreatBelt` | 0 (off) | in a fight with life under the drink line and at most N potions left, leave instead of drinking | U: card retreatfix; off by default | 0 | UNKNOWN (off) | arena with N=2 |
| C30 | `resource.hpReserve`, `mercDeadPack` | 1, 2 | potion kept for emergencies; leave a fight of 2+ hostiles once the merc is dead | U | merc died 5 to 19 times per run | UNKNOWN | merc-death cell |
| C31 | `bot.portalLifePct`, `portalCastMs`, `portalWalkMs`, `portalHitMs` | 50, 3000, 3000, 700 | expected damage over the cast exposure at or above 50 percent of current life blocks a portal cast; then drink else leave the game | V: card portalguard, soak 2 death; times are generous upper bounds (U, drill R3) | `portal cast refused` 0 to 23 per run | KEEP (measured death); values UNKNOWN | drill R3 timing, then n=8 |

## 4. Kite, curse, dodge, per-skill commit

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C33 | `combat.kiteEnabled`, `kiteLifePct` 60, `kiteDistance` 10, `kiteMaxSteps` 6, `kiteRetreat` 12, `runnerGuard` | knobs | step back from a melee monster below 60 percent life; not when a runner (Zombie, Brute, Blood Hawk) is close | U for numbers; V `runnerAIs` from `docs/research/monster-ai-trace.md` | kites per fight in the `combat fight` line (6270 lines over three runs) | UNKNOWN | kite A/B on a caster, deaths and kill time |
| C34 | `combat.curseRetreatPct` | 60 | under Amplify Damage or Iron Maiden: retreat and drink below 60 | U: docs/difficulty | not counted | UNKNOWN | cursed unique seed |
| C35 | `combat.missileDodge` | 0 (off) | sidestep missiles; threat model decides (`threat.go`) | V: card botthreat; knob off, `threatDodge` graduated 2026-11-29 | n/a | KEEP (off as shipped) | n/a |
| C36 | press / commit rows (`CommitLifePct` in profile data) | per profile | an uninterruptible spin is not started under a life line | U: data | not counted | UNKNOWN | profile rows, per class |
| C37 | `combat.sacrificeMinLifePct`, `sacrificeMinPotions` | 70, 1 | Sacrifice only above 70 percent life and with a potion | U: docs/palprofile | not counted | UNKNOWN | Paladin A/B |

## 5. Per-target danger, skip and avoid (affix.go, rules.go, target.go, death.go)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C40 | `TargetDanger` / `PackDanger` (`affix.go:76`) | levels 0..3; boss/champion 1..2; Mana Burn, Cursed, Fast, Strong, Teleport hard 2; Hell clvl<75 avoid affixes 3 | the pack danger feeds PreEngage `Avoid` and the rest line | S: docs/difficulty.md P1 item 9-15 (Arreat numbers V, thresholds R in the comment) | not counted | UNKNOWN; the SoloPlay `dangerScore` (expected damage over 2 s divided by life above the chicken line) is a different signal; a prior-art idea (death-avoidance idea 3, not adopted) | A/B counts-danger vs damage-danger on a champion cell |
| C41 | `avoidHellLevel` 75, `deadlyLevel`, `deadlyMinions` 5, `minionDangerMin` 3 | literals | Hell below clvl 75: avoid Cursed, Mana Burn, Lightning Enchanted, Spectral Hit | S: docs/difficulty P1 item 15; the comment says "a planning number, not a measurement" | none (Hell not run) | UNKNOWN; hardcode a clvl literal (breaks build rule) | Hell cell; move to data |
| C42 | `avoidWeight` 3.0 and the death-weight table (`death.go:112`) | 3.0 | a monster whose death-history weight is 3 or more is not fought unless the Kill target | U: weights learned from our deaths | none counted | UNKNOWN; this is a gate that grows with our own deaths | trace with one death on a seed |
| C43 | `avoidChampionGroup` (`target.go:145`) `championGroupMin`, `championGroupLevel` | per const | below the level, a group of champions is avoided | U: card champ | not counted | UNKNOWN | champion pack below the level, with and without |
| C44 | `packSkips` (immune packs) | any unique/champion/boss none of our attacks can hurt, or 3+ immune members | skips them before approaching | S: docs/difficulty P1 item 5 | not counted | UNKNOWN; a prior-art skip list is data (death-avoidance s3) | immunity seed per class |
| C45 | monster rules: Finger Mage NoMelee, Megademon6 Skip, Oblivion Knight KillFirst, Unraveler KillFirst, Doll spacing 4 | `monsterRules` in `rules.go` | plan flags on named classes | U (tagged U in the code comments) except megademon6 (V tables, all resists 145) | none | UNKNOWN; names a class id in Go | move to data |
| C46 | affix plan rules: Lightning Enchanted spacing 8 and NoMelee in Hell below 75, Mana Burn reserve 40 and NoMelee in hard, Cursed/Aura/Multishot kill first | `PlanForBuildTarget` | positioning and skill advice | V Arreat numbers, thresholds R | none | UNKNOWN | affix seed per class |

## 6. Hard-difficulty rules (resource/hell.go, combat/hard.go, entrygate.go, levelgap.go)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C48 | `EntryGate` (`entrygate.go`) | floors NM 36/44/50/56/58, Hell 66/72/75/80/82, dungeon 75; margins 2/5/8 | refuse an area below floor; stay easier | S: docs/difficulty.md 2.2 derived from levels.tsv minus a margin (R/U) | none (Normal only) | UNKNOWN; Hell uses the user's "Hell not reached" state | Register A/B owns the difficulty gate; flag only |
| C49 | `LevelGapOK` (`levelgap.go`) | margin 2/5/8; Hell gap 10 refuses | refuse an area with monster level above clvl+margin | R/U | none | UNKNOWN | same |
| C50 | Mana Burn watch (`hard.go`, hell.go `ManaBurnChicken` 15, 2 times) | 15 percent pool twice | leave the game when pool empty twice; 10 min cooldown | R (not measured) | none | UNKNOWN | Hell cell |
| C51 | `hellRejuvPct` 40, `hellLifePct` 60, antidote `MinAntidotes` 2 `AntidoteResist` 25 | literals | Hell drink lines and antidote carry | R | none | UNKNOWN | Hell cell |

## 7. Potion, kit and gear gates that stop a fight or a walk (resource/, bot/)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C53 | `resource.recoveryKitGate`, `kitGateLevel` 8, `kitMinHP` 4, `kitMinMP` 3, `kitTripCap` 2 | knobs | incomplete kit: a recovering character farms only Blood Moor and Cold Plains; trips capped at 2 then `kitgate-skip` | V: G1 attempt 8/11 gold drain and death spirals (deathspiral.md, recovery docs) | `kitgate-trip` 1 to 254 per run (2722: 254, Paladin 1 to 7); `invariant field-entry-no-kit` 0 to 61 | UNKNOWN; 254 trips in 2722 is a lot of wait | n=8 kitMin 4 vs 2 |
| C54 | `resource.gearGateMode` 1, `gearRiskMedium` 3, `gearRiskHigh` 6, `gearDeathsHigh` 4 | graded model | missing weapon or armor, no potions and no gold: first field only; deaths add risk | V: death spiral 2026-10-29 (Soaky naked, died four times at one spot) | not counted | KEEP (a measured spiral), values UNKNOWN | naked-char synthetic |
| C55 | `town.tripMinHPPotions` 2, `bot.resupplyPotions` 2, `combat.townPotionMin` 2, `resource.tripHPMin` 1, `tripBudget` 3 / `tripWindowMin` 10 / `tripGoldFloor` 300 | knobs | a trip when healing potions are low; budget of trips per window; below 300 gold a thin belt no longer sends home | U: SME potion policy; trip budget V from card tripbudget (not opened) | `trip done` lines not counted | UNKNOWN | n=8 2 vs 4 (hardcore row S says 4) |
| C56 | `bot.stalePackHostiles` 4, `stalePackMinutes` 10, `stalePackMinHP` 5 | knobs | after a chicken, portal or crowd exit with 4+ near, that area is closed 10 min (no portal return) unless 5 potions of tier 2 | U: "a guess at the time the kit needs to be rebuilt" (knob text) | not counted | UNKNOWN; knob says guess | stale-pack seed |
| C57 | `resource.minFieldBeltPct` | 0 (off) | leave town only with N percent of the planned potions | U | 0 | KEEP off | n/a |

## 8. Death, ban, spiral and corpse rules (docs/deathspiral.md, internal/bot)

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C60 | `bot.spiralDeaths` 4, `spiralMinutes` 15, `dangerBanMin` 20, `starterBanMin` 3 | knobs | 4 deaths in 15 min in one area (3 if monster level >= clvl+3 or no potions and no gold): area banned 20 min; slow rule 1.5x in an hour | V: G1 attempts 11, 12, 15 (deathspiral.md) for the shape; numbers set by user rule "dying is normal, a few deaths" (SOFTGATE) | 2722: 34 `area banned` lines, 6 deaths | UNKNOWN; SoloPlay has no ban (prior-art column) | n=8 ban off vs on; metric repeat deaths |
| C61 | `bot.repeatSiteBanMin` 30, `repeatSiteWindowMin` 30, `repeatSiteGapSec` 180, `repeatSiteEscalate` 1 (x4, x12, cap 6 h) | knobs | 2 deaths in an area in 30 min, or a death within 180 s of the last: area ban 30 min, growing | V: G1 attempts 11, 12, 15 same border spot (deathspiral.md); user-approved death rule plan-v2 10.2 | 2722: 15 repeat-site lines, 6 deaths (V) | UNKNOWN; the ban is a planning gate that can idle the bot | n=8 with and without |
| C62 | `bot.pauseDeathsPerHour` | 8 | 8 deaths in an hour pauses the bot (asks the user) | U | one `paused after 5 deaths` line in 2722 (V) | UNKNOWN | trace |
| C63 | `bot.areaIdleSec` 60, `navSkipSec` 150 | knobs | after 60 s of all-banned waiting, the bot farms the least bad area anyway | V: soak24 attempt 14 idle in town 18 min on nav faults | `area ban lifted` 9 to 39 | KEEP (fixes a measured idle) | n/a |
| C64 | corpse: `bot.corpseRetries` 3, `corpseReachLvl` 2, `corpseSpotTries` 3, `corpseValueMin` 1000, `corpseMinValue` 50 | knobs | in-field corpse run; skip when area monster level above clvl+2; 3 runs per spot; then reset game | V: card corpseretrieve, Paladin 2601 nine deaths (docs/deathspiral.md); Kolbot-style cap (idea only) | `corpse decision` 1 to 7 per Sorceress run | UNKNOWN | corpse seed; metric gear recovered per death |
| C65 | hardcore: no corpse run, no gold sweep (`death.go`, `goldsweep.go`) | rule | consequence branch kept by ADR 0035 | V: ADR | n/a | KEEP | n/a |
| C66 | `bot.zoneDial` and the quest-board `margin` (zone choice lines) | 1 balanced | readiness margin for zone choice | U | `zone choice: ... margin N.N (need N.N; low N.N)` in every run | UNKNOWN; Register B owns the board | n/a |

## 9. Merc rules

| id | where | value | what it does | origin | evidence | verdict | test |
|---|---|---|---|---|---|---|---|
| C67 | `merc.reviveMaxPerHour` 2, `stopDeathsPerHour` 3, `stopGoldMult` 5, `reviveGoldMult` 1, `reviveReserveLow/High` 0/50 | knobs | revives capped per hour and gated on gold | U: card mercrevive economics (`docs/research/merc-revive-economics-2026-12-02.md`, not opened) | `revive skipped (revive cap)` 25 to 142 per run; merc died 5 to 19 | UNKNOWN; cap fires every run, merc rarely replaced | n=8 cap 2 vs 6 |
| C68 | `merc.potionLifePct` 75, `merc.leaveGapSec` 5 | knobs | give the merc a potion below 75; leave once per 5 s with the merc down in a crowd | S: Kolbot merc heal 75 and one merc trip per 5 s (knob text) | `merc: down in a crowd, leaving` 0 to 19 per run | KEEP (prior-art quoted) | n/a |

## 10. Boss chicken and retreat lines (pointer; Register B owns the rows)

| id | where | value | origin | verdict |
|---|---|---|---|---|
| C69 | `internal/boss/encounters.json` Andariel rows (chicken 10 or 12, retreat 40 to 50, crowd 60 to 65, `pullMinPotions` 6, `pullMinPct` 80) and `scriptlines.json` (chicken 12 for 11 of 12 rows, 0 for one) | data | V: arena sweeps 2026-12-03/04 (`arena-gates`, CHEATED setup, mechanics) | UNKNOWN for the numbers; the Paladin row `onByDefault` is the only measured-on row |

## 11. Hardcore overlay (data/modevars/hardcore.json, 12 knobs)

All rows tag S, source "design note section 5, inferred, UNVERIFIED until a hardcore arena cell measures it": `combat.chickenPct` 45, `chickenHellPct` 50, `crowdPortalPct` 80, `crowdFarPct` 70, `townPotionMin` 4, `town.tripMinHPPotions` 4, `bot.resupplyPotions` 4, `resource.minEngageLifePct` 55, `resource.retreatBelt` 2, `bot.portalLifePct` 30, `boss.brPotions` 6, `bot.zoneDial` 0 (V file read). Boss row hardcore raises and the SoloPlay chicken ratio (45 vs 10 hardcore, 25 vs 10 Ancients) are quoted by the design note from a deep read (S; I did not re-open it). Verdict: KEEP the shape (mode as data key, ADR 0035); values UNKNOWN. Test: the `hcarena` and `hcrows1` cards in the design note (8 seeds per arm, deaths per seed, chickens per kill).

## 12. Cross-register pointers (not scored here)

| id | where | note |
|---|---|---|
| C70 | admission `minMaxLife` 100 for the caster `underground_passage` road (`internal/plandata/admission.json`) | V: stalled Sorceress 2722 for about 1800 game minutes (`docs/probes/sorc-b-slow-2026-12-08.md`). A measured stall: meets the "proven false" bar for the value 100 in our lab. Register A/B decide; mentioned because the guard is life-keyed |
| C71 | `route.monasteryMinLevel` 10, `towerMinLevel` 15, `towerMinLife` 150, `barracksMinLevel` 11, `kitRelaxMin` 30 | road guards keyed on level, life and kit; `route guard: blocked` 23 to 778 lines per run (2722: 778) |
| C72 | `boss.andarielMinLevel*`, `act gate unmet: the board holds the boss back` | 9 to 125 lines per run; Register B |

## 13. What fired in the earned runs (V, counted with `grep -a -c -F` on the M4 copies, `~/.cache/earnedrun/sum/*/level.fresh-andariel-*.bot.log`)

Label from the ledger line: Paladin rows `Earned`, Sorceress rows `Unverified` (V ledger.jsonl; why Unverified is not shown in what I read). `writes_after_start` 0 on all (V ledger).

| run | chicken exit | crowd step | crowd-retreat first | portal cast refused | rest-before-pack | route guard blocked | deaths | repeat-site | merc died | revive cap |
|---|---|---|---|---|---|---|---|---|---|---|
| Pal 2620 | 9 | 47 | 6 | 3 | 5 | 29 | 0 | 0 | 10 | 42 |
| Pal 2621 | 6 | 19 | 9 | 0 | 4 | 23 | 0 | 0 | 6 | 26 |
| Pal 2622 | 9 | 43 | 11 | 2 | 1 | 24 | 0 | 0 | 11 | 51 |
| Pal 2623 | 8 | 34 | 4 | 3 | 13 | 36 | 0 | 0 | 11 | 42 |
| Pal 2624 | 29 | 33 | 41 | 4 | 3 | 39 | 0 | 0 | 11 | 62 |
| Pal 2625 | 30 | 28 | 21 | 10 | 1 | 47 | 0 | 0 | 12 | 91 |
| Pal 2626 | 6 | 22 | 0 | 1 | 2 | 25 | 0 | 0 | 7 | 25 |
| Pal 2627 | 10 | 29 | 8 | 2 | 6 | 37 | 0 | 0 | 13 | 78 |
| Sorc 2720 (a, 1st log) | 38 | 25 | 17 | 17 | 431 | 266 | 0 | 0 | 9 | 54 |
| Sorc 2721 | 48 | 56 | 33 | 23 | 377 | 233 | 1 | 0 | 19 | 142 |
| Sorc 2722 (b) | 38 | 21 | 8 | 15 | 2439 | 778 | 6 | 15 | 5 | 0 |
| Sorc 2720 (rerun log) | 50 | 99 | 56 | 22 | 322 | 290 | 1 | 0 | 19 | 112 |

Reading (S): the 8 Paladin runs stay alive with chicken, crowd and potion lines firing a few dozen times, so 'KEEP as is' has 8 clean Earned runs behind it for the Paladin ladder; a clean run does not show a prior-art value would do as well or better. Chicken counts 29 and 30 (2624, 2625) are higher than the 6 to 10 of the others; the `boss: left the game` count is 0 for 2624 and 6 for 2625, so 2624's are field chickens and 2625's may be boss ones (U: not traced). The Sorceress ladder fires more (38 to 50 chickens) and 3 of 4 logs contain deaths; 2722's cost is rest and route-guard waiting more than fights.

Death lines in the Sorceress logs (V `death diff=` lines): killers Skeleton clvl 6, Dark Ranger clvl 12, Tainted clvl 17 (mlvl 11), Dark One clvl 16/19, Ghoul clvl 19, Andariel clvl 18; all `gap` negative (character above monster level), so the entry-level gap (C49 style) did not predict these deaths: a clvl 19 hero died to mlvl 10-12 monsters (S, from the logged gap field).

## 14. Open questions

1. Why the Sorceress rows carry label Unverified while Paladin is Earned (ledger field `run_label`; the rule is `docs/process/run-labels.md`, not opened). It decides whether the Sorceress numbers can count as evidence at all.
2. The agent a983b8c885abab79c "danger-score fight decisions" output was not found in docs, data or any worktree I looked at; only the scenario name `dangerscore/res/paladin-c14-off` appears (`docs/probes/stalls-2026-12-05.md`) and the SoloPlay `dangerScore` description in `death-avoidance-prior-art-2026-12-07.md` section 3 (V in that doc, not re-opened by me).
3. Chicken exits per kill is not a number the logs give directly; a per-kill rate needs the `combat fight` summary lines (6270 over three runs) joined to the chicken lines. Not done here.
4. Rows C42, C56, C67 cite design docs I did not open (`docs/research/merc-revive-economics-2026-12-02.md`, card tripbudget); their origin tag stays S/U until checked.
5. The design note's claim that SoloPlay chickens at 45 hardcore vs 10 softcore is quoted from `corpse-retrieval-prior-art-2026-12-07.md` (S here). It must come from the deep read before any default moves.
