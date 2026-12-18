# Immune packs: what each default table does today, and the class answer (card immuneanswer)

> status: research, docs only, nothing verified live (2026-12-18). Card TASK-1656, review gap 4 of [skill-usage-review-2026-12-04](skill-usage-review-2026-12-04.md). Target: classic 1.14d, offline. Proposals at the end are card text, not tasks.

Tags: **V** = read in this worktree or the extracted game tables (the source is named; no live game was run for any claim here), **S** = secondary source or doc claim I did not re-derive, **U** = unverified or from memory. Nothing here is "verified live": every V is a source read. "Tables" means the install's extracted `monstats.tsv` and `skills.tsv` (the lab cache, the same files `internal/data` loads); the bot's own copy of the element of a skill is `Skills.txt` `EType` through `elemOf` (`internal/combat/skills.go`).

## 0. Summary

1. The pick is correct and the answer is "skip" only when no known, affordable skill has a non-immune element (V `PickAttack`, `internal/combat/skills.go`; `fallbackSkill`, `packSkips`, `attackBlocked`, `internal/combat/fight.go` and `affix.go`). `ImmuneWorkaround` and `classOptions` (`rules.go`) are a from-memory name list that only writes a log line (V fight.go, the `hard` branch; the table is tagged U in its own comment).
2. Immunity is a Nightmare problem, and a narrow one (V monstats counts, section 1): Normal has no hostile immune except poison on skeleton archers and constructs; Nightmare adds fire 11, lightning 15, cold 16, poison 47, magic 0, physical 0 (3 rows, all Druid pets); Hell adds magic 11 and physical 20. Magic and physical immunity, the Necromancer's headline worry, does not exist before Hell.
3. Per default table (section 2) the picture is not "all skip". Four of seven defaults have a second damage type in their own band and never skip in Nightmare: Paladin, Barbarian, Amazon, Necromancer. Three are one-element and do skip or fall to a weak melee Attack on a fire-immune pack: Sorceress (fire), Druid (fire), Assassin (fire). Fire is the Nightmare gap for exactly the three fire defaults (V: 11 fire-immune rows, 0 for magic or physical).
4. The review's claim that the default Sorceress buys no Static Field is out of date (V: `build-sorceress_normal30_atk.json` buys it at clvl 6, commit eb750857c `sorcstatic`; docs/fixstatic.md and docs/combat.md line 46 still say it never does). Static Field is lightning, so it answers a fire-immune pack but never kills (S docs/fixstatic.md).
5. Two data-honesty findings that change what "immune" means to the bot (section 4): the bot reads the element of a skill from `EType` alone, so a skill with a blank `EType` (Zeal, Bash, Double Swing, Multiple Shot, Magic Arrow) is Physical to it and Frenzy, whose `EType` is `mag` with no elemental damage row, is Magic to it (V). And the existing Proving Ground row `necro.nova-immune` spawns `skeleton1`, which is not poison immune in the tables (V), so it does not test what its title says.

## 1. How often immune packs happen (V tables)

Source: the extracted `monstats.tsv` (`~/.cache/d2lod-cheat-data`, the same table docs/difficulty.md section 3 reads), rows with `enabled`, `killable` and not `npc`, resist 100 or more per element at that difficulty. My counts differ slightly from docs/difficulty.md (lightning 15 against 14, poison 47 against 43 in Nightmare, physical 20 against 14 in Hell), a different row filter; neither is checked against a game run (U).

| difficulty | physical | magic | fire | lightning | cold | poison |
|---|---|---|---|---|---|---|
| Normal | 0 | 0 | 1 (Fire Golem, a Necromancer pet) | 0 | 0 | 21 (skeleton archers 6 to 11, turrets, catapults, barricades, Iron Golem) |
| Nightmare | 3 (Spirit of Barbs, Heart of Wolverine, Oak Sage: Druid pets) | 0 | 11 | 15 | 16 | 47 |
| Hell | 20 | 11 | 113 | 105 | 137 | 130 |

- Hostile fire-immune rows in Nightmare (V, level in brackets): `fallenshaman5` (55), `doomknight1` (56) and its `dkfig1/2`, `skmage_fire3` (44), `goatman9` (62), `clawviper8` (61), `sandraider6` (59), `suicideminion5/8` (62/66). These are late Nightmare rows (level 44 and up), so a hero meets them past the first Nightmare act (U which area spawns each; the levels are V).
- Normal poison immunity matters only to a Poison Nova or Poison Dagger build: `sk_archer6` to `11` (Normal level 32 to 41, V) are the only hostile rows (V).
- Magic immunity first appears in Hell (V): `unraveler2`/`unraveler3` (Horadrim Ancient family), `zombie5` (Dark Elder), `brute5`. In Nightmare `zombie5` is 75 magic and `unraveler3` 50, not immune (V).
- Physical immunity first appears in Hell (V): `wraith1` and `wraith6` are 20 and 30 in Normal and Nightmare and 100 in Hell; `swarm1` 60, 70, 100.
- Enchant and champion mods add immunity on top of the base row (S docs/difficulty.md lines 122 to 134, from Arreat): Fire Enchanted +75 fire resist, so a base 25 fire row becomes immune; Magic Resistant +40 to three elements; at most two immunities from mods. The bot reads the live stat list, so these already show as immune to `Target.Immune` (V docs/difficulty.md line 147, `combat.refineResists`; whether the stat list includes curses and the difficulty penalty is U, line 111 and 147 disagree on curses).

So the real Nightmare question is the three one-element fire defaults on a fire-immune or Fire Enchanted pack; Hell is the Necromancer, Paladin, Barbarian and Amazon question.

## 2. Per default table: today and the class answer

Default table per class: `gear.DefaultBuild` and the Sorceress and Paladin overrides in `internal/leveler/build.go` (V). Profile: the table's `combat` key into `internal/combat/classdata/profiles.json` (V). Element: `EType` in `skills.tsv`, blank meaning Physical to the bot (V `elemOf`). Behaviour on an immune target, all classes (V fight.go `engage`): `PickAttack` skips every skill whose element the target is immune to; if none is left, `fallbackSkill` returns Static Field when the hero knows it and the target is not lightning immune; otherwise `IgnoreImmune`, and `packSkips` leaves an immune elite, boss or any immune member of a pack of three or more before approaching (a lone immune trash monster is still tried and then dropped by the loop). In Nightmare and Hell the pick is `PickByResist`, which only re-orders skills the hero already has. Pets and the merc keep fighting; no "let the merc finish" rule exists in the skill path (V, review section 2.1).

### 2.1 Necromancer (first)

Default: `necromancer_summoner_normal30`, profile `summoner` (V combat key). Table buys (V): Raise Skeleton, Raise Skeletal Mage, Skeleton Mastery, Clay Golem, Amplify Damage, Bone Armor, Teeth, Corpse Explosion. Band: `Teeth`, then `Attack` (V profile). Corpse Explosion is a corpse aim, not an attack band row.

| piece | element the bot uses | note |
|---|---|---|
| Teeth | magic (`mag`, V skills.tsv) | the one bolt |
| Attack (melee) | physical | the weapon swing |
| Raise Skeleton, Clay Golem, Raise Skeletal Mage | none for the bot; damage is the pet's | skeletons hit physical (S); the mage's element varies by mage type (U, not read) |
| Corpse Explosion | fire in `skills.tsv` (V), `phys` in `data/capabilities/capabilities.json` (V) | the two sources disagree; whether it is physical, fire or both in 1.14d is U here (docs/difficulty.md line 105 says "physical+fire", S) |
| Amplify Damage | curse, cast on anything (`"when": "any"`, V profile) | the profile has no Lower Resist and no `magicResist` row; the table buys neither Lower Resist nor Weaken beyond Amplify, so the `curseFor` `magicResist` rule (V necro.go lines 383 to 386) is dead for this hero |

Today against an immune pack:
- Physical immune (Hell only, V counts): Attack and every pet's hit are blocked; Teeth is not (magic), so the hero keeps killing. In Nightmare there is nothing to answer (0 hostile rows).
- Magic immune (Hell only, 11 rows, Horadrim Ancients and Dark Elder): Teeth is blocked, Attack (physical) is not; the skeletons and golem still hit. Reasonable on paper, weak in practice because a melee hero behind an army is the weak slot (S, the profile `stance` is "behindArmy"); not measured.
- Fire immune: nothing in the band is fire. Corpse Explosion's element is U (above). Nightmare has 11 fire rows; the Necromancer is not hurt by them.
- Poison immune: not relevant, no poison skill is bought.

Answers per immunity (class facts; the bot-side element tags are V, the in-game effect is U unless marked):
1. Physical immune: Teeth, Bone Spear, Bone Spirit are magic (V skills.tsv `mag`), so the magic line is the physical-immune answer, and it is also what the bot already has in the band. Bone Spirit needs clvl 30 with Bone Spear (V skills.tsv); the default band uses Teeth only (V profile). Whether Amplify Damage removes a physical immunity in 1.14d is U; docs/classes/necromancer.md line 12 says it does with a Maxroll source (S, the page is tagged D2R-era in other rows and I did not fetch it), and docs/difficulty.md line 111 says the Lower Resist and Conviction interaction was not verified for 1.14d. Do not rely on a curse breaking immunity.
2. Magic immune (Hell): Poison Dagger (req 6, V) and Poison Nova (req 30, prereq Poison Explosion, V) are poison; the Poison Nova bands already exist (V `poisonnova` profile: Poison Nova at clvl 30, then Bone Spear, Teeth, Attack; `poisonmage` profile: Poison Nova then Teeth). Those two profiles are the "second element" the review asked for, as data, but their tables are not the default. Poison immunity then costs the Poison Nova build 47 Nightmare rows, where its magic line takes over (V `PickAttack`, V `TestPoisonNovaAttackAndImmuneFallback` in `necro_data_test.go`).
3. Golems: Clay Golem is physical-damage (S), Fire Golem is fire and is itself fire-immune (V monstats, `firegolem` fire 100) which makes it blind to fire-immune packs only in the sense of damage (U damage type of its hit); the default table buys Clay Golem, and the default profile lists Fire Golem first in the golem list, so it takes over when learned (V profile `golems`, the table never buys it, V). Iron Golem is poison 100 by its row but needs an item and is unused (S docs/summon.md).
4. Curses: Amplify Damage (state 9) is cast on everything; Weaken and Decrepify on elites; Lower Resist only through a `magicResist` row that no profile carries (V). Lower Resist needs clvl 30 with Life Tap and Decrepify points (V skills.tsv), which the default table does not buy (V). So there is no curse-based immune answer today and building one needs table points first.

Verdict for the Necromancer: no Nightmare gap on the default table; the first gap is Hell magic immunity (11 rows, mostly Horadrim Ancients and the Dark Elder), answered by a poison line or by pets and a melee fallback.

### 2.2 Sorceress

Default: `sorceress_normal30_atk`, profile `fire` (V). Band: Fire Ball, Fire Bolt, Charged Bolt (V); the table buys Fire Bolt, Fire Ball, Fire Mastery, Static Field (1 point at clvl 6), Frozen Armor, Telekinesis, Teleport and never Charged Bolt (V `build-sorceress_normal30_atk.json`), so the Charged Bolt band row and its F6 key are dead.
- Fire immune (Nightmare, 11 rows plus Fire Enchanted): both attacks blocked; `fallbackSkill` casts Static Field (lightning, `ltng` V), which cannot kill (S docs/fixstatic.md), up to the floor (`combat.staticFloorNM` 33, V `staticFloor`); the target then makes no progress and drops through `combat.noProgressSec` (12, V docs/combat.md). Net: skip, after about 12 seconds per target of wasted mana (U duration live). A pack of three fire immunes is left at once by `packSkips`.
- Cold or lightning immune: no effect on a fire hero. Lightning immune also removes the Static Field fallback (V `fallbackSkill`).
- Class answer: a second element past clvl 30 as the review said, plus the rest of the table's points: the table is complete at 30 with nothing free (V rows run to clvl 30; free points after 30 are U, not computed here). Options by reqlevel (V skills.tsv): Charged Bolt 1 (dead band row exists), Lightning 12 (prereq Charged Bolt), Nova 12 (prereq Static Field, which the hero owns), Ice Bolt 1, Frost Nova 6, Glacial Spike 18 (prereq Ice Blast). Nova needs only the Static Field point already bought and is the lightning answer to fire immunes; whether Fire Mastery stays or yields is a build decision, U.

### 2.3 Paladin

Default: `paladin-normal30-v2`, profile `paladin` (V). Bands: Blessed Hammer (magic, `mag` V), Zeal (blank etype, so physical) and Attack at clvl 23 and up; Holy Fire aura needs a crowd; Might otherwise (V profile). Table buys Might, Holy Fire, Sacrifice, Prayer, Zeal, Blessed Aim, Holy Bolt, Blessed Hammer, Concentration (V).
- Physical immune (Hell, 20 rows): Zeal and Attack blocked, Blessed Hammer hits (magic). Magic immune (Hell, 11): Hammer blocked, Zeal and Attack hit.
- Fire immune: the aura ladder skips Holy Fire (V `wantAura`, `aura.go`, element test), keeps Might; the attacks are unaffected.
- Nightmare: no skip (V counts). The answer exists in the band as data: two damage types.
- Vengeance (cold per skills.tsv, prereq Zeal, req 18, V) is not bought.

### 2.4 Barbarian

Default: `barbarian_melee_normal30`, profile `barbarian` (V). Band: Frenzy at 24, Double Swing at 18, Bash, Attack (V). Frenzy is `mag` in this install's table with no elemental damage column (V `EMin` blank) and the others are blank (physical).
- Physical immune (Hell 20): Bash and Double Swing and Attack blocked; Frenzy is tagged magic, so the bot thinks it hits. If the game applies Frenzy as physical damage, the bot casts it into an immune pack and the no-progress timer drops the target (U: whether the `mag` tag has any in-game effect on Frenzy; Berserk has `mag` and an elemental damage row (`Berserk` is tagged `mag`, Concentrate too, V) but `EMin` for Berserk was not read here).
- Nightmare: 0 hostile physical rows (V); the hero never skips on physical. Answer: Berserk (magic, req 30, prereq Concentrate req 18, V skills.tsv) is the class physical-immune answer in the game's own text (S docs/difficulty.md line 106 and 107, from Arreat basics). Not bought and not in the profile.

### 2.5 Amazon

Default: `amazon_bow_normal30`, profile `amazon` (V). Band at clvl 18 and up: Exploding Arrow (fire), Multiple Shot (blank, physical to the bot), Fire Arrow (fire), Magic Arrow (blank etype, so physical to the bot), Attack (V profile and skills.tsv). Table buys Magic Arrow, Fire Arrow, Exploding Arrow, Multiple Shot (V).
- Fire immune: the bot falls to Multiple Shot, then Magic Arrow, then Attack. A real second damage type of the bow, by the tables; it is the physical line, and one point in Multiple Shot is weak (U damage). Physical immune in Hell (20) blocks all three (U whether Magic Arrow's magic damage portion is hit by physical immunity; the bot treats it as physical, V `elemOf`).
- Nightmare: no skip; weak answer. Poison Javelin (poison, req 6, V) and Lightning Bolt (req 12, prereq Poison Javelin, V) are the other elements; the table buys neither.

### 2.6 Druid

Default: `druid_fire_normal30`, profile `druid` (V). Band: Eruption (clvl 12), Firestorm, Molten Boulder, Attack, all fire except Attack (V). The layout is full: F1 Firestorm, F2 Molten Boulder, F3 Eruption, F4 Cyclone Armor, F5 Oak Sage, F6 Raven, F7 spirit wolf, F8 Fenris, of which F4 to F8 are dead (the table buys none, V; review gap 7).
- Fire immune (Nightmare, 11 rows plus Fire Enchanted): only Attack, the plain weapon swing of a caster (U damage, certainly low); then the no-progress drop. This is the weakest default in Nightmare against a fire immune.
- Class answer by reqlevel (V skills.tsv): Arctic Blast cold req 6 no prereq, Twister and Tornado physical req 18 and 24 (prereq Cyclone Armor, Twister), Shock Wave physical req 24 (prereq Maul), Fire Claws fire req 18 (no help), Hurricane cold req 30. The cold line (Arctic Blast) is the cheapest second element (one point, no prereq), and it replaces a dead layout row.

### 2.7 Assassin

Default: `assassin_fireblast_normal30`, profile `assassin` (V). Band: Fire Trauma (the Fire Blast skill, fire, V), Attack; trap driver lays Wake of Fire Sentry; the profile `traps` list also names Death Sentry, Lightning Sentry and Charged Bolt Sentry which the table never buys (V). `assassinTick` skips an immune target for the trap's element (V `assassin.go` line 25).
- Fire immune: Fire Trauma and the fire trap blocked, Attack (melee, a martial-arts or claw swing, U damage) remains; then no-progress drop.
- Class answer by reqlevel (V skills.tsv): Charged Bolt Sentry and Lightning Sentry (lightning, Lightning Sentry req 24 prereq Charged Bolt Sentry) are in the trap list already; Dragon Talon req 1, Dragon Claw req 6 (prereq Talon), Tiger Strike req 1: blank etype, physical. Lightning Sentry is the cheapest second element because the profile already lists it and F6 and F7 are bound to it (V layout).

### 2.8 One-line table

| class | default | second damage type in band today | Nightmare on a fire-immune pack | first Hell gap |
|---|---|---|---|---|
| Necromancer | summoner, Teeth + Attack + pets | yes (magic, physical, pets) | no skip needed | magic immune: melee and pets only |
| Paladin | v2, Hammer + Zeal + Attack | yes (magic, physical) | aura skipped, attacks fine | none per element; phys or magic each leave the other |
| Barbarian | melee, Bash/DS/Frenzy | no real one; Frenzy tagged magic (U effect) | no skip (physical) | physical immune (20 rows) |
| Amazon | bow, EA/MS/FA/MA | physical Multiple Shot, weak | Multiple Shot, Magic Arrow, Attack | physical immune (20 rows) |
| Sorceress | Fire Ball | no | Static Field, then skip | all three single elements |
| Druid | Eruption | no | Attack, then skip | same |
| Assassin | Fire Trauma + Wake of Fire | no | Attack, then skip | same |

## 3. Where the bot's own immune model is thin (V reads)

1. Element comes from `EType` alone (`elemOf`, V). A skill that does physical and elemental damage (Poison Javelin: `pois`; Exploding Arrow, Fire Arrow: `fire`; Frenzy: `mag` without an `EMin`) is treated as blocked by the elemental immunity even though a physical part exists in the game (U: which skills do mixed damage in 1.14d). That makes the bot skip packs it could hurt in part; correct for the Sorceress, over-eager for the Amazon and Paladin.
2. `Attack` is Physical and sits last in nearly every band, so "melee swing" counts as the physical answer against fire and magic immunes, with no check that the hero has a weapon worth swinging (V profiles).
3. `ImmuneWorkaround`/`classOptions` lists skill names by damage type from memory (V rules.go comment: "U") and is only logged; it contains names that do not match this install (`Fissure`, `Berserk`, `Fire Blast`, `Dragon Flight`). It does not drive the pick. Deleting or data-driving it is a separate cleanup, not an immune answer.
4. `packSkips` leaves an immune pack member when three are in view or when it is an elite, boss or unique. For a hero with no answer this is right; for a hero with a weak answer (Amazon Multiple Shot at 1 point, Druid Attack) the skip is also a loss of XP, not measured.
5. The lightning-immune gate in `rules.go` (`lightningImmune`, finger mages) is the one place an element is checked by name of monster family; the rest is by live resist (V).
6. Static Field never kills and is the only generic fallback; against the Fire Enchanted pack the hero casts it until the floor and then idles on that target until no-progress (V code, U the idle time live).

## 4. Data findings that affect any card (V)

- `necro.nova-immune` (V `tools/provingground/scenarios/necro.json` line 468) spawns `skeleton1` (14 of them) for a Poison Nova hero, "poison-immune pack". In the tables `skeleton1` has poison 50, 75 and 75 for Normal, Nightmare and Hell and is not immune at any difficulty (V monstats). The latest ledger row is RED, CHEATED, 3 runs (V docs/process/proving-ground-status.md line 241). The row's own note says the golem killed the eight, so no Bone Spear count could be asserted (V). A poison-immune pack that exists in Normal is `sk_archer6` to `sk_archer11` (poison 100, Normal level 32 to 41, V). Whether `debug spawn` can place that class in the Blood Moor at that level, and with which stats, is U.
- `Corpse Explosion` has `EType` fire in `skills.tsv` and element `phys` in `capabilities.json` (V both); decide which the bot should use before a Necromancer card relies on it.
- `Frenzy` has `EType` mag and a blank `EMin` (V). The same blank is true of other `mag` melee skills I did not read (`Concentrate`).

## 5. Proposed follow-up cards (proposals only, no tasks created)

Sorted by value for the first Nightmare run; all data except where marked. Each says what stays build-specific and where it lives, as AGENTS.md asks. Hot file `internal/bot/goal.go` is not touched by any of them.

**Card A. `immunedruid`: the default Druid gets a cold line for fire immunes.**
- owns: `internal/plandata/build-druid_fire_normal30.json`, `internal/combat/classdata/profiles.json` (the druid entry with no `build`), a table or profile test, docs for the class.
- change: table buys Arctic Blast, one point (req 6, no prereq, V), at a clvl after Fissure is paid, for example 28 to 30 (U exact row; check the points are free by reading the table, `buildfile.CheckTable`); profile `bands`: append `Arctic Blast` before `Attack` in the clvl 12 band and the base band; replace the dead F4 to F8 layout rows by `Arctic Blast` (the table never buys Cyclone Armor, Oak Sage, Raven, wolves, V), keeping review gap 7 as the same edit.
- criteria: (1) every skill named in the band is bought by clvl 30 (test, Druid plus one other class); (2) `PickAttack` on a fire-immune `Target` returns Arctic Blast, on a cold-immune one Eruption; (3) the dead layout rows are removed or bought.
- evidence: section 2.6.

**Card B. `immuneassassin`: the default Assassin buys the lightning sentry its profile already names.**
- owns: `internal/plandata/build-assassin_fireblast_normal30.json`, `internal/combat/classdata/profiles.json` (the assassin entry), a test.
- change: table buys Charged Bolt Sentry and Lightning Sentry (req 24 with prereq, V skills.tsv); the profile band and trap list already name them (V). Trap driver already skips immune elements (V assassin.go). Build-specific: the two rows and the point order.
- criteria: Lightning Sentry is laid on a fire-immune target and Wake of Fire is not (test with `mem.Fake`, Assassin plus one other class); table legal by `buildfile.CheckTable`.
- evidence: section 2.7.

**Card C. `immunesorc`: the default Sorceress buys the lightning answer to a fire-immune pack.**
- owns: `internal/plandata/build-sorceress_normal30_atk.json`, `internal/combat/classdata/profiles.json` (the sorceress entry with build `fire`), a test.
- change: one point in Charged Bolt (already in the band and layout, so it needs no profile change; req 1, V) and Lightning or Nova (Nova req 12, prereq Static Field, V) late in the table; or a Nova band row after Fire Bolt. Pick by points free after Fire Ball 20 (U, count them when the card starts). The Static Field fallback remains the third answer.
- criteria: on a fire-immune target the pick is lightning, not Static Field; on a fire and lightning immune target Static Field is not cast and the target is dropped immediately (not after 12 s); test for two classes (Sorceress and a class without Static Field).
- evidence: sections 2.2 and 3 item 6.

**Card D. `immuneelem`: the element a skill has in the bot is the element it is in the game.**
- owns: `internal/combat/skills.go`, `internal/combat/classdata/` data, `internal/data/skills.go` columns if needed, tests; Go (small).
- change: read the skill's elemental damage columns (`EMin` and the others) so a blank-`EMin` `mag` tag (Frenzy, Concentrate) is not an element, and let a skill list both a physical and an elemental part (Poison Javelin, Exploding Arrow, Fire Arrow) so it is blocked only when both are immune. Which skills are mixed is a table read, not a judgment (U until read).
- criteria: Frenzy is Physical; Poison Javelin is not blocked by a poison-immune target while physical works (or the card says why not); a test table for two classes. Needs the game tables on the worker host.
- evidence: sections 2.4, 2.5 and 3 item 1.

**Card E. `immunenecro`: Hell magic-immune answer for the Necromancer, as data.**
- owns: `internal/plandata/build-necromancer_summoner_normal30.json` (or the endgame table, U which), `internal/combat/classdata/profiles.json` (the summoner entry), a test.
- change: either Poison Dagger or Poison Nova rows past clvl 30 (reqs 6 and 30, V) as a band row below Teeth; or Lower Resist (req 30, prereqs Life Tap and Decrepify, V) plus a `magicResist` curse row in `necro.curses` (the rule exists and is dead, V). Nightmare is NOT the trigger for this card (0 magic-immune hostile rows, V): it matters from Hell, so the card stays below the Nightmare cards.
- criteria: profile test that every curse and band name is bought by the table; `curseFor` returns Lower Resist for a magic-resist target (the existing rule), written for the Necromancer and one other class.
- evidence: section 2.1.

**Card F. `immunecells`: the lab cells of section 6 as scenario rows.** Lane lab or board, not bot; filed through the coordinator.

**Card G. `immunerules` (cleanup, optional).** Delete `classOptions` or generate it from `skills.tsv` and the capability table; make `ImmuneWorkaround` return what the profile can actually cast. Go (small); only after Card D.

Order of value: A, C and B for Nightmare (the three fire defaults), D before any measuring, E for Hell. G is hygiene. Nothing here needs the respec driver; a second line is points in the table, not a respec.

## 6. The immune-pack lab cell (variable-control)

Format per [variable-control](../process/variable-control.md) section 1. One cell is one class, one default table, one immune element, one difficulty; arms differ in one named factor (the table with and without the second-element rows of Cards A to C). Tools: the Proving Ground (docs/process/proving-ground.md) and the boss-arena builder only for gear tiers; the existing row `necro.nova-immune` is the template (V scenario schema: `pre.difficulty`, `pre.spawn[].monster|n|mod`, `trigger.build`, `budget.virtual_min`, `assert`).

1. **Claim**: "A Nightmare fire-immune pack is killed by the hero with the second-element table at a rate no worse than a non-immune pack of the same level, and the hero without it skips or stalls". Label needed: direction only (CHEATED setup, mechanics: provenance below). A fix is not "Done" for play until an earned run, per AGENTS.md EARNED EVIDENCE.
2. **Measured event**: the pack is dead, or the bot's `ignore` line for it with reason `immune` or `no-progress`; the run ends at the first of: all spawned monsters dead, an ignore line for each, hero dead, or the budget. A run that never reached the pack (spawn failed, hero never engaged) is VOID, not a fail (variable-control item 2). Assert on the `combat ignore ... immune` journal code (`CodeImmuneSkip`, V engagelog.go) and the kill lines `combat kill ... last_skill=` (V the `necro.nova-pack` assert).
3. **Hero entry state**: class default table and profile as in section 2, at clvl 30, Nightmare, the class's T30 gear (V `scenario.CheckGearLevel`: T30 needs clvl 30), Static Field present for the Sorceress as the default table gives it. Source: `pre.hero_profile: played` with level, setup writes declared, CHEATED (V docs/process/test-heroes.md section 3). Build name and sha of the table go in the record, both arms.
4. **Gear and supply**: tier T30 kit sha, fixed purse, 6 mana potions or the class's own, merc on or off as one fixed value for both arms (U which; start with off so pets and merc do not finish the pack).
5. **Seeds**: n at least 8 per arm per cell (variable-control section 2 item 2 for arena evidence; replays of one seed count once); seeds from the registered heldout set (V `data/seeds/heldout.json` is where the claim rules say they live), 3 cells per class at most.
6. **Code and engine**: bot commit on main and `bot_sha256`, d2d build and sha, game data version; equal across arms except the table.
7. **Clock and host**: budget 6 virtual minutes (the pack is 6 monsters in an open field, U), wall cap as VOID only, one cell at a time, hidden instance, nice 19, 23:00 to 07:00 window (V docs/process/worker-capacity.md as cited by boss-arena.md).
8. **Judge**: runner verdict from a committed row; stop condition built into the row; no hand stop.
9. **Can fail**: the control arm is the current default table (no second element): it MUST fail (skip or stall) for the assert to mean anything; seen RED once before the treatment arm counts. Add a non-immune control pack of the same monster class at the same level (a fire-immune class with its fire resist 0) to separate "immune" from "the pack is hard".
10. **Decision rule, written before the run**: treatment arm kills at least 6 of 8 and ends with no `immune` ignore for the covered element; the control arm ends with an `immune` or `no-progress` ignore in at least 6 of 8. A treatment that fails keeps the table unchanged and spends the seeds.

Cells, in order (monster, difficulty, element the hero's default attack uses):
- **C1 `sorc.immune-fire-nm`**: Sorceress, Nightmare, fire. Spawn `skmage_fire3` x6 (fire 100 in Nightmare, level 44, V) or Fire Enchanted `fallen` (U monsters row); control arm default table, treatment Card C. U: `debug spawn` at Nightmare level 44 against a clvl 30 hero, a hard pack; use `doomknight1` (fire 100, level 56) only if the hero survives (U). The easiest fire-immune row by level is `skmage_fire3` (level 44, V).
- **C2 `druid.immune-fire-nm`**: Druid, same monsters, treatment Card A.
- **C3 `assassin.immune-fire-nm`**: Assassin, same monsters, treatment Card B.
- **C4 `necro.immune-pois-normal`** (fix of `necro.nova-immune`): Necromancer on the Poison Nova table (`necromancer_poison_nova_sme`), Normal, spawn `sk_archer6` x6 (poison 100 at Normal level 32; V). Control arm: Poison Nova only; treatment: the table as it is (Bone Spear in band). Replaces the `skeleton1` spawn (section 4).
- **C5 `necro.immune-mag-hell`**: Necromancer default, Hell, spawn `unraveler3` or `zombie5` x4 (magic 100 in Hell, V). Hell, so lowest priority; treatment Card E. Needs hero clvl in the 70s (V levels), out of reach until Hell cards exist.
- Barbarian, Paladin and Amazon have no Nightmare cell (0 physical or magic hostile rows, V); their first cell is Hell physical immune, listed in section 2.8.

Open items for the cell, all U until a first run: that `debug spawn` takes these rows at these levels; how a Nightmare spawn is scaled; whether the Fire Enchanted `mod` spawn value exists (`Spawn.Mod` is in the schema, V); how the runner counts an `immune` ignore line across `IgnoreMemorySec`.

## 7. Open questions for the owner or the coordinator

1. Is the Frenzy `mag` `EType` a real in-game effect or an inert field? Card D's first step reads the damage columns, but only a lab drill of Frenzy against a physical-immune pack (Hell wraith, or a physical-immune champion) settles it.
2. Should the answer to a fire-immune pack be a second skill in the default table (cards A to C, costs points that go to the main line) or a merc and pets rule ("leave it to the merc")? The review's own comparison puts Kolbot, Koolo and SoloPlay on the second option plus a skip list (V review table 2.1). I wrote the first because the brief asks for table rows; the merc rule is a Go card and is not drafted here.
3. Docs that still say the default Sorceress does not buy Static Field (docs/fixstatic.md, docs/combat.md line 46, review section 0 point 3) are out of date by the 2026-12-04 table; a doc fix is outside my `owns:`.

## 8. Sources read

`internal/combat/{skills,fight,affix,rules,necro,aura,assassin}.go`, `internal/combat/classdata/{profiles,skills}.json`, `data/capabilities/capabilities.json`, `internal/plandata/build-{sorceress_normal30_atk,paladin-normal30-v2,necromancer_summoner_normal30,necromancer_leveling_normal30,amazon_bow_normal30,druid_fire_normal30,assassin_fireblast_normal30,barbarian_melee_normal30}.json`, `internal/gear/gear.go`, `internal/leveler/build.go`, `internal/scenario/scenario.go`, `tools/provingground/scenarios/necro.json`, docs: skill-usage-review-2026-12-04, difficulty, fixstatic, combat, summon, classes/necromancer, process/{variable-control,boss-arena,proving-ground-status,test-heroes,necromancer-support}; the lab table extracts `skills.tsv` and `monstats.tsv` (the same install files, read with a script; nothing else was run, no game, no web fetch).
