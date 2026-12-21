# SoloLeveling against our bot, row by row: Barbarian, Act 1 to Andariel (2026-12-21)

> status: current (card slrow-barbarian, owner order 2026-12-21: every class gets a row-by-row comparison). Docs only: no Go, no data edit, no game, nothing pushed or posted. Audit written from file reads, not verified live. Prior-art rule (owner 2026-12-08): follow SoloLeveling unless a measured failure of our own proves a gate wrong. Softcore values throughout (SoloLeveling writes `me.playertype ? hardcore : softcore`; the second value is read).

## Legend

- Tags. **V** = I opened that file and line in this run (SoloLeveling source, the stock Kolbot core, or our tree at `origin/main` 2026-12-21). **S** = secondary: a doc of ours, a card result or a knob description that quotes it, named, not re-checked. **U** = unverified: inference, judgment, or not found. A row with two tags says which side each belongs to ("V / S" = SoloLeveling side V, ours S).
- Paths. `SL` paths are relative to the SoloLeveling repository's `libs/` directory (`SoloLeveling/Functions/Globals.js`, `config/Builds/Barbarian.Start.js`). `KC` is the stock Kolbot core under its `libs/` (`core/Auto/AutoSkill.js`). The prior-art Kolbot checkout is newer than the one SoloLeveling was written for (its core layout differs); where a KC rule matters, the row says so. Our paths are repo-relative.
- Verdict: **same** (value or behaviour equal), **different** (both exist, values or logic differ), **not modelled** (SoloLeveling has it, ours does not), **ours only** (ours has a rule SoloLeveling lacks).
- Effect is on reaching and beating Andariel in Normal (clvl 1 to about 25), words only: high, med, low, none, or U. Action is a pointer to a card in TOP DEVIATIONS or "none".
- A "clvl" cell in SoloLeveling tables comes from its build template; I replayed its allocators (`KC core/Auto/AutoSkill.js`, `AutoStat.js`) on the Skills.txt prerequisites to get the per-level order (method in A0).

## Rows taken from existing docs (not redone)

| Taken from | Rows | How used |
|---|---|---|
| `docs/probes/act1-ready-barbarian-2026-12-20.md` | B1 to B5 (attack template by clvl), C2, C3 (belt by clvl), E6 (our gate row) | I re-read the SoloLeveling lines myself (V); the our-side facts are re-read at current main (V). The audit's candidate cards are folded into TOP DEVIATIONS. |
| `docs/research/barb-sololeveling-read-2026-12-10.md` | A1 to A3 (stat milestones), B14 (merc), E3 to E5 | The doc read SoloPlay and SoloLeveling; its SoloLeveling Start-build stat targets and skill list match what I re-read (V). Its SoloPlay-only numbers are NOT used here (different bot). |
| `docs/research/architecture-review-2026-12-20/E10-supply-sheet.md` (Sorceress and Paladin sheets) | C7 to C16, D1 to D11 (class-independent supply and town rows) | Class-independent SoloLeveling lines (ToolsThread, MiscOverrides, TownOverrides) re-read where noted (V); our-side knob values re-read in `internal/env/` (V). The Barbarian value in the config file differs from the Sorceress and Paladin rows in C7 to C11 and is read from `config/Barbarian.SoloLeveling.js`. |
| `docs/probes/slecon-reconcile-2026-12-18.md` | D4, D6, E2, E3 (economy true-up status) | S, status words only. |
| `docs/research/decomp80-barb-dual-wield-2026-12-10.md` | B6, B7, F2, G1 (weapon gate of Double Swing and Frenzy) | S (game.exe emulator runs recorded there); I re-read only the gate sites on our side. |

Cheated or impossible heroes are not evidence anywhere in this doc; the arena Andariel cells named in E6 are CHEATED setups and are cited as mechanics only (`docs/probes/barbarian-andariel-2026-12-05.md`, S).

## What SoloLeveling does in Act 1 for a Barbarian, in one paragraph

The script list runs in fixed order every game: den, bloodraven, tristram, countess, pits, andariel, cows (V `SoloLeveling/Functions/Globals.js:15-21`; `smith` is commented out, `:16`). Each is guarded only by a quest-done or a short rule (V `Globals.js:219-262`): den until done, bloodraven until done, tristram while Normal and clvl under 15, countess while the character lacks the Tal and Eth runes or has under 10,000 gold, andariel until her quest is done. No area, boss or kit rule carries a clvl floor, a life floor, a potion count or a merc test in Act 1. The hero levels as a by-product of clearing: the Den level is cleared from clvl 1 (V `SoloLeveling/Scripts/den.js:7-32`), Tristram's pre-set clear spots (V `tristram.js:89`), every Countess floor below clvl 15 (V `countess.js:21-26`). Skills, stats, attack skill, belt and buffers come from two sources that are replayed together on each level-up: `SoloLeveling/BuildFiles/barbarian.StartBuild.js` (skill and stat targets) and `config/Builds/Barbarian.Start.js` (attack skill, belt, buffers per clvl). The Barbarian has no merc in Act 1 (V `SoloLeveling/Functions/Mercenary.js:81`: no hire before Act 2 access).

## A. Build: stat and skill order by clvl

**A0. Method (V).** SoloLeveling spends points on a level-up from two ordered lists. Stats: "attribute reaches value" targets, hard points (V `KC core/Auto/AutoStat.js:645-740`; the target is the total attribute because `getHardStats` subtracts only equipment bonus, `:509-550`). Skills: ordered `[skill, count]` entries; the next entry waits until the previous one reaches its count (`satisfy` defaults true, V `KC core/Auto/AutoSkill.js:79-88`) and a skill takes a point only while `hardPoints <= clvl - reqlevel` (`:54-62`, same game rule as ours, V `internal/leveler/autoalloc.go:14-39`). The Barbarian lists are V `SoloLeveling/BuildFiles/barbarian.StartBuild.js:15-40`. I replayed them with the Den point available at clvl 2 and no Act 2 point, using Skills.txt (reqlevel and prerequisites, S: the prior-art data package copy, tiers 1/6/12/18/24/30 agree with `internal/leveler/aheadhold_test.go:5`). The replay matches our transcription `internal/plandata/build-sololeveling_barbarian_start.json` (V rows) to within the quest-point timing, so that table is a faithful opt-in copy (tier experimental, `unproven`, never the default; V file header).

Per-level table. SL = replay of SoloLeveling Start build (points spent at that clvl); Ours = default table `build-barbarian_melee_normal30` row (V `internal/plandata/build-barbarian_melee_normal30.json`, the table `gear.DefaultBuild("barbarian")` returns, S `docs/research/class-audit-barbarian-2026-12-10.md`). Attributes are the cumulative Str/Dex/Vit (base 30/20/25, 5 points per level, quest rewards give no stat points, U for 1.14d); Mace/Axe = Mastery, DS = Double Swing, DT = Double Throw, BC = Battle Cry, BO = Battle Orders, (Q) = quest point.

| clvl | SL skill spent | SL Str/Dex/Vit | Ours skill spent | Ours Str/Dex/Vit |
|---|---|---|---|---|
| 2 | Mace, Mace | 30/20/30 | Bash | 30/20/30 |
| 3 | Mace | 30/20/35 | Axe | 30/20/35 |
| 4 | Bash | 30/20/40 | Axe | 30/20/40 |
| 5 | Bash | 30/20/45 | Axe; Axe(Q) | 30/20/45 |
| 6 | DS | 30/20/50 | DS | 30/20/50 |
| 7 | DS | 30/20/55 | DS | 30/20/55 |
| 8 | DS | 30/25/55 | DS | 30/25/55 |
| 9 | DS | 30/30/55 | DS | 30/30/55 |
| 10 | DS | 30/35/55 | DS | 30/35/55 |
| 11 | DS (6th) | 35/35/55 | DS (6th) | 35/35/55 |
| 12 | Bash | 40/35/55 | Howl | 40/35/55 |
| 13 | Bash | 45/35/55 | Shout | 45/35/55 |
| 14 | Bash | 50/35/55 | DT | 45/35/60 |
| 15 | Bash (6th) | 55/35/55 | Bash; Bash(Q) | 45/35/65 |
| 16 | Howl | 60/35/55 | Bash | 45/35/70 |
| 17 | Taunt | 61/35/59 | Bash | 45/35/75 |
| 18 | Mace | 61/35/64 | DS | 45/35/80 |
| 19 | BC | 61/35/69 | DS | 45/35/85 |
| 20 | Mace | 61/35/74 | DS | 45/35/90 |
| 21 | Increased Stamina | 61/35/79 | DS; Bash(Q) | 45/35/95 |
| 22 | Shout | 61/35/84 | DS | 50/35/95 |
| 23 | DT | 61/35/89 | DS | 55/35/95 |
| 24 | Frenzy | 61/35/94 | BO | 60/35/95 |
| 25 | Increased Speed | 61/35/99 | Frenzy | 60/35/100 |

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| A1 | Stat order clvl 2 to 13 | Vit to 55, Dex to 35, Str to 61, then all Vit (V `barbarian.StartBuild.js:16`); replay: Vit 55 at clvl 7, Dex 35 at 10, Str 45 at 13 | Vit 55 at clvl 7, Dex 35 at 10, Str 45 at 13 (V table rows 2 to 13) | same | none | none |
| A2 | Stat order clvl 14 to 25 | Str climbs to 61 by clvl 17, then all Vit (replay, V) | Vit +40 clvl 14 to 21, Str +15 clvl 22 to 24, Vit after (V rows 14 to 25) | different | med, U: at clvl 17 SL is +16 Str and 16 Vit lower (about 64 life, 4 life per Vit is U for 1.14d); the Str serves its mace and armor requirements, ours serves life | arm only, card 9 |
| A3 | Stats at clvl 25 | 61/35/99 (replay) | 60/35/100 (V) | same | none | none |
| A4 | Weapon mastery | Mace Mastery 3 by clvl 4, later 4 and 5 (V `barbarian.StartBuild.js:19,25,27`); matches its weapon rule (Mace or Scepter, V `config/Barbarian.SoloLeveling.js:141`) | Axe Mastery 3 by clvl 5, Axe is a "U check live" guess from the starting weapon (V table tags) | different | low: both put 3 points in a mastery that follows the weapon the hero holds | none (revisit with a weapon policy, card 2) |
| A5 | Bash points | 2 by clvl 5, 6 by clvl 15, 9 later (V list `:20,22,36`) | 1 at clvl 2, then none until clvl 15 (V rows) | different | high: Bash is our main attack to clvl 17 (B2 to B4) and sits at level 1 for 13 levels | card 3 |
| A6 | Double Swing points | 6 at clvl 11 (replay; the level cap gives 1 point per level from clvl 6, V rule A0) | 6 at clvl 11 (V rows), then 6 more by clvl 23 | same to clvl 11, ours then keeps buying | med: 6 to 12 points in a skill our profile does not cast before clvl 18 (B2 to B4, class audit BA2 S) | card 3 |
| A7 | Skills after clvl 11 | Bash to 6, Howl 16, Taunt 17, Mace 18, BC 19, Mace 20, Increased Stamina 21, Shout 22, DT 23, Frenzy 24 (replay) | Howl 12, Shout 13, DT 14 (Frenzy prerequisite), Bash, then DS, BO 24, Frenzy 25 (V rows) | different | low before Andariel (none of Howl, Shout, Taunt, BC, BO matters at clvl 11 to 17 unless cast, B9 to B12) | none |
| A8 | Frenzy first point | clvl 24 (replay; cap rule, V) | clvl 25 (V row 25; Frenzy needs reqlevel 24 plus DT, S Skills.txt) | different (one level) | none | none |
| A9 | Den quest point | spent by list order (Bash, the replay's slot 2 of 2 at clvl 2) | Axe Mastery 4th point (V row 5, tag `den_of_evil`) | different | none | none |
| A10 | Act 2 and Act 4 quest points | not reached before Andariel | row 15 Bash(Q radament), row 21 Bash x2(Q izual) (V) | n/a | none: both are after Andariel | none |
| A11 | Allocator stall rule | an entry that cannot take a point yet banks the point; all later entries wait (V `KC core/Auto/AutoSkill.js:84-88`) | the leveler plans the next legal row and has an "ahead hold" (S `internal/leveler/aheadhold_test.go:5`) | same effect | none | none |
| A12 | Respec | `respecOne` 32 into the Leveling build (V `config/Barbarian.SoloLeveling.js:59`) | `respec.enabled false` in both Barbarian tables (V files) | n/a (clvl 32 is out of scope) | none | none |
| A13 | Which table is played | the Start build to clvl 31 (V `Globals.js:103-115` `getBuild`) | the default table; the SoloLeveling table is opt-in and has no earned run (V `build-sololeveling_barbarian_start.json` header; S `act1-ready` check e) | different | U: no A/B result exists | card 4 |

## B. Combat: attack skill, buffs, melee approach, merc, Andariel

SoloLeveling's per-clvl attack skill is in `config/Builds/Barbarian.Start.js` (the `AutoBuildTemplate` rows), NOT in the class config (`config/Barbarian.SoloLeveling.js:209-210` holds only the clvl 0 default `[-1, 0, 0, 0, 0]`). All level rows are replayed on every level-up (V `KC core/Auto/AutoBuild.js:33-40`), so the row of the current clvl wins. `AttackSkill = [preattack, boss/special skill, its backup, other skill, its backup]` (V `SoloLeveling/Functions/ClassAttackOverrides.js:1143-1263` consumes it: `index = special or player ? 1 : 3`, `:1233`).

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| B1 | Attack skill clvl 1 to 5 | plain Attack for everything: `[-1,0,0,0,0]` (V `config/Builds/Barbarian.Start.js:42,60,72,83,94`) | Bash (once learned, clvl 2) then Attack, band 3 (V `internal/combat/classdata/profiles.json:1143-1148`, the default Barbarian profile, `internal/combat/classdata/profiles.json:1097`) | different | low: Bash 1 costs 2 mana | none |
| B2 | Attack skill clvl 6 to 11 | Double Swing (133) for special and normal targets (V `Barbarian.Start.js:105,122,133,144,155,166`) | Bash then Attack (V `profiles.json:1143-1148`); Double Swing only from clvl 18 (band at `:1134`, requires the skill) | different | high: SL swings its 6 Double Swing points from clvl 6; we hold 6 unused points and Bash 1. Double Swing only does its dual hit with a melee item in both hands, else the game swaps in a plain swing silently (S `decomp80` Q5, game.exe) | cards 2, 3 |
| B3 | Attack skill clvl 12 to 23 | Double Swing, plus pre-attack list `[Taunt 137, Howl 130, Battle Cry 146]` (V `Barbarian.Start.js:175,183,...,273`) | Bash (to 17), Double Swing from 18 when the pair rule passes (V `profiles.json:1134`, `internal/combat/gearcheck.go:77-84` drops it when the weapon pair cannot cast it) | different | high (same cause as B2) | cards 2, 3 |
| B4 | Attack skill clvl 24+ | Frenzy (147) for both targets; `LowManaSkill [133,133]` (V `Barbarian.Start.js:282-283`) | Frenzy band from clvl 24 once learned (clvl 25 in our table), then Double Swing, Bash, Attack (V `profiles.json:1124-1131`) | same (one level later) | low | none |
| B5 | Low-mana fallback | `LowManaSkill [0,0]` from clvl 1: plain Attack when the chosen skill costs more mana than held (V `Barbarian.Start.js:43`; applied V `ClassAttackOverrides.js:1249-1252`) | `Attack` is the last band entry, so an unaffordable Bash falls to a plain swing (V `profiles.json:1148`); the unaffordable test inside the band picker not re-read: U | same | low | none |
| B6 | Main attack decided by build table | the same file for build and attack, so they agree by construction (V) | the table's `main_attack` is dead data for the Barbarian: only the Amazon reads it (V `internal/combat/gearcheck.go:84`); the table says Bash to 17, Double Swing 18 to 24 | different | med: two sources of truth that disagree on Double Swing (S class audit BA2) | card 3 |
| B7 | Two-weapon requirement | none modelled (no gate in the attack code, no second-weapon rule in the config) | Frenzy, Double Swing and Double Throw need a melee item in BOTH hands (S `decomp80` V run: one weapon, weapon plus shield, two-hander alone are refused with status 2); `gear.SkillUsable` enforces it (V `internal/gear/gear.go:61`, `tables.go:584`); the board gate also asks for it (V `actgate.go:265`) | different | high: with SL's single mace the skill becomes a plain swing without a refusal (S decomp80 Q5), so SL's Barbarian is effectively a plain-Attack hero until it holds two weapons; ours casts Bash instead. Whether SL ever holds two weapons: G1 | card 2 |
| B8 | Buffs before fights | casts Battle Command (155), Battle Orders (149) and Shout (138) whenever the state is missing and the skill is known, before every attack call (V `ClassAttackOverrides.js:1151-1161`) | `buffs [[Battle Orders],[Shout]]`, `upkeep.vital [Battle Orders, Shout]`, recast margin 30 s (V `profiles.json:1149-1162`, skillRows) | same in shape | none before clvl 22: SL learns Shout at 22, BO at 26, BC at 19 (A7); ours Shout 13, BO 24 | none |
| B9 | Howl | pre-attack cast when more than 3 monsters stand near the target; the aura test is a string, always truthy, so only the count and a mana above 30 percent decide (V `ClassAttackOverrides.js:1178-1186,1176`) | `marks` Howl: 4 or more within radius 6 and own life 85 percent or less (V `profiles.json:1104-1114`) | different | low: SL learns Howl at 16, ours at 12 | none |
| B10 | Taunt | pre-attack only against a caster class list (V `ClassAttackOverrides.js:1187-1194`) | no Taunt rule (V: the default profile lists only Howl in `marks`; S cards 2121 and 2125 To Do) | not modelled | low before clvl 17 (SL learns it at 17) | card 10 |
| B11 | Battle Cry | keeps Battle Cry on the attacked unit when the skill is known (V `ClassAttackOverrides.js:1229-1231`) | no rule; our default table never buys it (V rows) | not modelled | low: SL learns it at clvl 19, after the usual Andariel window | card 10 |
| B12 | Iron Skin, Natural Resistance | none in the Start build to 31 (V build file lists neither) | none in the default table to 30 (V) | same | none | none |
| B13 | Melee approach, retreat | kolbot melee (`Attack.getIntoPosition`), no kiting and no step-back rule; the only exits are town at 35 percent and chicken at 10 (V `ClassAttackOverrides.js:1166-1170`, `config/Barbarian.SoloLeveling.js:95-99`) | `melee` block: back off to contact, reach 4, hold 500 ms, retreat at 40 percent life, surround 6 at 50 percent, `safety` crowd 4 at 45 percent (V `profiles.json:1099-1103,1202-1210`) | ours only | med, U: more machinery, never run live as a fresh Barbarian (S `act1-ready` h) | none |
| B14 | Merc in Act 1 | none: `hireMerc` returns before Act 2 access (V `Mercenary.js:81`); Kashya is only visited (V `SoloLeveling/Scripts/bloodraven.js:32`, `TownOverrides.js:1189`) | claim the free Rogue after Blood Raven, errand below clvl 20 or after 15 minutes, revive after the kit (V `internal/env/tuning_merc.go:94-96`, `:90`) | ours only | none to low: SL plays Act 1 alone | none |
| B15 | Merc dead in a fight | `MercWatch`: the attack code calls `Town.visitTown` when the merc is dead and affordable (V `ClassAttackOverrides.js:1146-1149`) | leave gap 5 s, boss scripts switch it off (V `tuning_merc.go` `merc.leaveGapSec`) | different | none: no merc in SL's Act 1 | none |
| B16 | Blood Raven | walk to the Burial Grounds by exits, kill, Kashya; no level or kit test (V `bloodraven.js:7-35`) | floor clvl 6, kit 0 potions, 0 gold, 0 TP (V `internal/env/tuning_boss.go:71,97-107`, "SL alignment") | same | none | none |
| B17 | Den of Evil | clears the whole Den level with `Attack.clearLevel()` from clvl 1; takes Cold Plains waypoint first (V `den.js:11-29`) | floor clvl 3 for melee, 5 with no kit, 2 belt potions to enter, 1 to stay (V `tuning_route.go:74-82`) | different | low: the audit kept our floors (S `slecon-reconcile` row 11, cheap) | none |
| B18 | Andariel approach | waypoint 35 then exits 36, 37; six fixed moves through the throne room, `Attack.kill`, wait 2 s, loot (V `SoloLeveling/Scripts/andariel.js:18-47`) | stage at arrival next to an open town portal, hold rings, crowd clear, pull hold 3 s, restock visit, staged retreat (V `internal/boss/encounters.json:66-90` Barbarian row) | different | U: SL's straight kill has no measured Barbarian result either | card 8 |
| B19 | Andariel retreat | none beyond the global town-at-35 and chicken-at-10 | `retreat portal` at 40 percent, `noRetreatBossPct` 25, `maxTrips 5`, chicken 10, `onByDefault false` and `boss.retreat` default 0 (V encounters row, `tuning_boss.go`) | ours only (off by default) | U | none |
| B20 | Andariel poison | if poison resist is below the cap (almost always in Normal): town, buy 8 Antidotes, drink them, portal back (V `andariel.js:27-32`, `TownOverrides.js:726-760`) | `preAntidotes 1`, `carryAntidotes 4`; board gate asks 3 antidotes (V encounters row, `actgates.json:17`) | different | med: Andariel poison is the usual killer (S `actgates.json` tag text); SL always loads 8 | card 6 |
| B21 | Andariel failed kill | the kill is in a try block; a failure is logged, the script ends, the next game repeats (V `andariel.js:42-48`); if the quest is not done afterwards it still calls `changeAct` (V `:50-52`) | `maxTrips 5` then the hero stops the attempt (V encounters row); retry policy via the board (S) | different | U | none |

## C. Supply: belt, potions, buffers, drink thresholds

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| C1 | Belt columns clvl 1 to 5 | `hp hp hp hp` (V `config/Builds/Barbarian.Start.js:44`) | `hp hp hp hp` (V `internal/resource/potion.go:155-171`, `colsForNeed`, Barbarian `manaNeed 0`, V `internal/d2/classtraits.json:10`) | same | none | none |
| C2 | Belt columns clvl 6 to 23 | `hp hp hp mp` from clvl 6 (V `Barbarian.Start.js:108`) | `hp hp hp hp` (V `potion.go:171`; comment tag U for the exact split, `:122`) | different | med, U: Double Swing costs 8 mana (Skills.txt, S), our Bash 2; our Barbarian has no mana potions at all, and mana is the only brake on the main skill | card 5 |
| C3 | Belt columns clvl 24 to 30 | `hp hp mp mp` from clvl 24 (V `Barbarian.Start.js:284`) | `hp hp hp hp` to clvl 30, `hp hp hp rv` from 31 (V `potion.go:162-171`) | different | low before Andariel (clvl 24 is past the window) | card 5 |
| C4 | Class-file belt | `hp mp mp rv` (V `config/Barbarian.SoloLeveling.js:108`) | n/a | n/a | none: replaced at clvl 1 by the template row; the class value only applies before the first replay | none |
| C5 | Inventory healing buffer | HPBuffer 6 at clvl 1, 2 from clvl 6 (V `Barbarian.Start.js:51,113`) | `packBuffer`: 3 healing from clvl 6, 5 from clvl 15 (V `classtraits.json:12`), scaled by `resource.packBufferPct` 100 and bought only above `packBufferGold` 250 (V `internal/resource/tuning.go:158-159`) | different | low: ours carries more healing spares from clvl 6; SL carries 6 at clvl 1 | none |
| C6 | Inventory mana buffer | MPBuffer 6 from clvl 6 (V `Barbarian.Start.js:114`) | none (Barbarian `manaNeed 0`; the pack buffer schema in `classtraits.json` shows only `hp`, U for a mana field) | not modelled | med with C2 | card 5 |
| C7 | Drink life | `UseHP 75` (V `config/Barbarian.SoloLeveling.js:102`; drunk by the tools thread, V `SoloLeveling/Tools/ToolsThread.js:688-692`) | `combat.drinkLifePct` 55 (V `internal/env/tuning_combat.go:134`); the Sorceress got a 75 row (S E10, `profiles.json` drink row type `internal/combat/drinkrule.go:12-29`); the default Barbarian profile has no `drink` row (V: keys list lacks it) | different | high: a melee hero in packs drinks 20 points later than SL; the class `safety` row records 19 of 23 chickens at 16 to 28 percent life with no portal tried (V `profiles.json:1099-1103`) | card 4 |
| C8 | Drink rejuvenation | `UseRejuvHP 40` (V `config/Barbarian.SoloLeveling.js:103`) | 40 (V `tuning_combat.go:134,152`) | same | none (no rejuvenation before clvl 31 in either) | none |
| C9 | Drink mana | `UseMP 55` (V `config/Barbarian.SoloLeveling.js:104`) | 25 (V `tuning_combat.go:134,162`); no mana column so moot | different | low | card 5 |
| C10 | Chicken (leave game) | 10 percent (V `config/Barbarian.SoloLeveling.js:95`; exits the game, V `ToolsThread.js:698-707`) | 25 percent Normal, 30 Hell (V `tuning_combat.go:134,160-161`) | different | low: ours leaves earlier and so trades kills for deaths | none |
| C11 | Town portal at low life | `TownHP 35` only when a Tome of Town Portal is carried (V `config/Barbarian.SoloLeveling.js:98,65`; run by `SoloLeveling/Tools/TownChicken.js:103-105`) | `combat.portalEarlyPct` 40 with a scroll, before drinking (V `tuning_combat.go:134,158`); `townPotionMin` 2 | different | low | none |
| C12 | Merc potion | `UseMercHP 75` (V `config/Barbarian.SoloLeveling.js:105`) | `merc.potionLifePct` 75 (V `tuning_merc.go:62`) | same | none | none |
| C13 | Potion gap | 1000 ms life and mana, 300 ms rejuvenation (V `ToolsThread.js:220-238`) | 1000 and 300 (V `tuning_combat.go:134`, `PotionGapMs`, `RejuvGapMs`) | same | none | none |
| C14 | Potion tier bought | the highest tier the vendor shows, no gold test (V `KC core/Town.js:717-730`; call `SoloLeveling/Functions/TownOverrides.js:442`) | tier by clvl: minor to 7, light to 15, regular to 27; at most tier 2 to clvl 12 (V `potion.go:124-146`); a poor hero buys minor (V `potion.go` doc comment on `PlanBuys`) | different | low: Akara's Normal stock is what both buy; U which tier the shop shows at which clvl | none |
| C15 | Potions need a tome | `buyPotions` returns at once without a Tome of Town Portal (V `TownOverrides.js:357-360`) | tome first, but a poor hero keeps potions first so it never deadlocks (V `tuning_town.go:90`, S `slecon-reconcile` row 5) | different (deliberate) | low | none |
| C16 | Rejuvenation stock | `RejuvBuffer 4` configured but `buyPotions` buys only hp and mp buffers (V `config/Barbarian.SoloLeveling.js:117`, `TownOverrides.js:457-476`); rejuvenation only from pickup | rejuvenation column from clvl 31 (V `potion.go:162-165`) | same in Act 1 | none | none |
| C17 | Stamina potions | none in Act 1; bought only in the Act 2 and Act 3 towns (V `SoloLeveling/Functions/TownOverrides.js:73-75`) | none (S audit BA9) | same | none | none |
| C18 | Antidotes outside Andariel | none (V `TownOverrides.js:726-760` is called only at the boss door) | none | same | none | none |
| C19 | Pickup of potions and scrolls | picks up minor, light and regular healing and mana potions in Normal, TP and ID scrolls and tomes, keys, runes from Pul up, perfect gems (V `SoloLeveling/Functions/Globals.js:149-190`) | `potionBuffer 4`, `potionBufferMana 2`, `rejuvSpare 3` (V `internal/env/tuning_loot.go:56-58`) and a rules engine (V `RulesEngine 1`) | different | low: both pick up ground potions; U the exact lists | none |

## D. Town and trips

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| D1 | Potion trip trigger | only while a tome is carried, clvl above 2, gold above 500, and NO healing potion (or no mana potion where a mana column exists) left in the belt (V `SoloLeveling/Functions/MiscOverrides.js:297-357`) | same three conditions, `town.beltTrigger` 1, `tripEmptyHPBelt` 1 (V `tuning_town.go:90,181-189`, `internal/town/chores.go:83-108`); the mana arm never fires for the Barbarian (no mana column) | same (healing), n/a (mana) | none | none |
| D2 | Town at low life | 35 percent with a tome (see C11) | see C11 | different | low | none |
| D3 | Heal in town | `HealHP 99`, `HealMP 99` (V `config/Barbarian.SoloLeveling.js:86-87`) | visit the healer below 70 percent life, 30 percent mana (V `tuning_town.go:85`) | different | none | none |
| D4 | Order of chores | heal, identify, clear inventory, tome, potions, tome scrolls, shop, keys, repair, merc revive, gamble, equip, merc hire, stash, junk (V `TownOverrides.js:25-86`) | tome first, potions, scrolls, repair, merc revive after the kit (V `tuning_town.go:91`, `tuning_merc.go:32`; S `slecon-reconcile` rows 5 and 8) | same (SL order adopted) | none | none |
| D5 | Repair | `townTasks` forces repair in Normal (V `TownOverrides.js:45`), `doChores` does not (`:108`). For the Barbarian, repair IS a trip reason: before every attack call the Barbarian attack code asks `Town.needRepair()` and visits town when it returns anything (V `ClassAttackOverrides.js:1144-1149`); `needRepair` is true when gold covers the repair cost and an item is under `Config.RepairPercent`, 40 in the stock core (V `TownOverrides.js:1299-1346`, `KC core/Config.js:328`). This corrects E10, which says repair is never a trip reason (true for its Sorceress and Paladin rows only if their attack code skips the call: not re-read) | repair chore below 30 percent durability, trip reason below 20 percent (V `tuning_town.go:86,88`) | different | low to med: SoloLeveling's melee hero goes home to repair earlier (40 against 20 percent) whenever it can pay, mid-fight; ours waits | none |
| D6 | Junk sale, low gold | `Config.LowGold 25000` in Normal; the pickit takes sellables worth 10 gold per cell (V `config/Barbarian.SoloLeveling.js:69`, S E10) | `loot.lowGoldBelow 25000`, `minValuePerCell 10` (V `tuning_loot.go:56-58`) | same | none | none |
| D7 | Identify | Tome of Identify and ID scrolls are picked up; unidentified sellables sold without ID at low level (V `TownOverrides.js:151-205`, `Globals.js:164-165`) | `town.identifyTome` 0, buy ID scrolls only while a valuable unidentified item is in the pack (V `tuning_town.go:91`) | different | low: gold and walking only | none |
| D8 | Gambling | on, starts at 1,250,000 gold (V `config/Barbarian.SoloLeveling.js:170-173`) | not wired as a chore (U: grep finds a drill and a text row only) | not modelled | none: the threshold is never met in Act 1 | none |
| D9 | Stash gold | keeps `charlvl * 100` in the pack (V `config/Barbarian.SoloLeveling.js:91`) | keeps 300 + 50 per clvl (V `tuning_town.go:88`) | different | low | none |
| D10 | Tome and scroll fill | buys the tome at the vendor price, fills it above 450 gold and skips at 13 or more scrolls (V `TownOverrides.js:286-355`, S E10 `fillTome` `KC core/Town.js:737-739`) | `town.tpTomeMinGold 450`, tome target 7 scrolls (V `tuning_town.go:87`) | same (target differs) | none | none |
| D11 | Keys | buys keys when chests are opened (`OpenChests true`, V `config/Barbarian.SoloLeveling.js:68`; trip reason when keys are missing, V `MiscOverrides.js:357`) | `town.keyTarget 0` never buys keys (V `tuning_town.go:87`) | different | low: chests are a small gold source | none |
| D12 | Merc hire | Act 2 only; needs 10,000 gold in Normal; wants a Prayer temp merc, later Might (V `Mercenary.js:55,81-95`) | Act 2 hire is the player's by default (`merc.autoHire 0`), price rule `campaign.hireGoldAct2 0` (V `tuning_merc.go:88`, `tuning_route.go` `campaign.hireGoldAct2`) | different | none before Andariel | none |
| D13 | Gold purse thresholds | 500 for a potion trip, 450 for the scroll fill, 10,000 as "low gold" in Normal (V `MiscOverrides.js:313`, `KC core/Town.js:738`, `ProtoTypesOverrides.js:811-821`) | 500 and 450 identical; "poor" at 150 gold and recovery at 500 to 900 (S E10) | same (trip) / different (poverty) | low | none |
| D14 | Cooldown and trip budget | none | `resource.tripBudget` 3 per 10 minutes, `town.futileMinutes` 10 (S E10) | ours only | low | none |

## E. Kit and progression gates before each Act 1 quest, area or boss

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| E1 | Order of Act 1 work | den, bloodraven, tristram, countess, andariel, every game (V `Globals.js:15-21`) | quest board plus farm bands: Den, Blood Raven, rest of Act 1 by the class level plan, field bands in between (V `data/questboard/act1.json`, `internal/plandata/farmband.json:424-` barbarian family, all tag U "never run") | different | med: SL's XP comes from the script list, ours from bands that no Barbarian run has used (S `act1-ready` h) | card 7 |
| E2 | Den | no level test (V `Globals.js:219-223`) | floor 3, no-kit floor 5, belt potions 2 (V `tuning_route.go:74-82`) | different | low | none |
| E3 | Tristram, Cain | Normal and clvl under 15: Inifuss tree, Cain's gibbet, clear spots (V `Globals.js:237-241`, `tristram.js:7-93`) | `search_for_cain`: autoStart never, floor melee 11 (V `data/questboard/act1.json`) | different | med: SL's clvl 8 to 15 XP road; the same row is OPEN in `slecon-reconcile` (S row 6) | card 7 |
| E4 | Countess | when the hero lacks the Tal and Eth runes (Stealth) or has under 10,000 gold: all six floors cleared below clvl 15, a straight walk to the Countess from 15 (V `Globals.js:243-247,461-468`, `countess.js:19-30`) | `forgotten_tower` quest floor melee 13; road floor clvl 15 (14 with a merc), life 150, 3 mana kit (V `data/questboard/act1.json`, `tuning_route.go:60-61`) | different | med: SL runs her nearly every game (gold is almost always under 10,000), ours from clvl 13 to 15 | card 7 |
| E5 | Tools of the Trade (Smith) | not in the script list (V `Globals.js:16` comment) | `campaign.imbueMinLevel` 20, needs a merc, floor 11; a Barbarian is a class the imbue helps (V `tuning_route.go:68-69`, `internal/bot/routeguard.go:39`) | same below clvl 20 (both skip) | none | none |
| E6 | Andariel readiness gate | none: `!me.andariel` only (V `Globals.js:255-259`) | THREE layers. (1) Board row for the Barbarian: clvl 16 (15 with a merc), 6 potions, torso armor, life 260, 3 antidotes, two weapons, tag "provisional, U" (V `internal/plandata/actgates.json:17,32`); the Paladin and Sorceress rows were aligned to SoloLeveling on 2026-12-17 and 12-18 (level 1, 1 potion, no torso, V `actgates.json:14-15`). (2) Campaign floor `quests.andarielGateLevel` 11, `boss.andarielMinLevel` 11 (10 with a merc), `boss_levels.go` Barbarian floor 11 or 10, recommended 14 or 13, plus a flat 4 potions (V `tuning_quests.go:90`, `tuning_boss.go:9-12`, `internal/plandata/boss_levels.go:33`). (3) `boss.andarielGateFromPlan` default 0, `boss.andarielHold` default 1 (V `tuning_boss.go:93,95`) | different | high: with the board on, the Barbarian row is the binding one. Two weapons, 260 life and a torso are conditions SoloLeveling does not have and no code path gets a second weapon (B7, F2) | card 1 |
| E7 | Andariel evidence for our Barbarian row | none | arena cells killed 0 of 6 at clvl 14 and 2 of 8 at 18, CHEATED, with a shield kit that could not cast its main attack (S `docs/probes/barbarian-andariel-2026-12-05.md`, V `actgates.json:32`); no earned row, no registered seeds, the launcher refuses the class (S `act1-ready` h) | n/a | high as an unknown: the row is a guess | card 8 |
| E8 | Roads to the Andariel door | no gate at all; the waypoint walk (V `andariel.js:18-25`); no jail or barracks script in the list | Monastery road clvl 10, Barracks 11, Tower 15 or 14, Cathedral and Catacombs areas 11 with 1 healing potion, underground passage 7 and life 180 (V `tuning_route.go:60-64`, `internal/plandata/admission.json:5-20,21`) | ours only | med: each road is a floor that can hold the hero in the fields (S `slecon-trueup` levers); the Catacombs row text says "owner 2026-12-20: follow SoloLeveling" | none (rows already aligned) |
| E9 | Life gates | none | Andariel row life 260; tower 150; underground passage 180 (V `actgates.json:17`, `tuning_route.go:61`, `admission.json:5`) | ours only | med: the clvl 15 Barbarian has 243 life by our table (S `actgates.json` tag text) | card 1 |
| E10 | Poverty and kit floors | none | kit floor (potions below 4 from clvl 8), lean entry (potions below 4, life 60), poverty rows (V `admission.json` `kitFloor`, `lean`, `poverty`); farm-band kit levels, Cold Plains kit 5, Stony Field kit 8 (V `farmband.json` barbarian rows) | ours only | med: all single-incident numbers ("needs seed set") | none |
| E11 | Level cap for the next difficulty | clvl 33 Normal, plus resist test (V `config/Barbarian.SoloLeveling.js:58`, `Globals.js:429-459`) | n/a before Andariel | n/a | none | none |
| E12 | Act change after Andariel | immediately, no clvl test (V `andariel.js:12-16,50-52`) | board act step after `act1_done` (S) | n/a | none | none |

## F. Gear: what is kept and worn in Act 1

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| F1 | Weapon rule | only Magic or better Mace and Scepter (or a runeword sword or mace), strength requirement at most 118; the starting weapon stays until one drops (V `config/Barbarian.SoloLeveling.js:141`) | needed-weapon table: "any usable melee weapon" below clvl 15, wear what drops if better, never trip for gear (V `internal/resource/earlygear.go:10-20`, S `docs/sme/early-gear-policy.md`) | different | low | none |
| F2 | Two weapons (dual wield) | the Barbarian's item to slot map allows weapons in either hand: right and left hand slots for every one-hand weapon type (V `SoloLeveling/Functions/ItemOverrides.js:89-111`, swap slots `:188-196`) | no rule gets or keeps a second weapon; the gear code only filters skills by the pair that is held (S class audit BA4, `act1-ready` card 8; V `gearcheck.go:77-84`) | not modelled | high: the whole Double Swing and Frenzy line depends on it (B7) | card 2 |
| F3 | Shield | no shield line in the equip table (V `config/Barbarian.SoloLeveling.js:139-164`); the starting shield, if any, is not replaced by a rule other than a weapon winning slot 5 (U) | Barbarian kit holds the shield; the arena kit had one (S decomp80 "the arena kit does not work") | different | U | card 2 |
| F4 | Armor, helm, belt, boots, gloves | Magic or better only; strength at most 118 for armor (V `config/Barbarian.SoloLeveling.js:143-151`) | equip-if-better of any quality; no armor trip below clvl 15 (S early-gear-policy) | different | low | none |
| F5 | Rings, amulets, charms | Magic or better rings and amulets, small charms by tier score (V `config/Barbarian.SoloLeveling.js:152-163`) | rings and amulets "not worn automatically yet" (S early-gear-policy); charms not modelled (U) | not modelled | low in Act 1 | none |
| F6 | Tier score | melee weights: IAS 3.5, damage 3, crushing blow 3, life 0.5 per point, life leech 1.5 (V `SoloLeveling/Functions/DynamicTiers.js:83-150`) | `WearScore` weights are U (S early-gear-policy) | different | low | none |
| F7 | Pickit keeps | quest items, tomes, gold at every size in Normal (`[gold] >= charlvl * 3 * diff`, diff 0), potions to the tier of the difficulty, scrolls, keys to 12, perfect gems, runes from Pul up (V `Globals.js:149-190`) | loot rules engine on; `PickStrictness 1`; valuables at 1,500 gold or priority 70 (V `tuning_loot.go:56-58`) | different | low | none |
| F8 | Runewords in Act 1 | Stealth (Tal and Eth) is a Normal-difficulty rune target that triggers Countess (V `Globals.js:461-468`) | none | not modelled | low: gear, not a gate | none |
| F9 | Merc gear | autoEquipMerc, merc score (V `config/Barbarian.SoloLeveling.js:157-159`) | swap when the score gains 10 percent, needs the merc's own Str and Dex (V `tuning_merc.go` `merc.swapGainPct`, `merc.reqStrDex`) | different | none: no SL merc in Act 1 | none |
| F10 | Belt item | belt slots weighted 1.55 per slot in the tier score (V `DynamicTiers.js:190`) | belt upgrade from clvl 10 (V `tuning_town.go:88`) | different | low | none |

## G. Class-specific things one side does and the other does not

| # | Parameter | SoloLeveling | Ours | Verdict | Effect on Act 1 | Action |
|---|---|---|---|---|---|---|
| G1 | Does SoloLeveling hold two weapons in Act 1? | equip map allows it (F2); whether a second weapon ever outscores the starting shield is not read: U | needs it for Double Swing and Frenzy; none of our code provides it | U | high as an open question: if SoloLeveling does not dual wield, its "Double Swing from clvl 6" is a plain swing and our Bash is the stronger honest choice until two weapons exist | card 2 (first step: read what the SoloLeveling Barbarian wields at clvl 12, from a run log if one exists) |
| G2 | Skill the game swaps silently | a refused Double Swing or Frenzy becomes a plain swing with no message (S decomp80 Q5: `AttackNoMana` set on 133, 147) | the fighter filters the skill out first (V `gearcheck.go:77-84`), so ours never wastes a cast | ours only | none | none |
| G3 | Increased Stamina, Increased Speed | bought at clvl 21 and 25 (replay of `barbarian.StartBuild.js:28,32`) | none in the default table (V) | not modelled | low: both are after the usual Andariel window; run and walk stamina is not read here (U) | none |
| G4 | Leap, Whirlwind, Find Item | none before clvl 30 (V `config/Barbarian.SoloLeveling.js:246-247`: `FindItem false`) | profile `moves` Whirlwind and Leap rows exist for other builds, none in the default band set before clvl 30 (V `profiles.json:1097-1215`) | same for the default | none | none |
| G5 | Battle Orders on the merc | recast after a revive when BO is known (V `TownOverrides.js:1286-1292`) | merc buff not modelled for the Barbarian (U) | not modelled | none in Act 1 | none |
| G6 | Howl before a town trip | not in SoloLeveling's town code (V `Tools/TownChicken.js`: no Howl) | `escapeCC` Howl once per portal, never on a boss (V `profiles.json:1116-1121`, source tag S SoloPlay) | ours only | low | none |
| G7 | Weapon swap and Find Item switch | `FindItemSwitch false`, `PrimarySlot 0` (V `config/Barbarian.SoloLeveling.js:70,247`) | none | same | none | none |
| G8 | Shrines | scan list of 14 shrine types (V `config/Barbarian.SoloLeveling.js:225`) | `internal/bot/shrine.go` and `shrinestep.go` exist; the list was not compared (U) | U | low | none |
| G9 | Chests | `OpenChests true` (V `config/Barbarian.SoloLeveling.js:68`) | not found as a knob (U) | U | low: gold and potions | none |

## TOP DEVIATIONS (ranked by likely effect on reaching and beating Andariel)

Each is a proposal for the coordinator to file; nothing is filed here. "Card" ids are suggestions.

1. **Barbarian Andariel readiness row is still the pre-SoloLeveling kit row (E6, E9).**
   - Card: `barbgate`, owns `internal/plandata/actgates.json` (+ its test).
   - Change: give the Barbarian the same shape as the aligned Paladin and Sorceress rows: level 1 (the knob floors 11 and 10 stay), potions 1, torso false, no life floor, no antidote count, `twoWeapons` false (move antidotes to B20 and the two-weapon condition to card 2).
   - Metric: a fresh Barbarian at clvl 11 with one potion becomes `ready` on the board (offline test on `actgates.go`); then the earned run of card 8 reads attempts and kills. Owner call: the row is "provisional, U" and the only evidence against it is CHEATED.
2. **No policy gets or keeps a second weapon, but Double Swing and Frenzy need one (B7, F2, G1).**
   - Card: `barbduals`, owns `internal/gear/**` and `internal/leveler/**`.
   - Change: for the Barbarian, wear a second one-hand melee weapon in the off-hand instead of a shield when one drops (SoloLeveling's equip map allows both hands).
   - Metric: share of Barbarian fight ticks where `gear.SkillUsable("Double Swing")` is true; Double Swing cast count per 100 kills in an offline scenario with two builds. First step: read what SoloLeveling wields (G1).
3. **Build and profile disagree on the main attack (A5, A6, B2, B3, B6).**
   - Card: `barbband`, owns `internal/combat/classdata/profiles.json` and `internal/plandata/build-barbarian_melee_normal30.json` (+ test).
   - Change: pick one of two consistent pairs. (a) Profile band `minLevel` 18 to 6 for `[Double Swing, Bash, Attack]`: `gearFilter` already drops Double Swing when the weapon pair cannot cast it (V `gearcheck.go:77-84`), so a one-weapon hero still gets Bash; the `frenzy` profile already has this band (V `profiles.json`). (b) Keep Bash as the main attack and move Bash to 2 by clvl 5 and 6 by clvl 15 (SoloLeveling's order) while Double Swing waits for a second weapon.
   - Metric: points held in a skill never cast before clvl 18 (today 6 in Double Swing at clvl 11, Bash 1) must be 0; plan-vs-profile agreement test passes for two builds.
4. **Life drink at 55 against SoloLeveling's 75 (C7).**
   - Card: `barbdrink`, owns `internal/combat/classdata/profiles.json` (data only).
   - Change: add a `drink` row `lifePct 75` to the four Barbarian profiles (the Sorceress row `a159e521fb` is the model, tag S); keep rejuvenation 40.
   - Metric: chicken events at 16 to 28 percent life and deaths per 100 game minutes in the earned run; no change in town trips per hour beyond +10 percent.
5. **No mana column or mana buffer for the Barbarian (C2, C3, C6, C9).**
   - Card: `barbbelt`, owns `internal/d2/classtraits.json` (data) and, if a mana buffer field is needed, `internal/resource/`.
   - Change: Barbarian `manaNeed 1` (the Paladin's value, gives `hp hp hp mp`) so clvl 6 to 30 matches SoloLeveling's layout, plus an `MPBuffer 6` equivalent from clvl 6; `UseMP 55` as a drink row. Only if a mana shortage of the main skill is measured (U today).
   - Metric: casts that fall back to a plain swing for lack of mana per 100 casts; mana potions bought per trip.
6. **Andariel poison preparation (B20).**
   - Card: `barbantidote`, owns `internal/boss/encounters.json` (Barbarian row).
   - Change: buy and drink 8 Antidotes at the door when poison resist is under the cap (SoloLeveling's rule, V `andariel.js:27-32`), instead of `preAntidotes 1`, `carryAntidotes 4`.
   - Metric: deaths with the poison state active in the earned Andariel run; antidote gold per attempt.
7. **The Tristram and Countess XP road under clvl 15 is not used (E1, E3, E4).**
   - Card: `barbxproad`, owns `tools/provingground/scenarios/levelfresh.json` (an arm) and the seed registry.
   - Change: an A/B arm "SoloLeveling order": Tristram while clvl under 15, Countess every floor under 15, no field bands between. The row is also OPEN as row 6 of `slecon-reconcile` (S).
   - Metric: game minutes and deaths from clvl 5 to the Andariel attempt against the band plan, on seeds registered before the run.
8. **No earned Barbarian Andariel row, no registered seeds, launcher refuses the class (E7).**
   - Card: `barbrecert`, owns `tools/provingground/scenarios/levelfresh.json`, `data/seeds/heldout.d/andyrecert.json`, then `tools/provingground/andyrecert.sh` (a lab-lane card).
   - Change: copy the Paladin recert row for the Barbarian with the build named; second arm `sololeveling_barbarian_start` (A13).
   - Metric: kills of 8 or more of 10 seeds on the shipping engine, `writes after start: 0`, label Earned (`docs/process/run-labels.md`). Without it every number above stays U.
9. **Strength to 61 by clvl 17 against our Vitality-first stats (A2).**
   - Card: `barbstat`, owns `tools/provingground/scenarios/` (an arm of the same run).
   - Change: arm only, not a table change: the SoloLeveling table is already in the repo.
   - Metric: clvl 17 life and kill time per target in the arena; adopt only on an earned difference.
10. **Taunt and Battle Cry marks (B10, B11).**
    - Card: the existing To Do cards 2121 and 2125 (`kolbotbuffs`, `kolbotbarbmarks`), owns `internal/combat/classdata/profiles.json`.
    - Change: add the marks from SoloLeveling's pre-attack list `[Taunt, Howl, Battle Cry]`; SoloLeveling learns Taunt at clvl 17 and Battle Cry at 19, so the effect before Andariel is small.
    - Metric: none before clvl 19; keep low priority.

## NOT COMPARABLE

- **Merc benefit.** SoloLeveling has no Act 1 merc; ours claims the free Rogue. No row can say what the Rogue is worth, and SoloLeveling's own Andariel result is unknown. (B14)
- **Their Andariel outcome.** No SoloLeveling run log is on this host, so "SoloLeveling kills Andariel at clvl N" is not available; the arena cells in E7 are CHEATED, with a kit that could not cast the main attack. (E6, E7)
- **Whether SoloLeveling dual wields.** Needs a run log or a read of the equip scoring against a starting shield. (G1)
- **XP per minute of its script list against our field bands.** Neither side has Barbarian numbers; our `areaxp.csv` is a table, SoloLeveling has none. (E1)
- **Stat quest points.** Whether Den or Radament give a stat point is U for 1.14d in both tables. (A0)
- **Chest and shrine value.** SoloLeveling opens chests and scans shrines; whether ours does is not read here. (G8, G9)
- **Stock Kolbot version.** The prior-art Kolbot checkout is newer than the one SoloLeveling targeted (its core layout differs): AutoStat, AutoSkill and `getPotion` semantics were read there and assumed unchanged (U).
- **Skills.txt level requirements.** Taken from a third-party data package copy, not from the 1.14d MPQ; the tiers agree with our own test comment (`internal/leveler/aheadhold_test.go:5`) (S).
- **Hardcore values.** Not compared (owner: softcore).
