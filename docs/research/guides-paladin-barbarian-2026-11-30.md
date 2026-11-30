# Community Paladin and Barbarian leveling guides, 1.14d Normal, clvl 1 to 30

> status: research, 2026-11-30, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `guides-pal-bar`. Docs only. Consumers: `internal/plandata/build-paladin-normal30-v2.json`, `internal/plandata/build-paladin_hammerdin_guide.json`, `internal/plandata/build-barbarian_melee_normal30.json`, `internal/plandata/build-barbarian_frenzy_guide.json`, `internal/combat/classdata/profiles.json`. Follows `docs/research/community-builds-2026-11-30.md` and `docs/research/sorc-guides-2026-11-30.md` (same method). User direction: D2 LoD is solved; use the community-standard answer.

Tags: SRC = one source says it (URL). CONSENSUS = two or more independent sources agree. DISAGREE = they differ (both shown). UNVERIFIED = no source found, or from memory. All pages read 2026-11-30 with the local Chrome extension, full page text. Almost every modern guide is Diablo II Resurrected (D2R, marked `[D2R]`). Skill tree, skill levels and Normal quest points are shared with classic 1.14d; Season 16 changes, Terror Zones, Token of Absolution, `/players` quality-of-life and runeword changes are D2R-only. Paraphrased; no table is copied.

## 0. Sources

| Id | Source | Ver | Read |
|---|---|---|---|
| IVP | Icy Veins, Paladin Fastest Leveling (per-clvl table, updated 2026-05-22): https://www.icy-veins.com/d2/paladin-fastest-leveling-build | D2R | full text |
| IVB | Icy Veins, Barbarian Fastest Leveling (Singer table): https://www.icy-veins.com/d2/barbarian-fastest-leveling-build | D2R | full text |
| IVF | Icy Veins, Frenzy Barbarian skills and stats: https://www.icy-veins.com/d2/frenzy-barbarian-build-skills | D2R | full text |
| IVZ | Icy Veins, Zealot Paladin skills and stats: https://www.icy-veins.com/d2/zealot-paladin-build-skills | D2R | full text |
| MRP | Maxroll, Paladin Leveling (Jymnasium, 2026-11-13): https://maxroll.gg/d2/guides/paladin-leveling | D2R S16 | first tab only (Act 1 to clvl 13); later act tabs are collapsed UI and were not in the text |
| MRB | Maxroll, Barbarian Leveling (Teo1904, 2026-11-13): https://maxroll.gg/d2/guides/barbarian-leveling | D2R S16 | first tab only (Act 1 to clvl 15), same limit |
| MRH | Maxroll, Blessed Hammer Paladin: https://maxroll.gg/d2/guides/blessed-hammer-paladin | D2R S16 | full text |
| MRL | Maxroll, Leveling Strategies: https://maxroll.gg/d2/resources/general-leveling | D2R | full text; written for parties |
| MRM | Maxroll, Mercenary Mechanics: https://maxroll.gg/d2/resources/mercenary | D2R | full text |
| AS | Arreat Summit, Barbarian Strategy (Wayback 2011): https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/classes/barbarianstrat.shtml | classic LoD | full text, thin (warcry stacking only) |

Not read: Reddit, PureDiablo, Almar's, d2runewizard (page budget; the sorceress doc already covered their classic-era general advice and found it thin). Gaps that follow: no classic-only Paladin or Barbarian leveling source was found; Maxroll's Act 2 to Act 5 and respec tabs were not readable, so the clvl 14 to 30 Maxroll order is taken from IVP and IVB only (single source per cell). No claim here was checked in game.

## 1. Quest points, respec, stat quests (shared rules)

- Skill points from quests, per difficulty: Den of Evil +1, Radament +1, Izual +2 (SRC IVP and IVB rows; both tables list Radament once and Izual twice in every difficulty). The brief's "Radament +2" is therefore not supported: Radament is 1 point. Act 3 Lam Esen's Tome gives +5 stat points (SRC IVP, IVB). That is 4 quest skill points per difficulty (CONSENSUS IVP and IVB, same author; the repo's own cards already use this split).
- Levels in Normal where the quest points typically land (IVP/IVB rows): Den at clvl 4 to 5, Radament at clvl 15, Lam Esen at clvl 20, Izual at clvl 23. The repo rows place Izual at 21 (barbarian melee) and 26 (hammerdin guide); the guides place it at 23.
- Respec: Maxroll says the game provides 3 respecs and the leveling build uses 1 (SRC MRP, MRB, text "1 out of the 3 respecs the game provides"). `[D2R]` free respecs. Whether classic 1.14d has a free respec, and the exact trigger (the brief names Den of Evil, Act 4, Hell): UNVERIFIED, no fetched source states the trigger. IVP respecs at clvl 18 (before Act 4) and IVB at clvl 18 and clvl 30 (Cow Level, per MRB tab titles). Treat "respec once around clvl 18 to 19 for Paladin, at clvl 30 for Barbarian" as the community pattern, `[D2R]` mechanism.
- Hell Den respec is not needed for the Normal-to-30 plan; not researched.

## 2. PALADIN

### 2a. Skill order, clvl 1 to 30 (pre-respec leveling spec)

| clvl | MRP (Maxroll) | IVP (Icy Veins) | Verdict |
|---|---|---|---|
| 2 | Might | Might | CONSENSUS |
| 3 | Sacrifice | Sacrifice | CONSENSUS |
| 4-5 + Den | Resist Fire x2 (Den point also Resist Fire) | Resist Fire x3 (4, Den, 5) | CONSENSUS (3 points total) |
| 6-9 | Holy Fire x4 | Holy Fire x4 | CONSENSUS |
| 10 | Smite | Holy Fire | DISAGREE (MRP buys Smite, IVP stays Holy Fire) |
| 11 | save the point | Holy Fire | DISAGREE (MRP banks it for Charge+Zeal at 12) |
| 12 | Charge + Zeal | Zeal | CONSENSUS on Zeal at 12 (it needs Sacrifice, so Sacrifice 1 is only a prerequisite) |
| 13 | Holy Fire | Holy Fire | CONSENSUS |
| 14-17 | (not readable) | Holy Fire; Radament point at 15 also Holy Fire | SRC IVP |
| 18 | respec | respec to the Hammer spec | SRC IVP; MRP progression tab says "Respec to LVL 35" for Act 4 Normal to Act 1 Nightmare |

Attack skill by clvl (SRC MRP): plain attack with Might to clvl 11; Zeal from 12 (Charge only for movement, high mana cost); a scimitar in the main hand for attack speed with Holy Fire; Blessed Hammer only after the respec. Smite is bought for tough single targets and magic-immune answers, not as the main attack (SRC MRH). So the community main attack is Zeal 12 to 18, Blessed Hammer 18+, with Holy Fire always on. Not Smite and not Charge.

### 2b. After the respec (Hammerdin, clvl 18 to 30)

SRC IVP (single source): respec at 18 refunds everything; spend 1 Hammer, 1 Vigor (plus the rest of Vigor later), 7 Blessed Aim, 1 Concentration; then every level 19 to 37 goes into Blessed Hammer; Vigor is the 2nd sink (clvl 23 Izual points); Charge at Nightmare Radament, Smite at Nightmare Den, Holy Shield and Concentration at Nightmare Izual. Maxroll's endgame build: 1 point each in Holy Shield, Cleansing, Redemption, Fanaticism; max Blessed Hammer, then Vigor, Concentration, Blessed Aim, Resist Lightning (SRC MRH). Rule: cast Hammers only with Concentration active (SRC MRP, MRH). Prerequisites and clvl: the repo says Hammer clvl 18 plus Holy Bolt, Concentration clvl 18 plus Blessed Aim (V in the repo's `skills.txt` notes; not re-fetched here). Hammer synergy: Concentration (UNVERIFIED for 1.14d from memory; MRH max order puts Concentration right after Vigor).

### 2c. Zealot / Fanatic (the other community leveling line)

SRC IVZ (single source, endgame spec, not a leveler): 20 Zeal, 20 Sacrifice, 20 Holy Shield, 20 Fanaticism, 1 each in prerequisites, Salvation optional. For Normal 1 to 30 the only real source is the Maxroll tab in 2a (Holy Fire plus Zeal at 12; Fanaticism is not a leveling aura). Fanaticism needs clvl 24 in vanilla (UNVERIFIED, from the usual skill table); so a Normal-to-30 Zealot runs Holy Fire or Might, not Fanaticism, until the mid 20s. IVZ's one useful fact for 1.14d: Phase Blade is the best Zeal base for speed (the -30 weapon speed; the Zeal 5 frames per hit breakpoint is D2R tooling, UNVERIFIED for 1.14d). Our `hammerdin_zeal` profile is the same two-stage idea.

### 2d. Stats

- MRP (SRC): clvl 2 to 5 all Vitality; clvl 6 one Dexterity, rest Vitality; 7 to 11 Vitality; 12 and 13 all Energy (Charge mana).
- IVP (SRC): 5 Vitality per level, 10 Strength at clvl 18 (respec), extra Strength at 24 and 25, Dexterity later for block. The first row ("5 Dexterity at clvl 2") looks like a table quirk.
- Endgame rule (CONSENSUS IVZ and MRH): Strength for gear, Dexterity for 75 percent block (130 to 170 on a Zealot), the rest Vitality, no Energy. Maxroll's Energy at 12 and 13 is a leveling exception.

### 2e. Auras and buffs

Might 2 to 11 (before Holy Fire is learned), Holy Fire from 6 and always on in fights (CONSENSUS MRP and IVP); Prayer is not in either leveling table (UNVERIFIED as a community choice; our plan buys it at clvl 4). After Hammer: Concentration only while casting Hammers, Holy Shield before combat, Vigor to run, Cleansing against curses, Redemption for sustain (SRC MRH). Fanaticism is for Zealot/hybrid.

### 2f. Mercenary

SRC MRM and MRH: Act 2 Desert Mercenary. In Normal only three auras are for hire: Prayer, Defiance, Blessed Aim; Thorns, Holy Freeze and Might open in Nightmare and Hell (SRC MRM, text "In Normal difficulty you only have access to 3 of the Auras"). `[D2R]` hire list; classic 1.14d Normal being Prayer, Defiance, Blessed Aim is UNVERIFIED but matches vanilla memory. Endgame choice is a Holy Freeze Insight merc (MRH). Act 1 Rogue (hired from Kashya at clvl 8 or after Quest 2) is the pre-Act-2 option (SRC MRM). Revival costs `min(int(hlvl*hlvl/2)*15, 50000)` (SRC MRM). The leveling pages themselves name no mercenary for Normal: UNVERIFIED which of Prayer, Defiance or an Act 1 Rogue they prefer.

### 2g. Potions, belt

SRC MRP: buy Life and Stamina potions after the Den, a Tome of Town Portal and Identify; a full inventory of potions for Charge's mana cost; Strangling Gas potions in the swap slot thrown at elite groups from clvl 6, restock by sell and rebuy. Belt column layout: no source (UNVERIFIED).

### 2h. Where to farm, and when to move on

Solo advice (SRC MRP, with MRL as the general guide):

| clvl | Where | Why |
|---|---|---|
| 1 to 5 | Den of Evil | first quest, free skill point (SRC MRP, MRL) |
| 5 to 13 | Stony Field / Tristram elites, Black Marsh, Forgotten Tower with the Countess (5 floors, at least 1 elite group per floor, rune drops) | SRC MRL, MRP; Tristram is optional |
| 13 to ~19 | Andariel (Catacombs 4), then Act 2: Farah belt, Radament, Halls/tombs | SRC MRP "Act 2-3 up to 19"; MRL tomb runs 13 to 20 |
| 20 to 25 | Travincal or Cow Level (party advice; the 25 target assumes Ancients) | SRC MRL, party-oriented `[D2R]` |
| 25+ | Normal Baal waves (party) | MRL; solo Normal progress to Act 4/5 is the usual substitute (UNVERIFIED) |
| Move on to Nightmare | around clvl 35 to 40 per MRP ("up to LVL 35" tab); MRL: "can leave a lot earlier than 40" | out of scope for Normal-30 |

Elite groups beat single monsters for XP (SRC MRP, MRB). Do the Countess in Normal and Nightmare for runes (CONSENSUS MRP, MRB).

### 2i. Gear and runewords while leveling

CONSENSUS MRP and the earlier notes (`docs/classes/paladin.md`): Scepter from Akara after the Den (the Maxroll list also wants a 2-socket scimitar); Steel (Tir + El) into a 2-socket scimitar, optional; Stealth (Tal + Eth) into 2-socket body armor by clvl 17; Ral runes in a 2-socket helm (Gemmed Cap); Paladin shields with 3 sockets or all-res; runewords never in magic bases; chipped gems re-roll a magic scepter for +Hammer; buy a Staff of Teleportation before clvl 24 (all SRC MRP). Check rings and amulets for +10 percent faster cast (MRP).

## 3. BARBARIAN

### 3a. Skill order, clvl 1 to 30

| clvl | MRB (Maxroll, Act 1 tab only) | IVB (Icy Veins "Singer" table) | Verdict |
|---|---|---|---|
| 2 | Bash | Bash | CONSENSUS |
| 3-4 | Mace Mastery x2 | Mace Mastery (3, 4, 5, Den point at 4) | CONSENSUS on Mace Mastery first (1.14d: Maxroll's preferred weapon is a Mace/Scepter) |
| Den | Bash | Mace Mastery | DISAGREE (minor) |
| 5 | save the point | Mace Mastery | DISAGREE (minor) |
| 6 | Double Swing + Leap | Double Swing | CONSENSUS on Double Swing at 6 (clvl requirement 6) |
| 7-11 | Double Swing x5 | Bash 7 to 14, 16, 17 | DISAGREE: MRB piles Double Swing, IVB piles Bash |
| 12-15 | Bash x4 | Bash; Leap at 15; Radament point on Bash | SRC |
| 18 | respec point | respec: Leap Attack, Leap, rest to Vitality | SRC IVB, odd; IVB then spends clvl 19 to 29 on Leap Attack |
| 30 | War Cry (post cow respec) | respec to War Cry, Natural Resistance, Increased Speed, Battle Command, Battle Orders x5, Battle Cry x13 | CONSENSUS on War Cry from clvl 30 |

Attack skill by clvl (CONSENSUS MRB and IVB intro): plain attack to clvl 5, Bash against tough monsters; Double Swing from 6 to the respec (with two weapons equipped, SRC MRB: "at this point you need to have 2 Scepters equipped"); no Frenzy and no Whirlwind before the respec. After the Cow Level respec War Cry is the main skill with Battle Command and Battle Orders always on (SRC MRB summary). This is the "Singer" route, not the Frenzy route (IVF is an endgame spec: 20 Frenzy, 20 Double Swing, a weapon mastery, 20 Battle Orders; it is not a leveling order).

Berserk, Whirlwind and Frenzy: Whirlwind needs a physical-immune answer (repo note, docs/classes/barbarian.md); Berserk is an endgame Elite hunter (MRB blurb). None of the fetched leveling pages uses them before clvl 30.

### 3b. Stats

- MRB (SRC): clvl 2 to 7 all Vitality; 8 to 10 Dexterity; 11 and 12 Strength; clvl 13 one Strength, four Vitality; 14 and 15 Vitality.
- IVB (SRC): Dexterity at 2, then mostly Vitality, Strength and Dexterity in the 8 to 12 band, then Vitality only; respec at 18 puts a total of 53 Strength, 35 Dexterity into the build.
- IVF (endgame, SRC): Strength for gear, Dexterity only if blocking, Vitality 250+, no Energy; Energy only while leveling if mana struggles (IVB does put 30 Energy into the War Cry respec). Strength: 1 percent damage per point (D2R/1.14d same, UNVERIFIED).

### 3c. Buffs

AS (classic, SRC): Battle Orders (Life, Mana, Stamina), Shout (Defense) and Battle Command (+1 to all skills) stack; cast Battle Command first. Only the last party warcry of each type holds. MRB: after respec keep Battle Command and Battle Orders up; War Cry is the damage skill. Before the respec no buff is in either leveling table (both put all skill points into attacks and masteries): our Shout and Battle Orders buys are a repo choice, not a community one.

### 3d. Mercenary

SRC MRM: Act 2 Desert Merc (Normal auras: Prayer, Defiance, Blessed Aim) is the commonly used one; Act 5 Barbarian merc (Qual-Kehk, needs Quest 2 done) Frenzy with Taunt and Iron Skin is the budget option (not available in Normal before Act 5); Act 1 Rogue Scout from Kashya. The MRB and IVB leveling pages name no merc. UNVERIFIED which one a Barbarian leveler should hire; the Barbarian itself is the melee tank so a Might/Prayer Act 2 merc is the vanilla answer (memory, UNVERIFIED).

### 3e. Potions, belt

SRC MRB: Stamina potions, Tome of Town Portal and Identify after the Den; Strangling Gas (and Choking Gas from poison shrines) thrown at elite groups from the swap slot; restock by sell and rebuy; Staff of Teleportation before clvl 24 (the Barbarian can still use it for movement).

### 3f. Where to farm

Same route as the Paladin (2h): Den, Stony Field plus the Tristram quest (Wirt's Leg for the Cow Level later), Countess, Andariel (SRC MRB). MRB act tabs: Act 1 to 15, Act 2 to 20, Acts 3 and 4 to 25, Act 5 to 31, then the Cow Level respec at 31 and Nightmare Act 1 to 40 (CONSENSUS with IVB respec at 30). Normal Act 5 is therefore the clvl 25 to 31 farm; "Barbarian arguably has the hardest time leveling by himself" (MRB closing paragraph).

### 3g. Gear and runewords

SRC MRB: two scepters from Akara (socket chipped gems that add damage); Stealth (Tal + Eth) in 2-socket armor; Nadir (Nef + Tir) in a 2-socket helm or two Ral runes; Malice (Ith + El + Eth) flail, or IVB's 3-socket flail with 3 Tal until clvl 30; Gemmed gloves and hunter's bow Ral mentions; swap to Crushing Blow gear against act bosses and Ancients. Mace Mastery matches the scepter and flail choice.

## 4. Compare with our data (read-only)

Sources: `internal/plandata/build-paladin-normal30-v2.json` (v2), `build-paladin_hammerdin_guide.json` (HG), `build-barbarian_melee_normal30.json` (BM), `build-barbarian_frenzy_guide.json` (BF), `internal/combat/classdata/profiles.json` (profiles, class entries paladin / paladin hammerdin / paladin hammerdin_zeal / barbarian / barbarian frenzy / barbarian warcry). Notation `(a:b)` = clvl a, b points.

### 4a. Paladin

| Item | Our value | Source value | Verdict |
|---|---|---|---|
| clvl 2 to 9 skills (v2) | Might, Sacrifice (3), Prayer (4), Might 5 to 9, Den point Might | Might (2), Sacrifice (3), Resist Fire (4, Den, 5), Holy Fire 6 to 9 | DIFFERS, moderate: community spends clvl 4 to 9 on Resist Fire plus Holy Fire (fire damage aura), ours on Might and Prayer. Our tag already says Holy Fire was dropped on purpose |
| clvl 10 | Smite | Smite (MRP) or Holy Fire (IVP) | agrees with MRP |
| clvl 11 | Holy Bolt (HAMMERORDER) | save (MRP), Holy Fire (IVP) | DIFFERS, minor; Holy Bolt 1 point is the Hammer prerequisite so it wastes 1 point only if we respec |
| clvl 12 to 15 | Zeal x4 (Charge 16) | Zeal at 12, Charge at 12 (MRP), Holy Fire 13 to 17 | agrees on Zeal at 12; differs on Charge timing (minor) and on Holy Fire after |
| Hammer start | 18 (no respec) | respec at 18 to 19 (CONSENSUS MRP tab "Respec to LVL 35" and IVP) | DIFFERS, large: community refunds everything, we keep ~12 points in Might/Prayer/Sac/Smite/Zeal/Holy Fire/Charge |
| Concentration | learned clvl 23 (v2), clvl 18 (HG) | with Hammer at the respec (1 point at 18, IVP); MRH "cast Hammer only with Concentration" | v2 DIFFERS, large (profiles bands expect Concentration at 18); HG agrees |
| Blessed Aim | 1 point at 22 (v2), 1 at 18 (HG) | 7 points at the respec (IVP); max after Vigor and Concentration (MRH) | differs, moderate |
| Vigor | not in v2 or HG | 1 point at respec, 20 points maxed second (IVP, MRH) | DIFFERS, minor for fights; matters for stamina and move speed |
| Respec | `respec.enabled false` (v2) | 1 free respec near 18 `[D2R]`; classic availability UNVERIFIED | open: depends on the classic quest rule |
| Stats | Str 2 Vit 3 per level early, Dex later | all Vit; Energy 12 and 13; Strength 10 at respec; Dex for 75 percent block later | differs, minor |
| Attack skill (profiles hammerdin) | Hammer 18+, Smite from 2, Attack | Zeal 12+, Hammer 18+, Smite for immunes | agrees on Hammer; differs on Smite as the clvl 2 to 17 attack (community: plain attack, Zeal from 12) |
| Auras (profiles paladin) | Prayer (rest 70 percent, fight 50 percent, 2 potions), Concentration, Holy Fire when crowded, Might | Holy Fire always, Might until 6, Concentration with Hammer | agrees on the Hammer band; differs on Prayer (community does not use it) |
| Mercenary | none in plandata JSON | Act 2 Prayer or Defiance, Holy Freeze Insight later | open: no merc data to compare |
| Where to farm | planner (not in these files) | Den, Countess, Andariel, Act 2 tombs | not compared |

### 4b. Barbarian

| Item | Our value | Source value | Verdict |
|---|---|---|---|
| clvl 2 to 5 skills (BM) | Bash x3, Axe Mastery 5 and Den | Bash 2, Mace Mastery 3 to 5 (IVB) or Bash then Mace 3 to 4 (MRB) | differs, moderate: ours is Bash-first; and Axe Mastery vs Mace (we use axe because the start weapon is an axe, U) |
| clvl 6 | Double Swing | Double Swing (+ Leap, MRB) | agrees |
| clvl 7 to 21 | Howl, Shout, Double Swing x2, Axe Mastery, Double Throw, Axe Mastery, Increased Stamina x2, Bash, Iron Skin x2, Axe Mastery, Bash x2 | MRB: Double Swing x5 (7 to 11), Bash x4; IVB: Bash x10 | DIFFERS, moderate to large: ours spreads about 7 points over Howl, Shout, Double Throw, Increased Stamina, Iron Skin that no leveling table buys |
| clvl 22 to 30 | Double Swing x2, Frenzy from 24, Battle Orders at 26 and 27 | Double Swing / Bash / Leap Attack until 30 (IVB), then respec to War Cry | DIFFERS, large: both sources never use Frenzy before the clvl 30 War Cry respec |
| Respec | `respec.enabled false`; profiles `warcry` band from clvl 30 | respec at clvl 30 (Cow Level, MRB; IVB) to War Cry plus Battle Orders and Battle Command | agrees on War Cry at 30 in profiles; no table implements the respec |
| Stats (BM) | Vit 5 to clvl 7, Dex 8 to 10, Str 11 to 13, then Vit | Vit 2 to 7, Dex 8 to 10, Str 11 and 12, Str+4 Vit at 13, then Vit (MRB) | agrees (our tag says V from Maxroll; confirmed) |
| Buffs (profiles) | Battle Orders f1, Shout f2, Battle Command f4 | Battle Command then Battle Orders always on after the respec (MRB); no buff before | differs, minor: community does not buy Shout or BO before clvl 30 |
| Attack skills (profiles barbarian frenzy) | Frenzy 24+, Double Swing 6+, Bash | Double Swing 6 to 30, War Cry 30+ | differs for Frenzy 24 to 29 |
| Leap | profiles list Leap Attack as a gap/escape move | MRB takes Leap at 6 (1 point) | agrees (minor) |
| Two weapons | profile weapon `any` | MRB: two scepters at clvl 6 for Double Swing | open: whether our bot buys and equips two weapons; check |
| Mercenary | none | Act 2 Desert Merc | open |
| Potions | not compared | Strangling Gas swap throw, Stamina potions | open: gas potions are a community damage tool we do not model |

## 5. Ranked data changes (not applied; evidence strength noted)

### 5a. Paladin, top 5

1. Respec at clvl 18 into Hammer (refund Might, Sacrifice, Prayer, Smite, Holy Bolt re-buy, Zeal, Holy Fire, Charge) and spend 1 Hammer, 1 Concentration, 7 Blessed Aim, 1 Vigor per IVP. Expected: roughly a dozen points move into the Hammer line at clvl 18 instead of sitting in the pre-18 skills (exact Hammer level per clvl not derivable from the text read, UNVERIFIED). Strong (two sources); blocked on whether classic 1.14d grants the respec and on bot support (UNVERIFIED).
2. Without a respec: move Concentration (1 point) to clvl 18 or 19 (HG does this; v2 waits to 23) so Hammers are not cast without the aura. Expected: higher Hammer damage during clvl 18 to 22 and no mismatch with the profile band. Medium (one source plus the engine's own band).
3. Buy Resist Fire (clvl 4 to 5, 3 points) and Holy Fire (6 to 9) instead of Might and Prayer in clvl 4 to 9. Expected: more damage vs the Might aura at the Den and Countess levels; fire resistance for the first 12 levels. Medium (CONSENSUS MRP and IVP); prior HAMMERORDER removed Holy Fire on purpose, so test before adopting.
4. Make plain Attack (Zeal from 12) the main skill for clvl 2 to 17 in the hammerdin and hammerdin_zeal profiles, with Smite only against tough or magic-immune targets. Medium (MRP, MRH); the sources never use Smite as a main attack.
5. Add Vigor (1 point) and Energy 12 to 13 (MRP): small QoL; low.

### 5b. Barbarian, top 5

1. Remove Frenzy and Double Throw from clvl 24 to 30; put those points into Double Swing and Bash; plan the clvl 30 respec (War Cry, Battle Orders, Battle Command, Natural Resistance, Increased Speed). Expected: higher single-skill damage for clvl 22 to 30 at the cost of the respec work; strong (CONSENSUS MRB and IVB on the Singer route).
2. Replace the clvl 7 to 21 filler (Howl, Shout, Increased Stamina, Iron Skin, Double Throw, Axe Mastery x3) with Double Swing and Bash (MRB) and the weapon mastery. Expected: Double Swing about 6 points by clvl 11 (MRB) versus 3 in ours; strong at that range (MRB).
3. Switch the weapon mastery to Mace/Scepter from clvl 3 and buy two scepters (or a flail) after the Den, or document why the axe is kept (the start weapon). Medium; community source; UNVERIFIED for 1.14d weapon availability.
4. Drop Shout and Battle Orders buys before clvl 30 (no source buys them); keep Battle Command and Battle Orders for the respec. Low to medium.
5. Throw Strangling Gas potions from the swap slot at elite groups (MRB, MRP). Not a data change; a combat-profile addition that lowers early-game risk: low.

## 6. Open questions

- Does classic 1.14d give a free respec, and where (Den, Act 4, Hell)? Needed before any respec row is trusted (UNVERIFIED).
- Maxroll's Act 2 to Act 5 tabs (clvl 14 to 31) were not readable; a headless dump of `https://maxroll.gg/d2/guides/paladin-leveling` and `barbarian-leveling` with all tabs would fill the clvl 14 to 30 column of 2a and 3a with a second source.
- Which mercenary do the community leveling pages hire for Normal (Prayer, Defiance, Might)? No page says.
- Blessed Hammer synergy and prerequisites in 1.14d: not re-checked here; defer to `docs/classes/paladin.md` and `docs/research/pal-skill-matrix.md`.
