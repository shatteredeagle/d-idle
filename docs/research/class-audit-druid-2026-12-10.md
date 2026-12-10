# Druid class audit: build lint mutation test, plan data, skill fidelity, gaps to an earned Andariel kill

> status: current (card druidaudit, 2026-12-10). Docs only; no Go change, no game. Modelled on `docs/research/class-audit-amazon-2026-12-10.md` (branch `agent/audit-amazon`, queued #2734). Read-only inputs: the build lint of branch `agent/buildlint` (queued #2730, tip `5a7f08b20`, not on main yet), the plan tables and combat profiles on main, the d2d fork's `src/components` tree.

Tags: **V** read or ran by this card (file, test or command named), **S** secondary (an older doc of ours, named), **U** unverified or from memory. Target: classic 1.14d, not D2R. Mutation runs were done in a scratch copy of the lint branch with a temporary test (not committed anywhere); commands in "Reproduce".

## Summary

1. **The lint's "0 violations" for the Druid is real for B1 to B4, B6 and B7 and wrong for B5.** Every injected fault of those rules fires (V section 1). B5 accepts 6 to 10 stat points at clvl 2 on a 30-level table and up to 20 on a 90-level one (limit = 5 per level plus the Lam Esen 5 times the difficulties, credited from the first row). It also does not see a hotkey or main-attack skill that is never bought, a default that disagrees between catalogue and Go, or the per-level skill cap.
2. **The default Druid is a pure fire line with no Energy, no defence skill and no summon** (`druid_fire_normal30`: Firestorm, Molten Boulder 2, Fissure to 19 by clvl 30; stats Vit plus 34 Str points, 0 Energy and 0 Dex; V). The class SME's own path buys 3 Energy at clvl 2, Arctic Blast and Cyclone Armor at 17/18, Raven, Spirit Wolf, Oak Sage and Dire Wolf, and its readiness row asks for Cyclone Armor before Andariel (S `docs/sme/class-druid.md` sections 3, 4, 10). The default table buys none of it, and the combat profile's buff ladder (Cyclone Armor) and the chores defaults (Oak Sage, Cyclone Armor, "Raven", "Creeper", "Wolves") are inert for it.
3. **No shapeshift handling exists in the bot, by design** (no match for form, Werewolf or Werebear in `internal/`, V grep). No default or catalogue table buys a form skill, so the town problem (portal scroll, belt, trade in form) cannot arise today. It would arise at the first shapeshifter build. Nothing reverts to human form.
4. **The "no Druid skill was ever cast live" claim in the capability table and `docs/process/druid-support.md` is stale**: the 2026-12-01 skill proof cast Firestorm 1117 times, Eruption 502, Tornado 858, Arctic Blast 270, Cyclone Armor 45 (CHEATED hero, mechanics only; S `docs/probes/skill-proof-druid-2026-12-01.md`), but `data/capabilities/proven.json` has no Druid row (V grep) and every Druid skill still reads `experimental` or `unsupported`.
5. **No earned Druid run exists** (V: the three `druid.*` scenarios say "NOT run yet"). The board holds the Druid to the generic caster row, clvl 18 (V `actgates.json`, `families.json`, the family tagged UNSURE).

## 1. Build lint mutation test for the Druid (V)

Method: scratch copy of the `agent/buildlint` tree, a temporary test loading the real tables (`LoadTables`, `LoadBuilds`, `LoadCatalog`), cloning a real Druid table (`druid_fire_normal30`, `druid_fire_guide`, `druid_tornado_endgame90`), injecting one fault, calling `LintBuild` or `LintAll`. Baseline: 0 violations on all three tables (and `go run ./cmd/buildlint --class druid` in the lint worktree prints 0 violations, V).

| Rule | Injected fault | Result |
|---|---|---|
| B1 | 2 level points in the clvl-2 row; extra point at clvl 30; a second Den point; 4 Izual points (pays 2) | all flagged (`level-points`, `quest:den_of_evil`, `quest:izual`) |
| B2 | Fissure (Eruption) at clvl 8 (needs 12); Cyclone Armor at 10 (12); Hurricane at 12 (30) | all flagged |
| B3 | Eruption without Molten Boulder; Spirit Wolf without Raven | flagged (`Eruption<-Molten Boulder`, `Summon Spirit Wolf<-Raven`) |
| B4 | Fire Ball (Sorceress skill); typo "Fissure" (the table name is Eruption); zero-point entry; 25 points in Firestorm | flagged (`/class`, `/unknown`, `/points`, `/max`) |
| B5 | 6 stat points in the clvl-2 row, `druid_fire_normal30` | **NOT flagged**; 10 also passes, 15 is flagged (slack 5 on a 30-level table) |
| B5 | 10, 15, 20 stat points at clvl 2, `druid_tornado_endgame90` | **NOT flagged**; 25 is flagged (slack 15 on a 90-level table) |
| B5 | a negative stat entry | flagged |
| B6 | Druid removed from catalogue defaults; default build with no tables | flagged |
| B6 | catalogue default switched to `druid_tornado` while `gear.DefaultBuild("druid")` says `druid_fire_normal30` | **NOT flagged** (no parity rule) |
| B7 | Sorceress hotkey; typo hotkey; catalogue names a table that does not exist | all flagged |

**B5 miss, measured:** `lint.go` limit is `5*(clvl-1) + statQuest*diffs` with `statQuest` the sum of every quest's stat reward (Lam Esen, 5) and `diffs` 3 past clvl 30, so the quest allowance exists from the first row. Same finding as the Amazon's.

**Gaps the lint does not see** (V by mutation or script):

| Gap | Evidence | Real Druid instance |
|---|---|---|
| Hotkey or main-attack skill never bought, or bought after its `from_clvl` | `druid_tornado_endgame90` with every skill row removed: 0 violations; with only Tornado removed the sole hit is `Hurricane<-Tornado` (a prerequisite, not ownership); `druid_fire_normal30` without Firestorm and Eruption: one hit, `Molten Boulder<-Firestorm` | `druid_tornado_endgame90`: Twister is main attack and hotkey F2 from clvl 18, first point at 21; Tornado from 24, first point at 26 (the Izual tag); Hurricane hotkey F6 from 30, first point at 44. The data lies for 2 to 14 levels (V `TestHotkeyTiming` output) |
| Catalogue default vs the Go maps | default switched in the catalogue: 0 violations | none today: catalogue `druid_fire` (default), `gear.DefaultBuild` `druid_fire_normal30`, `endgameBuild` `druid_tornado_endgame90` agree (V) |
| Skill points stranded | all skill entries removed: 0 violations | `druid_tornado_endgame90` carries rows 3 to 5 with empty `skills` (points saved by design, its schema text says so) |
| Per-level skill cap (clvl - req + 1) | `TestCapDruid`: `druid_fire_guide` clvl 15 Eruption 5 > cap 4; `druid_tornado_endgame90` Cyclone Armor one level above the cap at clvl 15 to 20 (6 rows) | U whether 1.14d enforces the cap; the older gap doc says the cap rows are "left" for the guide (S `docs/classes/druid-gap-2026-11-28.md` AC 3) and that the tornado table was rearranged to respect it in rows 6 to 11, yet 6 rows of Cyclone Armor still exceed it now |
| Quest-point timing | not checked by the lint | tornado table Den at 8, Radament 15, Izual 26 (the table says "U timing") |

## 2. Plan data and the default build

| Table | Role | Class default? | Notes (V, `internal/plandata`) |
|---|---|---|---|
| `druid_fire_normal30` | catalogue `druid_fire` default variant, `gear.DefaultBuild("druid")`, `levelplan-normal.json` and `act2plan.json` build, combat profile `druid` | yes (a fresh Druid) | clvl 2..30. Firestorm 1 to 5 (Den point at 5), Molten Boulder 6 and 7, Firestorm 8 to 11, Eruption (Fissure) from 12 every level, Radament and 2 Izual points into Firestorm. Firestorm 12, Molten Boulder 2, Eruption 19 at clvl 30. Stats: Vit 5 per level except Str 5 at clvl 12, 13, 22 to 25 (4 at 26); Energy 0, Dex 0 throughout |
| `druid_fire_guide` | catalogue second variant, opt-in (`levelerBuild druid_fire_guide`), tier experimental, combat `fire`, rows 2..99 generated from `internal/buildfile/testdata/druid-fire-guide.json` | no | Firestorm to 5, Molten Boulder at 7, Eruption from 12, Oak Sage 16, Arctic Blast 17, Cyclone Armor 18, Volcano 24, Izual points into Molten Boulder; Vit and Str only, rows 44 to 99 are Vit-only |
| `druid_tornado_endgame90` | `endgameBuild["druid"]` (selector `endgame`), catalogue `druid_tornado`, combat `tornado`, `mana_heavy` | endgame default | clvl 2..90. Raven 2, Spirit Wolf + Oak Sage + Arctic Blast 6, Cyclone Armor 12 to 20 (9 level points plus the Radament point), Twister 21 to 25, Tornado from 26, Hurricane from 44, Fenris 61, Grizzly 62; Str to 43 by 24 for a Spirit sword; points saved in rows 3 to 5 |
| `sololeveling_druid_{start,leveling,wind,elemental,fury,rabies}` | catalogue group `community`, opt-in, experimental | never | transcribed from a public bot (rewritten as data); `fury` and `rabies` are shapeshift orders, see section 3 |

How the default is chosen (V): `leveler.SelectBuild` calls `DefaultBuildName`, whose Go map `defaultBuild` has only Sorceress and Paladin, then `gear.DefaultBuild`, a Go `switch` on the class code (`dru` returns `druid_fire_normal30`). `endgame` resolves through the Go map `endgameBuild`. The catalogue serves the UI and `autoallocwire.go`. The same "builds are data" breach as the Amazon's; consistent today.

Sanity against a veteran build (S: the repo's SME file and Maxroll leveling notes; no new fetch this card; the d2-sme agent was not run):

- **Fire Normal table**: the early order (Firestorm 5, Molten Boulder 2, Firestorm to 9, Fissure at 12) matches Maxroll's and the SME path to clvl 16 (S `docs/sme/class-druid.md` section 4, `docs/classes/druid.md`). It diverges after: every point from clvl 12 to 30 goes to Fissure, so Fissure 19 and Firestorm 12 at clvl 30, against the SME's Fissure 10, Volcano 1 to 6, Cyclone Armor and the summon chain. The SME's mana arithmetic (pool about 64 at clvl 20, Fissure 15 flat, Firestorm 4) says Fissure 19 buys a skill the hero can cast four times (S section 3, T numbers). U whether Fissure 19 beats the SME split in Normal; the missing parts are not damage skills but the survival layer.
- **No Energy**: the SME puts 3 Energy at clvl 2 (S section 3); the default table puts none, and no Dex either. U for the effect at clvl 12 (3 points are +6 mana of about 50).
- **No Cyclone Armor, no Raven, no Oak Sage, no Spirit Wolf** in the default, although the SME readiness row for Andariel says "Cyclone Armor cast before the fight" and the weak-early-defence verdict calls them life savers (S sections 0, 3, 10). `unlocks-druid.json` says "No normal30 table spends it any more (2026-11-30); only the druid_fire_guide table buys it". The gap doc proposed Arctic Blast and Cyclone Armor at 17 and 18 as "SME change 3", not applied, "low confidence, and the ready table asks for Cyclone Armor before Andariel" (S gap doc). The table and its readiness source disagree and no one has decided.
- **`druid_tornado_endgame90`** has the end state of the Maxroll Tornado/Hurricane build with no respec (V table tags), with the cost of 10 points in Cyclone Armor by clvl 20 and Arctic Blast as the only early attack until 18; it is a Hell build whose Normal opening is Raven (clvl 2 to 5: Raven plus a staff) then Arctic Blast, which the SME rates "bad early" (S section 9). If `--build endgame` means the owner's "same default per class", this opening is a weak first 25 levels (U, needs an SME read).
- A Druid default that survives is closer to the SME path (Firestorm, Fissure, 1 each of Arctic Blast, Cyclone Armor, Raven, Spirit Wolf, Oak Sage) than to either shipped table. U which shape the owner wants; section 4 card DA3 proposes the SME path as a third table, not a rewrite.

`leveler.ParseBuild` still defaults an empty class to `"sorceress"` (V `build.go:145`); `LoadBuild` rejects a table without `class` and `combat` first, so shipped tables cannot reach it. `SelectProfile` documents "ties: the Sorceress" when a hero's skills match no profile (V `classdata.go:586`): a Druid with a skill set the profile does not use gets scored across all classes. Both are AGENTS.md "no silent Sorceress fallback" cases; neither bit a Druid in anything I read.

## 3. Skill fidelity, per skill

Columns: **cap** = capability tier and reqLevel from `data/capabilities/capabilities.json` (`reqSkills` checked by B2/B3 and, for the Druid, consistent with `docs/sme/class-druid.md` section 2; the table says S, not V, for non-Sorceress rows); **combat** = `internal/combat/classdata` (`skills.json` kind, profile use); **plan** = which tables buy it; **d2d** = grep of the private d2d fork checkout (`src/components`) (S: not re-run; the only differential V is `docs/research/skdruid-trace.md`: 0 of 27,800 calc cells differ, effects not run).

| Skill | cap | combat | plan | d2d and notes |
|---|---|---|---|---|
| Firestorm | req 1, experimental | `ground`, range 14; band opener and fallback in every fire profile | fire normal30, guide | `fight/missiles.cpp`, `skills.cpp`. Cast live 1117 times (skill proof, CHEATED) |
| Molten Boulder | 6 | ground 20; band fallback, **never selected** (skill proof: 0 casts) | fire tables (prerequisite) | `missile_damage.hpp`, `fight/missiles.cpp`; also physical half. Not in the immunity table |
| Eruption (Fissure) | 12 | ground 20, aim rule `cluster` radius 3 (U guess); main attack from 12 | fire tables | cast live 502 times; **the immunity table names it "Fissure", which matches no skill**, see below |
| Volcano | 24 | ground 25; layout key F6, in the default band only for the `elemental` profile from 30 | guide (1 point) | `rules/combat/missiles.cpp`. Not cast live |
| Armageddon | 30 | **no `skills.json` row**; buff ladder only in `elemental` | none | d2d `states.cpp` (do 124 storm, Param4 first strike); no recast clock in the bot (U) |
| Arctic Blast | 6 | bolt 10, hold; band for `tornado` from 6 | tornado, guide (prereq) | modelled via missiles; cast live 270 times |
| Cyclone Armor | 12, buff | buff ladder entry in every Druid profile; recast clock is a guess (state number not read, S capability reason) | tornado, guide | d2d: absorb pool, `cyclone_take`, aurastate `cyclonearmor`. Cast 45 times in the proof; absorb effect U |
| Twister | 18 | bolt 15; tornado band 18 to 23 | tornado | `fight/missiles.cpp`; flight unverified (skdruid-trace D1) |
| Tornado | 24 | bolt 15; tornado band from 24; aim without the random offset Kolbot uses (S capability reason) | tornado (from 26) | cast live 858 times, kills; erratic flight U |
| Hurricane | 30 | `skills.json` buff; in the `tornado` and `elemental` buff ladders; **cannot be cast in town, no recast clock** (S) | tornado from 44 | `test_hurricane_pulse.cpp`, `test_hurricane_debris.cpp` exist in d2d (V file names); never cast live |
| Raven | 1 | summon; census class 419 U; `tornado` layout F8; main attack clvl 1 to 5 in the tornado table | tornado (clvl 2) | `test_raven_summon.cpp`; skill proof: cast once, `no_effect`, census read 0 pets (U whether it stood) |
| Summon Spirit Wolf, Dire Wolf (Fenris), Grizzly | 6 / 18 / 30 | summon groups with guessed caps (5, 3, 1; U) | tornado (Fenris 61, Grizzly 62) | `test_pet_caps.cpp`, `pets.cpp`, `summons.cpp`; skdruid-trace: caps match game (V run) |
| Oak Sage, Heart of Wolverine, Spirit of Barbs | 6 / 18 / 30 | summon group `spirit`, exclusive; which census class is which U | tornado (Oak Sage); Heart and Barbs in no table | totem AI in d2d; no live proof |
| Plague Poppy, Cycle of Life, Vines | 1 / 12 / 24 | `skills.json` summon rows; census counts vines; **only the `elemental` profile has a `vine` group**, no table buys them | none | the chores default lists "Creeper", a name no table or `skills.json` row has (V) |
| Werewolf (Wearwolf), Werebear (Wearbear), Lycanthropy (Shape Shifting) | 1 / 6 / 1 | **Wearwolf, Wearbear and Shape Shifting have no `skills.json` row** (V) | none (SoloLeveling `fury`/`rabies` only) | d2d models the form: `ServerDoFunction::kShapeShift` (do 116) with shift back (`fight/states.cpp:157`, `strike.cpp`). The bot never casts a form |
| Feral Rage, Maul, Rabies, Fire Claws, Hunger, Shock Wave, Fury | 12 to 30, `unsupported` | melee rows (Hunger has none); nothing enters a form | none | modelled in d2d (missile/damage files); unusable by the bot until a form exists |

What is **not** modelled or wrong, each V by file:

1. **Immunity workaround table** `internal/combat/rules.go:266`: `classOptions[Druid]` = Fire {"Fissure", "Volcano", "Fire Claws"}, Cold {"Arctic Blast", "Twister"}, Lightning {"Shock Wave"}, Physical {"Maul", "Feral Rage"}. "Fissure" is the D2R/community name; the skill is `Eruption`, so the fire entry never matches the one skill the default table owns. Firestorm and Molten Boulder (the Normal workhorses) are absent; the Lightning and Physical entries are form skills (unusable) and miss Tornado, Twister, Hurricane. The function is only called to log a line at `fight.go:706` (the target is ignored either way), so today's effect is a misleading log, not a lost kill. Against a fire-immune pack the fire Druid ignores it and swings the staff, the same as the Amazon's `Attack` fallback. The SME counts 0 fire immune types in Normal Act 1 and 1 (Fire Golem) outside it (S section 8), so this is a Nightmare problem.
2. **Shapeshifting** is a hard "none": no verb, no state read, no form-aware hotkey, no revert for portal scrolls, belt, trade, stash or shop (no hit for any form term in `internal/`, V grep). Facts a card must start from (S `docs/sme/class-druid.md`, `docs/process/druid-support.md` D7): the Druid cannot cast Firestorm or Fissure while shapeshifted; the capability reasons say so for all 11 form rows. In classic 1.14d town menus and potions are unavailable in form (U from memory, not read in any file here); the bot would need the revert, the form recast clock (state read) and a rule against portal use in form. Lycanthropy lengthens the form (U exact duration).
3. **Summon and minion tracking** is a census by monster class id (`internal/combat/druid.go`, 419 to 428, "which skill makes which class is U"). Skill proof: all three summons logged `cast expect failed no_effect` and `pets=0 grew=false`, cast once and never recast; the census was not observed in the row (S `skill-proof-druid` findings; `read.minions` still reports nothing in a Proving Ground row). So pet upkeep is unproven and possibly wrong in both directions: a recast loop (paid mana, "no growth", `capSeen` set to 0) or a pet never counted. `combat.deliveryUpkeep` (shadow mode 1, driver mode 2) is the replacement path; the Druid still runs the old `druidTick` unless the knob is 2 (V `classTick`).
4. **Class-literal check** (V grep of `internal/combat`, `plandata`, `leveler`, `gear`): the Druid is a first-class key in `classByCode`, `classOptions`, `prefs.go` (caster values: staff/wand/orb bonus; pelts are U), potion factor, panel case, merc auras (`classtraits.json`: Defiance, Holy Freeze, Defiance; S), `boss_levels.go` (14/13/11/10 like every class), `act2plan.json` and `levelplan-normal.json` (life gates from the ready table, 190 at Andariel; S). The Sorceress-bound helpers `attackOrder`, `buffOrder`, `Layout` (`skills.go:126-135`) have no caller (same as the Amazon audit).
5. **Capability and proof state drift**: `capabilities.json` reasons still say "no Druid skill was ever seen cast in a game" (V); `proven.json` has no Druid entries (V grep). The skill proof proposed Eruption, Firestorm, Tornado, Arctic Blast, Cyclone Armor as proven (CHEATED, mechanics only, one seed) and never wrote them.
6. **`chores-defaults.json` Druid row** lists summons `["Raven", "Creeper", "Wolves"]` and buffs `["Oak Sage", "Cyclone Armor"]`: "Creeper" and "Wolves" are not skills.txt names; the default table buys none of the four real skills. A silent data mismatch the lint does not see (it reads plan tables only).
7. **Mana**: the SME's rule "attack with Firestorm, cast Fissure above 60 percent mana" is in no profile (druid-support D9); the band lists Eruption first, so the hero casts Fissure until the pool is empty and falls to the low-mana ladder (S `fight.go:728`, `lowMana`). The soak scenario (`druid.soak-3h-kit`) is the planned check and has not run.
8. **Gear**: the SME's no-respec path needs a staff with low Str and eventually a Leaf; the upgrade advisor has no Druid ladder (S druid-support D10). Prefs treat a staff, wand or orb as caster base; Druid pelts are "U and refused" for the merc, nothing says the hero wears them.

## 4. What an honest earned Druid run to the Andariel kill needs

Evidence in hand: none earned. The three Druid scenarios (`druid.level-1-30`, `druid.earned-act2`, `druid.soak-3h-kit`, `tools/provingground/scenarios/cls-druid-barbarian.json`) are marked "NOT run yet" with the Necromancer's budgets as guesses (V). The `points.druid-fire-lands-at-30` run (2026-11-20) and the 2026-12-01 skill proof are CHEATED stand-ins for mechanics; they are never evidence about survival or pace (S, per the provenance rule). The `levelplan` rows for the Druid are still `active: false` (S gap doc).

Andariel gate row (V): the board maps `druid` to the `caster` family tagged UNSURE (`data/questboard/families.json`); `actgates.json` has class rows for Paladin, Sorceress and Necromancer only, so the Druid reads the caster archetype row (clvl 18 alone and with merc, 6 potions, torso armour). `boss_levels.go` gives the Druid the common 14/13 recommended and 11/10 floor. The SME asks 16 to 18, life >= 190, Fissure 5 or more, 4 mana and 4 health potions, merc, Cyclone Armor cast first (S section 10). The `act2plan.json` Druid row uses life gates 190 to 230 (S). These are consistent with each other, none measured.

Gaps, ranked by impact on a kill:

| Rank | Gap | Evidence |
|---|---|---|
| 1 | Pool and survival layer missing from the default: 0 Energy, no Cyclone Armor, no pet or merc cover plan beyond the Act 1 Rogue, mana at about 64 at clvl 20 with Fissure 15 as the first attack | V section 2; S SME sections 3, 8 (deaths: out of mana mid-pack) |
| 2 | Minion census and cast-effect check never observed (summons: `no_effect`, `pets=0`); Cyclone Armor recast clock guessed | S skill proof; V `druid.go`, capabilities reasons |
| 3 | No earned run, no class gate row (caster 18 generic), family UNSURE | V |
| 4 | Mana discipline (60 percent rule, mana potion share) in no profile; belt 1:1 for casters in the chores default (S gap doc AC 4) | S druid-support D9 |
| 5 | Lint blind spots (B5 slack, hotkey ownership, default parity) and the stale hotkey `from_clvl` data in the tornado table | V section 1 |
| 6 | Immunity table wrong name ("Fissure") and missing Firestorm/Molten Boulder/Tornado/Hurricane; chores defaults name non-skills | V section 3 items 1, 6 |
| 7 | Capability and proven tiers stale versus the skill proof | V section 3 item 5 |
| 8 | Ground-aim: `cluster` radius 3 is a guess; no cooldown (Fissure delay 2 s, Firestorm 0.6 s) or line-of-sight table read | S druid-support section 5 |
| 9 | Shapeshift (K14) is absent; any form build is blocked, including `sololeveling_druid_fury` and `rabies` | V section 3 item 2 |

Ordered cards (new, hand-written proposals; ids to be taken by the coordinator; "Nights" = worker-host heavy-run nights in the 23:00 to 07:00 EST window with a hidden instance):

| Card | Title | Owns | Acceptance | Nights |
|---|---|---|---|---|
| DA1 | buildlint: close the B5 slack, add hotkey/main-attack ownership and default parity | `internal/buildlint/**` (after #2730 merges) | stat quest points credited only from the clvl the quest is reachable; every `main_attack` and hotkey skill has a point by its `from_clvl` (the three tornado-table rows become fixes or allowlist entries); a rule that `gear.DefaultBuild`, `defaultBuild`, `endgameBuild` and the catalogue default agree per class; the mutation table above as unit fixtures on a real table | 0 |
| DA2 | Fix the Druid data names and the immunity table | `internal/combat/rules.go`, `internal/plandata/chores-defaults.json`, tests | `classOptions[Druid]` uses `Eruption`, lists Firestorm, Molten Boulder first by damage type and Tornado, Twister, Hurricane for physical and cold, drops form skills until K14; chores summons and buffs use real skill names and only skills the default table buys; unit test with two classes | 0 |
| DA3 | Druid default shape: SME path table plus owner decision | `internal/plandata/build-druid_fire_sme30.json` (new), catalogue variant, tests | 3 Energy at clvl 2, Arctic Blast and Cyclone Armor by 18, Raven/Spirit Wolf/Oak Sage, Fissure no more than the SME split; B1 to B5 clean; chosen as default only if DA7 shows no regression, otherwise opt-in | 0 to 1 |
| DA4 | Mana discipline as data: Firestorm unless pool above a threshold; Cyclone Armor before the boss | `internal/combat/classdata/profiles.json` (`druid`, `fire`), tests | per-profile `manaFloorPct` for Fissure and Volcano (value 60 as the U start), two builds in the test (default fire and tornado); no skill name in Go | 0 |
| DA5 | Minion census observation and the `no_effect` follow-up | `internal/combat/druid.go`, `minionread` tests | one unit test per summon on recorded snapshots; the live read of `read.minions` reports in a row; `capSeen` cannot be set to 0 by a census blind spot; decision on `combat.deliveryUpkeep` 2 for the Druid | 1 (CHEATED row, mechanics only) |
| DA6 | Capability and proven refresh from the skill proof | `data/capabilities/proven.json`, capabilities reasons text | Eruption, Firestorm, Tornado, Arctic Blast, Cyclone Armor marked proven with the CHEATED caveat; the "never cast" sentences corrected | 0 |
| DA7 | Earned Druid Andariel row: fresh hero, zero setup writes, `writes after start: 0`, label per `docs/process/run-labels.md` | `data/scenarios/**` row, results doc | N registered seeds, Normal, default table, kill rate with a Clopper-Pearson interval, potion, mana and death tallies; provisional Druid row in `actgates.json` replaced by the measurement | 3 |
| DA8 | Druid ground-aim and cooldown table | `internal/combat/classdata/skills.json`, aim tests | `delay` read into the spec for Firestorm, Molten Boulder, Eruption, Volcano; aim radius tuned from a drill | 1 |
| DA9 | Shapeshift K14 design note (no code): form verb, state read, revert before portal, belt, shop; rule that Firestorm and Fissure are not castable in form | `docs/research/` note only | a sourced design; the coordinator decides whether the Druid ever shapeshifts | 0 |

Order: DA1, DA2, DA6 are offline and independent; DA3 and DA4 follow an owner choice on the default shape; DA5 before DA7; DA8 and DA9 after. Nothing here needs the Normal Act 1 gate to move before DA7 measures.

## 5. Open questions

- Is the intended Druid default the fire table as it is, the SME path (DA3), or the tornado `endgame` table from clvl 2? The default fire table and its readiness source disagree today (section 2).
- Does 1.14d cap a skill's hard points at `clvl - reqLevel + 1`? (U; shared with the Amazon audit; one drill settles it.)
- Which census class each Druid summon makes (Raven 419, wolves 420/421, spirits 422 to 424 in any order) is U (S `druid.go`).
- The Hurricane and Cyclone Armor state numbers and the Hurricane no-cast-in-town rule are U.
- The exact 1.14d town-in-form rules (menus, potions) are from memory only; a shapeshifter card must verify them before any design.

## Reproduce

```
# scratch copy of the buildlint tree, temporary test (not committed), per-package at nice 19:
nice -n 19 go test ./internal/buildlint -run 'TestMutDruid|TestHotkeyTiming|TestCapDruid' -v -count=1 -p 1
(in the buildlint worktree) go run ./cmd/buildlint --class druid   # 0 violations
python3 -I tools/backlog/check.py   # card shape
```
