# Community builds for Druid and Necromancer (1.14d view)

> status: research, 2026-11-30. Docs only, no data changed. Author: Claude (d2lod-bot research agent, internal run, branch `agent/builds-dru-nec`). Consumers: the plan tables (`internal/plandata`), class docs under `docs/classes/`. Sister docs: `docs/research/community-builds-2026-11-30.md`, `docs/research/sorc-guides-2026-11-30.md`.

Tags: SRC (URL) = one source read on 2026-11-30, paraphrased. CONSENSUS = two or more independent sources agree. DISAGREE = they differ. UNVERIFIED = no source read, or from memory. `[D2R]` = a D2R-only fact; every guide below is written for D2R (Season 16 pages dated Nov 2026), which shares the 1.14d skill tree. Skill names differ: D2R `Fissure` is 1.14d `Eruption`, `Summon Dire Wolf` is `Summon Fenris`, `Carrion Vine` is `Vines`, `Lycanthropy` is the Shape Shifting passive in the repo table. Tooling note: the D2R guides drop the 1.14d level gates for the endgame ("assumes clvl 75 before switching"), so every number below that is past clvl 30 is endgame information only.

## Sources (all fetched 2026-11-30 through a real browser, text read in full)

| Id | Page | Version |
|---|---|---|
| MX-FIS | https://maxroll.gg/d2/guides/fissure-druid | D2R S16 |
| MX-TOR | https://maxroll.gg/d2/guides/tornado-hurricane-druid | D2R S16 |
| MX-SUM | https://maxroll.gg/d2/guides/summon-druid | D2R S16 |
| MX-DLV | https://maxroll.gg/d2/guides/druid-leveling | D2R S16 |
| MX-NLV | https://maxroll.gg/d2/guides/necromancer-leveling | D2R S16 |
| MX-BSP | https://maxroll.gg/d2/guides/bone-spear-necromancer | D2R S16 |
| MX-NSU | https://maxroll.gg/d2/guides/summoner-necromancer-guide | D2R S16 |
| MX-PNV | https://maxroll.gg/d2/guides/poison-nova-necromancer | D2R S16 |
| IV-DLV | https://www.icy-veins.com/d2/druid-fastest-leveling-build | D2R, reviewed May 2025 |
| IV-NLV | https://www.icy-veins.com/d2/necromancer-fastest-leveling-build | D2R, reviewed May 2025 |
| IV-FUR | https://www.icy-veins.com/d2/fury-druid-build | D2R, updated to patch 2.8 |
| IV-BON | https://www.icy-veins.com/d2/bone-necromancer-build | D2R, updated to patch 2.8 |
| IV-POI | https://www.icy-veins.com/d2/poison-necromancer-build | D2R, updated to patch 2.8 |
| AS-NEC | Arreat Summit Necromancer strategy, https://classic.battle.net/diablo2exp/classes/necromancerstrat.shtml (summarised by a fetch tool) | LoD (Blizzard text) |
| CAP | repo `data/capabilities/capabilities.json` (schema `didle.cap/2`), `docs/capabilities.md`, `docs/agency.md` | repo, read 2026-11-30 |

Not reached or not used: the Arreat Summit Druid strategy page (404 at the classic URL; the archive snapshot was not read), Fandom and Fextralife (blocked), PureDiablo and Almar's (not read, no claim from them), Reddit (no claim), the Maxroll Fury, Shock Wave and Corpse Explosion pages (search listing only, not read), Icy Veins Wind, Fire and Summoner pages (only the Fire and Wind leveling table inside IV-DLV, and the Maxroll equivalents, were read). Everything about "Windy" (Arctic Blast) below is UNVERIFIED. The Maxroll skill-point sliders (clvl by clvl past 13) are not in the page text; clvl tables come from the Icy Veins leveling pages.

## 0. What the repo can run (read before the bot ratings)

- CAP (V, read in the repo): all 30 Druid and 30 Necromancer skills are rows, none carries `blocked: true`, every row has a `delivery` with a driver, so the computed tier is "experimental" (valid delivery, no green Proving Ground row; `docs/capabilities.md` says the same for "classes other than the Sorceress": short smoke runs only). The Druid and Necromancer rows are `S` (game knowledge, no `skills.txt` read on the box, `docs/capabilities.md` schema paragraph). Kinds in the table: Druid pets `summon/pet`, Wearwolf/Wearbear `utility/self`, Fury/Maul/Rabies/Hunger `damage/melee`, Shock Wave `damage/nova`, Tornado `damage/projectile`, Firestorm/Molten Boulder/Eruption/Volcano `damage/ground`, Armageddon and Hurricane `self`. Necromancer curses `curse/ground`, Teeth and Bone Spear/Spirit `damage/projectile`, Poison Nova `damage/nova`, Corpse Explosion/Poison Explosion `damage/ground`, Bone Prison/Wall `utility/ground`, golems/Revive/skeletons `summon/pet`.
- Known broken or unproven on the d2d build (SRC `docs/capabilities.md`, table lines read 2026-11-30): nothing Druid or Necromancer has run on d2d or in a game. Nova-shaped skills are the watch item: Frost Nova hits a monster many times per cast on stock d2d (hit-once fix only in a fork and upstream PR, not re-soaked), and Chain Lightning/Lightning are Known broken. Poison Nova and Shock Wave share the nova shape; whether they re-hit is UNVERIFIED. Curses on immune monsters: d2d adds a full curse on an immune (PR #160, open, same table). Mercenary hire, revive and feed are "Experimental". Nothing past Normal Act 1 has been played by the bot ("Quests, Acts 2 to 5 ... Not yet verified"). Teleport hops are proven for the Sorceress only.
- Consequence for ratings below: a skill the bot must cast by itself and re-cast on a timer (Frozen Armor recast is proven live for the Sorceress) is the best-understood pattern; summons, shapeshift forms, curses and corpse targeting are new patterns with zero live proof. Ratings are a judgement from skill shape, not a test result (UNVERIFIED).
- 1.14d gates from CAP (S): Druid Firestorm 1, Molten Boulder 6, Eruption 12, Cyclone Armor 12, Twister 18, Volcano 24, Tornado 24, Hurricane 30, Armageddon 30; Raven 1, Spirit Wolf 6, Oak Sage 6, Fenris 18, Heart of Wolverine 18, Vines 24, Grizzly 30; Wearwolf 1, Wearbear 6, Feral Rage 12, Maul 12, Rabies 18, Fire Claws 18, Shock Wave 24, Hunger 24, Fury 30. Necromancer Teeth 1, Raise Skeleton 1, Corpse Explosion 6, Clay Golem 6, Iron Maiden 12, Golem Mastery 12, Skeletal Mage 12, Bone Spear 18, Poison Explosion 18, Blood Golem 18, Bone Prison 24, Iron Golem 24, Decrepify 24, Poison Nova 30, Bone Spirit 30, Revive 30, Lower Resist 30. So no endgame skill of any build below exists before clvl 18 (Bone Spear) and most come online at 24 to 30.

## 1. Cross-build facts (clvl 1 to 30, Normal)

- CONSENSUS (IV-DLV, MX-DLV, IV-FUR): every Druid build levels as an Elemental (fire) Druid: Firestorm 1 point per level from clvl 2 (5 by clvl 5, plus one from the Den of Evil quest), 2 into Molten Boulder at clvl 6-7, back to Firestorm to about 11-12 points, then all into Fissure (1.14d Eruption) from clvl 12 (IV-DLV table: Fissure through clvl 31 on a 12-31 run; MX-DLV: Firestorm clvl 1-5, Molten Boulder 6-7, Firestorm 8-11, Fissure 12-13). Stats: Vitality except Strength at clvl 9-10 (IV-DLV) or 12-13 (MX-DLV). Nobody levels a Summoner, Wind or Werewolf Druid from scratch: SRC IV-FUR "not a starter character". [D2R] Fissure carries a 2 s cooldown in the Maxroll text (MX-FIS); whether 1.14d Eruption has one is UNVERIFIED (memory says it did not), so Eruption's value in 1.14d may differ from these guides.
- CONSENSUS (IV-NLV, MX-NLV, IV-BON, IV-POI): every Necromancer levels as a Teeth then Bone Spear caster. Teeth from clvl 2 (5 points by clvl 5), 1 Clay Golem at clvl 6, Teeth to 10, 1 Amplify Damage at 11, 1 Iron Maiden at 12 (MX-NLV and IV-BON suggest putting those two into Teeth if a +skills wand is bought), Teeth again at 13-17 with 1 Corpse Explosion at the Radament point (IV-NLV: clvl 15; IV-BON: clvl 13), Bone Spear from clvl 18. Stats: Energy at 2-3 (MX-NLV), then Vitality, Strength at 9-10 or 12-13. The Normal boss trick (MX-NLV): Iron Maiden on the boss then recast Clay Golem beside it every time it is hit (thorns damage); SRC only, bot-hard.
- Quest points (SRC IV-DLV, IV-NLV, D2R): Den of Evil +1 skill, Radament +1 skill, Lam Esen's Tome +5 stat, Izual +2 skills. Same in 1.14d (UNVERIFIED for the exact count; the quest rewards table of `community-builds-2026-11-30.md` source A2 gives Den of Evil only).
- Respec: 1.14d gives one free respec (Den of Evil reward, `community-builds-2026-11-30.md` section 1, SRC A2, W1 snippet). The D2R guides assume 3 respecs [D2R, Token of Absolution], so any "respec at clvl X into build Y" below needs checking against a single respec in 1.14d. Where the respec lands: IV-NLV respecs at clvl 28 (into Bone Prison, Wall, Corpse Explosion, spending the Teeth points back to Spear); IV-DLV respecs at clvl 45 (into Hurricane/Tornado/Cyclone Armor, Normal to 44 as Fire); IV-FUR respecs at clvl 30+ (into Werewolf); IV-POI at clvl 30 (into Poison Nova); MX-DLV says the Wind respec is "before Mephisto in Nightmare". DISAGREE on the timing, all agree the respec is after Normal for Wind and Poison and around the end of Normal for Bone.
- Mercenary (CONSENSUS across IV-BON, IV-FUR, IV-POI, MX-TOR, MX-SUM, MX-PNV): Act 2 Desert Guard, Might (offensive) or Holy Freeze (defensive), Insight on his weapon for mana. Both appear in Nightmare only; the Act 2 Normal choices are Defiance and Prayer (SRC, `community-builds-2026-11-30.md` W3 snippet). The guides' Normal-difficulty recommendation: UNVERIFIED (none gives one; MX-FIS says "Insight" for the starter merc).
- Gear plan for a solo run that reaches clvl 30 (SRC MX-DLV, MX-NLV, D2R and 1.14d agree on the rune items): farm The Countess (Black Marsh, Act 1) for Tal, Eth, Tir, Ral; make Stealth (Tal-Eth) in a 2-socket body armour, Ral in a helm; Staff of Teleportation or Teleport charges before clvl 24; Lore and Leaf need Normal-quality bases. Fast cast rate matters for Necromancer (75% breakpoint in IV-BON, 125% endgame).

## 2. Druid builds (five)

### D1. Fire Druid, Fissure/Eruption (leveling and clear)
- Role: leveling to Nightmare Act 3, then mob clear (SRC MX-FIS, IV-DLV). Strong in dense areas (Cow level, Stony Tomb), weak in single-target (SRC MX-FIS), Firestorm for bosses.
- Core skills (MX-FIS endgame): 1 point each in Oak Sage (last), Raven, Spirit Wolf, Dire Wolf (Fenris), Grizzly; max Fissure, Firestorm, Volcano, Molten Boulder, Armageddon, Oak Sage. Skill order and clvl: IV-DLV table above (Firestorm 2-5, Den of Evil Firestorm, Molten Boulder 6-7, Firestorm 8-11, Eruption 12 onward, Radament point to Firestorm, Izual two to Firestorm), clvl 24 Volcano is available but IV-DLV buys it only at clvl 39-44. Respec at the Wind switch (IV-DLV 45).
- Stats: Vitality, Strength only to wear gear (SRC MX-FIS, IV-DLV: Strength at clvl 9-10).
- Gear: Insight on the merc (SRC MX-FIS); Lower Resist wand for fire immunes (Nightmare Drognan, SRC); Flame Rift, Infinity, Ravenlore, Phoenix endgame [D2R/runewords from 1.10, not clvl 30]. Normal under clvl 30: Stealth, Ral helm, +skills pelt (SRC MX-DLV).
- Comes online: clvl 12 (SRC IV-DLV, MX-DLV) with Eruption; falls off Nightmare Act 4 (IV-DLV).
- Strengths: simple ground-cast, no summons needed (the 5 pets are optional). Weaknesses: fire immunes (Volcano and Molten Boulder do physical, SRC MX-FIS), low mobility, mana hungry (UNVERIFIED for Eruption).
- Mercenary: Act 2 Insight (SRC MX-FIS).
- Bot suitability: 4/5. Ground cast on a hostile pack, no state to manage, the same shape as the Sorceress's bolts but with area placement (the `ground` shape is already used by Blizzard-like skills in CAP); see below for fire-immune handling.

### D2. Tornado/Hurricane Wind Druid (clear, MF)
- Role: versatile MF clearer (SRC MX-TOR, IV-DLV), needs Enigma for full potential.
- Core: 1 point Oak Sage, Spirit Wolf, Dire Wolf, Grizzly; max Tornado, Hurricane, Cyclone Armor, Twister, Oak Sage (SRC MX-TOR). 1.14d gates: Twister 18, Tornado 24, Hurricane 30, Cyclone Armor 12.
- Order: IV-DLV spends Fire to clvl 44 then respecs 16 into Hurricane, 20 into Tornado, 15 into Cyclone Armor at clvl 45 (SRC); 1.14d single respec means the respec is a one-shot decision. Stats: Vitality, Strength and Dexterity only for gear (SRC MX-TOR).
- Gear: Enigma (Teleport) and +skills; a Staff of Teleportation otherwise; Act 2 Insight or an Act 5 merc with Lawbringer (SRC MX-TOR).
- Comes online: clvl 24 (Tornado) with real power at Hurricane clvl 30 and a clvl 45 respec in the guides. Strengths: tanky (Cyclone Armor, Grizzly, Oak Sage). Weaknesses: Tornado is hard to aim, reliant on Enigma, physical-immune walls need Bone Break [D2R], Decrepify merc.
- Bot suitability: 3/5. Hurricane and Cyclone Armor are timers like Frozen Armor, but Tornado's path is random and needs "telestomp" positioning. Aim: UNVERIFIED how d2d moves the Tornado projectile.

### D3. Summon Druid (support, boss)
- Role: passive, easy, elite hunter; weak density clear and low damage (SRC MX-SUM).
- Core: 1 point Oak Sage, Werebear, Shock Wave, Vines; max Raven, Dire Wolf (Fenris), Grizzly, Spirit Wolf, Heart of Wolverine (SRC MX-SUM). Ravens 5, Spirit Wolves 5, Dire Wolves 3, Grizzly 1; [D2R] the guide says all pets can be out at once since patch 2.4, UNVERIFIED for 1.14d.
- Order: not given for clvl 1-30; use the Fire leveling table and respec later. Stats: Strength for gear, rest Vitality (SRC MX-SUM).
- Gear: Teleport charge staff, Insight Act 2 Might merc; Hustle level 1 Fanaticism is also suggested (SRC MX-SUM).
- Online: Grizzly is clvl 30, Fenris 18, Spirit Wolf 6, Heart of Wolverine 18 (CAP, S). The guide says a clvl 75 base is expected.
- Strengths: safe, minimal gear. Weaknesses: clunky pet AI, bad density, physical immunes need Decrepify.
- Bot suitability: 3/5. Casting is easy but pets die and need recast, the bot must count them (Raven/wolves/bear/Oak/Heart = up to 5 timers). No pet-count read has been proven; "summons in town" is a hazard.

### D4. Fury Werewolf Druid (melee)
- Role: single-target melee (SRC IV-FUR: better on bosses than crowds, careful in the Chaos Sanctuary).
- Core: max Werewolf, Lycanthropy, Fury, 1 Feral Rage, Oak Sage 20, 1 point to all prerequisites (SRC IV-FUR). Fury is clvl 30 in 1.14d (CAP), so there is no Fury before clvl 30.
- Order: Elemental leveling to clvl 30+, then respec to Fury (SRC IV-FUR); Maul and Feral Rage (clvl 12) are the earlier melee options UNVERIFIED as leveling skills in this build.
- Stats: enough Strength and Dexterity for gear, rest Vitality (SRC IV-FUR). Gear: Grief, Stormshield, Fortitude, Jalal's Mane, Raven Frost, Highlord's Wrath, Ribcracker for damage (SRC IV-FUR, endgame [D2R] list).
- Comes online: clvl 30 plus a respec. Weaknesses: shapeshift lock (no Teleport or town portal while a wolf), needs Cannot Be Frozen past Normal (SRC IV-FUR), crowds.
- Mercenary: Might or Holy Freeze Act 2 with a Reaper's Toll (SRC IV-FUR).
- Bot suitability: 2/5. A melee skill is not hard, but the form is a state: the bot must enter the form after every town trip, cannot cast Teleport or buffs or open a portal in form, and Lycanthropy is a timed form. None of that exists in the repo (`Wearwolf` is a `utility/self` row).

### D5. Wind Druid, Arctic Blast ("Windy") variant (1.14d era)
- UNVERIFIED. No source read. Memory: 1.10-1.14 Windy Druids used Twister/Tornado and Arctic Blast (cold, clvl 6, `projectile` in CAP, ranged and short) with Cyclone Armor; Arctic Blast is a poor leveling skill without synergies and is not recommended by any guide read (MX-DLV, IV-DLV, IV-FUR all pick Firestorm/Fissure). Do not adopt before a source is read.
- Bot suitability: n/a (UNVERIFIED), treat as "D2 with Arctic Blast instead of Tornado".

## 3. Necromancer builds (five)

### N1. Teeth to Bone Spear leveler (the leveling spine of all Necromancers)
- Role: leveling to Normal end (SRC IV-NLV, MX-NLV, IV-BON): IV-NLV calls Bone the fastest Necromancer.
- Order (SRC IV-NLV): Teeth 2-5 and Den of Evil, Clay Golem 6, Teeth 7-10, Amplify Damage 11, Iron Maiden 12, Teeth 13-17, Corpse Explosion 1 (Radament), Bone Spear 18-27 (11 points by 28). MX-NLV: Teeth to Level 13, Bone Armor 14, Bone Wall 15-16, Corpse Explosion 17, Bone Spear 18 on (search snippet, S, the page's slider is not in the text). DISAGREE minorly on clvl 14-17.
- Stats: Energy 2-3 (MX-NLV only; IV-NLV is Vitality), Vitality, Strength 9-10 and 20-21 (IV-NLV). DISAGREE on Energy.
- Gear: +Teeth wand (3,500 gold for +2, 5,500+ for +3, MX-NLV), Stealth, Gemmed helm for mana, Ring/Amulet of the Apprentice for FCR to 75% (SRC MX-NLV).
- Comes online: clvl 2 with Teeth, Bone Spear from clvl 18.
- Strengths: ranged magic damage, one skill for most of Normal. Weaknesses: slight lack of damage early (SRC IV-BON), mana (Energy not bought in IV-NLV).
- Respec: IV-NLV clvl 28 into Prison, Wall, Corpse Explosion and Spirit later. Bone Spirit is clvl 30, so before 30 the build is only Teeth then Spear.
- Mercenary: Act 2 Might or Holy Freeze (Nightmare, SRC IV-BON); in Normal UNVERIFIED.
- Bot suitability: 4/5. A projectile with a target, same driver class as Fire Bolt (CAP `projectile`), golem recast. Teeth "doesn't shotgun" (MX-NLV, hits one target per tooth), a plus for hit-once concerns.

### N2. Bone Spear / Bone Prison / Corpse Explosion (clear, endgame)
- Role: endgame clear and farm (SRC MX-BSP, IV-BON). Core: max Bone Spear, Bone Prison, Bone Wall, Bone Spirit, Teeth, 1 Clay Golem, Decrepify, Life Tap (SRC MX-BSP); IV-BON also adds 20 Teeth and Corpse Explosion and 1 Amplify Damage.
- Order: N1 to clvl 28 (Bone Spear, then Prison 24, Wall, Spirit 30; IV-NLV: Prison 38-48, Wall 49-59, Spirit 60-75 in the levelling table).
- Stats: enough Strength for gear (about 150 total, IV-BON), rest Vitality, no Energy.
- Gear: wand with +Bone Spear, Spirit shield with FCR 35% (75% breakpoint), Stealth/Lore/Ancients' Pledge early (SRC MX-BSP); endgame Enigma, Harlequin Crest [D2R lists, same runewords in 1.14d].
- Online: clvl 18 (Bone Spear), Prison at 24, Spirit at 30 (CAP).
- Strengths: three damage types (magic spear, fire/physical Corpse Explosion), safe with Bone Armor and Prison. Weaknesses: Bone Prison can box the Necromancer in without Teleport (SRC MX-BSP), "high average APM", spear wants corridors.
- Bot suitability: 3/5. Bone Spear is a line projectile (aim at the pack), but Prison/Wall are `ground` casts around a target and are a self-trapping hazard; Corpse Explosion needs a dead-monster target and Amplify Damage first (curse, `curse/ground`); corpse-target handling does not exist in the repo (UNVERIFIED).
- Mercenary: tank and Meditation source: Insight, Treachery (SRC MX-BSP).

### N3. Summoner (Skeleton/Golem/Revive + Corpse Explosion)
- Role: safe, slow ramp, wide farming (SRC MX-NSU, AS-NEC "Summoning ... Golems are the strongest minions").
- Core: 1 point each in Iron Golem, Summon Resist, Decrepify, Dim Vision, Lower Resist, Revive; max Raise Skeleton, Skeleton Mastery, Corpse Explosion, Bone Prison, Bone Wall (SRC MX-NSU). Amplify Damage and Life Tap are the curses; Terror clears trash.
- Order: N1 to clvl 27, then a respec. 1.14d gates: Raise Skeleton 1, Skeletal Mage 12, Iron Golem 24, Decrepify 24, Revive 30. So Revive and the Iron Golem swap come at clvl 24-30 (CAP, S).
- Stats: Strength for gear, rest Vitality (SRC MX-NSU).
- Gear: the 125% FCR breakpoint, Teleport for repositioning minions, Infinity merc [D2R wording, rune from 1.10].
- Online: slow; minion damage scales with skeleton level and +skills, no clvl given (MX-NSU: "slow to ramp"). Solid by Nightmare (UNVERIFIED).
- Strengths: nearly untouchable behind minions, Revive for boss damage. Weaknesses: gear dependent, positioning of pets, minions get "stuck" after Teleport (SRC MX-NSU).
- Mercenary: Insight or Infinity, Act 2 (SRC MX-NSU).
- Bot suitability: 2/5. Summons need corpses, counts and recasts (Skeleton, Mage, Golem, Revive timers), curses must be refreshed, Corpse Explosion needs a corpse target. Last-hit rules: AS-NEC says some item effects do not trigger when a minion makes the kill.

### N4. Poison Nova Necromancer (AoE clear)
- Role: density clear, strong in the Pit and Cows, poor single target (SRC MX-PNV, IV-POI).
- Core: 1 point Amplify Damage, Lower Resist, Bone Armor, Skeleton Mastery, Revive, Golem Mastery, Summon Resist, Iron Golem; max Poison Nova, Poison Explosion, Poison Dagger, Corpse Explosion (SRC MX-PNV; IV-POI: Poison Dagger 20, Poison Explosion 20, Poison Nova 20, Corpse Explosion 1-20, Lower Resist 1).
- Order: N1 to clvl 28-30, respec at clvl 30 into the nova line (SRC IV-POI). Poison Nova itself is clvl 30 (CAP, SRC IV-POI), Poison Explosion 18, so before 30 the build equals N1.
- Stats: Strength for gear, rest Vitality, no Energy (SRC IV-POI, MX-PNV).
- Gear: Insight Iron Golem (Meditation), Death's Web, Harlequin Crest, Trang-Oul's Wing [D2R-era unique choices, items from 1.10 on], starter 75% FCR; Poison Sunder Charm is a D2R feature [D2R].
- Online: clvl 30 plus respec. Strengths: three damage types, no corpse needed for the first hit. Weaknesses: weak starter, best-in-slot rare, bad bosses (SRC MX-PNV).
- Mercenary: Act 2 Might with Insight (SRC MX-PNV).
- Bot suitability: 3/5. Poison Nova is a self-centred nova (cast, step back, repeat); the rotation Lower Resist, Poison Nova, Amplify Damage, Corpse Explosion is 4 casts with 2 curse timers (SRC MX-PNV); d2d nova hit-once behaviour is UNVERIFIED for Poison Nova (see section 0). Needs a clvl 30 respec.

### N5. Corpse Explosion and curse Necromancer (CE-focused, support)
- Role: only partly separate in 1.14d guides: the Summoner (N3) and Poison Nova (N4) builds already use Amplify Damage + Corpse Explosion as the finisher (SRC MX-NSU, MX-PNV, IV-BON). A pure CE or Curse build was not read (Maxroll mirror search listing only), so this entry is the leveling hybrid: Teeth plus 1 point each into Amplify Damage, Iron Maiden and Corpse Explosion until clvl 17, as in IV-NLV and MX-NLV.
- Bot suitability: 3/5, same as N2 for the CE part; the curse-before-CE order is the new pattern. UNVERIFIED as a standalone build.

## 4. Summary table

| Build | Role | Online at | Bot suit. (1-5) | Why |
|---|---|---|---|---|
| D1 Fire/Eruption Druid | Leveling, clear | clvl 12 | 4 | ground cast, no state, same as the Sorceress pattern; fire immunes need Volcano/Boulder |
| D2 Tornado/Hurricane | Clear, MF | clvl 24, 30 | 3 | Hurricane/Cyclone Armor are timers, Tornado aim random, Enigma-reliant |
| D3 Summon Druid | Support, boss | clvl 18-30 | 3 | easy casting, 5 pet timers to track, pets die |
| D4 Fury Werewolf | Melee boss | clvl 30 + respec | 2 | form state, no cast in form, town trips |
| D5 Arctic Blast ("Windy") | unverified | n/a | n/a | no source read |
| N1 Teeth to Bone Spear | Leveling | clvl 2, 18 | 4 | projectile like Fire Bolt, golem recast, no Energy needed |
| N2 Bone Spear/Prison/CE | Clear, endgame | clvl 18-30 | 3 | spear easy, Prison traps self, CE needs corpse target |
| N3 Summoner | Safe, slow | clvl 24-30 | 2 | corpse-bound pets, curses, positioning |
| N4 Poison Nova | AoE clear | clvl 30 + respec | 3 | nova rotation with curses; d2d nova behaviour unverified |
| N5 CE and curse hybrid | Support | clvl 6 | 3 | curse-then-CE order, corpse targeting |

## 5. Which fit d.idle best

- Best two: N1 (Teeth then Bone Spear) and D1 (Fire/Eruption), because both are the leveling lines every guide agrees on up to clvl 30 and need no summons, forms or corpse targeting; a bot built only from the existing projectile and ground drivers can run them. UNVERIFIED live: the Necromancer and Druid rows are `S`, so a first step is a Proving Ground row for Teeth and Firestorm/Eruption.
- Next: N2 and N4 once a corpse-target rule and a curse timer exist (Amplify Damage, Lower Resist); Poison Nova needs a check that d2d does not re-hit monsters (Frost Nova precedent).
- Later: D2, D3 (pet counting) and N3, then D4 (shapeshift state), last.
- Quest and respec fit: with one free respec (1.14d, Den of Evil) the cleanest respec-free plans are Bone (no respec until the end of Normal) and Fire (respec at the Wind switch). The "Poison at clvl 30" and "Fury at clvl 30" plans spend the single respec.
- Not found, ask: no source here gives a Normal-only (clvl 1-30) mercenary recommendation for either class, nor the 1.14d Eruption mana cost or cooldown. Both are open questions for the SME or a live probe.

## 6. Notes for the coordinator

- The Fire build uses `Eruption` in this repo's table; Maxroll/Icy Veins write `Fissure`. The plan table name must be the 1.14d one.
- Summon naming: `Summon Dire Wolf` equals `Summon Fenris`, `Carrion Vine` equals `Vines`.
- No glossary or ADR change proposed.
