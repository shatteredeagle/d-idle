# SoloLeveling build inventory: every build file, what is selectable, what is not (2026-12-06)

> status: current (card `slbuilds`, branch agent/slbuilds). Owner request 2026-12-06: every build from SoloLeveling selectable in d.idle. Companion to [sololeveling-deep-read-2026-12-05](sololeveling-deep-read-2026-12-05.md) (what the bot does) and [../probes/sololeveling-builds-test-2026-12-05](../probes/sololeveling-builds-test-2026-12-05.md) (the first six tables and their arena test). Machine-readable twin: `data/sololeveling-builds.json`, checked by `internal/leveler/sololeveling_test.go`.

Tags: V read or run this session, S derived from a source, I inference, U not verified. Licence: SoloLeveling is GPL-3.0 (public prior art, `docs/process/prior-art-sweep.md`). Only skill names, orders and numbers were taken (game facts and a player's choices); no code, file, text or comment of that repository is in ours. Every table repeats this in its `note`.

## 1. Answer

- The repository has **34 build files** (V, `gh api repos/isid0re/SoloLeveling/git/trees/HEAD?recursive=1`, `libs/SoloLeveling/BuildFiles/`, last push 2022-08, studied at commit e938a70; the deep read said 35, one off). Per class: Amazon 4, Assassin 3, Barbarian 5, Druid 6, Necromancer 5, Paladin 4, Sorceress 7. There are no other variants: `config/Builds/` holds the same 34 as attack tables (V, file list).
- **33 of 34 are now selectable.** 32 are plan tables (6 existed, 26 are new), one more (Paladin Leveling) is the same list as Hammerdin and shares its table. **1 is not**: the Sorceress Lightning build (section 5).
- Every table is opt-in and unproven. Nothing is a default: `DefaultBuildName`, `EndgameBuildName` and `SelectBuild` are unchanged (pinned by `TestSelectionUnchangedForAllClasses`, run green).

## 2. How their builds are structured (V, `Functions/Globals.js` getBuild, config/<Class>.SoloLeveling.js)

Three phases per class: **Start** (until the first respec level), **Leveling** (from the first respec to a gear-gated second respec) and one **final** build chosen at install time. First respec level: Amazon 25, Assassin 30, Barbarian 32, Druid 24, Necromancer 26, Paladin 19, Sorceress 28. The second respec waits for named endgame gear (V `respecTwo`), so a final build is only played from the 70s and 80s in their repo. Our tables are Normal difficulty and stop at clvl 30, so a Leveling or final table here is a **what-if applied from clvl 2**, which their bot never does (S). Only the Start tables are the order their bot really plays at those levels.

## 3. Inventory (34 files)

Main attack = their normal-monster primary skill in the last attack row of the phase file (V `config/Builds/<Class>.<Build>.js`). Profile = the combat profile the table names (the closest of ours; `-` where it shares a table). Measured = arena kills at clvl 18 from the earlier card, set-up gear, direction only.

| class | their build | phase | respec | main attack | table | profile | status |
|---|---|---|---|---|---|---|---|
| Amazon | Start | start | 25 | Exploding Arrow | sololeveling_amazon_start | amazon | new |
| Amazon | Leveling | leveling | 25 | Slow Missiles/Plague Javelin set | sololeveling_amazon_leveling | javelin | new |
| Amazon | Javazon | final | 25 | Lightning Fury | sololeveling_amazon_javazon | lightningfury | new |
| Amazon | Witchyzon | final | 25 | Strafe | sololeveling_amazon_witchyzon | multishot | new |
| Assassin | Start | start | 30 | Fire Blast | sololeveling_assassin_start | assassin | new |
| Assassin | Leveling | leveling | 30 | Shock Web | sololeveling_assassin_leveling | assassin | new |
| Assassin | Trapsin | final | 30 | Shock Web | sololeveling_assassin_trapsin | assassin | new |
| Barbarian | Start | start | 32 | Double Swing | sololeveling_barbarian_start | barbarian | new |
| Barbarian | Leveling | leveling | 32 | War Cry | sololeveling_barbarian_leveling | warcry | new |
| Barbarian | Frenzy | final | 32 | Frenzy | sololeveling_barbarian_frenzy | frenzy | new |
| Barbarian | Singer | final | 32 | War Cry | sololeveling_barbarian_singer | warcry | new |
| Barbarian | Whirlwind | final | 32 | Whirlwind | sololeveling_barbarian_whirlwind | whirlwind | new |
| Druid | Start | start | 24 | Fissure | sololeveling_druid_start | fire | new |
| Druid | Leveling | leveling | 24 | Tornado | sololeveling_druid_leveling | tornado | new |
| Druid | Wind | final | 24 | Tornado | sololeveling_druid_wind | tornado | new |
| Druid | Elemental | final | 24 | Fissure | sololeveling_druid_elemental | elemental | new |
| Druid | Fury | final | 24 | Fury | sololeveling_druid_fury | druid | new |
| Druid | Rabies | final | 24 | Fury | sololeveling_druid_rabies | druid | new |
| Necromancer | Start | start | 26 | Teeth, Bone Spear from 19 | sololeveling_necromancer_start | bonespear | existing; measured 0 of 8 |
| Necromancer | Leveling | leveling | 26 | Bone Spear | sololeveling_necromancer_bone | bonespear | existing (the name `bone` is their Leveling file) |
| Necromancer | Bone | final | 26 | Bone Spear | sololeveling_necromancer_bonefinal | bonespear | new |
| Necromancer | Poison | final | 26 | Poison Nova | sololeveling_necromancer_poison | poisonnova | new |
| Necromancer | Summon | final | 26 | Teeth | sololeveling_necromancer_summon | summoner | existing |
| Paladin | Start | start | 19 | Zeal from 12 | sololeveling_paladin_start | paladin | existing; measured 8 of 8 |
| Paladin | Leveling | leveling | 19 | Blessed Hammer | sololeveling_paladin_hammerdin | hammerdin | alias (same list as Hammerdin) |
| Paladin | Hammerdin | final | 19 | Blessed Hammer | sololeveling_paladin_hammerdin | hammerdin | new (was dropped, section 4) |
| Paladin | Smiter | final | 19 | Smite from 65 | sololeveling_paladin_smiter | zealer | new |
| Sorceress | Start | start | 28 | Charged Bolt, Static Field | sololeveling_sorceress_start | lightning | existing; measured 0 of 8 |
| Sorceress | Leveling | leveling | 28 | Blizzard (Fire Ball aura) | sololeveling_sorceress_leveling | fire | existing; measured 6 of 8 |
| Sorceress | Blizzballer | final | 28 | Blizzard | sololeveling_sorceress_blizzballer | blizzard | new |
| Sorceress | Blova | final | 28 | Blizzard (Nova) | sololeveling_sorceress_blova | nova | new |
| Sorceress | Cold | final | 28 | Blizzard | sololeveling_sorceress_cold | cold | new |
| Sorceress | Lightning | final | 28 | Chain Lightning | none | - | **not implemented** |
| Sorceress | Meteorb | final | 28 | Meteor | sololeveling_sorceress_meteorb | meteor | new |

Counts: 34 files, 26 new tables, 6 existing tables, 1 alias, 1 gap. Classes with a table for every file: Amazon, Assassin, Barbarian, Druid, Necromancer, Paladin; Sorceress 6 of 7.

Alias note (V): `paladin.LevelingBuild.js` and `paladin.HammerdinBuild.js` differ only by the gear list (diff), so one table serves both. The necromancer Leveling table kept its earlier name `sololeveling_necromancer_bone`; the new Bone final build is `sololeveling_necromancer_bonefinal` so the two cannot be mistaken.

## 4. The Hammerdin, why it was dropped and what changed

The first card (slotest) wrote a Hammerdin Leveling table from clvl 2, then removed it in the merge fix commit when the merge queue's table checks failed on it (V `git show 1be0d0667`; the probe doc says the table "spends nothing until clvl 12 (blocked required levels, 5 points idle)" and failed the export/import identity test). I could not recover the exact failure. What I did differently (I): points no entry can take yet now wait for the next level instead of being dropped (the old generator also lost a quest point that no entry could take), and all new tables are generated with the same rule. The new table passes `TestShippedTablesValidateAgainstCapabilityRules` (the round-trip check), `TestBuildTablesConsistent`, the golden rotations and the catalogue tests (V, run).

What the table does (V from the rows): Might 1 at clvl 2, Smite 3, Prayer 4, Holy Bolt and Defiance at 6, then points wait until clvl 12 (Charge, Blessed Aim and Cleansing need level 12); Blessed Aim 7, then **Blessed Hammer 1, Concentration 1 and Vigor 1 at clvl 18**, Blessed Hammer 7 by 24 and 11 by 30, Holy Shield 1 and Meditation 1 near 30. Vitality 60, dexterity 30 and strength 27 first (their stat list). The `hammerdin` combat profile already has the matching rows: a band `minLevel 18, requires Blessed Hammer` with the aura ladder Prayer, Concentration, Might, the Holy Shield upkeep and `hammerSpots` (V `internal/combat/classdata/profiles.json`). Blessed Hammer, Concentration, Vigor and Blessed Aim have capability drivers (attack, aura, aura, aura), so the build is not blocked by missing support. What it cannot buy in Normal: Redemption (clvl 30, after Vigor), Concentration and Vigor above 3, Hammer above 11, Blessed Aim 20 and Holy Shield 20 (level and point limits by clvl 30).

## 5. What is not selectable and why

- **Sorceress Lightning** (`sorceress.LightningBuild.js`, Chain Lightning and Lightning as the main skills). The capability table blocks `Lightning` and `Chain Lightning` (broken on the lab d2d: re-hit and a different cast than game.exe, `docs/d2d-deviations.md` R01), and `TestSorceressPlanTablesSkipBrokenLightning` fails any Sorceress table that spends a point on either. A table without them would be a Charged Bolt and Nova hero under their name, so it is not shipped. It is a listed gap in `data/sololeveling-builds.json` with this reason. To add it: lift the block with a proven row, run the generator again (name `sololeveling_sorceress_lightning`, profile `lightning`), add the card variant.
- Nothing else is blocked. All skill names of the 34 files resolve to a capability row of their class (V, generator check; `TestEveryCatalogTableParsesAndResolves`). Dragon Flight, the one Assassin skill without a row, is in none of the lists.

## 6. What a table cannot buy by clvl 30 (Normal difficulty)

The tables stop at clvl 30 (29 level points and 4 quest points). Each table's `note` lists, from its own list, the entries it never reaches and why ("needs clvl N" or "no points left"). Pattern (V from the generated notes):

- Final builds list their endgame skills first or last: Javazon and Witchyzon reach only the early chain: Lightning Fury needs clvl 30 and Plague Javelin and the points run out before it (7 entries unreached each); the Javazon list names no prerequisites, so the generator buys Jab, Poison Javelin and Plague Javelin as prerequisite points, as our planner does (S, `internal/leveler/plan.go` buyReqs).
- Assassin Leveling and Trapsin (Death Sentry and Shadow Master need clvl 30, Mind Blast clvl 24 after Cloak of Shadows) leave 6 entries unreached.
- Smiter reaches Smite 18 and Holy Bolt; Fanaticism, Salvation and the resistances come later (6 entries).
- Singer buys Shout 18 and no attack skill; Fury and Rabies druids buy Wearwolf 20 or Rabies 12 and no attack skill our fighter can cast.

## 7. Skills these builds use that the fighter cannot cast yet (V, `data/capabilities`, driver none)

Whirlwind, Tornado, Hurricane, Fury, Rabies, Lightning, Chain Lightning, Wearwolf, Plague Poppy, Shape Shifting, Feral Rage, Bone Wall, Decrepify, Terror, Iron Maiden, Dim Vision, Charge, Battle Cry, Battle Command, Blaze, Inferno, Fire Wall, Frozen Orb and a few utilities. Bought by clvl 30: Tornado (the two wind tables), Wearwolf, Rabies and Feral Rage (the two werewolf tables), Charge (all Paladin tables), Battle Cry (Barbarian Start and Leveling), Inferno, Blaze and Fire Wall (the fire Sorceress tables), the curses and Bone Wall (Necromancer tables). Whirlwind, Fury and War Cry need clvl 30 (and Leap Attack and Concentrate, Rabies, Battle Orders) and the points run out first in their tables, so those tables fight with the earlier skills of the profile. Three tables buy no skill that any band of their profile attacks with, which `TestMainAttackSkillsHaveAKey` flags, so they are recorded as known debt in `cmd/d2bot/necroplay_test.go`: `sololeveling_barbarian_singer`, `sololeveling_druid_fury`, `sololeveling_druid_rabies` (the fighter falls through to plain Attack with them).

## 8. How a player selects them

- By name through the existing selector: `--build <table>` or config `levelerBuild` (`leveler.buildFiles` is filled from each table's `selector` key at start, `registerDataTables`). Example: `--build sololeveling_paladin_hammerdin`. An unknown name is an error naming it. Defaults are untouched.
- In the build picker: each class has one new card `sololeveling_<class>` in `internal/plandata/build-catalog.json` ("Paladin, SoloLeveling orders (experimental)"), listing every table of that class as a variant with a plain label and a one-line why. Measured kill rates sit in the variant text where they exist (Paladin Start 8 of 8, Sorceress Leveling 6 of 8, Sorceress Start 0 of 8, Necromancer Start 0 of 8); every other variant says it is unproven. The cards carry two-star estimates with "Unproven, not measured" and no boss names or gear.
- The automatic allocator lists every table, and a table with the new data key `"unproven": true` is shown as `experimental` with the note "Experimental, not measured in a real run" and needs the extra confirmation before it locks (`leveler.Build.Unproven`, `cmd/d2bot/autoallocwire.go`). All 32 tables carry the key, the six existing ones included (key added only).

## 9. How the tables were made

Same method as the first six (S, `docs/probes/sololeveling-builds-test-2026-12-05.md` section 2): 5 stat points per level from clvl 2 into the first unmet target of their list (class base stats as the game's); one skill point per level plus the quest points at the clvl rows of the class's own default table; each point goes to the first list entry whose required level, prerequisite and per-level cap `min(20, clvl - reqLevel + 1)` allow it; a blocked entry is skipped. New in this card: a point nothing can take waits for the next level (quest tag kept), and an entry blocked only by a missing prerequisite buys it first. The generator reproduces the six existing tables row for row without the prerequisite rule (V, compared), so those six are untouched; with the rule only the Necromancer Start would differ (Amplify Damage). The script is kept outside the repo, as for the first six. `mana_heavy` is false in all (the merge tests fix the mana-heavy list at 11 builds).

## 10. Checks run (V, per package, `go test -p 1` on the worker host at nice 19)

`internal/plandata`, `internal/leveler` (new `sololeveling_test.go`: all 34 inventory lines accounted for, every table loads, is picked by name, resolves its combat profile and its skills, sits on a catalogue card; every table of the whole catalogue parses and resolves; a foreign skill is reported with table and class), `internal/points`, `internal/combat` (golden rotations regenerated additively: 754 new lines, none changed), `internal/agency`, `internal/watch`, `internal/gear`, `cmd/d2bot`, `tools/uishots`. No game, no arena run, no kill rate measured here: the offline planner ran each table for its class to clvl 30 inside `TestMainAttackSkillsHaveAKey` (smoke), nothing more.

## 11. Left open

- Kill rates for the 26 new tables (the card did not measure; seeds and arena cell are in the earlier probe doc).
- The Sorceress Lightning gap (section 5).
- The two werewolf and the Singer tables only buy points until a shapeshift band and shout rotation exist (profile data, not this card).
- The what-if reading (a final table from clvl 2) is not how their bot plays it; a per-phase respec path (Start to Leveling at their respec level) stays documented in the Start tables' `respec` key with `enabled: false`.
