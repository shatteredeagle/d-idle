Author: Claude (research agent, card `slgatesadd`)

# SoloLeveling gates addendum: cube, runewords, all 34 build files (2026-12-08)

> status: research, offline, docs only (no Go, no game, nothing pushed or posted). Extends [priorart-sololeveling-gates-2026-12-08.md](priorart-sololeveling-gates-2026-12-08.md) (called "the gate read" here), which left the cube override, the runeword override and the build files NOT READ. Owner directive 2026-12-08: read prior art deep, trust it until proven false. Impact on [gates-synthesis-2026-12-08.md](gates-synthesis-2026-12-08.md) is in section 7.

Source: `isid0re/SoloLeveling`, fresh read-only clone at commit `e938a70` (the gate read's local clone was not found on this box, so I cloned again and checked out that commit). GPL-3.0: ideas only, every rule restated in my words, no code copied. Paths are under `libs/`. Target is classic 1.14d offline; the bot runs expansion first. D2R facts: none used.

Tags as in the gate read. **clear** = I read the line and the rule is what it says. **inferred** = depends on Kolbot engine code that is not in this repo (`Runewords.makeRunewords`, `Cubing.doCubing`, `AutoSkill`, `Attack.checkInfinity`) or on game facts I did not re-check. "Ours" names our nearest equivalent as earlier docs cite it; I did not re-read our tables.

## 0. New surprising rules (against a typical hand-written bot)

1. **The runeword "when" gate lives in the seven class config files, not in the two override files.** `CubingOverrides.js` and `RunewordsOverrides.js` are pure data (recipe ingredient lists, rune id lists) with no condition except the ladder switch. The gates are `if` blocks at `config/<Class>.SoloLeveling.js:249-520` (Barbarian 249, Paladin 258, Amazon 260, Sorceress 262, Druid 259, Assassin 268, Necromancer 271).
2. **A runeword is hunted only while the slot it fills is still weak.** Each block tests the equipped item's tier score in that slot (Lore helm under 285, Ancients' Pledge shield 304, Stealth armor 233, Smoke armor 634, Spirit sword 777, Spirit shield 1000, merc Insight weapon 3600, merc Treachery armor 15000) or "no such runeword owned yet". Only then does the pickit learn the rune and base lines. Once a better item sits there, the bot stops collecting for it.
3. **The pickit is the recipe book.** Rune lines are added with a quantity cap of one for low runes and no cap for high ones; base lines name the exact socket count, quality Normal to Superior only (never magic or rare), mostly non-ethereal. A base is also picked up only after the key rune is in hand (CTA: after Ohm; Heart of the Oak: after Vex). `config/Necromancer.SoloLeveling.js:281-337`.
4. **Difficulty narrows what is worth making.** Smoke, Spirit sword, Ancients' Pledge and Insight low-base runes only before Hell; Stealth only in Normal; Spirit shield only in Hell; Steel and Malice (Barbarian) only in Normal. Cheap words are for early difficulties, by rule.
5. **Ladder-only runewords are OFF by default.** `Developer.addLadderRW` is false (`Tools/Developer.js:14`) and the word table returns `false` for every ladder-only word unless `me.ladder` or that flag. That removes Spirit, Insight, Infinity, Fortitude, Grief, Oath. The unguarded Fortitude, Grief (Paladin Smiter, Druid Rabies) and Oath blocks still add their rune and base lines (inferred: hoarding for a word that is never made).
6. **The second respec, and so the whole "final" phase, is unreachable for 9 of the 20 final builds under their own default flags** (section 3): every Grief, Oath and Infinity build, plus Witchyzon (needs a ladder-only unique-to-elite recipe). Eleven finals are reachable only through drops (Enigma or Tal Rasha pieces).
7. **The rune upgrade chain above Shael to Dol is ladder-only in their code** (`CubingOverrides.js:269-382`), so the Sur to Ber and Ber to Jah steps the Enigma block queues are no-ops without the flag. In default state Jah, Ber and Vex have to drop (inferred, section 6 Q2).
8. **They never craft.** Of 70 recipe kinds defined, configs use only: rune upgrades, socket-adding (armor, weapon, shield), flawless-to-perfect gem, and one unique-to-elite upgrade (Witchyzon). Hit Power, Blood, Caster, Safety, rerolls, tokens, rare upgrades are defined and never enabled.
9. **Socket rewards beyond Larzuk:** a perfect diamond pair into Moser's, Um into Harlequin Crest, Ral into the merc's Andariel's Visage (D26 in the gate read named only the Larzuk targets). `ItemOverrides.js:435-455`.
10. **Runeword bases are invisible to the equip scorer** (score forced to -1 for the player and merc) so a socketed-but-unfinished base is never worn or thrown away. `DynamicTiers.js:67-72, 311-322`.

## 1. File read status

FULL = read end to end this pass. Counts were checked on the clone: `BuildFiles/` holds **34** files, not 35 (the 2026-12-06 inventory had it right): 7 Start, 7 Leveling, 20 final.

| file | status | note |
|---|---|---|
| `Functions/CubingOverrides.js` (392 lines) | FULL | recipes only, ladder switch, no gate |
| `Functions/RunewordsOverrides.js` (96 lines) | FULL | rune id lists, ladder-only block |
| `config/{Amazon,Assassin,Barbarian,Druid,Necromancer,Paladin,Sorceress}.SoloLeveling.js` "LOD gear" blocks | FULL (the runeword part, lines 249-end; the rest as in the gate read) | where the runeword gates are |
| `Functions/Globals.js` 40-101 (`respecTwo`) | FULL | second respec rule |
| `Functions/ItemOverrides.js` 270-330, 395-455, 440-490; `PickitOverrides.js` 36-60; `DynamicTiers.js` 55-90 | read for the cube and runeword hooks | pickit order, sockets |
| `config/Builds/*.js` (34 attack tables) | PARTIAL (grep of every non-attack setting: belt, buffers, immunities, town) | final tables change no belt or buffer |
| BuildFiles: `amazon.{Start,Leveling,Javazon,Witchyzon}` | FULL | |
| `assassin.{Start,Leveling,Trapsin}` | FULL | |
| `barbarian.{Start,Leveling,Frenzy,Singer,Whirlwind}` | FULL | |
| `druid.{Start,Leveling,Elemental,Wind,Fury,Rabies}` | FULL | |
| `necromancer.{Start,Leveling,Bone,Poison,Summon}` | FULL | |
| `paladin.{Start,Leveling,Hammerdin,Smiter}` | FULL | |
| `sorceress.{Start,Leveling,Blizzballer,Blova,Cold,Lightning,Meteorb}` | FULL | `sorceress.LevelingBuild.js` is a Blizzballer copy (its header says so) |

Still not read: `NTIPOverrides.js`, `StorageOverrides.js`, `MuleloggerOverrides.js`, `Overlay.js`, `Tracker.js`, and the Kolbot engine files these call.

## 2. What the gate read missed because of the unread files

- Its open question 4 ("when to make a runeword") is answered: sections 5 and 6 below, rows D31-D50.
- Its D16 ("final gear wins, 100 000 plus tier") is confirmed, with variations: Trapsin weapon HotO 200 000, Bone, Poison and Summon rings 99 000, Witchyzon amulet and rings 110 000, Druid Elemental carries a flat 100 000 with no item score term, so the first matching item wins (rows D52-D53).
- Its D18 respec list was complete for Enigma, Grief and Tal Rasha but did not say that 9 of 20 finals can never trigger (surprise 6).
- New: runeword-slot tier thresholds, difficulty narrowing, base rules, the socket reward list, and the never-craft finding.

## 3. What "final" requires

Phase by level (`Globals.js:103-115`): below `respecOne` Start, from `respecOne` Leveling, from `respecTwo` the final build named at install. `respecTwo` is 100 (never) until the trigger item is owned, then the current level (`Globals.js:58-101`); classic uses 75 (Paladin 85).

| final build | trigger to enter | reachable without ladder runewords |
|---|---|---|
| Paladin Hammerdin | Enigma | yes by drop (inferred) |
| Paladin Smiter | Grief | no |
| Sorc Blizzballer, Cold, Meteorb | four Tal Rasha pieces (amulet, belt, armor, orb) | yes by drop |
| Sorc Blova, Lightning | Infinity (engine `checkInfinity`) | no (inferred) |
| Necro Bone, Poison, Summon | Enigma | yes by drop |
| Barb Singer | Enigma | yes by drop |
| Barb Whirlwind | Grief | no |
| Barb Frenzy | Grief and Breath of the Dying | no |
| Druid Elemental, Wind | Enigma | yes by drop |
| Druid Fury | Oath and Chains of Honor | no |
| Druid Rabies | Grief and Bramble | no |
| Amazon Javazon | Infinity | no |
| Amazon Witchyzon | Witchwild String (needs unique-to-elite recipe, ladder only) | no (inferred) |
| Assassin Trapsin | Enigma | yes by drop |

`Globals.js:62-97`, `CubingOverrides.js:171`, `RunewordsOverrides.js:61-84` (all clear except where marked).

Every final build file also carries an `autoEquipTiers` list (final gear scored 100 000 plus the item score), a swap list (Battle Orders weapon, Spirit shield) and a merc list (Fortitude, Andariel's Visage), a stat plan and a skill plan. Final tables change no belt, buffer or town setting (grep of `config/Builds`); only attack tables, skip-immune lists (Blizzballer skips fire and cold, Cold skips cold, Hammerdin skips magic in Hell without Act 5) and Fury's Werewolf form.

## 4. A. Roads, campaign, leveler (new rows)

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| A24 | cube is a campaign gate for runewords | the Act 2 `cube` script is first in Act 2; `Config.Cubing` is true only while the Horadric Cube (item 549) is in the pack, expansion only; runeword making is on in expansion for every class | `Scripts/cube.js`; `config/*.SoloLeveling.js:73-77` | act2 cube step, `merc`/`gear` feature unlock | clear |
| A25 | no recipe script of its own | nothing walks to a recipe; cubing and runeword making are two chore calls run before and after each other at the start of every town visit and again in the full chore pass | `TownOverrides.js:33-35, 96-98` | town visit order | clear |

## 5. B and C: nothing new except build flags

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| B23 | merc target by build | `mercDiff` is the difficulty at which the wanted aura is hired and `mercAuraWanted` the aura id: Druid Start, Leveling, Elemental, Wind want Blessed Aim at Normal (index 0); Fury, Rabies, Barbarian, Necro Bone and Summon, Witchyzon want Might; Sorceress, Paladin, Javazon, Assassin, Necro Poison want Holy Freeze, at Nightmare (index 1) | `BuildFiles/*.js` header lines; `Mercenary.js:53-54, 81` | `merc` plan per build | clear |
| B24 | immunity skips per final | Blizzballer skips fire and cold immunes, Cold skips cold, Hammerdin skips magic in Hell without Act 5; Fury sets Werewolf | `config/Builds/Sorceress.Blizzballer.js:44`, `Sorceress.Cold.js:43`, `Paladin.Hammerdin.js:45`, `Druid.Fury.js:43` | immune skip data | clear |
| C23 | caster flag | each phase file sets `caster` (Barbarian Start and finals melee except Singer and Leveling; Smiter flips to non-caster the level of its respec); the engine uses it for ranged versus melee town and attack behavior (engine not here) | `BuildFiles/*:caster`, `paladin.SmiterBuild.js` | class trait | inferred |
| C24 | final tables carry no safety change | belt, buffer and town-HP settings are written only in Start and Leveling tables; final tables keep the leveling values | grep of `config/Builds` | none | clear |

## 6. D. Town, economy, gear, respec, stat and skill allocation (new rows)

Mechanism common to D31-D50 (clear for the lines, inferred for the engine): for each runeword the class config tests a slot-tier or ownership condition; if it holds it adds rune lines and base lines to the pickit (`NTIP.arrayLooping`, `NTIP.addLine`), and appends `[word, base]` pairs to `Config.Runewords` and a recipe or two to `Config.Recipes`; the engine then makes the word when all parts are in the pack, and `KeepRunewords` filters the result (mostly an identity test on a fixed stat, so not roll quality).

| # | topic | their rule | file:line | ours would be | conf |
|---|---|---|---|---|---|
| D31 | slot-tier gate | make a runeword only while the equipped item in its slot scores under a number: Lore 285 (helm), Ancients' Pledge 304 (shield), Stealth 233 and Smoke 634 (body armor), Spirit sword 777 (weapon), Spirit shield 1000 (shield), merc Insight 3600 (merc weapon), merc Treachery 15 000 (merc armor); merc Fortitude only until the merc's armor carries the Fortitude prefix | `Necromancer.SoloLeveling.js:75-233` (same in every class) | gear milestones, `leveler.gearScore` | clear |
| D32 | ownership gate | skip the block when the word is already owned (`haveItem` on the runeword flag and name) | same blocks | one-of-each rule | clear |
| D33 | rune quantity cap | low runes capped at one in the pack (Ort, Sol, Tal, Thul, Amn, Ral, Tir, Eth, Nef, Lum, Shael, Lem, Dol, El, Io, Ith, Ko); high runes uncapped (Jah, Ber, Mal, Ist, Ohm, Um, Pul, Gul, Vex, Lo, Sur) | same | rune keep rules | clear |
| D34 | base rule | exact socket count; quality Normal to Superior; not already a runeword; non-ethereal except the merc Fortitude, Insight, Oath and Breath of the Dying bases; Enigma 3 sockets on Mage Plate, Scarab Husk, Wyrmhide, Dusk Shroud; Chains of Honor and Bramble 0 or 4 sockets on Archon Plate, Dusk Shroud, Wyrmhide; Spirit 4 sockets on Broad or Crystal Sword or Monarch | same | base policy | clear |
| D35 | base after key rune | CTA bases (Crystal Sword, Flail, 5 sockets) and Heart of the Oak bases (Flail, Knout, 4 sockets) are picked up only once Ohm (CTA) or Vex (HotO) is in hand | `Necromancer.SoloLeveling.js:292-297, 321-326` | base after rune | clear |
| D36 | Enigma | runes Jah, Ith, Ber; if no Ber queue Sur to Ber, if no Jah queue Ber to Jah; the maker is armed only when both Ber and Jah are held; non-ethereal; keep test fast run 45 or more. Not in the Sorceress or Amazon configs | `Necromancer.SoloLeveling.js:333-358` | Enigma gate | clear (chain is ladder-only, see D49) |
| D37 | Call to Arms | runes Amn, Ral, Mal, Ist, Ohm; no recipe pushed for any of them (must drop); weapon slot is the swap slot (Battle Orders); no level or difficulty condition; every class | `Necromancer.SoloLeveling.js:290-306` | CTA swap | clear |
| D38 | Heart of the Oak | Thul, Pul, Ko, Vex; if no Vex queue the chain Um, Mal, Ist, Gul upward; made for Hammerdin, Sorceress Blova and Lightning, Singer, Elemental, Wind in their final branches and for every Necromancer and Assassin regardless of build; fixed 40 cast rate is the keep test | same, `Paladin.SoloLeveling.js:272-288`, `Sorceress.SoloLeveling.js:340-352` | HotO gear milestone | clear |
| D39 | Chains of Honor, Bramble | CoH: Dol, Um, Ber, Ist (Sur to Ber if no Ber) for Javazon, Lightning, Blova, Fury, and the Amazon generic block; Bramble: Ral, Ohm, Sur, Eth (Ist to Gul to Vex to Ohm if no Ohm) for Rabies; both socket the base first by recipe | `Druid.SoloLeveling.js:318-407`, `Amazon.SoloLeveling.js:89-106` | final armor gate | clear |
| D40 | Lore | runes Ort, Sol; low helms (Crown, Bone, Full) only before Hell, high helms always; 2 sockets; keep test light resist 25 or more | `Necromancer.SoloLeveling.js:136-153` | early helm | clear |
| D41 | Ancients' Pledge | runes Ral, Ort, Tal, collected before Hell; Normal also queues Ral to Ort; bases Large Shield (Normal only) and Scutum, 3 sockets; keep test resist sum 187 or more | `Necromancer.SoloLeveling.js:154-176` | early shield | clear |
| D42 | Smoke, Stealth | Smoke Nef plus Lum before Hell, nine light-to-medium armors, 2 sockets; Stealth Tal plus Eth in Normal only, Studded Leather or Breast Plate in Normal, Light Plate before Hell, Ghost, Serpentskin, Mage Plate always | `Necromancer.SoloLeveling.js:206-238` | early armor | clear |
| D43 | Treachery (merc) | Shael, Thul, Lem, 3-socket elite or medium armor; made for the merc while merc armor tier is under 15 000; every class | `Necromancer.SoloLeveling.js:193-205` | merc kit | clear |
| D44 | Barbarian early weapons | Steel (Tir plus El, mace, Normal only, weapon tier under 100), Malice (Ith, El, Eth, flail, Normal only, under 350), Black (Thul, Io, Nef, flail, knout or scourge, any difficulty, under 1000) in either hand because of dual wield | `Barbarian.SoloLeveling.js:236-270` | Barbarian weapon plan | clear |
| D45 | Whirlwind and Frenzy weapons | Grief (Eth, Tir, Lo, Mal, Ral, Phase Blade 5 sockets; ladder-gated for Barbarian), Silence (Dol, Eld, Hel, Ist, Tir, Vex, Phase Blade 6 sockets), Breath of the Dying (Vex, Hel, El, Eld, Zod, Eth, ethereal Colossus Blade 6 sockets); keep tests fixed attack speed 30, 20, 60 | `Barbarian.SoloLeveling.js:4-90` | Barbarian final weapon | clear |
| D46 | Spirit | Tal, Thul, Ort, Amn, ladder only; sword in Normal and Nightmare (Broad or Crystal Sword; Normal queues Ral to Ort to Thul if no Amn; plain level 26 to 40 swords are socketed by recipe), Monarch shield in Hell (Paladin and Barbarian use class-specific shield bases); keep test fast cast 25 or 35 and mana 89 or more | `Necromancer.SoloLeveling.js:75-112` | ladder RW off (ADR) | clear |
| D47 | Insight and Infinity (merc polearm) | Insight Ral, Tir, Tal, Sol; Infinity Ber, Mal, Ist; eliminates themselves unless ladder is on; ethereal elite polearms at 0 sockets are socketed by recipe, low polearms only before Hell; keep tests Meditation 12 or Conviction 12 | `Necromancer.SoloLeveling.js:112-135`, `Sorceress.SoloLeveling.js:262-300` | ladder RW off | clear |
| D48 | merc Fortitude | El, Sol, Dol, Lo plus an ethereal elite armor with 700 or more defense (0 sockets) or 1000 or more (4 sockets); socket by recipe on twelve armor kinds; the block is not ladder-guarded | `Necromancer.SoloLeveling.js:177-192` | merc kit | clear (word is ladder-only, inferred idle) |
| D49 | rune upgrade chain | recipes exist for every rune; three-of-a-kind up to Ort, plus a gem for Thul to Amn, Amn to Sol, Sol to Shael, Shael to Dol; Dol to Hel and everything above are ladder-only; the Pul and up recipes take two runes plus a gem. Configs push a step only when the target rune is missing, so the chain is demand-driven | `CubingOverrides.js:239-383` | rune cube plan | clear (code), inferred (game truth, Q2) |
| D50 | socket recipes | socket weapon: Ral, Amn, gem; armor: Tal, Thul, gem; shield: Tal, Amn, gem; helm exists but is never enabled; ethereal flag decided per call (`Roll.NonEth` for Enigma, CoH, Spirit, Witchyzon) | `CubingOverrides.js:203-217`; config `Recipes.push` lines | socket step | clear |
| D51 | the other sockets | Sorceress: flawless diamonds up to three are kept until a perfect diamond is held, then flawless to perfect by recipe; two perfect diamonds go into Moser's, Um into Harlequin Crest, Ral into the merc's Andariel's Visage (Hell starts the Ral hunt) | `Sorceress.SoloLeveling.js:84-87`; `ItemOverrides.js:435-455` | socket rewards | clear |
| D52 | final scoring | final list lines score 100 000 plus item score (ties broken by the normal tier score), with exceptions: Trapsin HotO 200 000, Bone, Poison and Summon Dwarf Star 99 000, Witchyzon amulet and rings 110 000; Druid Elemental lines score a flat 100 000 with no item score term, so the first match wins | `BuildFiles/*Build.js` autoEquipTiers | final kit | clear |
| D53 | swap and merc lists | swap slot: Battle Orders weapon, Spirit shield (Barbarian carries a Spirit sword in the swap weapon); merc: Fortitude armor 100 000, Andariel's Visage 50 000 (100 000 for Sorceress, Druid Fury, Rabies, Javazon), Reaper's Toll for Druid Fury and Rabies | same | merc kit | clear |
| D54 | final stat targets (cumulative, last is "rest to vitality") | Hammerdin: vit 60, dex 30, str 27 up to vit 279, dex 147, str 95; Smiter: str 115, dex 136, vit 300, dex for block; Sorcerer Cold, Blizzballer, Meteorb: str 48, vit 165, str 61, vit 252, str 95, dex for block; Blova and Lightning: str 156, dex 35; Necromancer all three: str 48, vit 165, str 61, vit 252, str 156; Druid Elemental: same with str 156 earlier; Wind: str 48, vit 165, str 61, dex 35, vit 252, dex 73, str 156; Fury: dex 55, str 156; Rabies: dex 136, str 106; Barbarian Whirlwind: str 118, dex 136; Frenzy and Singer: vit 40 to str 156 ladder of seven pairs (dex 35 once); Javazon: str and vit ladder to str 156; Witchyzon: str 89, vit 100, dex rest; Trapsin: str 47, dex 46, vit 166, str 61, vit 241, str 79, dex 79 | `BuildFiles/*Build.js` stats | stat plan rows | clear |
| D55 | final skill targets | one point on prerequisites first, then max the main skills in a fixed order (Hammerdin: hammers 1 to 20 in steps, Concentration and Vigor alternate to 20, Holy Shield and Blessed Aim last; Cold Sorceress: Blizzard and Cold Mastery 17, then Ice Blast, Glacial Spike, Ice Bolt to 20; Meteorb: Meteor, Frozen Orb 20 then Fireball and Fire Mastery 20; Bone Necromancer: Bone Spear, Bone Wall, Bone Prison, Bone Spirit 20 and Teeth 20; Whirlwind: Battle Orders, Shout, Whirlwind, Sword Mastery 20, Natural Resistance 16) | `BuildFiles/*Build.js` skills | skill plan | clear |
| D56 | skill entries with a third element false | 60 final and leveling entries carry `false` (Singer 21, Druid Elemental, Wind and Leveling 19 each, Whirlwind 18, Summon 17, others fewer); in the Kolbot engine this is the "satisfy" flag (meaning inferred: do not skip ahead if unmet) | `BuildFiles/*:skills` | strict skill hold (D1) | inferred |
| D57 | Start phase skill orders (new classes) | Amazon bow: Critical Strike, Fire Arrow to 4, Dodge, Fire Arrow 7, Magic Arrow, Multishot, Exploding Arrow 5, 12, 13, 20, Fire Arrow 10, 11, 20. Assassin: Fire Blast 3, Claw Mastery, Burst of Speed 2 and 5, Fire Blast 4, Wake of Fire 10, Fire Blast 6, Wake 20, Fire Blast 10. Barbarian: Mace Mastery 3, Bash 2 and 6, Double Swing 6, Howl, Taunt, Mace Mastery 4 and 5, Battle Cry, Stamina, Shout, Double Throw, Frenzy 1, Speed, Battle Orders, Frenzy 2, Battle Orders 2, Bash 9, War Cry, Battle Command, War Cry 2. Druid: Fire Storm 4, Molten Boulder 2, Fire Storm 8, Fissure 8, Fire Storm 11, Fissure 20, Fire Storm 18. Necromancer: Teeth 5, Bone Armor, Dim Vision, Clay Golem, Teeth 12, Iron Maiden, Golem Mastery, Amplify Damage, Corpse Explosion, Bone Spear 7, Bone Wall 4. Paladin: Might, Resist Fire 4, Holy Fire 3, Sacrifice, Smite, Zeal 1, Charge, Zeal 4, Holy Fire 6, Resist Fire 16 | `BuildFiles/<class>.StartBuild.js` | start plan rows | clear |
| D58 | Leveling phase skill orders | Paladin Leveling is the Hammerdin list; Amazon: Critical Strike, Penetrate, Jab, Power Strike, Poison Javelin, Lightning Bolt, Plague Javelin, Charged Strike 13, Power Strike 12, Pierce and Lightning Fury interleaved to 5 and 20, Charged Strike 20, then Dodge, Avoid, Evade, Valkyrie; Assassin and Trapsin share one list: Fire Blast 10 and Charged Bolt Sentry 5 first, Shock Web, Claw Mastery, Burst, Fade, Weapon Block, Cloak, Lightning Sentry 7, Death Sentry, Mind Blast, Shadow Master, sentries to 20, Fire Blast and Charged Bolt Sentry climbing together to 20; Barbarian Leveling: Howl, Shout, Taunt 10, Battle Cry, Battle Orders, Battle Command, War Cry 3, Mace and Sword Mastery, Iron Skin, Natural Resistance, Bash, Double Swing 9, Frenzy; Druid Leveling = Wind: Raven, Spirit Wolf, Oak Sage, Dire Wolf, Grizzly, Arctic Blast, Cyclone Armor, Twister, Tornado 13 to 20 with Hurricane; Necromancer Leveling: one point of nearly every curse and utility, then Bone Spear, Bone Prison, Corpse Explosion, Bone Wall, Teeth to 20 | `BuildFiles/<class>.LevelingBuild.js` | leveling plan rows | clear |
| D59 | classic fallback | classic mode: second respec at 75 (Paladin 85), no runeword blocks (all behind `!me.classic`), no cube | `config/Paladin.SoloLeveling.js:60`; `*.SoloLeveling.js:73-77` | classic build | clear |
| D60 | Amazon ring line typo | the Raven Frost line in Javazon and Witchyzon reads `[tier] == # [tier] == 100000 + ...`, probably a typo that makes the line never match; two of three Amazon ring lines are the working ones (inferred) | `amazon.JavazonBuild.js`, `amazon.WitchyzonBuild.js` ring lines | none | inferred |

## 7. Impact on the gate synthesis

Re-checked against the verdict table of [gates-synthesis-2026-12-08.md](gates-synthesis-2026-12-08.md) (all cells there are S for SL, so each change below is a prior-art correction, not a measurement).

| id | now | change |
|---|---|---|
| D7 | KEEP | stays KEEP. Add a note: the "second at a named final item" half is unreachable for 9 of 20 finals under SL's own default flags; the first-respec levels are unaffected |
| D8 | ADOPT-PRIOR-ART | unchanged: their respec mechanism is the Start-to-Leveling step. The Leveling-to-final step, which D8's text ("their central mechanism") may also cover, is gated by the item test, not a level |
| D11 | UNKNOWN | UNKNOWN to KEEP-DATA: the SL rule is now known (100 000 plus score for named finals, tiers 99 000, 110 000 and 200 000 in six builds), so the `UNKNOWN` reason "endgame only" no longer applies; the question that remains is ours (which final items are reachable offline without ladder runewords) |
| M6 | KEEP | confirmed, with a surprise: SL itself ships ladder runewords off. Stronger KEEP (their default equals our ADR 0024) |
| D1, D2 | KEEP, ADOPT-PRIOR-ART | unchanged; D56 shows the third `false` element on 60 entries, which does not contradict the strict hold (meaning inferred) |
| G1 | KEEP | the gear policy question gets harder: every SL runeword gate (D31) assumes autoequip scores to decide what to hunt, so a player-decided kit cannot use them |
| (no row) | n/a | a new row is needed for "runeword hunt gated by slot tier and difficulty" (D31, D33-D43) and one for "the second respec" trigger list (section 3). They are endgame (clvl 70 plus in their runs) and do not touch the road gates in the synthesis top 5 |

No ADOPT, KEEP or REMOVE verdict of the synthesis flips. One UNKNOWN (D11) becomes decidable, and D7 gets a scope note.

## 8. Open questions

1. Does `Attack.checkInfinity()` test only the merc's weapon prefix? Engine code, not in this repo. Decides whether Blova, Lightning and Javazon can ever enter their final build.
2. Is the cube rune chain above Shael to Dol really ladder-only in 1.14d offline, or is that their wrapper's assumption? If the game allows it, Jah, Ber and Vex are reachable by cube and the Enigma and Heart of the Oak gates become real (a check against `cubemain.txt` or a cube run, not done here).
3. What is the item score of a finished runeword (the 285, 304, 634 thresholds)? The tier tables live in `NTIPOverrides.js` and the pickit lines, not read.
4. Do the unguarded ladder-only blocks (Fortitude, Grief, Oath) fill the pack with runes for a word that cannot be made? Needs a run with ladder runewords off.
