# Community Druid and Necromancer leveling guides, 1.14d Normal, clvl 1 to 30

> status: research, 2026-11-30, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `druidnecroguides` (TASK-1381). Docs only. Consumers: `internal/plandata/build-druid_fire_normal30.json`, `build-necromancer_summoner_normal30.json`, `build-necromancer_leveling_normal30.json`, `internal/combat/classdata/profiles.json`, `docs/classes/druid.md`, `docs/classes/necromancer.md`. Sister doc: `docs/research/sorc-guides-2026-11-30.md` (same method; its general sections on Normal farming windows and potions apply to every class and are not repeated). User direction 2026-11-30: D2 LoD is a solved game, the plan should follow community standard.

Tags: SRC = one source says it (URL). CONSENSUS = two or more independent sources agree. DISAGREE = they differ (both shown). UNVERIFIED = no source found or memory only. All pages accessed 2026-11-30 with the local Chrome extension (read only, no logins, no CAPTCHA). Target classic 1.14d. Modern guides are Diablo II Resurrected (D2R, marked `[D2R]`); skill levels, prerequisites and Normal quest points are shared, but Faster Cast breakpoints, Terror Zones, the 2.4 summon rework, three respecs and the all-six-auras mercenary pool are D2R only.

## 0. Sources

| Id | Source | Ver | Notes |
|---|---|---|---|
| IVD | Icy Veins Druid Fastest Leveling, per-clvl table 2-75 (updated 2026-05-22): https://www.icy-veins.com/d2/druid-fastest-leveling-build | D2R | full text |
| IVN | Icy Veins Necromancer Fastest Leveling (Bone), per-clvl table: https://www.icy-veins.com/d2/necromancer-fastest-leveling-build | D2R | full text |
| IVSN | Icy Veins Summoner Necromancer Skills: https://www.icy-veins.com/d2/summoner-necromancer-build-skills | D2R | totals only, no per-clvl |
| IVSD | Icy Veins Summoner Druid Skills: https://www.icy-veins.com/d2/summoner-druid-build-skills | D2R | totals only |
| MRD | Maxroll Druid Leveling (Teo1904, 2026-11-13): https://maxroll.gg/d2/guides/druid-leveling | D2R | the per-clvl slider for Acts 2-5 is not in the page text; only clvl 1-13 are readable |
| MRN | Maxroll Necromancer Leveling (2026-11-13): https://maxroll.gg/d2/guides/necromancer-leveling | D2R | same slider limit |
| MRM | Maxroll Mercenary Mechanics: https://maxroll.gg/d2/resources/mercenary | D2R | |
| WHD | Wowhead Druid Leveling (Ladder Season 14 text, 2026-02-20): https://www.wowhead.com/diablo-2/guide/druid-leveling-best-build-skills-gear | D2R 2.4 | Summoner as the leveling build |
| WHN | Wowhead Necromancer Leveling: https://www.wowhead.com/diablo-2/guide/necromancer-leveling-best-build-skills-gear | D2R 2.4 | two-phase with an Akara respec at clvl 20 |
| AS-E / AS-S / AS-N / AS-C / AS-P | Arreat Summit skill pages (classic LoD text): druid-elemental, druid-summoning, necromancer-summoning, necromancer-curses, necromancer-poison under https://classic.battle.net/diablo2exp/skills/ | classic LoD | required levels, prerequisites, count tables; the one primary-quality source here |
| AS-Q | Arreat Summit Quest Rewards: https://classic.battle.net/diablo2exp/quests/rewards.shtml | classic LoD | quest points, Den respec |
| AS-H | Arreat Summit Hirelings (Wayback copy 2020): https://web.archive.org/web/2020id_/http://classic.battle.net/diablo2exp/basics/hirelings.shtml | classic LoD | aura list per difficulty |
| AL | Almar's Guides Leveling: https://almarsguides.com/Computer/Games/Diablo2/Leveling/ | LoD, undated | clvl windows, same page as in the Sorceress doc |

Not read: Reddit and the Fextralife/Fandom wikis (blocked or restricted), d2runewizard, PureDiablo (no Druid/Necromancer Normal guide was needed beyond the above). Nothing here was verified in game. The Maxroll sliders (Acts 2-5 per-clvl lists) were not readable, so for clvl 14-30 the per-level evidence is Icy Veins plus Wowhead.

## 1. Rules the build tables rest on

- Skill points: one per clvl from clvl 2 (29 level points to clvl 30), plus quest points in Normal: Den of Evil +1, Radament +1, Izual +2 (Act 4). CONSENSUS (AS-Q: Den +1, Radament +1, Izual +2; IVD and IVN list exactly those rows). Total 33 by clvl 30 if Izual is done by then. Lam Esen's Tome +5 stat points (AS-Q). The original brief said Radament +2 and the coordinator corrected it to +1: verified against AS-Q (Radament +1, Izual +2), IVD and IVN (one Radament row, two Izual rows) and `internal/plandata/quest-points.json` (Radament 1, Izual 2, V). No source differs; D2R Maxroll also uses 1 and 2 (MRD, MRN list no other numbers).
- Our three Normal tables each buy only 32 points (29 level points, Den, Radament and ONE Izual point); the second Izual point is never spent (V, counted from the three JSON files; `quest:izual` appears once per table). If the bot clears Izual before clvl 30, one point is wasted.
- Respec. SRC AS-Q: the Den of Evil reward is "1 Free Respecialization" (classic text, accessed 2026-11-30). SRC IVD/IVN: respec used at clvl 28-45 [D2R, three respecs, one per difficulty, MRD says "1 out of the 3 respecs"]. UNVERIFIED whether that classic respec is Akara's reusable per-difficulty respec or a one-time token in 1.14d; the repo tables carry `respec: null` / `enabled:false` (V, JSON). A no-respec plan, which is what the bot has, must put its points in the final skill from the start, not take a leveling skill that the guides later respec out of.
- Skill requirements are classic V (AS-E/S/N/C/P), and match the repo ("prerequisites and reqlevels checked against skills.txt", V, tags in the JSON). Condensed:

| Class | Skill (clvl) | Prerequisites |
|---|---|---|
| Druid | Firestorm 1, Raven 1, Poison Creeper 1 | none |
| Druid | Molten Boulder 6 | Firestorm |
| Druid | Arctic Blast 6 | none (classic page; no prerequisite listed) |
| Druid | Oak Sage 6, Summon Spirit Wolf 6 | Spirit Wolf needs Raven |
| Druid | Fissure 12 | Firestorm, Molten Boulder |
| Druid | Cyclone Armor 12 | Arctic Blast |
| Druid | Twister 18, Heart of Wolverine 18 | Twister: Arctic Blast, Cyclone; HoW: Oak Sage |
| Druid | Summon Dire Wolf 18 | Raven, Oak Sage, Spirit Wolf |
| Druid | Volcano 24, Tornado 24 | Volcano: Fissure; Tornado: Twister |
| Druid | Hurricane 30, Armageddon 30, Summon Grizzly 30 | late line |
| Necro | Teeth 1, Bone Armor 1, Raise Skeleton 1, Skeleton Mastery 1, Amplify Damage 1 | Mastery: Raise Skeleton |
| Necro | Clay Golem 6, Corpse Explosion 6 (needs Teeth), Poison Dagger 6, Dim Vision 6, Weaken 6 (needs Amplify) | |
| Necro | Iron Maiden 12 (needs Amplify), Terror 12 (Amplify, Weaken), Bone Wall 12 (Bone Armor), Skeletal Mage 12 (Raise Skeleton), Golem Mastery 12 | |
| Necro | Bone Spear 18 (Teeth, Corpse Explosion), Poison Explosion 18 (Teeth, CE, Poison Dagger), Blood Golem 18, Confuse 18, Life Tap 18 | |
| Necro | Bone Prison 24, Decrepify 24 (Amplify, Weaken, Terror), Summon Resist 24, Iron Golem 24 | |
| Necro | Bone Spirit 30, Poison Nova 30, Revive 30, Fire Golem 30, Lower Resist 30 | |

## 2. DRUID

### 2a. Fire (Firestorm, Molten Boulder, Fissure): the community leveling standard

Per-clvl evidence. IVD and MRD agree to clvl 13 and IVD continues.

| clvl | IVD (Icy Veins) | MRD (Maxroll) |
|---|---|---|
| 2-5 | Firestorm x4 (a point each) | Firestorm 1-5 (their range) |
| Den of Evil | Firestorm | Firestorm |
| 6-7 | Molten Boulder x2 | Molten Boulder x2 |
| 8-11 | Firestorm x4 | Firestorm x4 |
| 12-13 | Fissure | Fissure |
| 14-30 | Fissure each level (to 20 by clvl 31) | "Primarily use Fissure"; no list readable |
| Radament (about clvl 15) | Firestorm | not readable |
| Izual x2 (about clvl 23) | Firestorm x2 | not readable |
| 31-38 (Nightmare) | Firestorm to 20, Volcano 39+ | respec before Mephisto in Nightmare |

- CONSENSUS (IVD, MRD, repo table): Firestorm 1-5 plus Den, Molten Boulder 6-7, Firestorm 8-11, Fissure from 12, quest points into Firestorm. Both call Fissure the "destroyer of worlds" in Normal; IVD says it stays strong to Nightmare Act 4.
- CONSENSUS (IVD, MRD): no Volcano, no Armageddon, no Cyclone Armor, no Oak Sage in clvl 1-30 (IVD takes Cyclone only at its clvl 45 respec; MRD says "after respecing keep Cyclone Armor up", i.e. after Normal). SRC AS-E: Volcano needs clvl 24 and Fissure; no guide buys it before clvl 39. SRC AS-E: Firestorm gets +23% per level from Molten Boulder and Fissure; Fissure gets +12% from Firestorm and Volcano; so Firestorm points raise Fissure damage, which is why IVD puts the quest points into Firestorm.
- Stats. IVD: Vitality 2-8, Strength 9-10, Vitality 11 onward. MRD: Vitality 2-11, Strength 12-13. CONSENSUS: Vitality first, Strength about 10 points of 5 at clvl 9-13 for armor, nothing in Energy (IVSD/IVSN: "Energy nothing"). SRC IVD adds 5 Vitality from Lam Esen's Tome (clvl 20 row).
- Attack skill: Firestorm clvl 1-11 (MRD: start casting at clvl 2, hit as many targets as possible), Molten Boulder as a second option from 6 ("larger monsters make the boulder burst, use Firestorm on those", MRD), Fissure from 12, "cast it into high-density groups while running past" (MRD), Molten Boulder finishes fire-resistant monsters (MRD).
- Gear and runewords. SRC MRD: Short Staff from Akara for the runeword Leaf later, 2-socket body armor for Stealth (Tal Eth), 2-socket helm for Lore, Ral/Tir from the Countess; Druid Pelts with +Fissure (later Tornado); Staff of Teleportation before clvl 24; chipped gems plus an Ort rune recharge it. SRC WHD: Stealth (clvl 17), Steel at clvl 13 (Tir El) for melee help, Lore (clvl 27) as the first +1 All Skills. Teleport is Sorceress-grade convenience, not required in Normal.

### 2b. Summoner druid (Raven, Spirit Wolf, Dire Wolf)

- SRC WHD [D2R 2.4]: Summoner is the recommended leveling build ("safest", solos Act bosses): Ravens 7 points (1 at a time until clvl 6, the 7th after Oak Sage), Spirit Wolf up to 20 from clvl 6 ("five by clvl 11"), Oak Sage 1, Dire Wolf from clvl 18 (7 points, three wolves), Grizzly from clvl 30. SRC IVSD [D2R]: Dire Wolf main skill, Poison Creeper early then dropped by mid game, Oak Sage or Heart of Wolverine to 20; "Summon Druid is still overall a weaker build".
- The 2.4 buffs to Ravens and the wolf scaling are D2R only (WHD says so: "Patch 2.4 catapulted the Summoner Build"). UNVERIFIED for 1.14d that the same ordering is as strong. The IVD/MRD authors, who are speed-run oriented, level as Fire, not Summoner: DISAGREE on the best leveling druid (WHD Summoner vs IVD/MRD Fire).
- V classic numbers (AS-S): Spirit Wolf count is 1..5 at levels 1-5 and stays 5, so points past 5 add no wolves, only the attack and defense synergy for Dire Wolf and Grizzly; Dire Wolf is 1, 2, 3 wolves at levels 1-3 then 3; Raven 1..5 birds at levels 1-5; Grizzly is one bear. "Place 5 points in Spirit Wolf as quickly as possible" is the Arreat advice. The repo profile guesses (wolf 5, dire 3, bear 1, raven 5) match this table (V); the one-per-level wording in the profile source is wrong for the plateau, harmless as a cap.
- Derived, NOT sourced: Dire Wolf is clvl 18 and needs Raven 1, Oak Sage 1 and Spirit Wolf, so a wolf druid's first 17 levels have 12 free points beyond those prerequisites and the Spirit Wolf cap (5 points for 5 wolves). No source gives a per-clvl list for clvl 14-30. The repo has no wolf druid Normal table at all (only Fire, `build-druid_fire_normal30.json`); `profiles.json` has wolf groups, so a table would only be data.

### 2c. Elemental / Tornado and Arctic Blast / Fury

- SRC MRD, IVD: the wind line (Tornado, Hurricane, Cyclone Armor, Twister) is a post-respec build (Nightmare), not Normal. SRC IVD: respec at clvl 45 (16 Hurricane, 20 Tornado, 15 Cyclone Armor); SRC MRD: respec before Mephisto in Nightmare (clvl about 38). DISAGREE on when (38 vs 45), irrelevant before clvl 30.
- Arctic Blast is clvl 6 with no prerequisite (V AS-E), cold damage over time, short range (5.3 yards at level 1); no leveling guide in clvl 1-30 uses it as an attack. It is the prerequisite of Cyclone Armor (12) and Twister (18). Fury (werewolf) is an endgame build in IV/WHD [D2R], not a leveling line; WHD calls its leveling "varying degrees of difficulty". Its skill levels (Werewolf, Lycanthropy, Feral Rage, Fury 24) were not read: UNVERIFIED.

### 2d. Mercenary, potions, farming (Druid)

- Mercenary. V AS-H: Act 2 desert hires carry one aura chosen by difficulty: Normal Combat Prayer, Defense Defiance, Offense Blessed Aim; Nightmare Thorns, Holy Freeze, Might; Hell back to Prayer, Defiance, Blessed Aim (no Might in Hell classic). The aura is shared with minions and party (V AS-H). `[D2R]` MRM says Normal has Prayer, Defiance, Blessed Aim and "in Nightmare and Hell all six" (so Might in Hell is D2R only). SRC WHD: hire Blessed Aim in Act 2 Normal, switch to the Act 5 dual-wield Barbarian later. SRC MRD does not name an aura. DISAGREE only against our docs: `docs/classes/druid.md` wants Might and an Insight polearm (a Nightmare plan). For Normal a fire druid has no minions, so Prayer (heal, mana) or Defiance fit a fragile caster; WHD's Blessed Aim is for minion builds. UNVERIFIED which is best for a bot.
- Potions. CONSENSUS (MRD, WHD, MRN, WHN): buy Life, Mana and Stamina potions at Akara; throwing Strangling/Choking Gas potions are the Act 1-2 AoE booster (WHD: "great damage in Act 1 and 2"). Tomes of Town Portal and Identify (MRD). No source gives a belt layout or count; our "health plus mana columns" is U.
- Farming. CONSENSUS (MRD, MRN, AL, sister doc): Den of Evil at clvl 2-5 for the skill point; MRD then goes to the Black Marsh waypoint and the Countess's area for her runes, then Catacombs 4 for Andariel; Tristram runs for clvl 4-15 need Cain rescued (AL; sister doc), Act 2 quests plus Tal Rasha's tombs 17-25 (AL), Act 3 quests then Chaos/Baal 26+ (AL). MRD/MRN: focus elite groups, not single monsters (AL: boss/unique x5, champion x2 experience, S). The repo levelplan (V, `levelplan-normal.json`, `active: false` for both classes) covers Blood Moor, Cold Plains, Caves, Stony Field, Dark Wood/Black Marsh, Tamoe, Jail, Catacombs, Forgotten cellars and Andariel and has `find_cain` only as an optional quest slice. Nothing to change here beyond the sister doc.

## 3. NECROMANCER

### 3a. Teeth into Bone Spear (the community leveling standard)

| clvl | IVN (Icy Veins) | MRN (Maxroll) | WHN (Wowhead) |
|---|---|---|---|
| 2-5 | Teeth x4, Den Teeth | Teeth 2-5, Den Teeth | Teeth to 20 points in the 1-20 phase |
| 6 | Clay Golem | Clay Golem | Clay Golem (1 point) |
| 7-10 | Teeth x4 | Teeth x4 | Teeth |
| 11 | Amplify Damage | Amplify Damage (or Teeth if you hold a +Teeth wand) | Amplify Damage 1 |
| 12 | Iron Maiden | Iron Maiden (same wand caveat) | Iron Maiden 1 |
| 13-17 | Teeth; Radament: Corpse Explosion | Teeth 13 | one Corpse Explosion point after Teeth fades |
| 18+ | Bone Spear 18-27 | Teeth until 18, Bone Spear after (respec) | Teeth dies off by 20, Bone Spear main |
| Izual x2 | Teeth x2 | not readable | not readable |
| Respec | clvl 28 (11 Bone Spear, 5 CE, 5 Bone Prison, 8 Bone Wall) | page header: respec at the Nightmare stage | Akara respec at clvl 20 |

- CONSENSUS (IVN, MRN, WHN): Teeth is the main attack from clvl 2 to 17, Bone Spear takes over at clvl 18 (its required level), Corpse Explosion gets one point first because it is Bone Spear's prerequisite (V AS-P: CE needs Teeth and clvl 6). IVN: "Teeth falls off at 18, Bone Spear takes over" and use CE once a few mobs are dead.
- CONSENSUS (IVN, MRN, WHN): Clay Golem at clvl 6 plus Iron Maiden at 12 is the Normal Act boss recipe (curse the boss, resummon the golem beside it so it reflects the melee hits). V AS-C: Iron Maiden reflects physical damage only, only vs melee, becomes weaker in Nightmare and Hell.
- DISAGREE on the respec: WHN clvl 20 (Akara), IVN clvl 28, repo comment cites "Maxroll respec at 27" (older Maxroll text; current MRN slider says Act 1 Nightmare, unread). Without a respec (our tables) Teeth stays at 14-15 points at clvl 30 (V, `build-necromancer_leveling_normal30.json`: Teeth 14, Bone Spear 9, CE 6) while the guides keep leveling Teeth to 17 then put everything into Bone Spear. After clvl 18 the sources are respec-built, so there is no source for a no-respec Bone line at 18-30 except "Bone Spear all the way" (IVN to 28, WHN after 20).
- Stats. CONSENSUS (IVN, MRN, WHN): Vitality, Strength only for gear. IVN: Vitality 2-8, Strength 9-10, Vitality 11-19, Strength 20-21 (5 each). MRN: 2-3 Energy, 4-11 Vitality, 12-13 Strength, then Vitality. WHN: some Energy 1-20, none after the respec. Same recipe as our table (2-3 Energy), V.
- Gear. SRC MRN: shop Akara for a +2/+3 Teeth wand (about 3,400 / 5,500 gold), a Bone Wand with +Bone Spear before clvl 18; the optional +1 Iron Maiden wand from Akara needs clvl 7 to shop, +10% Faster Cast rings and amulets [D2R: breakpoints are D2R, FCR in 1.14d also exists but its breakpoints differ, S], Gemmed Helm for mana (Ral or Tir in a 2-socket cap), Stealth in a 2-socket body armor, Lore later; WHN adds Ancient's Pledge (Ral Ort Tal, clvl 21) and White at clvl 35. Chipped gems rerolling wands is D2R-era (Horadric Cube recipe exists in 1.14d, U).
- Potions: Strangling Gas from clvl 6 (MRN, WHN). Mana potions are bought in bulk (MRN).

### 3b. Summoner (Raise Skeleton, Skeletal Mage, Golem)

- SRC IVSN [D2R, totals not order]: Raise Skeleton 20, Skeleton Mastery 20, one point in every prerequisite, 1 Clay Golem, 1+ Corpse Explosion, 1 Summon Resist, 1 Amplify, 1 Decrepify, optional Revive; Iron Maiden, Life Tap, Bone Armor 1 optional. IVSN: Skeleton Mages are "significantly weaker", must be replaced, damage "does not benefit from curses"; Revive is a "filler" for strong monsters. IVSN says the character is "nearly untouchable" with Enigma; Teleport via Enigma moves all minions.
- V classic numbers (AS-N): skeleton count by Raise Skeleton level: 1, 2, 3, 3, 3, 4, 4, 4, 5, 5, 5, 6, 6, 6, 7, 7, 7, 8, 8, 8 (levels 1-20; Skeletal Mage the same table). So levels 3-5 add no bodies and each extra body costs 3 points from level 5 on; Skeleton life base 21 in Normal, +8 per Mastery level; skeleton damage tiny until Mastery or Raise levels (1-2 up to level 7). AS-N text: skeletons "work great throughout Normal, especially with points in Skeleton Mastery"; by Hell they die fast. Revive is clvl 30, needs the whole golem chain and skeletal mage (V), not a Normal 1-30 skill. Fire Golem 30, Blood Golem 18, Iron Golem 24 (V).
- Mercenary (necro): SRC AS-H: the Act 2 hire's aura reaches minions. SRC WHN: "any mercenary is fine in Normal, don't spend on keeping them alive", Holy Freeze defense merc from Nightmare but frozen monsters cannot be Corpse Exploded (a real interaction, WHN). SRC IVSN: desert guards are the natural choice because auras share. `docs/classes/necromancer.md` says Defiance in Normal and Hell, Might only in Nightmare, consistent with AS-H (V). Normal offers Prayer, Defiance and Blessed Aim (V AS-H); no source ranks them for a necromancer and all three reach the minions. UNVERIFIED which is best.
- No source gives a per-clvl Summoner table for 1-30. Wowhead and Icy Veins both treat Summoner as an endgame build reached from the Bone/Teeth leveling build (IVN lists "Summoner Necromancer" under "Builds To Play at Max Level", WHN lists it). That is the main DISAGREEMENT with our own Summoner table, which levels as a summoner from clvl 2 (see section 5).

### 3c. Poison Nova and Curse leveling

- Poison Nova is clvl 30 and needs Poison Explosion 18 (needs Poison Dagger 6, Corpse Explosion 6, Teeth 1) (V AS-P). It is an endgame build in both IV and WHN, not a Normal 1-30 line; its points start at the respec. A Normal-leveling "Poison Nova" is therefore the Teeth/Bone line with the build switched at clvl 30 or later. The repo's `profiles.json` Poison Nova profile (min level 30 band, Bone Spear 18+ fallback) matches this (V).
- Curses. V AS-C: Amplify Damage clvl 1, Dim Vision 6, Weaken 6, Iron Maiden 12, Terror 12, Confuse 18, Life Tap 18, Attract 24, Decrepify 24, Lower Resist 30. Decrepify needs Amplify, Weaken and Terror (three extra points for one useful curse; its effect does not scale with points, AS-C). IVN/WHN/MRN take only Amplify and Iron Maiden before clvl 30. Amplify Damage removes physical immunity (AS-C) and only affects physical damage; Corpse Explosion is 50% physical, 50% fire (AS-C and AS-P). Corpse Explosion deals 70-120% of the corpse life with radius 2.6 yards at level 1 up to 9 at 20 (AS-P): one point is enough for the Bone line (IVSN: "one point, percent-based damage does not grow").

## 4. Where the sources agree on potions, merc and stats, one line each

| Topic | Verdict |
|---|---|
| Stat order | Vitality first; Strength for gear (about 10-25 points by clvl 13, more by 20-26); Energy only for early mana (necro 2-3 points); Dexterity none. CONSENSUS (IVD, IVN, MRD, MRN, WHN, IVSN, IVSD) |
| Skill: first point | Druid Firestorm at clvl 2; Necromancer Teeth at clvl 2; a summoner necro would put Raise Skeleton first (IVSN), but the Teeth start is what the leveling guides use |
| Quest points | Den, Radament, Izual go into the attack skill line (IVD Firestorm, IVN Teeth/CE) |
| Respec | Present in every guide (clvl 20-45); our tables have none |
| Gas potions | CONSENSUS Act 1-2 booster (MRD, MRN, WHD, WHN) |
| Merc | Act 2 desert guard in Normal for the shared aura; which aura DISAGREE (Blessed Aim WHD; Defiance, Prayer our docs/sister doc) |
| Normal XP sink | elite packs, Den, Countess runes, Andariel then Act 2 (MRD, MRN, AL) |

## 5. Compare with our data (read-only)

### 5a. Druid (`build-druid_fire_normal30.json`, `profiles.json` druid and fire)

| Item | Ours (V, JSON) | Source | Verdict |
|---|---|---|---|
| Firestorm 2-5, Boulder 6-7, Firestorm 8-11, Fissure 12+ | same | IVD, MRD CONSENSUS | SUPPORTED |
| Den point to Firestorm, Radament to Firestorm | same | IVD | SUPPORTED |
| Izual | 1 Firestorm point | IVD 2 points, AS-Q +2 | GAP: second point missing |
| Oak Sage at 16, Arctic Blast 17, Cyclone Armor 18 | 3 points, all U | no source buys them before clvl 30 (IVD at 45, MRD post-respec) | NOT SUPPORTED; costs 3 Fissure levels (16 vs 19 at clvl 30); Cyclone Armor (12) needs Arctic Blast |
| Fissure points at clvl 30 | 16 | IVD 19 (20 at 31) | LOW by 3 |
| Firestorm total at 30 | 11 | IVD 12 (4+1+4+1+2) | LOW by 1 (Izual) |
| Stats | Str 34, Vit 111, Energy 0 | IVD Str 10 + a few later; MRD Str 10 | Strength heavy: ours buys Str at 12-13 and 22-26 (about 34) to meet Staff/armor needs, U; sources stop at 10 by 13. Minor |
| Main attack | Firestorm to 11, Eruption (Fissure) 12+ | IVD, MRD | SUPPORTED |
| Merc | doc says Might/Insight | AS-H: Might is a Nightmare aura; Normal is Prayer, Defiance, Blessed Aim | doc is a Nightmare plan |
| Summoner/wolf variant | no table | WHD [D2R 2.4] | none needed unless the bot adds a wolf build |
| `profiles.json` minion caps (wolf 5, dire 3, bear 1, raven 5) | U guesses | V AS-S plateau 5, 3, 1, 5 | CORRECT as caps |

Ranked data changes, Druid (none applied):
1. Spend the second Izual point (Fissure/Firestorm): +1 of 33 points; free if Izual is done before clvl 30, dormant otherwise (V AS-Q, IVD).
2. Drop Oak Sage 16, Arctic Blast 17 and Cyclone Armor 18 and put the 3 points into Firestorm: V AS-E gives Fissure +12% fire damage per Firestorm level, so about +36% Fissure damage (three Fissure levels instead: +23%, 158 to 194 average at levels 16 to 19). Cost: the survivability the three give a bot (U); the guides buy no defensive skill before clvl 30.
3. Keep spare points in Firestorm rather than Fissure at clvl 16+: at Fissure level 16 one more Fissure level adds about 7.6% (12 flat on about 158, V AS-E table), a Firestorm level adds 12%. This is why IVD puts quest points in Firestorm; the repo already does.
4. Cut the Strength total from 34 to about 10-15 by clvl 13 (IVD, MRD) if the staff and armor allow; the freed rows go to Vitality. Low impact, U.
5. Buy Arctic Blast only if Cyclone Armor (12) is wanted; otherwise skip it (rule above, V AS-E).

### 5b. Necromancer Bone (`build-necromancer_leveling_normal30.json`, `bonespear` profile)

| Item | Ours | Source | Verdict |
|---|---|---|---|
| Energy 5 at clvl 2-3 (10 total) | yes | MRN: 2-3 Energy rows (5 each); IVN: Vitality only; WHN: some Energy | SUPPORTED by MRN, DISAGREE with IVN |
| Teeth main, Clay Golem 6, Amplify 11 | same | CONSENSUS | SUPPORTED |
| Iron Maiden at 12 | not bought (Teeth instead) | IVN, MRN, WHN CONSENSUS (recipe for Act bosses) | deliberate repo choice (profile does not cast it); NOT SUPPORTED vs sources, SME reviewed |
| Corpse Explosion first point | clvl 17 (a quest row 21: second CE) | IVN: Radament clvl 15 | OK; prerequisite for Bone Spear 18 satisfied (V) |
| Bone Spear from 18 to 27, 9 points | yes | IVN: Bone Spear 18-27 | SUPPORTED (IVN spends 10 in 18-27, ours 9 by 27 plus none at 28-30) |
| Teeth total | 14 | IVN: 16 by clvl 28 (13-17 plus Izual x2) | LOW by 2 because ours skips Iron Maiden and spends rows on Teeth anyway; small |
| Rows 28-30 to Corpse Explosion | 3 | IVN: respec at 28 to CE 5 | roughly the same end |
| Bone Prison, Bone Wall | none | WHN: all points into Bone Spear + Bone Prison from clvl 20 | GAP only if a respec exists; Bone Prison needs clvl 24 and Bone Wall (12) |
| Quest points | Den, Radament, Izual (1) | AS-Q: Izual +2 | GAP: second Izual point |
| Strength 32 | yes | IVN Str 20-21 at 5 each | SUPPORTED |

### 5c. Necromancer Summoner (`build-necromancer_summoner_normal30.json`, `summoner` profile)

| Item | Ours | Source | Verdict |
|---|---|---|---|
| Raise Skeleton 8, Skeleton Mastery 7 at 30 | yes (2, 4, 7, 9, 18, 21@izual, 25, 30; Mastery 3, 5@Den, 8, 10, 19, 22, 26) | IVSN: both to 20 in the end state; no Normal order | Final-state direction SUPPORTED; order is U |
| Raise Skeletal Mage 8 | yes, from clvl 12 | IVSN: weaker, "must constantly be replaced", curses do not apply | NOT SUPPORTED: IVSN would put those 8 points in Raise Skeleton/Mastery |
| Skeleton count by level | profile `max: 12` skeletons, 4 mages, 8 revive | V AS-N: 1,2,3,3,3,4,4,4,5,... (8 at 18-20) | profile caps are guesses; real bodies at 8 points: 4 skeletons, at 12 points: 6 |
| Raise Skeleton 4th and 5th point | clvl 9 and 18 | V AS-N: levels 3, 4, 5 all give 3 bodies; the 4th body needs the 6th point (ours: the clvl 21 row) | the 4th and 5th points add life/damage only through nothing: no body, so Mastery is the better use; the 4th body comes late |
| Clay Golem 6, Amplify 11, Bone Armor 14 | same | CONSENSUS as the Bone line | SUPPORTED |
| Corpse Explosion 5 points | yes | IVSN: 1 point (percent-based, no scaling) | NOT SUPPORTED: 4 points wasted vs 1 |
| Teeth 1 | yes | IVSN: 1 prerequisite point | SUPPORTED |
| Energy 3 at clvl 2 | yes | MRN 2-3 Energy; IVSN "nothing, a few for mana while leveling" | SUPPORTED |
| Summoner from clvl 2 | yes | WHN/IV: summoner is reached from Bone/Teeth leveling then respec | DISAGREE: both guides level a Bone character first |

Ranked data changes, Necromancer (none applied):
1. Summoner: move Corpse Explosion points 2-5 (rows 21, 24, 27, 29) to Skeleton Mastery and Raise Skeleton: IVSN and V AS-P treat CE as a one-point skill (percent damage, no scaling); four Mastery points are +32 skeleton life and +8 damage each (V AS-N), or the 6th Raise Skeleton point is one more body.
2. Summoner: swap the 8 Raise Skeletal Mage points for Skeleton Mastery and Raise Skeleton: IVSN says mages are weak and must be replaced, and curses do not boost them. Expected: skeletons 8 points -> 4 bodies up to 12 points -> 6 bodies, with more life and damage per body.
3. Summoner: spend the 4th and 5th Raise Skeleton points (clvl 9 and 18) on Mastery and buy Raise Skeleton to level 6 sooner: levels 3-5 all give 3 bodies, the 4th body needs level 6 (V AS-N).
4. Both Necromancer tables and Druid: add the second Izual point (Teeth, as IVN, or Bone Spear): 33 instead of 32 points.
5. Bone line: take Iron Maiden at 12 (MRN, WHN, IVN) only if the combat profile gains a Clay-Golem-plus-Maiden rule against Act bosses; `bonespear` has no Maiden step today (V in the JSON tags), so the SME's Teeth choice stands until that rule exists.

## 6. Open questions

1. Is the classic Den respec a one-time token (AS-Q text) or Akara's reusable per-difficulty respec in 1.14d? UNVERIFIED; matters for how much the bot's no-respec tables diverge from the guides.
2. Maxroll's Acts 2-5 per-clvl sliders were not readable through the page text; a screenshot read or the site's data file would confirm Fissure counts for clvl 14-26 and the necro respec level.
3. A classic (non-D2R) wolf druid Normal order: none found; Wowhead's is D2R 2.4. A d2d probe of the wolf and raven counts would settle the real caps.
4. Fury and Werewolf skill levels were not fetched (the Shape Shifting Arreat page): needed only if a Fury build gets a Normal table.
5. `docs/classes/druid.md` still plans Might and Insight; the Arreat aura list (Normal: Prayer, Defiance, Blessed Aim) says that is Nightmare only.
