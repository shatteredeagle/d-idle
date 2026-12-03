# Boss fight review: Andariel, Paladin and Sorceress, bot versus a veteran Normal player (2026-12-03)

> status: review, docs only, nothing applied. Card fableboss (TASK-1528). Read at `origin/main` 4df5b675a. No game was run and no lab log was opened for this review; the Paladin row `loadout.paladin-act1-andariel` that was running at the time is not read here and its result should be laid over section 4 when it lands.

Tags. CONFIRMED = I traced it in the code at the file named. PLAUSIBLE = follows from the code but the outcome depends on game behaviour nobody measured. V = read in the repo (file named). S = a repo doc citing a source. EXP = veteran play knowledge, mine, not measured. U = unverified or from memory. I = my arithmetic from V numbers. Classic 1.14d, Normal.

## 1. Short answer

The bot has never fought Andariel with a realistic hero. The only kill on record is a lab drill with a clvl 30, 2000-life stand-in and a rare broad sword (V `docs/probes/quest-drill-matrix-2026-11-23.md` note 35: mechanics only); the try-anyway attempts of 2026-11-24 reached the lair and died at the door crowd ("18 hostiles, dead in 11 s", V comment in `internal/bot/tripreturn.go`); `docs/capabilities.md` lists Andariel as not verified.

The fight code is two layers that were never tuned together: a per-boss script (`internal/boss/act1.go` `andariel()`, run by `internal/boss/run.go`) and, underneath, the ordinary fighter (`combat.Fighter.Kill` in 3 s slices, `cmd/d2bot/boss.go` `Attack`). The fighter's own survival lines win almost every time, and they are field lines: leave the game at 25 percent life. Against a boss that takes a fifth of the life bar per hit this turns a fight a veteran wins with one town-portal round trip into a save-and-exit loop that resets the boss each time.

A veteran's Andariel in Normal, either class (EXP): arrive with a full belt and full life, clear the antechamber, open a town portal before the pull, drink an antidote, let the mercenary take her first look, hit her without walking around, step into the portal at about 40 percent, heal at Akara for free, refill, walk back out to a boss that kept her damage. The bot does none of the portal part and cannot express the per-class part as data.

Ranked gaps: section 3. What must change for a data-first boss tactic: section 6. Test plan: section 7.

## 2. What the bot does today (code trace)

| Step | Behaviour | Where (V) |
|---|---|---|
| Gate | Level floor per class row, all classes the same: floor 11 alone, 10 with a living merc, recommended 14 / 13 (warning only); kit 4 healing, a portal, 3 mana for a caster, 2 antidotes (waived under 150 gold); unattended hold `boss.andarielHold` (1) | `internal/plandata/boss_levels.go`, `internal/task/gate.go` `bossGates`, `kitShort`, `antidoteGold`; `internal/env/tuning_boss.go` |
| Kit in town | Supply profile `andariel`: healing 8 (6 on an 8-slot belt), mana 3, portal 1, gold carry 3000; 2 antidotes from two levels under the floor | `internal/supply/profiles.json`, `internal/bot/routeguard.go` `andarielKitOn`, `internal/bot/loop.go` `antidotesWanted` |
| Route | Waypoint Catacombs 2 (35), stairs to 36, 37; refuses under 3 belt potions at the start only; no life check on the way (`RouteMinLifePct` 0) | `andariel()` in `internal/boss/act1.go`; `approach` in `run.go` |
| Door | Sweeps the arrival crowd (radius 30, 90 s) only with 5 or more hostiles and life at 70 percent or better; below 70 percent it skips the sweep and goes to find her | `clearOuter` in `run.go` |
| Find | Boss in the unit list, else the Kolbot hint (22549, 9520), else explore | `locate` |
| Fight, script lines | chicken under 12 percent; portal under 30 percent only with no potion left or under 15; drink under 50; hazards: no-potion under 35, antidote when poisoned and one is in the belt (20 s), step 10 away from a poison missile within 6, clear 5 adds within 12; a non-melee hero walks to one of two side points (14 left or right of her spawn) whenever she is within 10, at most every 1.5 s; one antidote before the first attack when poison resist is under 75 | `fight`, `kite`, hazards in `internal/boss/hazard.go` |
| Fight, fighter lines (inside every 3 s `Attack` slice) | healing potion under 55 percent, 1 s gap, a second same-tier potion only under 30; at or under 25 percent in a fight: rejuvenation if one is in the belt, else leave the game; portal only when hurt with no potion at all, and replaced by drink or leave when the cast is too exposed | `internal/combat/safety.go` `decideBase`, `meleeCastGuard`; defaults in `internal/env/tuning_combat.go` (`combat.chickenPct` (25), `combat.drinkLifePct` (55), `combat.potionEmergencyPct` (30)) |
| Paladin attack | plan `paladin_normal30_v2`, combat profile `paladin`: plain Attack with Might until Zeal at clvl 12; Blessed Hammer band from 23; Prayer replaces Might under 50 percent life with 2 or fewer potions; Holy Fire only in a crowd; melee block backs off 12 subtiles at or under 40 percent | `internal/plandata/build-paladin-normal30-v2.json`, `internal/combat/classdata/profiles.json`, `meleeGuard` in `internal/combat/fight.go` |
| Sorceress attack | default table (the energy plan since 2026-12-02), combat profile `cold`: Charged Bolt only until Ice Bolt at 21; Static Field as an opener on a boss inside its range, 4 casts per fight call; Frost Nova is bought but no profile plays it; Telekinesis is bought at 11 and never used; Teleport at 18 | `internal/plandata/build-sorceress_normal30.json` note, `staticOpener` in `internal/combat/fight.go` |
| Merc | floor is one level lower with a living merc; a dead merc with under 1000 gold adds 2; a hurt merc gets a belt potion; nothing requires her alive at the pull | `internal/task/gate.go` `andarielFloor`, `internal/merc/policy.go` `MercAliveGate`, `internal/combat/mercfield.go` `mercPotion` |
| After a failure | escape by portal goes to chores and back through the portal; a leave or a death starts over from town; 3 deaths or 8 chicken exits in 90 minutes park the quest until a level-up; 4 re-entries in 15 minutes pause the whole bot | `cmd/d2bot/boss.go` `mapBossErr`; `internal/task/executor.go` `strike`, `strikeChicken`; `internal/bot/goal.go` `noteReentry` |

Numbers the fight turns on: Andariel is level 12, 1024 life, 45.6 average damage per attack (V `docs/probes/andariel-gate-recalibration-2026-11-24.md`, from the install through `danger.Boss`). Paladin life 229 to 271 at clvl 16 to 19 (V `docs/research/paladin-pace-diagnosis-2026-12-02.md`), about 200 at clvl 10 to 11 (V recalibration doc). Sorceress on the energy plan: 164 life and 109 mana at clvl 16, 175 to 197 life at clvl 18 to 20 (V `docs/probes/sorceress-seed13-2026-12-02.md`, `sorceress-quests-proof-2026-12-02.md`). The Act 1 shop sells Minor potions only (V `docs/research/paladin-pace-diagnosis-2026-12-02.md`); a Minor Healing gives 30 life spread over several seconds (EXP, class multiplier U), and a second one adds time, not rate (V knob text of `combat.potionEmergencyPct`).

## 3. Ranked gaps

### Important

**G1. The fighter's 25 percent leave-game line overrides every boss threshold. CONFIRMED (code), outcome PLAUSIBLE.**
The script's 12 / 15 / 30 percent lines are only read between `Attack` slices; inside a slice `Fighter.Safety` runs every 60 ms tick with the field tuning, and at or under 25 percent life in a fight with no rejuvenation in the belt it returns `Chicken` (a healing potion is not even tried at that line). One Andariel hit is 17 to 23 percent of a 200 to 270 life Paladin and 23 to 28 percent of a 164 to 197 life Sorceress (I). From the 55 percent drink line two hits land under 25 inside one potion gap. Leaving the game makes a new game: Andariel at full life, the lair restocked, the walk from Catacombs 2 (or five levels when that waypoint is missing, V comment in `internal/bot/earlyexit.go`) done again.
Veteran: never save-and-exits against a Normal act boss; the portal is the exit because it keeps her damage.
Recommendation: a per-encounter survival row (section 6) applied for the duration of the boss run, the way `unpinned` in `cmd/d2bot/boss.go` already swaps two tuning values around a slice: drink line up, portal-out line above the leave line, leave line as the last resort only when the portal is blocked.

**G2. No town portal before the pull, and the escape portal is cast in her face. CONFIRMED.**
`escape` calls `ToTown` at the moment life is low; `meleeCastGuard` then turns a too-exposed cast into a drink or a leave. There is no step that opens a portal at the door, and `RetreatPct` / `MaxRetreats` (the walk-back-and-drink rule Blood Raven uses) are 0 on the Andariel script.
Veteran: portal open in the cleared antechamber before she is touched, fight within a few steps of it.
Recommendation: script fields `PrePortal` (open one at `State.Arrival` after the outer clear, reuse it for every retreat) and a retreat target of "portal" instead of "arrival point". Both are generic runner behaviour keyed by data.

**G3. The antidotes are bought and never drunk. CONFIRMED for the mismatch, PLAUSIBLE for the pack landing.**
The gate counts antidotes in belt and pack (`internal/bot/goal.go` `antidotes`); the fight counts and drinks belt only (`boss.View.Antidotes` in `cmd/d2bot/boss.go`, `Fighter.Antidote`). The belt planner knows healing, mana and rejuvenation columns; an antidote is "Other" (`internal/town/belt/belt.go`), nothing moves one into the belt, and the pack-drink fallback covers healing and rejuvenation only (`drinkMode` in `internal/combat/fighter.go`). With all four columns planned, a bought antidote can only sit in the pack (U how the engine places the purchase), so `PreAntidoteBelow` and the `poisoned` hazard see zero. Supporting sign: seed 13 of the quests-long Paladin bought 2 antidotes in the whole run (V `paladin-act2-diagnosis-2026-12-02.md` on branch agent/palandy), which is the first purchase never consumed. The comment on `andarielNodes` in `internal/task/act1.go` ("poison in Normal is handled by Fighter") is false: `hardTick` drinks antidotes in Hell only (`internal/resource/hell.go` `AntidoteNeeded`). The supply file says so itself: "Not applied (need behavior code): antidote and thawing lines" (V `internal/supply/profiles.json` comment).
Veteran: one antidote at the door, one more each time the green bar comes back and life is under about 60 percent; three or four carried.
Recommendation: let the pack drink take a potion kind (antidote included), and make the antidote count and "drink before the pull" a line of the supply profile row instead of the literals 2 in `gate.go` and `loop.go`.

**G4. Sorceress: the script's walk-kite can starve the attack. CONFIRMED (code), PLAUSIBLE (outcome).**
In `fight`, a non-melee hero kites whenever the boss is within 10 and 1.5 s have passed since the last kite; `lastKite` is stamped before the walk, and a walk to a side point 14 to 28 subtiles away takes longer than 1.5 s, so if she is still within 10 on return the next loop kites again. The script kite has no step cap (the fighter's own kite has, after the dead end recorded in `docs/digest/combat.md`: "kiting every target separately burned the budget"). Andariel follows and has a ranged poison spray (EXP; her speed against a running hero is U). The side points are Kolbot's dance for a Teleport character (S comment in `act1.go`); `StandPoint.NeedsTeleport` exists and is false here; the plan buys Teleport at 18 and the floor is 10 or 11. Likely result: minutes of walking between two points with no cast, ending in the 12 minute timeout or in G1.
Veteran without Teleport: does not run from her. Stands behind the mercenary, casts, takes the portal when hurt.
Recommendation: `Kite` only when the stand point `NeedsTeleport` and the hero can teleport; otherwise no script kite (the row says `kite: none`). Add a step cap to the script kite in any case.

**G5. Sorceress damage plan against her does not exist. CONFIRMED (data), numbers I/U.**
At the floor the only attack is Charged Bolt. Static Field fires only inside `staticRange(level)`, which is 3 subtiles at skill level 1 (`internal/combat/skills.go`; the test comment in `internal/boss/andariel_floor_test.go` says 5: the two disagree), that is, in her melee reach, while the script tries to keep 10 away. When she does close in, the opener counter restarts with every 3 s slice (the per-target track lives in one `Kill` call), so the Sorceress casts Static Field and nothing else until 25 percent (`combat.staticFloorNorm` (25); Normal has no floor in the game, EXP). Andariel is believed to resist lightning by half and to be weak to fire (U from memory; read it from the install, `combat.Target.Res` already carries it), which halves both skills the table owns.
Arithmetic (I, on U inputs): 1024 life against Charged Bolt at level 8 to 10 with half resisted is on the order of 50 casts and 350 to 400 mana, three to four full pools of the energy plan, over 35 s or more of uninterrupted casting; she kills a 120 to 165 life Sorceress in three to four hits. The energy plan helps the mana side and costs about 37 life (V seed 13 doc), which is most of one hit.
What the energy build can survive: at the floor, nothing without a living mercenary holding her; realistic from clvl 16 with 6 or more mana potions and the merc alive, which is also the repo's own SME row (V `docs/sme/class-sorceress.md`: clvl 16 to 18, life 160 or more, mana pool 75 or 6 mana potions).
Recommendation: the per-class level row in `boss_levels.go` is a user decision (2026-11-24, same for every class); I do not propose moving it. Add a readiness line that is not a level: minimum life points and "merc alive" for a profile whose encounter row says `needsTank` (section 6), and put the Static Field opener (casts, range, floor, "only while a tank holds the target") in the Sorceress profile rows, which also removes build-flexibility-audit items 7, 8 and 15.

**G6. Paladin: backs away from a boss that follows. CONFIRMED (code), PLAUSIBLE (cost).**
`meleeGuard` walks 12 subtiles away at or under 40 percent life (profile `melee.retreatLifePct` 40) from any hostile within 8, up to 6 times per 10 s. It does not ask whether the monster follows (`runnerClose` is used by the caster kite, not here, and Andariel's AI is not in `runnerAIs` anyway), and the boss adapter's `unpinned` wrapper only switches off `KiteEnabled` and `DodgeRadius`, which `meleeGuard` does not read. Every back-off is a lost swing and a hit in the back. The Prayer rule (under 50 percent life with 2 or fewer potions) then swaps Might out in the last third of the fight, when damage decides it.
Veteran: stands and swings with Might on, drinks, leaves by portal.
Second Paladin issue, not combat code: the proof runs wear the starting Short Sword because `resource.gearDecisions` is 0 in those rows (V agent/palandy diagnosis; V recalibration doc: the weapon is the factor 3 in `k_hero`). Kill time against 1024 life is set by the weapon far more than by any threshold here.
Recommendation: encounter row `meleeBackoff: false` and `auraHold: true` for a boss; run the Andariel row with `resource.gearDecisions` 1.

**G7. A hurt hero skips the door sweep and walks on to the boss. CONFIRMED.**
`clearOuter` returns without sweeping below `MinLifePct` 70 with the note "a hurt hero walks on to the retreat rules", but this script has no retreat rules, the route has no life check and the potion floor is only checked in town. So the worst arrival (hurt, crowd at the door) goes straight to `locate`, with the crowd behind it. This is the shape of the live death of 2026-11-24.
Veteran: never opens that door below full life and a full belt; portal out and come back.
Recommendation: `OuterClear` gets a `BelowLife` action (drink to the line, else portal to town and return); `RouteMinLifePct` 50 and an arena potion floor on the Andariel row.

**G8. Nothing makes the mercenary part of the fight. CONFIRMED.**
The merc only moves the level floor by one. The Rogue was dead on 13 to 55 percent of zone entries in the Paladin quest seeds, with 22 to 67 "revive skipped (revive cap)" lines (V `docs/probes/paladin-quests-proof-2026-12-02.md`), and on two thirds to three quarters of entries for the Sorceress (V `sorceress-quests-proof-2026-12-02.md`). The boss kit carries 3000 gold but no rule says "revive before the pull". The merc potion verb is U on the fork (V comment in `mercfield.go`).
Veteran: revives before a boss, always; for a Sorceress the merc is the fight.
Recommendation: boss gate line `merc: revive-first` (a chore inserted like the kit trip; the revive cap does not apply inside the boss purse), and `needsTank` profiles refuse the pull with a dead merc.

**G9. Retry policy repeats a lost fight. CONFIRMED (caps), PLAUSIBLE (loop).**
Eight chicken exits per 90 minutes are allowed before the quest parks, each a full reset (G1), and the 4-in-15-minutes re-entry pause can stop the whole bot first and needs a person to resume. Blood Raven has the better rule already: `boss.brMaxRetreats` (2), then wait for levels.
Recommendation: per-boss `maxResets` (2) in the boss row: the second leave-game exit of one clvl parks the quest until the next level.

**G10. A boss tactic cannot be written as data today. CONFIRMED.** See section 6.

### Nits

- N1. Stale numbers in text (CONFIRMED): the knob descriptions in `internal/env/tuning_boss.go` say "Paladin 16, recommended 17" and "Paladin 14, recommended 15" while the row is 11 / 10 and 14 / 13 (these feed the generated `docs/knobs.md`); the header comment of `andarielLevels`; `progression-normal.json` area 37 purpose ("default 17 without a merc, 15 with"); `andarielNodes` comment "clvl 22"; `docs/boss.md` banner already admits it.
- N2. `power.BossPack` judges her as one melee monster with no poison and no minions, and `internal/danger/bosses.json` gives her no mods and 0 minions (CONFIRMED); the board word is therefore optimistic about exactly the two things that kill (poison, door crowd).
- N3. `poisonCloudMissiles` in `cmd/d2bot/boss.go` is a U list that contains `andypoisonbolt`, a missile in flight: the `poison-cloud` hazard would walk the hero 10 subtiles every 1.5 s during a spray (PLAUSIBLE), more walking on top of G4 and G6.
- N4. Supply `tierFloor` 2 on the Andariel healing line cannot be met from the Act 1 shop; harmless while nothing reads it, a deadlock when something does (the stale-pack hold already did this once, V comment in `earlyexit.go`).
- N5. The antidote requirement is waived under 150 gold; with the 3000 boss purse this only matters for a broke hero, who should not be at her door.
- N6. Telekinesis: bought at 11, no profile uses it. The veteran use in this fight is entering the town portal from range (EXP). Low value until G2 exists.
- N7. Lightning-enchanted and immunity concerns: Andariel has no random mods (V `bosses.json`); Normal Catacombs immunities are U and I found no cold or lightning immune recorded for areas 34 to 37 in the docs I read. Random lightning-enchanted uniques on Catacombs 3 and 4 are a route risk for a 120 to 165 life Sorceress; the fighter's avoid rule covers champion groups at low level and the Hell affix list only (V `internal/combat/target.go`), not a Normal lightning-enchanted unique. Not traced further.
- N8. "Teleport-less approach": the route is three plain stair hops and needs no Teleport; the open issue is the missing Catacombs 2 or Jail waypoint on some seeds (V pace diagnosis: seed 12 never activated 32 or 35), which is a navigation card, not a fight card.

## 4. Scenarios

1. **Paladin, clvl 16, 250 life, Short Sword, 3 Minor Healing in a 4-slot belt, Rogue dead (revive capped).** Arrives in Catacombs 4 at 60 percent after two levels. Door crowd of 8: sweep skipped (under 70). Finds her. Antidotes are in the pack: no pre-drink. First spray and hit: 45 percent, drinks a Minor. Second hit: 27 percent. Third: under 25, no rejuvenation: leaves the game. New game, full walk, same result; parks after 8 exits or pauses after 4 quick ones. Veteran with the same hero: portal at the door, sweep from the stairs, antidote, fight to 40 percent, portal, Akara, back; two or three trips kill her even with that sword.
2. **Paladin, clvl 12, 200 life, same kit, Rogue alive.** Zeal 1, Might 6. At 40 percent `meleeGuard` walks away, she follows, hits land during the walk, 25 percent, leave. The Rogue keeps shooting and may die to the spray, which then costs a revive the cap refuses.
3. **Sorceress, energy plan, clvl 11, about 120 life, 95 mana, 2 healing and 2 mana columns.** Passes the floor with a living Rogue. Andariel closes inside 10: kite to the west point; on arrival she is inside 10 again: kite east; no cast for as long as she chases. One spray plus one hit is half the bar. Ends in a leave or a death within a minute, or the 12 minute timeout if she is slow to follow.
4. **Sorceress, clvl 17, 170 life, 115 mana, Rogue alive, antidote drunk (needs G3).** Without the script kite: Rogue draws her, Charged Bolt from behind the Rogue, portal at 45 percent, two refills of mana from the pack. Plausibly a three to five minute kill with one or two town trips. This is the fight the SME row describes and the bot cannot currently run.

## 5. Veteran versus bot, by topic

| Topic | Veteran (EXP unless tagged) | Bot today | Gap |
|---|---|---|---|
| Poison | antidote at the door (resist boost for about 30 s, S `internal/combat/hard.go`), again when poisoned and hurt; poison resist is not gear-fixable at this level | pre-drink and re-drink exist in the script but read the belt only | G3 |
| Her pattern | melee plus a wide poison spray; do not stand at range in the open, do not turn your back; fight at the door of her room with the antechamber clear behind you | stand points relative to her spawn inside her room, door sweep conditional | G4, G7 |
| Minions | the Dark Ones and shamans in the antechamber are the first danger (V live, 16 at the landing) | sweep at 70 percent life or better | G7 |
| Route | Catacombs 2 waypoint, stairs, clear only what blocks | same; no life or potion check before the lair | G7, N8 |
| Life line | potion at about 60 percent, never two hits from dead | 55 percent, then a 25 percent leave | G1 |
| Potion timing | Minor potions do not out-heal her; the portal is the heal | drinks Minors until the leave line | G1, G2 |
| Merc | alive at the pull; Rogue as a second damage source and distraction | optional | G8 |
| Retreat or push | push while a potion and the portal are both available; retreat at 40 percent through the portal; never by save-and-exit | retreat on foot (Paladin) or by walking in circles (Sorceress); exit by leaving the game | G1, G2, G4, G6 |
| Death loop | one death means a level or a better weapon before the next try | 3 deaths or 8 exits per 90 minutes | G9 |

## 6. Can the existing data express a boss tactic? No. What must change

Today (CONFIRMED):
- Boss scripts are Go constructors with boss literals: `andariel()`, `ClassAndariel`, the hint coordinate, hazards built by Go functions with closures. `run.go` `floor` tests `r.s.Name == NameAndariel`; `Opts.AndarielMinLevel` is a boss-named field; the antidote stock 2 is a literal in two packages.
- The combat profile (`bands`, `aura`, `moves`, `melee`, `stance`, `presses`, `aims`, `buffs`) has no notion of what is being fought. The only bridge from build to boss script is one boolean, `View.Melee`.
- The Static Field opener is a skill-name literal with a boss-name substring test (`"bloodraven"`), already listed in `docs/research/build-flexibility-audit.md` items 7, 8 and 15.

Proposed shape, data first, no class or boss name in Go:

1. **Boss rows as data** (`internal/boss/scripts.json`, loaded into `Script`): match, route, anchor, stand points, thresholds, kit, and hazards as `{kind, params}` resolved by a registry of the five existing detectors. The Go constructors stay until a golden test shows the loaded rows equal them, then go. `MinLevel` reads the gate table by the row's gate key, which removes the name test.
2. **Encounter block on the boss row** (boss-side facts): `burstPctOfLife` or the damage number from `danger.Boss`, `poison: true`, `follows: true`, `prePortal: true`, `doorSweep: {radius, belowLife: "town"}`, `maxResets`, `antidotes: {carry, preDrink}`.
3. **Encounter block on the combat profile** (build-side behaviour), keyed by encounter kind `boss`, not by boss name:
   `"encounters": {"boss": {"kite": "none|step|teleport", "meleeBackoff": false, "auraHold": true, "needsTank": true, "openers": [{"skill": "...", "maxCasts": 4, "untilTargetLifePct": 25, "onlyWhileTanked": true}], "survival": {"drinkLifePct": 65, "portalOutPct": 40, "leavePct": 12}}}`
   The runner merges 2 and 3 into the tuning for the run. A profile without the block gets today's behaviour and one log line naming the profile, never another class's row.
4. **Supply row carries antidotes** (count, where: belt column or pack drink), replacing the two literals.

Build-specific parts and where their data would live: the Paladin's "stand and hold the aura" and the Sorceress's "needs a tank, no walk-kite, Static opener" are profile rows in `internal/combat/classdata/profiles.json`; poison, door crowd and portal are boss rows. Tests go against two builds (the default Sorceress and the Paladin profile), as AGENTS.md asks.

Go changes this needs (not data): the loader and registry; `Fighter` reading a per-run survival override; pack drink by kind; `PrePortal` and portal retreat in the runner; a step cap on the script kite. Roughly one card each for G1+G2, G3, G4, and the loader.

## 7. Test plan

Offline first (per package, `-p 1`):

1. `internal/boss`, fake world (`fake_test.go` pattern): a boss that follows at a given speed. Assert for a non-melee and a melee view that `Attack` is called at least N times per virtual minute and that kite steps are bounded (catches G4; fails today for the non-melee view, PLAUSIBLE).
2. `internal/boss`: view with antidotes in the pack only: expect a pre-drink call (fails today, G3). View at 60 percent life with 6 hostiles at the door: expect drink or town, not `locate` (fails today, G7).
3. `internal/combat` `Decide` table for a boss encounter row, two builds: at 38 percent with a portal and fewer adjacent than the cast guard: `TownPortal`; at 20 percent with a healing potion and no portal: `DrinkLife`, not `Chicken`. With no row: today's answers unchanged.
4. Duel sim (extend `internal/resource/sim.go` or add next to `internal/power` `BossWord`): hero life, potion rate and count, portal round trip, merc on or off, against boss damage per hit, hit interval and a poison rate. Output survive time against kill time for the Paladin row and the Sorceress row at clvl 11, 14, 17 as a fixture like `docs/probes/andariel-decisions-2026-11-24.json`. It replaces "one melee monster" in N2 and gives G5 a number instead of my arithmetic. Inputs still U (her hit interval, poison rate, resists) are read from the install, like the floors report test.
5. Golden test: loaded `scripts.json` rows equal the Go constructors.
6. Text fixes of N1 need no test beyond `tools/ci/check.sh` (knobs doc regeneration).

Lab, after the offline set, hidden slot, zero writes, night window:

7. Re-run `loadout.paladin-act1-andariel` with added asserts: at least one `potion kind=antidote` line in area 37; no `chicken` in the `boss run` phases while a portal source exists; at most 2 `boss run` lines with `killed=false` per clvl. Add `resource.gearDecisions` 1 on a sibling row.
8. A stand-in drill at clvl 14 with plan-class gear for both classes (CHEATED, mechanics only, never evidence for a floor): measures her hit interval, poison rate and whether the Rogue holds her, which fills the sim inputs.

## 8. Open questions for the coordinator

- The running Paladin row: if it shows a kill, the order of G1 to G9 should be re-read against its `boss run` phases before any card is cut; this review predicts leave-game exits and unused antidotes, and that prediction is cheap to check in its log.
- G5 touches a user decision (one level row for every class). The proposal avoids the number, but a readiness line that holds a Sorceress with a dead merc is a behaviour change the user should see.
