# Community Sorceress leveling guides, 1.14d Normal, clvl 1 to 30

> status: research, 2026-11-30, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `sorcguides` (TASK-1378). Docs only. Consumers: `internal/plandata/build-sorceress_normal30.json`, `docs/sorceress-early.md`, `docs/research/class-early-game.md`. Follows up `docs/research/community-builds-2026-11-30.md` (its S/U Sorceress claims are firmed up here). User direction 2026-11-30 ("Option A"): the plan should follow community-standard leveling instead of the cold-from-clvl-12 table.

Tags: SRC = one source says it (URL named). CONSENSUS = two or more independent sources agree. DISAGREE = they differ (both shown). UNVERIFIED = no source found. All pages accessed 2026-11-30. Target classic 1.14d; almost every modern guide is Diablo II Resurrected (D2R, marked `[D2R]`). The skill tree, skill levels and Normal-difficulty quest points are shared; Faster Cast breakpoints, Terror Zones, runeword changes, Token of Absolution and the 2026 ladder season notes are D2R-only and not used.

## 0. Sources and how each was read

| Id | Source | Ver | How read |
|---|---|---|---|
| IV1 | Icy Veins, Sorceress Fastest Leveling Build (per-clvl table, updated 2026-05-22): https://www.icy-veins.com/d2/sorceress-fastest-leveling-build | D2R | local Chrome (extension), full text |
| IV2 | Icy Veins, Blizzard Sorceress Skills: https://www.icy-veins.com/d2/blizzard-sorceress-build-skills | D2R | same |
| IV3 | Icy Veins, Fireball Sorceress Skills: https://www.icy-veins.com/d2/fireball-sorceress-build-skills | D2R | same |
| MR1 | Maxroll, Sorceress Leveling (Teo1904, updated 2026-11-13): https://maxroll.gg/d2/guides/sorceress-leveling | D2R | headless Chrome dump, full text |
| MR2 | Maxroll, Leveling Strategies: https://maxroll.gg/d2/resources/general-leveling | D2R | headless Chrome; written for multiplayer parties |
| MR3 | Maxroll Blizzard Sorceress (endgame, merc advice only): https://maxroll.gg/d2/guides/blizzard-sorceress | D2R | headless Chrome |
| PD1 | PureDiablo, Hardcore Sorceress Guide (Rush, 2009), pages 2 and 5: https://www.purediablo.com/strategy/diablo-2-hardcore-sorceress-guide/5 | classic LoD, hardcore, untwinked | headless Chrome, full text |
| AL1 | Almar's Guides, Leveling: https://almarsguides.com/Computer/Games/Diablo2/Leveling/ | LoD, undated | headless Chrome |
| A3 | Arreat Summit, Sorceress Strategy (Wayback of classic.battle.net/diablo2exp/classes/sorceressstrat.shtml) | LoD | headless Chrome |
| A4 | Arreat Summit, Skill Point Planning and Sorceress Cold Spells (hiveworkshop mirror of classic.battle.net/diablo2exp/skills/) | LoD | headless Chrome |
| SN1 | SegmentNext, D2R Sorceress Leveling: https://segmentnext.com/diablo-2-resurrected-sorceress-leveling | D2R | headless Chrome |
| WS | Web search result snippets (mercenary forum posts, gamerguides) | mixed | snippets only, tagged S |

Not read: Reddit (the browser extension refused old.reddit.com as a restricted site; no Reddit claim below), Fextralife (404 on the guessed URL, blocked per brief), Fandom (blocked per brief), d2runewizard (the dump held only navigation text, 2 KB, unusable), the Icy Veins page was first behind a Cloudflare verification for headless Chrome and was then read normally in the extension browser (no CAPTCHA was solved or bypassed). Nothing here was verified in game; D2R guides are used for the skill order, the repo's own docs for skill levels.

## 1. Skill order, clvl 1 to 30

Level rule used throughout (V, `docs/research/skill-req-check.md`, repo table): Charged Bolt 1, Static Field 6, Frost Nova 6, Telekinesis 6, Nova 12 (needs Static Field), Teleport 18 (needs Telekinesis), Ice Bolt 1, Ice Blast needs Ice Bolt, Glacial Spike needs Ice Blast, Blizzard 24 needs Glacial Spike, Cold Mastery 30, Fire Ball 12, Meteor 24, Energy Shield 24 (prerequisites per repo table; the SME's differ, U). Points: one per level from clvl 2, plus the Den of Evil point (clvl 3-5) and Radament (clvl 17+ in Act 2) in Normal, Izual (+2) at Act 4.

### 1a. Lightning-first into Blizzard (the standard "Blizzard Sorceress" leveling)

The community-standard order. Two independent guides agree on the first 11 levels.

| clvl | IV1 (Icy Veins) | MR1 (Maxroll) |
|---|---|---|
| 2-4 | Charged Bolt x3 | Charged Bolt x3 |
| Den quest | Charged Bolt | Charged Bolt |
| 5 | save the point | save the point |
| 6 | Frost Nova + Static Field | Frost Nova + Static Field |
| 7-11 | Charged Bolt x5 | Static Field x3 (7-9), Telekinesis (10), Frozen Armor (11) |
| 12-17 | Nova x6 | Nova (12-13, then 14-17; main attack from 13, "not at 12": poor mana efficiency) |
| Radament | Telekinesis (at clvl 15) | save it, spend at 18 into Nova with Teleport |
| 18 | Teleport | Nova + Teleport |
| 19-20 | Nova | Nova |
| 21 | Ice Bolt | Nova (21-26) |
| 22 | Ice Blast | Nova |
| 23 | Glacial Spike | Nova |
| 24-29 | Blizzard (all) | Nova to 26, then respec |
| 30 | respec, then Cold Mastery and Blizzard | after the respec: Blizzard 27-30, Cold Mastery 30 |

- CONSENSUS (IV1, MR1): Charged Bolt for clvl 2-4 plus the Den point, save the clvl 5 point, Frost Nova and Static Field at 6, Nova from 12 or 13, Teleport at 18, no Energy Shield, no Warmth before the respec. Both take Frost Nova for slowing, not damage.
- CONSENSUS (IV1, MR1, PD1): Teleport is taken at exactly clvl 18; MR1 says to reach 18 before Act 3 (use the Tal Rasha tombs if needed).
- DISAGREE on Charged Bolt vs Static Field: IV1 puts 9 points into Charged Bolt and one into Static Field by 11; MR1 puts 4 and 4. MR1 says Static Field radius at skill level 1 is too short to reach enemies until skill level 3; PD1 (classic, HC) also takes Static Field to 3 by clvl 8-9 and "about 6" by 18. SRC MR1/PD1: Static Field helps from level 3; IV1 treats it as a 1-point utility.
- DISAGREE on Telekinesis: MR1 clvl 10, IV1 at Radament (clvl 15 in its table). Telekinesis is Teleport's prerequisite so a Normal table cannot wait for Radament if Radament is done after clvl 18 (AL1 puts Act 2 quests at clvl 17-25).
- DISAGREE on when cold takes over: IV1 and IV2 say Blizzard at clvl 24 (one point in it "still clears many mobs", IV2) after Ice Bolt 21, Ice Blast 22, Glacial Spike 23; MR1 keeps Nova to 26 and respecs. SN1 (D2R): "cold only after 24, fire/lightning before". CONSENSUS (IV1, IV2, SN1, PD1): nobody plays cold as the main attack before clvl 24 except as Frost Nova/Glacial Spike support. PD1 (classic) is the one outlier: Ice Bolt and Glacial Spike (a Glacial Spike at clvl 18-30) are the "easiest and safest" leveling attack, viable to 30. See DISAGREE in section 1d.
- CONSENSUS (IV1, MR1, SN1): invest in the second, short-lived element only as long as needed; both D2R guides respec at 26-30 (MR1 at 26 after the Cow Level, IV1 at 30). Respec is a free Akara item in D2R (Act 1 Normal quest reward, once per difficulty, kept for later) [D2R and 1.13+ rule; see previous doc section 1]. The repo's table has `respec: null` so no respec is available to the bot (V, `build-sorceress_normal30.json`).

### 1b. Fire (Fire Bolt then Fire Ball, Meteor at 24)

- SRC IV3: Fire Bolt is the starting skill; "once the Sorceress hits level 12 Fire Ball takes over". Max Fire Ball first, then Meteor (clvl 24), Fire Bolt as synergy, Fire Mastery last; one point each in Static Field (clvl 6), Frozen Armor and Teleport (clvl 18). IV3 lists second-element Lightning as optional. No per-clvl table.
- SRC SN1 (D2R): all points into Fire Bolt for clvl 2-5 save the 5th, then Static Field and Frost Nova 1 each, Static Field 7-8, Telekinesis / Frozen Armor / Fire Bolt 9-11, Fire Ball from 12 to 24 with Teleport at 18, Fire Mastery, then respec to Blizzard/Meteor at 24.
- SRC PD1 (classic, HC): untwinked, melee with the Fire Bolt staff to clvl 6, then a first skill point in Frozen Armor, second in Warmth, third and fourth in Ice Bolt and Charged Bolt, Frost Nova and Static Field at 6, Static Field to 3 by clvl 8-9, Lightning or Blaze from 12 ("Blaze is extremely mana effective"), Lightning chosen for Energy Shield's prerequisite; Fire line: Blaze 18-24 (Fire Wall too short), Fire Wall level 5 by 24, Meteor at 24. Inferno and Blaze "not very useful beyond Normal".
- DISAGREE (IV3/SN1 vs PD1): Fire Ball is the clvl 12 to 24 main attack (IV3, SN1) versus Blaze/Fire Wall (PD1, classic). Fire Ball needs a Cain-rescue unlock in this repo (`unlocks-sorceress.json`), Blaze and Fire Wall need the Countess (V, same file, tag S/U).
- UNVERIFIED: any source with a complete per-level Fire table for classic 1.14d. The Fextralife Normal fire guide the search found was not readable.

### 1c. Lightning (Charged Bolt, Static Field, Nova), no Lightning / Chain Lightning

- The "Lightning Sorceress" guides spend points on Lightning and Chain Lightning (IV3 lists them as the second element; PD1 uses Lightning to clvl 18 as the Energy Shield prerequisite). Those two are blocked in d2d here (`docs/research/sorc-lightning-line-fate.md`), so the only lightning leveling that survives in the repo is: Charged Bolt to clvl 11, Static Field, Nova from 12 (Nova unlock-gated until Andariel in `unlocks-sorceress.json`).
- CONSENSUS (IV1, MR1): that is exactly the path in section 1a: Charged Bolt and Nova are the main attacks to clvl 24. No source claims Charged Bolt alone beyond clvl 13: MR1 says Nova takes over "at Level 13", IV1 at 12. Pure Charged Bolt past clvl 17 is UNVERIFIED (PD1 has it as one point only).
- SRC PD1 (classic): "the hardest sorceress type to play"; Lightning and Chain Lightning have a fixed 23-frame cast, monsters in Hell Act 4 resist lightning. Not a Normal clvl 1-30 problem.

### 1d. What the sources say about mastery, Energy Shield, Warmth, Frozen Armor, Frost Nova, Telekinesis, Teleport

| Skill | Finding |
|---|---|
| Teleport | CONSENSUS (IV1, IV2, IV3, MR1, SN1, PD1): take at clvl 18; one point is enough. Telekinesis first (prerequisite). |
| Telekinesis | 1 point, clvl 10-15 (DISAGREE above); IV2/IV3 add "required" only with Teleport. |
| Frozen Armor | SRC MR1 clvl 11; SRC PD1 the very first point (melee phase, untwinked HC); SRC IV2/IV3 "when starting to teleport" (clvl 18); IV1 adds it only at the clvl 30 respec. DISAGREE between 1, 11, 18 and 30; no consensus. |
| Frost Nova | CONSENSUS (IV1, MR1, PD1): 1 point at clvl 6; SN1 also. Chill for slow, not damage. |
| Static Field | CONSENSUS (IV1, MR1, PD1, SN1, IV2, IV3): 1 point at clvl 6; MR1 and PD1 want 3-4+ early, IV1 only 1. |
| Warmth | SRC IV2, IV3: 1 point "once at a higher level with many +skills", optional. SRC PD1: the second skill point, untwinked (mana regeneration). SRC A3 (Blizzard): "she must develop the Warmth skill" unless she can supplement mana with items. DISAGREE: IV1, MR1, SN1 take none to 30. |
| Energy Shield | UNVERIFIED as a Normal 1-30 point for D2R guides: IV1, IV2, MR1, SN1 never take it. SRC PD1: take it for Duriel at clvl 24 (classic, HC). DISAGREE (classic HC vs D2R speed guides). |
| Cold Mastery | CONSENSUS (IV1, IV2, MR1): clvl 30 is the first possible point (A4 chart: Cold Mastery requires clvl 30); the guides spend it only at or after the respec, not before 30. |
| Glacial Spike | SRC IV1: 1 point at 23 (prerequisite for Blizzard) and then the 13 points after respec. SRC PD1: with Static Field the viable main attack 18-30. |
| Ice Bolt, Ice Blast | SRC IV1 prerequisites at 21, 22 (one point each). MR1's cold points are all post-respec (Ice Blast 7, Glacial Spike 9, Blizzard 3 of 32 points). |
| Synergy investment | CONSENSUS (IV1, IV2, MR1): put the first point in Blizzard at 24 or the respec; the synergies (Ice Blast, Glacial Spike, Ice Bolt, Cold Mastery) come only after Blizzard is high or at the clvl 30 respec (IV1 puts 13 into Glacial Spike and 6 into Ice Blast at the respec, MR1 7 and 9). |

## 2. Stat points

- CONSENSUS (IV1, MR1, IV2, IV3, SN1): Vitality first, Strength only for gear; no Energy in the build. IV1: Vitality clvl 2-8, Strength 9-11 (5 each), Vitality 12-19, Strength 20-21, Vitality from 22. MR1: Vitality 2-10, Strength 11-13, Vitality 14-16, 22 Strength + 3 Vitality over 17-21, Vitality 22-26. Both end near 25-35 Strength by clvl 21-26 (the "25 Strength for belts / 30 for armor" figure SN1 gives).
- IV2/IV3 (D2R): "Energy: nothing... while leveling, if you struggle with mana, add a few points and respec them out later".
- DISAGREE, classic: PD1 (hardcore, classic, untwinked) says Strength/Vitality/Energy in 2/2/1 until 75 Strength (for the big shield), then Vitality:Energy about 3:2; "you need energy early or you will run out of mana"; VIT:ENE between 1:1 and 1:2. Different aim (hardcore survival, ES builds). Sorceress base 35 mana plus 2 per clvl (S, `docs/sme/class-sorceress.md`); at clvl 18 PD1 expects about 150 life and 150 mana.
- SRC A3: Strength for armor, Vitality because of low life, Energy always "a consideration".
- Our current floors (V, `build-sorceress_normal30.json`): 5 Vitality per level, Strength 5 at 25 and 30 and 3 at 26, no Energy. SUPPORTED: Vitality-first and no Energy (consensus above). Strength timing differs: the sources buy Strength at clvl 9-11 and 20-21 (about 25-35 points before clvl 22), the table buys it at 25-30 (13 points).

## 3. Where to level at clvl 12-30 (Normal, single player)

| Window | Source | Area |
|---|---|---|
| 1-4 / 1-5 | CONSENSUS (AL1, MR2, PD1, IV1) | Den of Evil; PD1: enter the Den at clvl 3, leave at 4-5 |
| 4-8 | SRC PD1 (solo, untwinked) | Cold Plains, then Stony Field to clvl 8, Underground Passage |
| 4/5-15 | CONSENSUS (AL1, MR2) | Tristram runs (Cain must be rescued first, AL1/MR2); MR2 pairs it with Countess runs at 5-15 |
| 5-13 | SRC MR1 | Den, then Black Marsh waypoint and the Forgotten area with the Countess for runes; MR1 does her at about clvl 8-13 then Catacombs 4 |
| 12-13 | SRC PD1 | Black Marsh, "by 13 abandon melee" |
| 13-15 | SRC PD1 | Tamoe Highlands, Outer Cloister to clvl 15 |
| 15-17 | CONSENSUS (AL1, MR1, PD1) | kill Andariel (Catacombs level 4); PD1 says the Barracks and beyond (Jail, Cathedral, Catacombs) are not safe for a solo Sorceress, so party for Andariel; MR1 goes Catacombs 4 after the Countess |
| 15-18 | SRC PD1 | Act 2 sewers (static the skeleton archers) |
| 17-25 | SRC AL1 (all quests) / PD1 | Act 2 quests, then Tal Rasha's tombs (AL1 15-24, MR2 13-20 `[D2R]`) |
| 18-24 | SRC PD1 | Far Oasis, Lost City, Ancient Tunnels |
| 24-25 | SRC AL1, PD1, MR1 | into Act 4 at about clvl 25; MR1 aims for 19.8 by the end of Act 3 and skips little; PD1 skips Act 3 entirely (flayers) |
| 25+ | all | Chaos Sanctuary / Baal waves (multiplayer), Cow level (MR1) |

- Cold Plains, Stony Field, Cellar, Cloister, Barracks, Jail relevance: SRC PD1 only (the untwinned HC classic guide), which uses Cold Plains and Stony Field as the clvl 4-8 route and Outer Cloister for 13-15; every other source skips them. UNVERIFIED that the Cellar or the Jail levels have any XP value; no source mentions them. Barracks and Jail: PD1 advises against solo.
- Countess: MR1, SN1 and AL1 treat it as the rune source; MR1 farms her in Normal for runes before Andariel (S, ordering only).
- MR2 and AL1 give multiplayer and fast-leveling ranges; for single player MR2 adds that `/players` raises XP at the cost of monster life and damage `[D2R]`.

## 4. Potions, belt, mercenary

- Potions. SRC MR1: buy "some Life, lots of Mana and Stamina potions" from Akara; Strangling Gas throwing potions in the weapon swap against elite groups (also SRC SN1: "choking gas potions ... incredible damage in the first two acts"). CONSENSUS (MR1, SN1): thrown gas potions are part of the standard plan. PD1: at clvl 18 expect to return to town every 30 s, "a Sorceress needs the same mana for 2 monsters or 20". No source gives a number of mana potions. UNVERIFIED count. Belt: SRC MR1: "Belt from Farah" in Lut Gholein at about clvl 14-17 (before Act 3), SN1: Strength 25 for belts; no source gives a belt layout.
- Mercenary. SRC A3 (Arreat): Act II hirelings (defensive) are "great for getting the Sorceress through Normal" until she is stronger at about clvl 30; "Defiance, or an Act V hireling that does significant damage". SRC WS: Normal Act 2 offers Defiance and Prayer; forum snippets favor Prayer early; the Act 1 rogue (Fire Arrow / Cold Arrow) is called a weaker fit for a caster that needs a front line. MR3 (endgame) wants a Might Act 2 merc for Cold Immunes (Nightmare+, `[D2R]` text; Might is a Nightmare/Hell hire, S). CONSENSUS (A3, WS): Act 2 desert mercenary in Normal, aura Defiance (A3) or Prayer (WS). DISAGREE on which. UNVERIFIED which of Defiance/Prayer is better for the bot.
- IV2: "adding a Fire or Lightning skill as a small secondary can be useful until the mercenary is strong enough": relevant for Cold Immunes beyond Normal, not needed to clvl 30 Normal (no Cold Immune monsters in Normal Act 1-4 in the sources; UNVERIFIED for the Normal immunities).

## 5. What this means for the repo (current table vs the sources)

Current table (V, `build-sorceress_normal30.json`): Warmth 2, Charged Bolt 3-5, Frozen Armor 5, Frost Nova 6, CB 7-10, Telekinesis 11, Ice Bolt 12, Ice Blast 13-14 and 16-17 and 19-23, Frost Nova 15, Teleport 18, Glacial Spike 24, Ice Blast 25-29, Blizzard 30; stats Vitality, Strength 25-26-30.

| Choice in the repo | Sources |
|---|---|
| Charged Bolt first, Frost Nova at 6 | SUPPORTED (CONSENSUS IV1, MR1) |
| Telekinesis by 11, Teleport at 18 | SUPPORTED (CONSENSUS) |
| Vitality only, no Energy | SUPPORTED (CONSENSUS) |
| Static Field not bought | NOT SUPPORTED: CONSENSUS buys 1 at clvl 6 (it is also Nova's prerequisite) |
| Warmth at clvl 2 | NOT SUPPORTED for D2R guides (late, optional); PD1 classic untwinked has it as its second point; DISAGREE |
| Frozen Armor at clvl 5 | PD1 only; MR1 11, IV2 18: DISAGREE, no consensus |
| Ice Bolt at clvl 12, Ice Blast 13-23, Frost Nova x2, Glacial Spike only at 24, Blizzard only at 30 | NOT SUPPORTED: the sources never start cold before clvl 21-24; they play Charged Bolt then Nova to 24 and Blizzard from 24 (IV1) |
| Ice Blast heavy 25-29 and Blizzard 1 at 30 | NOT SUPPORTED: IV1 puts Blizzard 24-29 (6 points) and the synergies later, only after a respec; with no respec the better cold order is Blizzard first |
| Strength at 25-30 | partly: sources buy 25-35 Strength by clvl 21-26 |
| Nova | gap: the plan never buys Nova; it is gated on Andariel and needs Static Field (V `unlocks-sorceress.json`) |

## 6. Proposed Sorceress cold table (NOT applied)

Shape follows `build-sorceress_normal30.json` (V): per-clvl rows `{clvl, strength, dexterity, vitality, energy, skills:[{skill, points, quest?}]}`; rows are a priority list, a quest-tagged row is bought only once a quest point is held (`internal/leveler/build.go` comment on `SkillPts.Quest`, V). Constraints checked against the repo:

- Never buys Lightning, Chain Lightning, Lightning Mastery or any charge skill (blocked in d2d, `docs/research/sorc-lightning-line-fate.md` V, `didle.cap/2`); `mustFree` in `unlocks-sorceress.json` lists Charged Bolt, Ice Bolt, Frozen Armor, Warmth, Ice Blast, Glacial Spike as always free.
- Gates (V `unlocks-sorceress.json`): Frost Nova (Den of Evil, flows to Charged Bolt if skipped), Static Field (Bishibosh or the Cold Plains waypoint), Telekinesis (Blood Raven), Teleport (Catacombs 2 waypoint), Nova (Andariel). A point whose skill is gated, not legal yet, or whose prerequisite is missing moves to the next legal row (`build-sorceress_normal30.json` note). So Nova rows are placed after the earliest Andariel clvl (15) and the clvl 12-14 points go to Charged Bolt, which is never gated and matches IV1 (Charged Bolt to 11, MR1 Nova "not at 12").
- No respec (table `respec: null`): the cold Blizzard line is taken straight from IV1 clvl 21-29, with the Izual points spent on Blizzard instead of Nova because no respec follows.
- Cold Mastery is clvl 30 and is left out (all sources take it at the respec or after).
- UNVERIFIED: whether d2d's Nova works well (Frost Nova is experimental, `docs/capabilities.md` line 34; Nova not re-checked here). If Nova is poor the nova rows collapse to Charged Bolt and the table degrades to the repo's current shape; the coordinator can re-point them without touching the cold chain.

| clvl | Skill rows | Stats | Source |
|---|---|---|---|
| 2 | Charged Bolt 1 | Vit 5 | IV1/MR1 |
| 3 | Charged Bolt 1 | Vit 5 | IV1/MR1 |
| 4 | Charged Bolt 1 | Vit 5 | IV1/MR1 |
| 5 | Charged Bolt 1 (quest den_of_evil); the clvl 5 point is saved | Vit 5 | IV1/MR1 |
| 6 | Frost Nova 1, Static Field 1 | Vit 5 | CONSENSUS |
| 7-10 | Charged Bolt 1 each | Vit 5 at 7-8, Str 5 at 9-10 | IV1 |
| 11 | Telekinesis 1 | Str 5 | MR1 clvl 10 / IV1 |
| 12 | Frozen Armor 1 | Vit 5 | MR1 clvl 11 |
| 13-14 | Charged Bolt 1 each (Nova not unlocked before Andariel) | Vit 5 | gating |
| 15-17 | Nova 1 each | Vit 5 | IV1 |
| 18 | Teleport 1, Nova 1 (quest radament) | Vit 5 | CONSENSUS, MR1 |
| 19-20 | Nova 1 each | Vit 5 at 19; Str 5 at 20 | IV1 |
| 21 | Ice Bolt 1 | Str 5 | IV1 |
| 22 | Ice Blast 1 | Vit 5 | IV1 |
| 23 | Glacial Spike 1 | Vit 5 | IV1 |
| 24-29 | Blizzard 1 each (Izual: Blizzard 2) | Vit 5 | IV1/IV2 |
| 30 | Blizzard 1 | Vit 5 | IV1 |

Result at clvl 30 (arithmetic from the table, not run): Charged Bolt 10 points, Static Field 1, Frost Nova 1, Telekinesis 1, Frozen Armor 1, Nova 6, Teleport 1, Ice Bolt 1, Ice Blast 1, Glacial Spike 1, Blizzard 7 (9 with Izual). Total 31 points, equal to 29 level points plus the Den and Radament points; Izual's two points are extra if the Act 4 quest is done by 30. U: one-point Blizzard hits at clvl 24 "still clears many mobs" is SRC IV2, not verified.

JSON rows (same shape as the plan file; points per level):

```json
[
 {"clvl":2,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":3,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":4,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":5,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1,"quest":"den_of_evil"}]},
 {"clvl":6,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Frost Nova","points":1},{"skill":"Static Field","points":1}]},
 {"clvl":7,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":8,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":9,"strength":5,"dexterity":0,"vitality":0,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":10,"strength":5,"dexterity":0,"vitality":0,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":11,"strength":5,"dexterity":0,"vitality":0,"energy":0,"skills":[{"skill":"Telekinesis","points":1}]},
 {"clvl":12,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Frozen Armor","points":1}]},
 {"clvl":13,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":14,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Charged Bolt","points":1}]},
 {"clvl":15,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Nova","points":1}]},
 {"clvl":16,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Nova","points":1}]},
 {"clvl":17,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Nova","points":1}]},
 {"clvl":18,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Teleport","points":1},{"skill":"Nova","points":1,"quest":"radament"}]},
 {"clvl":19,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Nova","points":1}]},
 {"clvl":20,"strength":5,"dexterity":0,"vitality":0,"energy":0,"skills":[{"skill":"Nova","points":1}]},
 {"clvl":21,"strength":5,"dexterity":0,"vitality":0,"energy":0,"skills":[{"skill":"Ice Bolt","points":1}]},
 {"clvl":22,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Ice Blast","points":1}]},
 {"clvl":23,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Glacial Spike","points":1}]},
 {"clvl":24,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":25,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":26,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":27,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":28,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":29,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]},
 {"clvl":30,"strength":0,"dexterity":0,"vitality":5,"energy":0,"skills":[{"skill":"Blizzard","points":1}]}
]
```

Notes on departures from the sources, made so the table fits the bot: (1) Frozen Armor at 12 (MR1 11), Telekinesis at 11 as the floor already has it; (2) Nova rows start at 15 because Nova is gated on Andariel (IV1 starts at 12); the clvl 12-14 points stay on Charged Bolt (IV1's own order to 11); (3) the clvl 18 Radament quest row is a point only if Radament is done (id `radament` exists in `quest-points.json`, V); (4) the Izual points are not listed: they flow to the next row, which here is Blizzard; (5) Strength total is 25 points by clvl 21, the amount the sources buy before clvl 22, versus 13 in the current table; (6) no Warmth, no Energy Shield, no Cold Mastery.

### Fire variant (sketch only, no table)

If the user prefers fire: the sources say Fire Bolt 2-4 and Den, Static Field and Frost Nova at 6, Telekinesis and Frozen Armor around 9-11 (SN1), Fire Ball from 12 to 24 (SN1, IV3) with Teleport at 18, Meteor at 24 (IV3, PD1). Fire Ball is gated on the Cain rescue in `unlocks-sorceress.json` (U) and Fire Ball is clvl 12. `build-sorceress_fire_normal30.json` already exists in the repo; this research did not re-compare it.

## 7. Open questions

- No classic 1.14d-only Sorceress table was found; all per-level tables are D2R (IV1, MR1, SN1). Only PD1 (HC, 2009) and the Arreat Summit pages are classic, and they differ in shape (more Warmth, Energy, Ice Bolt, Glacial Spike).
- Count of mana potions, belt layout and Defiance vs Prayer: UNVERIFIED, no source gives them.
- Whether Normal single-player d2d Nova and Charged Bolt are strong enough to replace the Ice Blast table at clvl 12-23: not measured here; needs a live comparison (not done, no game).
- Whether the radament quest point is reachable before clvl 18 in the bot's route: AL1 puts Radament after clvl 17.
