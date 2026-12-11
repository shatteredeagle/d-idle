# Class audit: Assassin (2026-12-10)

> status: current offline audit, docs only (card classaudit-assassin). Nothing here ran in the game. Tags: V = read or run this session (file, test, command named), S = secondary (a repo doc or an SME note), U = unverified or from memory. Target: classic 1.14d. Earlier audit of the same class: `docs/classes/assassin-gap-2026-11-28.md` (cls2); this page adds the lint mutation test, the d2d source map and the Andariel ordering, and corrects two points of the old page (section 3.2, 3.3).

## 0. Verdict

The Assassin is plan-ready for Normal Act 1 on paper and weak on proof. Three things stand between it and an honest earned Andariel kill:
1. Both default tables break the d2d skill-point rule `clvl >= reqlevel + points held` (V, 37 points), and the build lint has no rule for it, so "0 violations" hides it. The repo contradicts itself on whether the game has that rule (section 1.3).
2. The trap planner has only ever run on a CHEATED clvl 30 hero (V `docs/probes/skill-proof-assassin-paladin-2026-12-01.md`); no earned Assassin run exists. Lightning, Charged Bolt and Death Sentry have never been cast by the bot.
3. A fire-skill name bug (`Fire Blast`, `Dragon Flight`) silently disables the fire immune workaround, and `Dragon Flight` is missing from the capability table (section 3.1).

## 1. Build lint mutation test (rules B1 to B7)

Method (V): detached worktree of `agent/buildlint` (`5a7f08b20`), a scratch Go test (not committed anywhere) that loads the real tables (`LoadTables`, `LoadBuilds`, `LoadCatalog`), takes the real `assassin_sentry_endgame90` table (clean: 0 violations, V) and injects one mutation at a time into a deep copy, then calls `LintBuild` or `LintAll`. `nice -n 19 go test -p 1 ./internal/buildlint`. `go run ./cmd/buildlint --class assassin` prints `0 violations (0 new, 0 allowlisted)` and the allowlist file is empty (V), so the zero is real, not allowlisted.

### 1.1 Result per rule

| Rule | Mutation injected | Caught |
|---|---|---|
| B1 | second skill point in a one-point level row (clvl 10) | yes |
| B1 | quest point with an unknown quest id | yes |
| B1 | eight extra `izual` quest points in one row | yes |
| B2 | Wake of Fire Sentry (req 12) at clvl 5 | yes |
| B2 | Death Sentry (req 30) at clvl 20 | yes |
| B3 | Lightning Sentry with Charged Bolt Sentry replaced | yes |
| B3 | Shock Field replaced everywhere, so Charged Bolt Sentry loses its prerequisite | yes |
| B4 | Paladin skill `Zeal` on an Assassin | yes |
| B4 | 14 extra points into one skill (above 20) | yes |
| B4 | skill name not in the table (`Wake of Inferno`, the display name) | yes |
| B5 | 6 extra stat points at clvl 2 | NO |
| B5 | negative stat row | yes |
| B6 | Assassin removed from the catalogue defaults | yes |
| B6/B7 | default build names a plan table that does not exist | yes (both) |
| B7 | hotkey on a Paladin skill; hotkey on a skill not in the table | yes |
| B7 | respec target that is not a plan table | yes |

### 1.2 Misses (V by the run above, cause by reading `internal/buildlint/lint.go`)

- B5 slack. The stat limit is `5*(clvl-1) + statQuest*difficulties` with every quest stat point allowed from clvl 2. `quest-points.json` has one stat reward (Lam Esen, 5 points), so 15 extra points are legal at clvl 2 for a table that reaches clvl 31 or more (V: the +6 mutation passed). A table that front-loads stats by up to 15 points is accepted. Fix: gate the quest stat points on the quest's act (Lam Esen is Act 3), or at least cap the slack to the difficulties actually reached.
- No per-skill level cap rule (section 1.3). The lint checks only the first point of a skill against its required level (B2); later points are never checked against `reqlevel + points held`.
- The lint trusts `data/capabilities/capabilities.json`. Its Assassin rows say `reason: generated row: class is S (game knowledge, no skills.txt on the build box)`. Cross-check (V, script): for all 26 Assassin skills present in `internal/power/skilldamage.json` (a Skills.txt extract) the required levels agree with the capability table; Claw Mastery, Weapon Block, Quickness, Fade, Cloak of Shadows, Shadow Warrior and Shadow Master are not in the extract (levels S, from game knowledge); prerequisites are S for every skill (the extract has no prerequisite column). `Dragon Flight` is in neither table. So "0 violations" means "consistent with a table that is partly S". An oracle that reads prerequisites from Skills.txt (the d2d fork's `Tables::class_skills`, `components/rules/rules.cpp` `can_learn`) would turn the S into V.
- Stat minimums for kit are not checked (stated in the lint header): the endgame table buys Str and Dex for claws and a Mage Plate (V, table tags) and nothing checks that they meet `weapons.txt` or `armor.txt`.
- Hotkeys and `main_attack` skills are checked to exist and to belong to the class; their `from_clvl` is not checked against the skill's required level (U: reading the lint, no rule covers it; `main_attack` Lightning Sentry from clvl 24 does match the table, V by eye).

### 1.3 The per-skill cap, and a contradiction in the repo

- V: d2d `components/rules/rules.cpp:1513`, `can_learn`: `clvl < class_skill.req_level + points` refuses the point (also max level and prerequisites). The header comment in `components/rules/points.hpp` says the same: "the character level (reqlevel plus the points already in it)".
- V: `internal/points/points_test.go:150` says "the game has no per-level cap: a second point in a level-18 skill at clvl 18 is legal", and `internal/points/legal.go` calls the cap "optional" ("the kolbot rule"). `internal/points/tables_test.go` only logs the breaks, it never fails.
- So one of: the fork's `can_learn` is stricter than game.exe, or the points package is wrong. Neither is settled by a primary source in this audit (U which is right for real 1.14d). The fork is a decomp-derived port; its comment cites reqlevel plus points, which is a specific claim, so I lean to the cap being real (U, lean only).
- Effect if real (V, script over the five Assassin tables): `assassin_fireblast_normal30`: 16 points (Wake of Fire levels 5 to 20, clvl 15 to 29); `assassin_sentry_endgame90`: 21 points (Charged Bolt Sentry levels 5 to 8 at clvl 15 to 18, Lightning Sentry levels 4 to 20 at clvl 26 to 40); the three SoloLeveling tables: 0 (they were generated with the cap). Over all 71 plan tables: 12 tables, 130 points. In play the game refuses the point; what the leveler then does with it is U (not read; the SoloLeveling tables' header says a refused point "waits", the planner behaviour for hand tables was not checked).

## 2. Plan data (V unless tagged)

### 2.1 Rows

| Table | Build id (catalogue) | Role | Rows | Combat profile |
|---|---|---|---|---|
| `assassin_fireblast_normal30` | `assassin_traps`, `classDefault: true`, `defaultVariant` | the fresh Assassin default (also `gear.DefaultBuild("ass")`, `internal/gear/gear.go:384`) | clvl 2..30 | `assassin` (traps ladder) |
| `assassin_sentry_endgame90` | `assassin_traps` second variant `fromLevel 30`; `leveler.EndgameBuildName("assassin")` | endgame alias, opt-in | clvl 2..90 | `assassin` |
| `sololeveling_assassin_start` / `_leveling` / `_trapsin` | `sololeveling_assassin`, group `community`, experimental | opt-in, never default (catalogue validator `validateClassDefaults`) | clvl 2..30 | `assassin` |
| profile `build: martial` | none | no plan table names it; no table has `combat: martial` (grep over `build-*.json`) | n/a | unreachable |

Default choice: `plandata.DefaultForClass` reads the one `classDefault` entry of the catalogue (`internal/plandata/catalog.go:497`); `gear.DefaultBuild` and `leveler` freshBuild give the same table. The catalogue validator rejects a class with vetted builds and no default or a community order as default (V `catalog.go:219-239`).

### 2.2 Names

The tables use Skills.txt keys, the game shows other names: `Fire Trauma` = Fire Blast, `Shock Field` = Shock Web, `Quickness` = Burst of Speed, `Wake of Fire Sentry` = Wake of Fire, `Inferno Sentry` = Wake of Inferno, `Royal Strike` = Phoenix Strike (V: capability `reason` strings and the unlocks file note). Dragon Flight has no row anywhere in the Go data (V grep).

### 2.3 Against a veteran build

Veteran references (S): Maxroll Assassin leveling and Lightning Sentry guide quoted in `docs/classes/assassin.md` (fetched earlier by another agent; not re-fetched today; the Maxroll text is D2R Season 14, the skill points and order are the same in 1.14d as far as I know, U).

| Item | Our table | Veteran | Smell |
|---|---|---|---|
| Opening | Fire Blast 2-5, Claw Mastery from Den, Burst of Speed 5 points 6-10, Fire Blast 11, Wake of Fire from 12 (normal30) | the same (S, `build-assassin_fireblast_normal30.json` tags: Maxroll plus Icy Veins) | fine |
| Normal 30 | Wake of Fire to 20 by clvl 29, Fire Blast 8 | Wake of Fire from 12, Fire Blast on bosses | fine, but the points land later than the cap allows (1.3) |
| Trap final | Lightning Sentry 20 by clvl 40, Death Sentry 20 by 72, Charged Bolt 20 by 82, Shock Field about 20, Fire Blast 20 at 90; 1 each Psychic Hammer, Claw Mastery, Cloak, Fade, Weapon Block, Mind Blast, Burst of Speed | Lightning Sentry, Charged Bolt Sentry, Shock Web, Death Sentry, Fire Blast, 1 each Burst, Fade, Cloak, Mind Blast, Weapon Block (S, table tags quote Maxroll) | matches the Maxroll end state; Maxroll respecs at 36-38, our table never respecs (`respec.enabled false`) |
| Order smell | Shock Field and Psychic Hammer at clvl 9-11, Charged Bolt only from 12 | Shock Web is a prerequisite of Charged Bolt Sentry, Psychic Hammer of Cloak | Psychic Hammer bought at clvl 10 but needed at 19 (one point of early damage skill lost; minor, U) |
| Never bought | Shadow Warrior, Shadow Master, Venom, any martial art | veterans of the trapsin skip them too (S) | profile lists Shadow Warrior/Master as the shadow group, but no default table buys them, so the shadow group never fires (V profile, V table) |

Stat smell: normal30 puts Energy 10 at clvl 2-3, then Vitality, Strength 5 at 11, 15 at 22-25; Dexterity 0. Consistent with Maxroll (S table tags). Endgame table puts Dex and Str 57 for claws at 50 (table tags).

### 2.4 Points that are never cast

The default profile (V `internal/combat/classdata/profiles.json`, `assassin` default) casts: Fire Trauma and Attack as band, four traps, Quickness/Fade as buffs, shadow group. It has no `marks` row for Cloak of Shadows and no rule for Mind Blast, Psychic Hammer or Venom (the martial profile has Cloak and Venom). So Cloak of Shadows (clvl 19) and Mind Blast (41) are bought and never used by the default build; Weapon Block and Claw Mastery are passives and fine (U that Claw Mastery applies, see 3.2). Cost is small (4 points), but "points modelled with fidelity" is not met for these skills.

## 3. Skill fidelity map

Columns: d2d = the fork source (the private d2d fork checkout, HEAD `2d84307d0`, local checkout, not an upstream claim); bot = `internal/combat` and `classdata`; V means a file or test exists, not that the model matches game.exe (the fork's own differentials are out of scope here).

| Skill (internal name) | d2d | Bot / data |
|---|---|---|
| Fire Blast (`Fire Trauma`, 251) | V: `ServerDoFunction` row, `test_start_attackrate.cpp` etc. (grep) | V: band attack, capability row projectile range 8, proven by the cheated 12-01 run (982 kills) |
| Shock Web, Blade Sentinel | V: `kBladeSentinel`, `test_blade_sentinel.cpp`; Shock Web via `kTrap` | Shock Web: no layout key, never cast (table buys it as prerequisite / synergy); Blade Sentinel: capability row only |
| Wake of Fire, Wake of Inferno | V: `kTrap` (`FUN_005d6170`), `test_sentry_breath.cpp` (inferno sentry breath) | Wake of Fire: V trap planner proven cheated (570 `combat trap` lines); Inferno Sentry: capability row, not in the `traps` ladder |
| Charged Bolt Sentry, Lightning Sentry | V: `kTrap`, scattered bolts (`kScatteredBolts`) | on the ladder and keys f6/f7; never cast live (U, `trap.go` header says no Assassin ever laid a trap, now outdated by the 12-01 run for Wake of Fire only) |
| Death Sentry | V: MonAI 104 DeathSentry (`components/rules/ai/pets.hpp:831`), corpse blast | V offline: `TestDeathSentrySharesTheCorpseReservation` (gap doc); corpse pick `aimcorpse.go`; never cast live |
| Blade Fury, Blade Shield | V: `kBladeFury`, `kBladeShield`, `test_blade_shield.cpp` | capability rows only, not played (fine, no build uses them) |
| Tiger Strike, Cobra Strike, Phoenix Strike (`Royal Strike`) | V: `kChargeUp`, `charge_bonus` in `skills.hpp`, `test_skills.cpp:127` | martial profile band names them; combat has `KindCharged` (`internal/combat/skills.go:35`) and `d2dctl/combat_reads.go` reads the charges held; no plan table, so unreachable; two-step timing is called "not used" in `docs/classes/assassin.md` |
| Fists of Fire, Claws of Thunder, Blades of Ice | V: `kElementalChargeUp`, 5 tests | capability rows only |
| Dragon Talon, Claw, Tail | V: `kDragonTalon`, 5 tests | Talon in the martial profile; `Dragon Claw` in the immune workaround (cold); Tail capability row |
| Dragon Flight (275 in the game, id from memory, U) | V: `kDragonFlight = 52`, 6 tests (`test_dragon_flight_events.cpp`) | no capability row, no profile entry; `rules.go:271` lists it under fire with a name that matches no row |
| Claw Mastery, Weapon Block | Weapon Block V: stat 348 `weapon_block` in `combat.hpp:80` (two claws only), 1 test; Claw Mastery: no named code (U: passive stats from Skills.txt, not checked) | passive capability rows; claws not special-cased in gear (grep: only a comment in `resource/earlygear.go`) |
| Burst of Speed (`Quickness`), Fade, Venom | V: `kSelfState` (`FUN_005c9480`: Burst of Speed, Fade, Venom), `test_venom_state.cpp`, `test_warp_fade_skill.cpp` | buffs `[[Quickness, Fade]]` in the default profile, `[Fade, Quickness], [Venom]` in martial; recast logic shared (`buffrecast_test.go`) |
| Psychic Hammer, Mind Blast, Cloak of Shadows | V: `kPsychicHammer`, `kMindBlast`, `kCloakOfShadows`, `test_cloak_of_shadows.cpp` | Cloak: martial profile mark only; Psychic Hammer and Mind Blast: capability rows, no rule |
| Shadow Warrior, Shadow Master | V: `components/rules/ai/shadows.hpp`, `test_shadow_venom.cpp` | shadow group, exclusive, `afterFight`, `KeepShadow` (`assassin.go:101`); never cast live; shares the 5-trap cap in the real game (U, `docs/classes/assassin.md`) |

### 3.1 What the bot does with a skill it does not model (grep, V)

- `SelectProfileChecked` returns an error for an unknown class or profile id; it never returns the Sorceress (V `classdata.go:587`). When the class profile uses none of the known skills it picks the profile using the most (`classdata.go:596-614`); an Assassin with only martial skills on the default profile scores 0 everywhere and keeps the Assassin profile (V by reading). The doc comment still says "ties: the Sorceress"; the code does not (comment is stale, U that it is only cosmetic).
- A skill without a layout key is simply not bound or cast; there is no warning (V: `KnownSkills` binds layout skills only, `telekey.go` note). The lint (B4) catches unknown skills in tables, not "table buys it, profile never casts it" (section 2.4).
- Bug (V by grep): `classOptions[d2.Assassin]` in `internal/combat/rules.go:271` names `"Fire Blast"` and `"Dragon Flight"`. The skill name is `Fire Trauma` and `Dragon Flight` has no row. The comment on `classOptions` says "names from memory of skills.txt". Effect: against a fire immune target `ImmuneWorkaround` returns a skill name the fighter cannot resolve (U, did not trace the consumer further).
- The old gap doc flagged the same `Dragon Flight` row; it is still open.

### 3.2 Placed objects

The bot models traps as placed objects (V): `internal/combat/trap.go` (planner, per-skill caps, age, lay point on the pack centre, Death Sentry on corpses), `assassin.go` (`pickTrapTarget`, `assassinTick`, five-trap cap `maxTraps`), `druid.go` (`CountAssassinPets`, census of AI 410-415 units). `trapClassGuess` is empty on purpose: which monster class each sentry makes is learned at run time. Correction to the old page: "no Assassin ever laid a trap" is no longer true. The 12-01 cheated run logged 570 Wake of Fire `combat trap` lines (V `docs/probes/skill-proof-assassin-paladin-2026-12-01.md` section 1), but that hero had `writes after start: 0` only after a SETUP at clvl 30, so it is mechanics evidence only. Whether the learned-class map filled (`trap learned` lines) is not reported there (U).

### 3.3 Charge-ups

d2d models them fully (V `skills.hpp` lines 738-758: Tiger Strike ED per charge, Cobra Strike steals, elemental finishers, `progressive_tohit`). The bot has the vocabulary (`KindCharged`, charges read) but no table and no profile row reachable, and the plan doc rejects martial arts for "input complexity". A martial Assassin is therefore a build gap, not a bug. It does not block an Andariel kill.

## 4. Earned run to the Andariel kill

Chain (S, `docs/research/andariel-chain-needs.md`, from 2026-10-31 and possibly stale): Den, Blood Raven (clvl 9 and 250 gold gate), Andariel floor 15 with a living merc, 20 without. That doc is class-neutral; the Assassin differs only in the combat part. Andariel facts (V `docs/research/andariel-fight-anatomy-2026-12-04.md`): 1024 life in the lab cells, about 10 to 12 life per second taken, poison before the pull; Paladin/Sorceress cells show the kill-time to survival ratio is the lever (1.0 to 3.7). Her resistances are U there (not read); Wake of Fire is fire, so the answer needs a monstats read (U).

### 4.1 Gaps, ranked by how much they can stop a kill

| # | Gap | Evidence | Stops a kill? |
|---|---|---|---|
| 1 | No earned (uncheated) Assassin run of any length; trap planner proven only on a CHEATED clvl 30 | skill-proof 12-01; `assassin.level-1-30` and `assassin.earned-act2` rows exist in `tools/provingground/scenarios/amazon-assassin.json` (V) but no result doc for them (grep over `docs/probes`: none) | yes, unknown until run |
| 2 | Boss fight never tried: Wake of Fire damage on a 1024 life boss, trap lay point vs a moving boss, Fire Blast kill time | Andariel cells cover Paladin and Sorceress only | yes (damage ratio unknown) |
| 3 | Plan tables above the d2d cap (1.3), contradiction unresolved | section 1.3 | partly: Wake of Fire is 1 to 4 levels lower than planned at clvl 15 to 25, which lengthens the kill |
| 4 | Fire immune workaround names (3.1) | `rules.go:271` | no for Andariel Normal (U), yes for later fire immunes |
| 5 | `NeedsWeapon(Assassin)` is true (`resource/earlygear.go:14`) although the tables say no weapon is required (V table tag: Fire Blast and traps need none, `itypea` empty in skills.txt) | the early gear policy may chase claws and katars for a hero that does not need one (U effect) | no, wastes trips |
| 6 | Mana: Fire Blast 3, Wake of Fire 13 base mana at level 1 (V `skilldamage.json` mana column); Energy 10 points only | endgame table puts no Energy at all | maybe in long fights (U) |
| 7 | Never-cast points (Cloak, Mind Blast, Psychic Hammer) and the idle shadow group | 2.4, 2.3 | no |
| 8 | Martial arts, Dragon Flight, Blade skills: no table | 3.3 | no (variety, not Andariel) |
| 9 | Lint blind spots (1.2) | section 1 | no, but lets the next table repeat gap 3 |

### 4.2 Ordered cards

Sizes in agent runs (one card, one PR). Worker-host nights are the 23:00 to 07:00 EST window for heavy lab runs (the ops overlay rules); offline work runs any hour at nice 19.

1. `skillcap-oracle` (offline, 0 nights). Title: settle the per-skill point cap. Owns: `docs/probes/skill-cap-2026-12-xx.md`, and only after it is settled `internal/buildlint/`, `internal/points/points_test.go`. Acceptance: a primary source (game.exe FUN_004ac200 read by the decomp agent, or the fork `can_learn` differential against game.exe) says whether `clvl >= reqlevel + points` holds; the contradiction between `points_test.go:150` and `rules.cpp:1513` is resolved in one direction; if the cap is real, a lint rule B8 (per-skill cap) and B5 quest-stat timing are added with mutation tests (the cases of section 1.1 as the fixture, plus the two misses).
2. `assassin-tablefix` (after 1; offline, 0 nights). Owns: `internal/plandata/build-assassin_*.json`, `internal/plandata/build-catalog.json` text only if needed. Acceptance: both Assassin default tables pass the new rule; skill order keeps the Maxroll end state; two-build test (one other class) stays green; per-package `go test -p 1`.
3. `assassin-namefix` (offline, 0 nights, independent of 1). Owns: `internal/combat/rules.go`, `data/capabilities/capabilities.json`, tests. Acceptance: `classOptions[Assassin]` names resolve to capability rows (a test asserts every name is a row), a `Dragon Flight` row with level and prerequisites from the Skills.txt extract, and `NeedsWeapon` for the Assassin follows the build (data field) rather than a class constant, with a test on two builds.
4. `assassin-earned-1-30` (1 night, 3 seeds at nice 19, hidden instance). Owns: result doc `docs/probes/assassin-earned-1-30-2026-12-xx.md` (and `tools/provingground/scenarios/amazon-assassin.json` only to fix a row). Acceptance: fresh hero, `writes after start: 0`, scenario `assassin.level-1-30`, at least one `combat trap` line, deaths and clvl pace reported per seed, the `trap learned` lines listed so `trapClassGuess` can be filled (V when seen), labelled Unverified/Verified/Earned per `docs/process/run-labels.md`.
5. `assassin-andariel-arena` (1 night). Owns: scenario row and `docs/probes/assassin-andariel-arena-2026-12-xx.md`. Acceptance: the Andariel arena cells (clvl 14, 16, 18, 20, same method as the Paladin/Sorceress sweep) for `assassin_fireblast_normal30` with kill time, survival time and their ratio per cell; her resistances read from the monstats extract (V) and the trap lay point behaviour on a moving boss described. Outcome feeds the floor, not tuning.
6. `assassin-earned-act1` (2 nights). Owns: result doc; code only if the run finds a defect named in the doc. Acceptance: earned run Den to Andariel on the default table; Andariel kill or a named blocker with the log line; floors from card 5 used; honest label.
7. Later, only after the owner picks the build: `assassin-martial-table` (charge-up grammar, new combat logic), `assassin-cloak-mindblast-rules` (give the bought-but-idle skills a profile rule or drop the points from the endgame table). Not on the Andariel path.

Not a card: the hotkey blocks of the plan tables (`F1..F8`) differ from the profile `layout` (profile: Wake of Fire on f2, table: Quickness on F2). I found no consumer of the table `hotkeys` field in `internal/` (grep for `.Hotkeys` shows only the fighter's own key map), so the profile layout wins by default (U, one reader should confirm).

## 5. Dead ends and limits

- No `Skills.txt` is on this box (the capability rows say so), so prerequisites stay S. The d2d fork binary loads it; a one-shot dump through the fork's `Tables` would turn them into V (part of card 1 or its own card).
- Maxroll was not re-fetched today; the veteran columns repeat `docs/classes/assassin.md` (S).
- The d2d "V" in section 3 means the model exists and has a test; it does not say the model matches game.exe. Differential evidence for the Assassin skills is in the fork's own parity logs and was not read.
