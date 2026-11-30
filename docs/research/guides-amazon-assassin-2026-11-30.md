# Community Amazon and Assassin leveling guides, 1.14d Normal, clvl 1 to 30

> status: research, 2026-11-30, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `guides-ama-ass`. Docs only. Consumers: `internal/plandata/build-amazon_*.json`, `build-assassin_fireblast_normal30.json`, `internal/combat/classdata/profiles.json`, `docs/classes/amazon.md`, `docs/classes/assassin.md`. Sibling: `docs/research/sorc-guides-2026-11-30.md` (same method and sources). User direction 2026-11-30: D2 LoD is solved, follow community-standard answers.

Tags: SRC = one source says it (id and URL below). CONSENSUS = two or more independent sources agree. DISAGREE = they differ (both shown). UNVERIFIED = no source read, or from memory. All pages accessed 2026-11-30. Almost every modern guide is Diablo II Resurrected (D2R, marked `[D2R]`): the skill tree, skill levels and Normal quest points are shared with 1.14d; Terror Zones, Token of Absolution, D2R runeword and item changes, Faster Cast breakpoints and the 2026 ladder season notes are not used.

## 0. Sources and how each was read

| Id | Source | Ver | How read |
|---|---|---|---|
| MA1 | Maxroll, Amazon Leveling (Teo1904, updated 2026-11-13): https://maxroll.gg/d2/guides/amazon-leveling-guide | D2R | Chrome extension, `get_page_text`; the per-clvl slider shows only the clvl 2-13 act, later acts are not in the text |
| MA2 | Maxroll, Lightning Fury Amazon endgame (2026-11-13): https://maxroll.gg/d2/guides/lightning-fury-amazon-guide | D2R | same |
| MS1 | Maxroll, Assassin Leveling (2026-11-13): https://maxroll.gg/d2/guides/assassin-leveling | D2R | same; the clvl 14-38 slider is not in the text |
| IA1 | Icy Veins, Amazon Fastest Leveling (per-clvl table, updated 2026-05-22): https://www.icy-veins.com/d2/amazon-fastest-leveling-build | D2R | same |
| IS1 | Icy Veins, Assassin Fastest Leveling (per-clvl table): https://www.icy-veins.com/d2/assassin-fastest-leveling-build | D2R | same |
| MG | Maxroll, Leveling Strategies: https://maxroll.gg/d2/resources/general-leveling | D2R | same |
| MM | Maxroll, Mercenary Mechanics: https://maxroll.gg/d2/resources/mercenary | D2R | same |
| AL | Almar's Guides, Leveling: https://almarsguides.com/Computer/Games/Diablo2/Leveling/ | LoD, undated | same |
| AS1 | Arreat Summit, Amazon Strategy (Wayback of classic.battle.net/diablo2exp/classes/amazonstrat.shtml): https://web.archive.org/web/2020/http://classic.battle.net/diablo2exp/classes/amazonstrat.shtml | classic LoD | curl, HTML to text |
| AS2 | Arreat Summit, Quest Rewards (Hive Workshop mirror): https://classic.hiveworkshop.com/diablo2exp/quests/rewards.shtml | classic LoD | Chrome extension |
| REPO | `build-*.json`, `profiles.json`, `quest-points.json`, `docs/classes/*.md` in this worktree | repo | read, not run |

Not read, and why: Reddit and d2runewizard (not tried; the budget went to the pages above), PureDiablo (not tried for these classes), Fandom and Fextralife (blocked per brief). The Arreat Summit Assassin strategy page and the Quest pages for Radament and Izual are not in the Wayback (404, tried 2020 snapshot), and an Icy Veins "kicksin-build-skills" guess returned 404, so no Martial Arts / Dragon Talon source was read (section 4). No CAPTCHA or login was met. Nothing here was verified in game.

Ids in repo data: the game names Fire Blast `Fire Trauma` and Burst of Speed `Quickness` internally (REPO uses those strings); this doc uses the player names.

## 1. Quest points, respec, stat quests (all classes)

- SRC AS2 (classic): Den of Evil +1 skill point and 1 free respecialization; Radament +1 skill point and 10% price reduction; The Fallen Angel (Izual) +2 skill points; Lam Esen's Tome +5 stat points; Golden Bird +20 life.
- SRC IS1/IA1 tables: one skill point row at Den and Radament, two rows at Izual, a 5 Vitality row at Lam Esen, in every difficulty (the tables repeat them in Nightmare and Hell). REPO `quest-points.json` agrees (Den 1, Radament 1, Izual 2, Lam Esen 5; all difficulties). CONSENSUS (AS2, IS1, IA1, REPO): Den 1, Radament 1, Izual 2. The brief's "Radament +2" is not supported by any source read: DISAGREE with the brief, Radament is +1 (the 2 belongs to Izual).
- Respec: SRC AS2 says Den of Evil gives one free respec. SRC MA1/MS1 `[D2R]`: the leveling plan "used 1 out of the 3 respecs the game provides" and respecs once, around clvl 32-38, into the endgame build (MA1: recommended at 32+; IA1 table clvl 35; IS1 table clvl 35, MS1 at the start of Act 4 Nightmare if clvl 36+). The 3-respec count is D2R (Token/quest respecs per difficulty); classic 1.14d is UNVERIFIED beyond AS2's single free respec. No respec is needed to clvl 30 Normal in any of the plans.
- Quest points are spent as soon as turned in: IA1 and IS1 list them as extra rows at the quest's clvl (Radament clvl 15 for Javazon and Trapsin, Izual clvl 23 / 21), the Den point at clvl 3-5 (saved for clvl 6 by IA1).

## 2. Amazon

### 2a. Skill order, clvl 1-30

Level requirements (SRC IA1 table; the skill clvl requirements below are U from memory unless marked): Fire Arrow 1, Magic Arrow 1, Poison Javelin 6, Power Strike 6, Multiple Shot 6 (REPO bow note: req 6), Exploding Arrow 12, Lightning Bolt 12 (REPO javelin note), Charged Strike 18 and Plague Javelin 24 and Lightning Fury 30 (IA1 buys them at those clvl, matching U requirements), Strafe 22 (U), Valkyrie 30 (U, REPO `docs/classes/amazon.md`).

| clvl | MA1 (Maxroll, bow + javelin swap) | IA1 (Icy Veins, javelin) |
|---|---|---|
| 2-5 | Fire Arrow x4 | clvl 2 Jab 1; 3-5 saved for clvl 6 |
| Den point | Magic Arrow 1 | saved for clvl 6 |
| 6-10 | Poison Javelin x5 | Power Strike and Poison Javelin (6-9 both), Poison Javelin 10+ |
| 11 | Multiple Shot 1 | Poison Javelin |
| 12-13 | Exploding Arrow x2 | Poison Javelin |
| 14-17 | (page text ends at 13) Exploding Arrow "until you respec" | Poison Javelin; Radament point (clvl 15): Lightning Bolt 1 |
| 18-28 | Exploding Arrow | Charged Strike from 18 (11 points); Izual (2): Power Strike x2 at 23 |
| 29-30 | Exploding Arrow | clvl 29 Plague Javelin 1, clvl 30 Lightning Fury 1 |
| 31-34 | Exploding Arrow to ~31 then Fire Arrow 32-38 (via `docs/classes/amazon.md`, not in the fetched text) | Lightning Fury x5 |
| 35 / 38 | respec 32+: MA1 summary says Lightning Fury and Charged Strike respec "recommended at Level 32+" | respec at 35: Lightning Fury 6, Pierce 4, Lightning Strike 4, Charged Strike 18 |

- SRC MA1 summary: "Use Javelins and Poison Javelin until Level 12. Use Exploding Arrow until you respec." Skill plan to clvl 13: Fire Arrow 2-5, Den Magic Arrow, Poison Javelin 6-10, Multiple Shot 11, Exploding Arrow 12-13. Weapon swap: bow for Exploding Arrow in the main hand, javelins in the swap for Poison Javelin ("from your secondary Weapon Swap", MA1).
- SRC IA1: javelin only, no bow: "Poison Javelin is the main skill for damage and kiting"; Charged Strike from clvl 18 is "a massive damage boost that will remain strong"; Lightning Fury respec around clvl 35.
- DISAGREE (MA1 vs IA1): bow-first with a weapon swap (MA1) versus javelin-only (IA1). Both start by throwing the starting javelin until clvl 6 (MA1: "keep using Throw ... until you hit Level 6. Yes... This is painful"). CONSENSUS: Poison Javelin is the clvl 6-12 attack skill; CONSENSUS: the first 5 level points go to Vitality in both tables.
- Multishot / Strafe bowazon (the brief's second line): SRC AS1 (classic): "Long term, most Bowazons focus in either Strafe (10-20) or Multishot (6-10)", Guided Arrow 1, Critical Strike 3-6, Pierce 3-14, Valkyrie 1-20, Dodge/Avoid 1-3, Evade 1. No per-clvl table exists for it in the sources read (MA1/IA1 only link to the endgame guides); an endgame Strafe guide exists on Maxroll (named in the MA1 related list) but was not read. UNVERIFIED which clvl a Multishot/Strafe build leaves Exploding Arrow.
- Fire Arrow leveling (brief): SRC MA1 spends Fire Arrow 2-5 (4 points) and nothing after Poison Javelin starts; Exploding Arrow replaces it at clvl 12 (needs Fire Arrow and Multiple Shot per REPO bow note). No source keeps Fire Arrow as a main attack past clvl 12.
- Lightning Fury (Javazon endgame, MA2): Lightning Fury first, then Charged Strike, Lightning Strike, Power Strike, Lightning Bolt; 1 point each in Jab, Pierce, Dodge, Avoid, Evade, Slow Missiles, Decoy, Valkyrie. Assumes clvl 75 first. For clvl 30 Normal this is out of range (Lightning Fury needs clvl 30 and a respec).

### 2b. Stat points

- CONSENSUS (MA1, IA1): Vitality for clvl 2-11 (MA1: all into Vitality 2-11; IA1: Vitality except 5 Dexterity at clvl 2 and 5 Strength at 9).
- SRC MA1: clvl 12 is 3 Dexterity and 2 Strength; clvl 13 all Strength (wear a Hunter's Bow / armor). SRC IA1: Strength at clvl 20 and 21 (5 each), Lam Esen's 5 Vitality, otherwise Vitality all the way (to clvl 75 except the respec).
- SRC AS1 (classic): bow damage scales with Dexterity (Weapon damage times (Dex+100)/100), throw/melee with Strength; "Typically you will not want to raise Energy, but will instead want to use items that steal % Mana"; once Strength and Vitality are done "dump more points into Dexterity". A bowazon wants Strength about 95-125 at endgame, not at clvl 30.
- CONSENSUS (AS1, MA1, IA1): no Energy. No source read has a bow table that adds Energy at clvl 14-16 (see section 5, change B1).

### 2c. Attack skill by clvl (what each source fires)

| clvl | MA1 | IA1 |
|---|---|---|
| 1-5 | Throw (javelin) | Throw (javelin), Jab optional |
| 6-11 | Poison Javelin (swap) | Poison Javelin, Power Strike filler |
| 12-17 | Exploding Arrow with a Ruby-socketed Hunter's Bow (Poison Javelin in the swap to end of Act 1) | Poison Javelin |
| 18-29 | Exploding Arrow | Charged Strike |
| 30+ | until respec | Lightning Fury |

- SRC MA1 gear: "Hunter's Bow" because of attack speed, filled with the best Ruby you have at clvl 12 (Chipped Ruby, upgrade with Gem Shrines) because fire damage increases Exploding Arrow's explosion; mana cost of Exploding Arrow is "massive", pack potions and equip a Tir-socketed (mana per kill) cap.
- Javelin-in-melee skills: Power Strike and Charged Strike are melee skills (REPO `skills.json` kind `melee`, range 7); REPO `docs/classes/amazon.md` notes "Charged Strike is melee, needs melee positioning" for the bot. UNVERIFIED whether Charged Strike consumes javelin quantity in 1.14d: MA2 advises spare javelins in the cube and swapping when "Quantity is depleted", REPO notes javelins are limited stacks.

### 2d. Respec, mercenary, potions and belt

- Respec: see section 1. Neither plan respecs before clvl 30.
- Mercenary. SRC MM `[D2R]` Act 2 Desert Mercenary: "The Act 2 Desert Mercenary is the most frequently used one"; Normal has only Prayer, Defiance and Blessed Aim, Nightmare/Hell add Thorns, Holy Freeze and Might; main attack is jab. SRC MA2 `[D2R]` endgame: Act 2 Might with an Insight polearm for mana. Act 1 Rogue Scout (Kashya) is a bow merc (cold or fire arrow, Inner Sight) free at Quest 2 or hireable at clvl 8; Act 5 Barbarian; Act 3 Ironwolf is not offered until Act 3. Normal-difficulty pick for an Amazon: none of MA1/IA1 names one. UNVERIFIED which of Defiance/Prayer the community prefers for an Amazon in Normal (the sibling doc's Arreat A3 and forum snippets favored an Act 2 Defiance/Prayer merc for casters, not re-read here). Hiring a new merc deletes the old merc's items (SRC MM): take his gear off first.
- Potions. SRC MA1: after the Den, sell loot to Charsi, buy Javelin stacks, Life and Stamina potions from Akara, Tome of Town Portal and Tome of Identify. No mana-potion count or belt layout in any source; REPO `potions-belt.json` policy applies. UNVERIFIED belt: all sources are silent.
- Gear while leveling. SRC MA1 checklist: 2-socket studded leather for Stealth (Tal + Eth), two 2-socket helmets (Ral/Tir into one, the second for Lore later), a Hunter's Bow (shop at Charsi or drop), Chipped Rubies, 1 Tal and 1 Eth from the Countess; a Gnarled Staff of Teleportation before clvl 24 and a Wand of Lower Resistance before clvl 36 (SRC MA1 summary). Runewords only work in non-magic bases (MA1 warning). SRC MA1 keeps Chipped Gems plus an Ort rune in the stash to recharge charge items in the cube. D2R-only: the cube recipe wording and some runeword states; Stealth, Lore, Leaf exist in 1.14d (U).
- Javelin/bow/charm needs: javelins: spare stacks, and the Maiden Javelin strength/dex (REPO `build-amazon_javelin_normal30.json` note: str 33 / dex 47, V weapons.txt) means plain Javelin/Pilum stacks at clvl 30; bow: Hunter's Bow needs 28 Dexterity (REPO, V weapons.txt). Charms: the sources read mention none for clvl 1-30.

### 2e. Where to level (Normal) and when to move on

| clvl | Source | Area |
|---|---|---|
| 1-4 | CONSENSUS (AL, MG, MA1) | Den of Evil (AL: Quest 1 and Quest 3) |
| 4/5-15 | CONSENSUS (AL, MG) | Tristram runs (Cain rescued, MG: Stony Field Cairn Stones) |
| 6-13 | SRC MA1 | Black Marsh waypoint, Forgotten Tower: farm the Countess for Tal, Eth, Ral, Tir; check Charsi for 2-socket armor and helmets each run |
| 13+ | SRC MA1 | Catacombs level 4, Andariel (MG: Act 1 Quest 6, clvl 15-17) |
| 17-25 | CONSENSUS (AL, MG) | Act 2 quests then Tal Rasha's tombs (AL 17-25, MG 13-20 for parties) |
| 25-26 | SRC AL | Act 3: Golden Bird, Lam Esen's Tome, "Flayer Jungle is a decent spot" |
| 26-40 | CONSENSUS (AL, MG) | Chaos Sanctuary / Baal runs (multiplayer wave runs; MG: one Sorceress teleports) |
| 20+ | SRC AS2 | Act 5 Rite of Passage gives one full level, only at clvl >= 20 in Normal |

- Move to Nightmare: SRC MG (party advice) "You can leave for Nightmare a lot earlier than Level 40"; SRC AL: "run to each Waypoint" in Nightmare. MA1's plan finishes Act 5 Normal near clvl 26 and runs Acts 1-3 Nightmare to clvl 38. For a solo bot, clvl 30 on the way out of Normal is consistent (MA1: Act 2-5 Normal up to clvl 26). All pages are D2R or undated; only AS2 and AS1 are classic.
- SRC AL: Boss and Unique monsters and their minions give 500% experience, Champions 200%: kill elite groups, skip singles (also MA1: "Elite Groups are your primary focus"). This is the bot's best XP-per-risk lever (UNVERIFIED that the bot's route picks elites).

## 3. Assassin (Fire Blast and Wake of Fire, then traps)

### 3a. Skill order, clvl 1-30

| clvl | MS1 (Maxroll) | IS1 (Icy Veins) |
|---|---|---|
| 2-4 | Fire Blast x3 | Fire Blast x3 |
| Den point | Claw Mastery | Fire Blast |
| 5 | Fire Blast | Claw Mastery |
| 6-7 | Burst of Speed x2 | Burst of Speed x2 |
| 8 | Fire Blast | Burst of Speed |
| 9-11 | Burst of Speed x3 | Burst of Speed (9-10), Fire Blast 11 |
| 12-31 | Wake of Fire from 12 ("primarily use Wake of Fire") | Wake of Fire 12-31, Radament and Izual points (Fire Blast) |
| 32-34 | Fire Blast (via REPO doc, not in fetched text) | Fire Blast x3 |
| 35-38 | respec: Lightning Sentry 12-15, Death Sentry 6-9, Charged Bolt Sentry 10 (REPO doc) | respec at 35: Mind Blast, Burst of Speed 5 to Vitality, Death Sentry 6, Lightning Sentry 12, Charged Bolt Sentry 10 |

- CONSENSUS (MS1, IS1): Fire Blast 2-5 (with the Den point), Claw Mastery (prerequisite of Burst of Speed, U) at clvl 5, Burst of Speed 5 points by clvl 11, Wake of Fire from clvl 12 to 31, respec to Lightning Sentry plus Death Sentry plus Charged Bolt Sentry in the clvl 35-38 window. Wake of Fire is "set and forget", put down 2 traps and Fire Blast single targets and Act bosses (MS1). Fire Blast is clvl 1, Wake of Fire clvl 12 (U, matches both tables).
- SRC IS1: "having points in Burst of Speed not only increases your run/walk speed but also how fast you can lay traps". SRC MS1: "Buff yourself with Burst of Speed at Level 6 and keep it up at all times". Fade and Burst of Speed are mutually exclusive (REPO doc).
- Kicksin (brief, Martial Arts / Dragon Talon): SRC IS1 only names "Dragon Talon Assassin (Kicksin)" as a max-level build. No leveling table was read; UNVERIFIED which clvl Dragon Talon (U: clvl 12 via Dragon Claw prerequisites) or Tiger Strike become usable. REPO rejects martial arts for the bot (`docs/classes/assassin.md`: two-step charge timing). Not evaluated.
- Trapsin (Lightning Sentry plus Fire Blast, brief): this is the clvl 35+ respec target above; it needs the respec and is outside clvl 30 Normal. MS1 summary: respec "at the start of Act 4 Nightmare if you're at least Level 36".

### 3b. Stat points

- SRC MS1: clvl 2-3 all Energy, 4-10 Vitality, 11 Strength, 12-13 Vitality. SRC IS1: Vitality only, with Strength at clvl 9, 20 and 21 (5 each), Lam Esen's 5 Vitality, 25 Strength at the clvl 35 respec. DISAGREE on Energy: MS1 buys 10 Energy at clvl 2-3, IS1 none; both agree on Vitality after. REPO matches MS1 exactly through clvl 11.

### 3c. Attack skill by clvl

SRC MS1/IS1: Fire Blast at clvl 2-11, Wake of Fire traps from 12 with Fire Blast for bosses; at clvl 6 Strangling Gas Potions (thrown) on elite groups from the weapon swap, "You don't need Strangling Gas Potion anymore" once Wake of Fire is up (MS1). Equip a Dagger from Charsi after the Den (MS1). Aim Fire Blast at the middle of a pack (area effect, MS1).

### 3d. Respec, merc, potions, belt, gear

- Respec: section 1; MS1 and IS1 both respec once at clvl 35-38, none earlier.
- Mercenary: SRC MM Normal Act 2 Desert Mercenary has Prayer, Defiance, Blessed Aim; no assassin-specific Normal advice in MS1/IS1. REPO `docs/classes/assassin.md` (from the Maxroll Lightning Sentry guide, not re-read): hire after Act 4, Act 2 Holy Freeze Infinity polearm for Hell. UNVERIFIED Normal choice.
- Potions. SRC MS1: buy Life, Mana and Stamina potions, Tome of Town Portal and Identify. Trap assassins have low mana need once Teleport costs 1 (REPO doc); early Wake of Fire mana is UNVERIFIED. Belt: no source.
- Gear: SRC MS1: Short Staff (shop at Akara after the Den) for Leaf (Tir + Ral) later, 2-socket armor for Stealth, two 2-socket helmets (Ral/Tir into one, Lore Ort + Sol into the other), 1 Tal, 1 Eth, 1 Tir, 1 Ral from the Countess in Normal; Gnarled Staff of Teleportation between clvl 20 and 24, Wand of Lower Resistance at clvl 31-35; Lore and Spirit from Nightmare Countess. Claws are not required (REPO).
- Where to level: same table as 2e. MS1: Countess runes at about clvl 8-13, Catacombs 4 and Andariel next; MS1 plan to clvl 26 is "Act 2 - Act 5 Normal". REPO doc: Wake of Fire "struggles in narrow corridors" (Maggot Lair, Arcane Sanctuary).

## 4. Disagreements and gaps that matter

| Topic | MA1 / MS1 | IA1 / IS1 | Note |
|---|---|---|---|
| Amazon weapon | bow + javelin swap | javelins only | bot has no weapon swap (REPO) |
| Amazon clvl 18+ main skill | Exploding Arrow | Charged Strike | melee vs ranged |
| Assassin Energy | 10 pts at clvl 2-3 | none | REPO follows MS1 |
| Assassin Den point | Claw Mastery | Fire Blast (then Claw Mastery at 5) | same total |
| Respec timing | Amazon 32+, Assassin 36-38 | 35 | D2R plan, no respec needed to 30 |

Gaps: no classic-only Amazon or Assassin leveling table; Reddit, PureDiablo and Fextralife were not read; Dragon Talon leveling UNVERIFIED; belt and mana-potion counts UNVERIFIED for both classes.

## 5. Compare with our data (read-only)

REPO data read: `build-amazon_javelin_normal30.json`, `build-amazon_bow_normal30.json`, `build-assassin_fireblast_normal30.json`, `profiles.json` (amazon x3 profiles, assassin x1).

| Our value | Source value | Verdict |
|---|---|---|
| Javelin: rows 2-5 empty, 5 Poison Javelin at clvl 6 (Den point folded in), +1 each 7-13 | IA1: saved to 6, Power Strike and Poison Javelin 6-9, Poison Javelin to 17 | SUPPORTED to clvl 13 (same Poison Javelin line) |
| Javelin: Lightning Bolt 14-30 (about 17 points), 1 Lightning Bolt via hotkey F2, no Power Strike or Charged Strike | IA1: Poison Javelin to 17, Charged Strike 18-28 (about 11 points), Lightning Bolt 1 (Radament) | NOT SUPPORTED: no source maxes Lightning Bolt; Lightning Fury plans list it last |
| Javelin stats: Vit, then 3 Str 2 Dex at 12-16, Vit to 30 | IA1: Vit, 5 Str at 9, 20, 21 | SUPPORTED (Vitality first); Strength timing differs |
| Bow: Magic Arrow 1 (clvl 2), Fire Arrow 3-11, Multiple Shot at 7, Exploding Arrow 12-30 | MA1: Fire Arrow 2-5, Magic Arrow (Den), Multiple Shot 11, Exploding Arrow 12+ | SUPPORTED (REPO documents the Poison Javelin to Fire Arrow adaptation) |
| Bow stats: Vit 2-11, 2 Str 3 Dex at 12, 5 Str at 13 | MA1: Vit 2-11, 3 Dex 2 Str at 12, Str at 13 | SUPPORTED |
| Bow stats: 15 Energy at clvl 14-16, Vit 17-30 | MA1 fetched text ends at 13; AS1: no Energy; IA1: no Energy | NOT SUPPORTED by any source read (the REPO tag attributes 14-16 Energy to Maxroll, not found in the fetched text) |
| Bow: no Dexterity beyond +3 | AS1: Dex is the bow damage stat | PARTLY: classic formula favors Dex, clvl 30 amount UNVERIFIED |
| Amazon profile: javelin hotkeys Poison Javelin F1, Lightning Bolt F2 from 14; default and multishot profiles Valkyrie buff | IA1: Valkyrie at clvl 45-50; MA2 endgame has 1 point; AS1 Valkyrie 1-20 | Valkyrie buff cannot fire before a point exists; table buys none (NOT SUPPORTED to rely on it at clvl 30) |
| Assassin: Fire Blast 2-5, Claw Mastery from Den, 1 Burst of Speed at 6, Fire Blast 7-11, Wake of Fire 12-30 (Radament, Izual on Wake), Fire Blast at 30 | MS1/IS1: Burst of Speed 5 points by clvl 11, Fire Blast about 5 points by 11, Wake of Fire 12-31 | PARTLY: Wake, Claw Mastery, stats through 11 SUPPORTED; Burst of Speed 1 vs 5 differs |
| Assassin stats: Energy 2-3, Vit 4-10, Str 5 at 11, Str 18 over 22-25 | MS1: Energy 2-3, Vit 4-10, Str 11; IS1: Str 9, 20, 21 | SUPPORTED (REPO matches MS1) |
| Assassin: no respec, no Strangling Gas, no Dagger | MS1/IS1: respec at 35+, Strangling Gas at clvl 6-11, Dagger | SUPPORTED for clvl 30 (no respec needed); the Gas and Dagger items are not planned |

### Ranked changes, Amazon (not applied)

1. A1: swap Lightning Bolt 14-30 for Poison Javelin to clvl 17, Power Strike 1 plus Charged Strike from 18 as the main attack (IA1). Expected effect: the main attack becomes the community-standard clvl 18-30 skill and Lightning Bolt's mana drain goes away. Cost: Charged Strike is melee (range 7), needs melee positioning and an Amazon melee path the profile does not have; risk is higher damage taken.
2. A2 (bow): replace the 15 Energy at clvl 14-16 with Vitality (AS1, MA1, IA1 agree on no Energy). Expected effect: about 45 more life and 22 fewer mana by clvl 16 (class point values U: 3 life and 1.5 mana per point). Cost: Exploding Arrow mana is "massive" (MA1), so mana potions or a Tir cap must replace it.
3. A3 (bow): put part of the clvl 17-30 Vitality points into Dexterity (AS1 formula: bow damage times (Dex+100)/100). Expected effect: roughly +1% bow damage per point (arithmetic from the formula). Cost: Vitality loses the same points; no source gives a clvl 30 split, so the amount is UNVERIFIED.
4. A4 (gear data, not plan): buy a Hunter's Bow with 2 Chipped Rubies at clvl 12 (MA1), plus a Tir Rune cap (MA1). Expected effect: more Exploding Arrow damage and mana per kill.
5. A5: move the Radament point to Lightning Bolt 1 only if Charged Strike is adopted (A1 prerequisite chain, IA1 buys it at Radament; U whether it is a hard prerequisite).

### Ranked changes, Assassin (not applied)

1. S1: Burst of Speed to 5 points by clvl 11 (MS1 and IS1 consensus), replacing 4 of the Fire Blast points at 7-11. Expected effect: faster run and trap casting (IS1) and the plan matches the table the data cites. Cost: Fire Blast level is lower at clvl 7-11 when it is the only attack.
2. S2: spend the clvl 30 point on Wake of Fire instead of Fire Blast, or keep Fire Blast for Fire-immune packs; MS1/IS1 keep Wake to 31 and Fire Blast 32-34 (D2R plan). Expected effect: small; only matters at clvl 30.
3. S3: add Strangling Gas Potions (weapon swap, MS1) for elite groups at clvl 6-11 and a Dagger from Charsi. Expected effect: faster elite kills before Wake of Fire. Cost: bot needs a throw-potion action.
4. S4: Gnarled Staff of Teleportation at clvl 20-24 and a Wand of Lower Resistance at 31-35 (MS1); the first is useful for Normal Act 2 and 3 travel. Expected effect: shorter routes. Cost: gold and charge handling.
5. S5: make the respec decision explicit (`respec.enabled: false` now); MS1 and IS1 both respec at 35-38, which is outside clvl 30, so no change is needed within this window.

## 6. Open questions

- Which Normal merc aura (Prayer or Defiance) does the community pick for Amazon and Assassin? No page read says.
- Does Charged Strike use javelin quantity or only durability in 1.14d? Needed before A1.
- Is the Energy 14-16 row in `build-amazon_bow_normal30.json` from a Maxroll page not in the fetched text? The REPO tag says Maxroll; the page read here lists no Energy.
- Does the leveler give the second Izual point to the next row? REPO test `questtables_test.go` expects Izual 2, so it likely does (not checked here).
- Not read: Reddit, PureDiablo, Fextralife, any classic-only table; Kicksin leveling.
