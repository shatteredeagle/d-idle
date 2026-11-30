# Community-standard Normal leveling, class-independent (clvl 1 to about 30)

Author: Claude (research agent, internal run), 2026-11-30. Docs only: no data changed.
Target: classic LoD 1.14d, offline single player. D2R-only facts are flagged **[D2R]**.

Tags: **SRC** one source I read (URL), **CONSENSUS** two or more independent sources, **DISAGREE** sources differ, **UNVERIFIED** memory or no source found. All pages accessed 2026-11-30 (page text read in the browser or by fetch). A tag on a number means that source printed it; nothing was measured live.

Sources (short names used below):
- MXL-LV = https://maxroll.gg/d2/resources/general-leveling (D2R guide, updated Feb 2026; party-oriented)
- MXL-ST = https://maxroll.gg/d2/resources/full-story-progression **[D2R]** (quest rewards, Feb 2026)
- MXL-MC = https://maxroll.gg/d2/resources/mercenary **[D2R]**
- MXL-SO = https://maxroll.gg/d2/guides/sorceress-leveling **[D2R]** (Season 16; the Act 1 to Act 5 Normal text is class-light)
- ARR-RW = Arreat Summit quest rewards, classic mirror https://classic.hiveworkshop.com/diablo2exp/quests/rewards.shtml (the 1.1x official strategy site)
- ARR-A1 = https://classic.hiveworkshop.com/diablo2exp/quests/act1.shtml
- ALM = https://almarsguides.com/Computer/Games/Diablo2/Leveling/ (classic-era route table)
- DBY = https://www.diablobytes.com/d2-resurrected/guides/leveling-guide/ **[D2R]** (states "verified pre-3.3", old)
- PD-Q = https://www.purediablo.com/?p=7009 (area levels, mandatory vs optional quests)
- PD-M = https://www.purediablo.com/?p=1133 (merc guide written for 1.10, 2005)
- AB-XP = https://www.theamazonbasin.com/wiki/index.php/Experience (level-difference table; version not stated)
- BLZ = https://us.forums.blizzard.com/en/d2r/t/learning-the-game-diablo-2-and-how-to-level-a-character-properly/165312 (forum post, thin, S)
- KOL = kolbot sample config https://raw.githubusercontent.com/kolton/d2bot-with-kolbot/master/d2bs/kolbot/libs/config/Sorceress.js (community bot defaults)
- D2RW = https://d2runewizard.com/runewords/low-level-runewords and https://blizzpro.com/2021/11/10/diablo-ii-resurrected-low-level-runewords-perfect-leveling (runeword lists)
- Our own prior SME notes are cited by path (docs/sme/...); they were not re-fetched.

Not reachable or empty this run: Fextralife, Fandom (blocked), Diablo Wiki respec page and Potions page (403), Maxroll `/getting-started/leveling-guide` (404; the real page is general-leveling). No web source I could read gave per-clvl flee rules, potion counts or gold per hour; those sections lean on kolbot defaults and our own soak logs and say so.

## 1. Normal leveling route

### 1.1 What the sources print

| clvl | Maxroll party route (MXL-LV) | Almar classic route (ALM) | DiabloBytes (DBY) |
|---|---|---|---|
| 1 to 5 | Den of Evil first (full party reaches 3 to 5) | Den (Q1) then Search for Cain (Q3), clvl 1 to 4 | Tristram from the start |
| 5 to 15 | Tristram run (Cairn Stones, kill the champion pack and the unique pack, Cain must be rescued) or Countess run (Black Marsh WP, Countess keep floors with at least one elite pack each, runes) | repeat Tristram, 4 to 15 | Tristram, 1 to 15, "kill everything including Griswold", about 30 min |
| 13 to 20 | Tal Rasha's Tombs (7 tombs from the Canyon of the Magi WP) | Andariel at 15 to 17, then Act 2 quests 17 to 25 plus tomb runs | tombs 15 to 20 |
| 20 to 25 | tombs to about 23.5, or Travincal, or Cow level | tombs to 25 | cows 20 to 24, Ancients at exactly 24 |
| 25 to 40 | Baal runs (waves give XP from 25) | Chaos Sanctuary to about 35, then Act 5; or Baal runs | Baal runs |

Tags: the table is SRC per column. CONSENSUS (3 of 3): Den of Evil is the first objective (it is the standard first quest and gives a skill point); Tristram is the standard clvl 5 to about 15 field in Act 1; Tal Rasha's tombs are the standard Act 2 XP field (13 or 15 up to about 20 to 25). All three assume parties or Cain rescued, and none gives a solo-with-no-gear safety review; in offline single player the party multipliers do not apply (see 1.4).

Single-player note: MXL-LV says that in single player the `/players` command raises monster life/damage and XP. **[D2R text; the command exists in 1.14d too, U]**. We keep players at 1 (bot rule unchanged); the report does not recommend changing it.

### 1.2 Area levels for Normal (PD-Q, SRC; our `progression-normal.json` header quotes the same numbers)
Blood Moor and Den 1; Cold Plains and Cave 2; Burial Grounds, Crypt, Mausoleum 3; Stony Field and Underground Passage 4; Dark Wood 5; Tristram 6; Black Marsh 6; Hole 5; Cellar levels 7; Tamoe Highland 8; Pit 7; Monastery Gate 8; Outer Cloister 9; Barracks 9; Jail 10; Inner Cloister 10; Cathedral 11; Catacombs 11 to 12. Act 2: Halls of the Dead 12 to 13; Sewers 13 to 14; Harem and Palace Cellar 13; Claw Viper Temple and Arcane 14; Rocky Waste 14; Dry Hills 15; Far Oasis 16; Canyon of the Magi 16; Tal Rasha's Tomb 17; Lost City and Ancient Tunnels 17; Maggot Lair 17; Valley of Snakes 18. Act 3: Spider Forest 21; Flayer Jungle 22; Bazaar 22; Upper Kurast 23; Sewers 23 to 24; Causeway, Travincal 24; Durance 25. Act 4: Steppes and Plains of Despair 26; River of Flame 27; Chaos Sanctuary 28. Act 5: Foothills 24; Highlands 25; Plateau 26; Tundra 27; Crystalline Passage, Glacial Trail, Ancients' Way 29. Cow Level 28. Area level is the level monsters spawn at before superunique and champion bumps (U for the bump size in 1.14d).

Reading rule from PD-Q (SRC): fights are most balanced within about 5 levels of the monster. AB-XP (SRC, version not stated) gives the exact XP multiplier for clvl below 25: 100% from 5 above to 5 below the monster, 87.9% at monster +6, 68.0% at +7, 35.9% at +8, 14.8% at +9, and below the monster by 6, 7, 8, 9 levels 80.9%, 62.1%, 43.0%, 23.8%, then 5.1% beyond. So a clvl 20 hero in Dry Hills (15) gets full XP, in Far Oasis (16) full, in Catacombs (11 to 12) from clvl 17 to 18 starts losing (about 80% at 6 below).

### 1.3 The standard Normal route, with entry and leave levels

Tag for every row: **CONSENSUS** unless it says otherwise; "ours" means `internal/plandata/progression-normal.json`.
- Blood Moor 1 to 3 or 4, then Den of Evil. Both ours (enter 1, Den quest) and ARR-A1 agree. The Den kills all monsters for Akara's reward: +1 skill point and the free respec (ARR-RW, SRC; MXL-ST, SRC).
- Cold Plains and Burial Grounds: Blood Raven is the Rogue quest (ARR-A1). Her quest reward is a free Rogue merc only if you have none (docs/sme/mercenary.md V from Amazon Basin; MXL-MC says Kashya gifts one after quest 2).
- Stony Field, Underground Passage, Dark Wood (Inifuss bark), Cairn Stones, Tristram: ARR-A1 SRC. Tristram is the XP field for about clvl 6 to 15 (CONSENSUS, section 1.1).
- Black Marsh, the Countess keep: Countess for Tal and Eth (Stealth) and low runes (MXL-SO SRC: "farm The Countess ... for the key Runewords"; D2RW SRC: Countess drops El to Ral range). Both Maxroll sources run the Countess keep before Andariel, at roughly clvl 12 to 15 (MXL-LV puts Countess keep runs in the clvl 5 to 15 band). Ours: tower floor 14 with merc, 15 without.
- Jail, Barracks (Tools of the Trade, Smith; Malus quest requires clvl 8, MXL-ST SRC), Cathedral, Catacombs 2 to 4, Andariel. Almar: Andariel at clvl 15 to 17 (SRC). Blizzard forum author: clvl 12 minimum before finishing Act 1 (BLZ, S). Ours: floor 10 to 11, recommended 13 to 14 (`internal/plandata/boss_levels.go`).
- Act 2: arrive Lut Gholein, hire the Desert Mercenary (section 3), Radament (Sewers level 3, Book of Skill, +1 skill point, cheaper vendors in Act 2: ARR-RW and MXL-ST say +1, the brief's "+2" is wrong), Cube in Halls of the Dead, Viper Amulet at Claw Viper Temple, Staff at Maggot Lair, Arcane Sanctuary and Summoner, then tombs for XP, Duriel. Mandatory path is Cube, Staff, Amulet, Summoner journal, Tal Rasha's tomb and Duriel (PD-Q SRC); Radament is optional but standard.
- Act 3: Spider Cavern (Eye), Flayer Dungeon (Heart), Kurast Sewers (Brain), first Council member (Flail), Travincal, Durance, Mephisto (PD-Q SRC). Optional but standard: Golden Bird (Jade Figurine from a random elite group, Alkor's Potion of Life +20 life, ARR-RW and MXL-ST SRC), Lam Esen's Tome (+5 stat points; Ruined Temple in Kurast Bazaar, ARR-RW and MXL-ST SRC).
- Act 4: Izual (Plains of Despair, +2 skill points from Tyrael, MXL-ST SRC), Hellforge (4 gems plus a rune El to Sol in Normal, MXL-ST; ARR-RW says El to Amn, DISAGREE on the cap, so treat the cap as U), Diablo.
- Quest rewards, summary: skill points Den +1, Radament +1, Izual +2 (4 per difficulty, 12 in all: MXL-ST SRC); stat points Lam Esen +5; life Golden Bird +20; all-resist +10 from Anya's scroll via Malah in Act 5 (ARR-RW lists it with no difficulty limit, MXL-ST says all difficulties, CONSENSUS; the brief's "Hell only" is not supported). Rewards are once per difficulty. Free respec: Den of Evil, once per difficulty (ARR-RW, MXL-ST, MXL-SO "3 respecs the game provides"; CONSENSUS).
- Rite of Passage (Act 5 Ancients) gives exactly one level in Normal if clvl is at least 20, best at 24 or so: fixed 1,400,000 XP, one level at most (ARR-RW SRC). DBY, ALM and BLZ agree it is done around clvl 24 (CONSENSUS) but our plan has no Act 5 stop before clvl 38 at Arreat Summit.

Expected clvl on reaching bosses (what sources print, SRC each): Andariel 15 to 17 (ALM), at least 12 (BLZ, S); Duriel: no source states a number; clvl about 24 on finishing Act 3 and 24 at the Ancients (BLZ, DBY); Mephisto: about 24 (BLZ). Duriel and Mephisto levels are therefore only CONSENSUS for "about 24" and UNVERIFIED as a gate.

### 1.4 What guides call efficient
- Elite groups (champion and unique packs) are the XP source; skip single monsters (MXL-SO SRC). Unique and minion 5x, champion 3x XP (AB-XP SRC; ALM says "bosses and uniques 500%, champions 200%", DISAGREE on champions 3x vs 2x; classic table value U).
- Player count multiplies XP only with extra players (1.5x at 2, up to 4.5x at 8; AB-XP): offline solo is 1x, so every party-route number in MXL-LV and DBY is 2 to 4 times faster than a solo hero can match (ALM itself notes an untwinked character is unlikely to follow its fastest route).
- No XP loss on death in Normal (5% Nightmare, 10% Hell: AB-XP SRC, version not stated; U for 1.14d). Death costs gold (revive), a corpse run and time, not levels.

## 2. Potion economy

Honest status: no community page I could read gives counts. Evidence is thin; what exists:
- Belt: starting belt has 4 slots; Sash and Light Belt 8, Belt 12 (Heavy and Plated 12 or 16 in our table U); rows stack. Shift-right-click in a shop fills empty belt slots (S, search snippet of diablowiki, page itself returned 403).
- Maxroll Sorceress guide, Den to Andariel (MXL-SO SRC, **[D2R]**): after the Den sell loot, buy life, "lots of" mana and stamina potions from Akara; get a Tome of Town Portal and a Tome of Identify when gold allows; use Strangling Gas potions from the weapon swap against tanky elite packs. No count.
- KOL defaults (community bot, SRC): drink life at 75%, rejuvenation at 40%, mana at 30%, chicken at 30%, belt columns life, mana, rejuvenation, rejuvenation, go to town when a column has fewer than 3 potions (MinColumn 3 3 0 0). Its leveling advice: none.
- Boss kits: Antidote potions for Andariel's poison (PD-Q SRC, "Antidotes help"), Thawing potions before Duriel (BLZ S). Our docs already say the bot does not shop these (docs/sme/potion-policy.md, V grep).
- Gold per hour: no web source gives a number (UNVERIFIED). Our own logs: income 430 to 1,270 gold/h at clvl 5 to 12, 80 to 85% from selling items, piles 15 to 20%, shop spends all of it, potions 16 to 25 per hour (docs/goldfloor.md V, our soak data). MXL-SO: Akara sells a Short Staff of +2 Charged Bolt at about 3,400 gold; that is the community's idea of a first big purchase (D2R prices).

## 3. Mercenary

Table (classic 1.14d unless flagged; our SME note docs/sme/mercenary.md and docs/sme/merc-auras.md hold the extracted-table evidence, V):
- Act 2 Desert Mercenary, Greiz: the standard choice (MXL-MC SRC; PD-M "always favored for their auras"; BLZ prefers a Defense merc). Normal auras: Prayer (combat), Defiance (defensive), Blessed Aim (offensive) (MXL-MC, PD-M; CONSENSUS). Might is Nightmare only in 1.14d; MXL-MC says Nightmare and Hell both have all six **[D2R]**, DISAGREE with our extracted table (Hell = Prayer, Defiance, Blessed Aim). Which aura: nothing ranks them for Normal beyond PD-M (Defiance for defence, Aim for attack-rating builds; Prayer's regen is weak with leech). Our `AuraPrefs` order is Defiance, Prayer, Aim last: consistent.
- Act 1 Rogue Scout, Kashya: free after Blood Raven if you have no merc, otherwise hire at clvl 8 (MXL-MC, ARR via docs/sme/mercenary.md). Ranged, fragile, AI "often leaves her exposed" (PD-M SRC).
- Act 3 Iron Wolf (Asheara): casters that rarely hit; needs spell gear (MXL-MC, PD-M); low priority for Normal.
- Hire level: 1.10 rules cap hire level at the player's, ranges Rogue 3 to 7, Desert 9 to 13, Iron Wolf 15 to 19, Barbarian 28 to 32 (PD-M); 1.11 and later hires land within 5 levels of the player (Amazon Basin via docs/sme/mercenary.md S).
- Revive: gold = min(int(hlvl*hlvl/2) * 15, 50,000) (MXL-MC SRC, hlvl = merc level). At hlvl 20 that is 3,000 gold; at 30 it is 6,750 (computed from the formula, I). Any Act NPC can revive, including Tyrael in Act 4 (MXL-MC, PD-M; Tyrael sells no merc). Hiring a new merc destroys the gear on the old one (MXL-MC SRC).
- When: community says hire in Act 2 on arrival. Because the Rogue is free after Blood Raven, the sources imply use her in Act 1 and swap to the Desert Mercenary in Act 2 (ours: first Lut Gholein visit, docs/merc.md).

## 4. Leveling gear and runewords (Normal)

Runewords available in 1.14d that matter before clvl 30 (D2RW SRC; levels printed by the site):
| Runeword | Runes | Base | clvl | Use |
|---|---|---|---|---|
| Stealth | Tal Eth | 2-socket body armor | 17 | cast, run and hit-recovery +25%, Countess runes; every Maxroll class uses it (MXL-SO, our docs/sme/builds-gear.md V) |
| Leaf | Tir Ral | 2-socket staff | 19 | fire casters |
| Ancients' Pledge | Ral Ort Tal | 3-socket shield | 21 | all-res; Act 5 "Rescue on Mount Arreat" gives the three runes in Normal (MXL-ST SRC, D2RW SRC; ours S) |
| Spirit | Tal Thul Ort Amn | 4-socket shield or sword | 25 | best, needs 4 sockets: Crystal Sword from Cow level or Larzuk (MXL-LV) |
| Insight | Ral Tir Tal Sol | 4-socket polearm, staff, missile | 27 | mana regen; Sol is hard in Normal |
| Rhyme | Shael Eth | 2-socket shield | 29 | cannot be frozen |
| Steel (13), Malice (15), Strength (25), Edge (25) | Tir El; Ith El Eth; Amn Tir; Tir Tal Amn | melee/bow | as listed | cheap melee/bow options |
White-socket sources named by guides: Charsi's shop for 2-socket helms and body armor each visit (MXL-SO SRC); Larzuk in Act 5 (quest, MXL-ST SRC: Crystal Sword with ilvl 26 to 40 gets 4 sockets, Monarch always 4); crystal swords with four sockets are "fairly common" in Normal (D2RW SRC); the Act 1 shop and cheap rare/imbue (Malus at clvl 8, item level = clvl + 4, MXL-ST SRC) are community tricks: imbue a Circlet or Diadem. For an offline solo bot the realistic goal is Stealth at about clvl 17 (Tal, Eth from the Countess plus a Charsi 2-socket armor), a +skills weapon if it drops, and nothing beyond; Spirit and AP need Act 5 or Cow, which is past the clvl 30 horizon.

D2R-only caution: runeword rune-order and level tables are the same, but rune drop rates and Hellforge/Larzuk reward values (Rescue-on-Arreat runes) are D2R-confirmed only (U for 1.14d, S).

## 5. Deaths (what experienced players do)

Found, SRC unless noted:
- Kill elite packs with their minions before moving on (BLZ S). Use Frost Nova style crowd control and Static Field style damage reduction where the class has them (MXL-SO; class-specific, **[D2R]** text).
- Poison Andariel: Antidotes (PD-Q). Cold-resist for Duriel: Thawing potions (BLZ S).
- Do not enter the next act or area with area level more than about 5 above clvl (PD-Q, AB-XP: below 6 gap XP drops quickly and fights get hard).
- Heal before a boss: "drink potions before boss fights" (S, a beginner-guide snippet; weak).
No web source gave rules for Fallen shamans, Blood Raven's arrows, Countess, Cloister or Barracks, or "when to flee" (UNVERIFIED). The internal state of knowledge: d2-sme measured a cold Sorceress losing 100 to 190 of about 190 life in Cloister and Barracks at clvl 15 to 16 and moved the entry to 18 (docs/research/sorc-clvl16-plateau.md per the note in `progression-normal.json`, not re-read here).

## 6. Respec rules (1.14d)
- Free respec: Akara after the Den of Evil quest, once per difficulty (3 in a full run) (ARR-RW SRC; MXL-ST SRC; MXL-SO SRC). This respec arrived in patch 1.13 (S, three search results all say 1.13; none printed 1.14d text).
- Token of Absolution (extra respecs from four Hell essences) is not in the 1.14d sources I read; the snippets that mention it are D2R-era (S). Treat as **[D2R]**/UNVERIFIED for 1.14d.
- Our bot does not respec (docs/leveler.md, docs/autoalloc.md say "not built"). The Maxroll Sorceress path itself uses one respec at clvl about 26 (MXL-SO) so builds with rows after clvl 26 assume Akara's free respec.

## 7. Compare with our data (read only)

Files read: `internal/plandata/progression-normal.json`, `internal/plandata/levelplan-normal.json` (paladin rows; other classes inactive), `internal/plandata/boss_levels.go`, knobs in `docs/knobs.md`, docs/sme/potion-policy.md, early-gear-policy.md, mercenary.md, merc-auras.md, docs/goldfloor.md.

| Topic | Ours | Sources | Verdict |
|---|---|---|---|
| Den of Evil | after Blood Moor, enter 2, leave 6 | first objective, 1 to 4 (MXL-LV, ALM) | agrees |
| Tristram | levelplan v3: quest only ("find_cain", optional), progression has no Tristram row | standard 5 to 15 field in 3 of 3 sources | DISAGREE, ours is measured (953 XP/min vs Dark Wood 1,022, Tamoe 1,212, areamon, I) |
| Act 1 fields | Cold Plains, Stony, Dark Wood, Black Marsh, Tamoe, Catacombs 2 to 4 (clvl 12 to 18) | Tristram then Countess keep/Countess then Catacombs | agrees on shape, different middle |
| Andariel | floor 10 to 11, recommended 13 to 14 | 12 minimum (BLZ S), 15 to 17 (ALM) | ours is 2 to 4 levels lower than the printed guides; user decision 2026-11-24 stays |
| Countess keep/Countess | enter 14 merc, 15 alone; farm flag off in progression | run before Andariel for Stealth runes (MXL-SO) | agrees, ours later and gated |
| Act 2 route | Sewers 18 to 22, Dry Hills, HotD 2, Far Oasis, Lost City, Arcane, Tomb 1 at 24 to 26, Duriel 26 | tombs are the field from 13 to 15 up to 24 | DISAGREE: ours uses tombs only at 24+; area levels (Tomb 17, Canyon 16) make tombs a fit from about clvl 17 |
| Duriel | enter 26 | about 24 by Act 3 (BLZ, DBY) | roughly agrees |
| Radament | skill book, Sewers 2; `quest-points.json` says +1 | +1 skill point (ARR-RW, MXL-ST; coordinator confirms Icy Veins too, not fetched by me); the brief's +2 was wrong | agrees |
| Lam Esen | Ruined Temple at clvl 26 | +5 stat points, optional | agrees |
| Golden Bird (+20 life) | no row in the plan I read | Act 3 optional standard | gap (U: the campaign file lists Act 1 chapters only) |
| Izual +2 | Plains of Despair 30 to 32 | +2 skill points | agrees |
| Anya +10 all res | Harrogath 32 row mentions the scroll | every difficulty, not Hell only | agrees |
| Respec | not done | free after Den, once per difficulty | gap |
| Mercenary | Act 2 Desert, Defiance then Prayer, Aim last | Prayer/Defiance/Aim in Normal, Act 2 standard | agrees |
| Potion drink line | `combat.drinkLifePct` 55, rejuv 35, mana 25 | KOL 75, 40, 30; our SME 60 to 65, 35 to 40, 30 | ours is the low end; our own soak shows effective drink about 45 |
| Belt columns | casters hp hp mp mp (clvl up to 30); melee hp hp hp mp | KOL hp, mp, rejuv, rejuv; our SME target hp mp mp rv from 15 | agrees with our SME, no web source |
| Town trip | `town.tripMinHPPotions` 2, `bot.resupplyPotions` 2 | KOL MinColumn 3 | ours slightly lower |
| Boss consumables | Antidote and Thawing not shopped | Andariel and Duriel (PD-Q, BLZ) | gap, known (potion-policy.md) |
| Stealth at 17 | docs/sme/builds-gear.md V | Stealth 17 (D2RW, MXL-SO) | agrees |

## 8. Ranked data changes (proposals only; nothing applied)

1. Raise `combat.drinkLifePct` from 55 to 60 or 65 and `combat.drinkManaPct` from 25 to 30. Sources (KOL 75/30; our SME 60 to 65) and our soak (effective drink point about 45, 306 fights under 50% with no potion) agree. Expected: fewer deaths at clvl 8 to 16. Risk: more potions per hour; needs the A/B our potion-policy.md asks for.
2. Evaluate a Tristram farm slice for clvl 6 to 14 (areaxp already has Tristram at 953 XP/min). Three of three sources use it as the standard field. Expected: a field that is not Dark Wood/Black Marsh; measured XP says it is no better than ours, so run the existing simulator before changing (our data wins on XP, theirs on safety folklore). Low expected gain.
3. Add Act 2 Tal Rasha tombs (area 66 and the other tombs, alvl 17) as a farm slice from about clvl 20 to 25 (levelplan rows 66 is only 24 to 26). All sources use tombs for Act 2 XP. Expected: more XP per minute in Act 2 where our plan has gaps (Lost City 21 to 25 only). Needs a survival check (Duriel's tomb is the 7th, not entered).
4. Respec at Akara after the Den, or at clvl ~26 when a table assumes it (docs/leveler.md; builds with rows after clvl 26). Expected: unlocks tables that need respec; not a leveling speed change.
5. Add the Golden Bird quest (+20 life, Act 3) and keep Lam Esen. Expected: 20 life permanently, cheap; the elite-pack random drop may not happen, so a quest chapter with a timeout.
6. Shop Antidote (Andariel) and Thawing (Duriel) into the boss gate (docs/sme/potion-policy.md already lists it as undone). Expected: removes a known death cause; costs gold at clvl 13 to 26.
7. Raise town trip floor `town.tripMinHPPotions` from 2 to 3 (KOL MinColumn 3). Expected: fewer empty-belt minutes (9 to 45% of minutes in our soak, goldfloor.md). Costs gold; goldfloor.md says trips under 30 gold are already common, so test first.
8. Keep Andariel floors unchanged (user decision 2026-11-24); note that printed guides say 12 to 17, so a rise of one level to 12 or 13 for the floor without merc would match the sources. Low priority.

## 9. Open questions
- 1.14d versus D2R Hellforge Normal rune cap (El to Sol vs El to Amn): sources differ.
- Does the clvl >= 25 XP formula (clvl/mlvl for higher monsters, AB-XP) match 1.14d? Version not stated.
- Gold per hour, potion counts and flee rules: no web source; they must come from our soak data and the d2-sme.
