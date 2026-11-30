# Community builds survey: Sorceress and Paladin (5 each) for a solo offline 1.14d player

> status: research, 2026-11-30. Docs only; no Go, no data change. Consumer: the plan tables and class docs (`docs/research/community-builds-2026-11-30.md` is the Normal-to-clvl-30 companion; read it for Hammerdin, Zealot and cold-Sorceress leveling detail). Author: Claude (internal agent run, card builds-sor-pal).

## How to read this

Tags (access date 2026-11-30 for every web source): SRC (one source says it, URL given), CONSENSUS (two or more independent sources), DISAGREE, UNVERIFIED (U: from my memory of 1.14d, no source fetched). `[D2R]` marks a fact that only exists in Diablo II: Resurrected (the community guides are almost all D2R now); classic 1.14d is the target.

Sources actually fetched:

| Id | Source | Version |
|---|---|---|
| H1 | Arreat Summit skill pages, mirror: https://classic.hiveworkshop.com/diablo2exp/skills/sorceress-cold.shtml (also `-lightning`, `-fire`, `paladin-combat`, `paladin-offense`, `paladin-defense`) | LoD (Blizzard text; skill level charts) |
| H2 | Arreat Summit class strategy (Wayback): https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/classes/sorceressstrat.shtml and `paladinstrat.shtml` | LoD |
| X1 | Maxroll Blizzard Sorceress https://maxroll.gg/d2/guides/blizzard-sorceress | D2R S16 |
| X2 | Maxroll Fire Ball Meteor Sorceress https://maxroll.gg/d2/guides/meteor-sorceress | D2R S16 |
| X3 | Maxroll Lightning Sorceress https://maxroll.gg/d2/guides/lightning-sorceress | D2R S16 |
| X4 | Maxroll Frozen Orb Sorceress https://maxroll.gg/d2/guides/frozen-orb-sorceress | D2R S16 |
| X5 | Maxroll Nova Sorceress https://maxroll.gg/d2/guides/nova-sorceress-guide | D2R S16 |
| X6 | Maxroll Zeal Paladin https://maxroll.gg/d2/guides/zeal-paladin | D2R S16 |
| X7 | Maxroll Smite Paladin https://maxroll.gg/d2/guides/smite-paladin | D2R S16 |
| X8 | Maxroll Fist of the Heavens Paladin https://maxroll.gg/d2/guides/fist-of-the-heavens-paladin | D2R S16 |
| X9 | Maxroll Holy Fire Paladin https://maxroll.gg/d2/guides/holy-fire-paladin | D2R S16 |
| C1 | `docs/research/community-builds-2026-11-30.md` (Maxroll M1 to M4, PureDiablo P1, d2runewizard R1, Almar G1, Arreat A1 to A3, all read 2026-11-30) | mixed |

Not reached: Icy Veins, Fandom, Fextralife, Reddit (no fetch; no Reddit claim below). The Maxroll gear tabs and skill planners are collapsed widgets in the page text, so item lists below come from the prose of each guide plus U memory, and say so. All five Sorceress and all five Paladin pages above are D2R Season 16 text; where the build depends on a D2R patch change it is flagged.

Facts used by every build:
- Skill levels and prerequisites (V, H1 plus `data/capabilities/capabilities.json`, whose Sorceress rows are V from skills.txt and Paladin rows S): Sorceress Blizzard 24 (Frost Nova + Glacial Spike), Frozen Orb 30 (Blizzard), Meteor 24 (Fire Ball + Fire Wall), Fire Ball 12, Lightning 12, Chain Lightning 18, Nova 12 (Static Field), Teleport 18 (Telekinesis), Static Field 6, Energy Shield 24, Hydra 30 (Enchant), the three Masteries 30. Paladin Holy Bolt 6, Zeal 12 (Sacrifice), Charge 12 (Smite), Blessed Hammer 18 (Holy Bolt), Vengeance 18, Holy Shield 24 (Charge, Blessed Hammer in the table), Conversion 24, Fist of the Heavens 30, Holy Fire 6 (Might), Concentration 18 (Blessed Aim), Fanaticism 30 (Concentration), Conviction 30 (Sanctuary), Salvation 30, Vigor 18, Meditation 24.
- Respec (C1, SRC A2 Blizzard text 2010 snapshot, S for the 1.13 detail): the Den of Evil quest gives one free respec (stat and skills) plus 1 skill point; the community-valid choices are to hold it and spend it at clvl about 18 to 30, or to plan without one. D2R's "3 respecs" (X-guides) and Tokens of Absolution are `[D2R]`, treat as absent in 1.14d.
- Bot blocked list (data/capabilities/capabilities.json, schema didle.cap/2, read in this worktree): Lightning and Chain Lightning (d2d deviation) and Paladin Charge (driver none). Proven-live skills for the Paladin (docs/probes/paladin-proof-2026-11-29.md, 3 seeds): Attack, Zeal, Might, Prayer GREEN 3 of 3; Holy Fire GREEN 2 of 3; Blessed Hammer, Concentration, Thorns, Holy Shield and Charge RED (not learned by the plan in the run, or no driver). For the Sorceress see `docs/capabilities.md`: Fire Bolt and Charged Bolt are the experimental early attacks; Teleport hops are proven for navigation.
- A caution that applies to the Sorceress guides: "Blizzard and Frozen Orb have a cooldown that cannot be reduced" is `[D2R]` wording in X1 and X4 (SRC). In 1.14d I recall Blizzard having a long fixed cast delay and Frozen Orb a short one (U); the Arreat Summit "Casting Delays" page (H1 nav) would settle it and was not read.

---

## SORCERESS

### S1. Blizzard (cold) - the classic Hell clearer and boss killer

- Role: boss and Hell clear from clvl about 30, good magic find at endgame. SRC X1 calls it the best "starter" for a ladder, "very squishy", needs kiting and specific Faster Cast Rate breakpoints; CONSENSUS with the cold Sorceress notes in C1 (nobody levels pure cold from clvl 1).
- Core skills: Blizzard (main), Glacial Spike (freeze, AoE), Ice Blast (single target filler), Ice Bolt (synergy), Cold Mastery, Teleport, Static Field (1 point or heavily for immunes), Frozen Armor, Warmth 1, Telekinesis 1 (all SRC X1). Synergies in 1.14d: Blizzard gets Ice Blast, Ice Bolt, Frost Nova, Glacial Spike (U, 1.14d table; X1 order matches: Glacial Spike, Ice Blast, Ice Bolt).
- Skill order, clvl milestones to 30 (a LEVELING path, since a pure cold start is weak): SRC M3 via C1: Charged Bolt 2-4, save at 5, Frost Nova and Static Field 6, Static 7-9, Telekinesis 10, Frozen Armor 11, Nova 12-26, Teleport 18, respec at 26 into Static 5, Teleport 1, Frozen Armor 1, Ice Blast 7, Glacial Spike 9, Blizzard 3, then Blizzard 27-35 with Cold Mastery at 30 `[D2R]` numbers (Nova leveling is helped by a D2R 2.4 Static Field synergy, see S5). 1.14d-consistent alternative (CONSENSUS C1, G1): Fire Bolt or Charged Bolt then Fire Ball from 12 to the respec at 24-26, because pure Ice Bolt/Blast at clvl 6 to 20 is weak. Endgame allocation (SRC X1): 1 point each in Static Field, Telekinesis, Teleport, Frozen Armor, Warmth; then max Blizzard, Glacial Spike, Ice Blast, Ice Bolt, Cold Mastery; leftover into Static Field. 1.14d classic builds usually max Blizzard first, then Glacial Spike, then Cold Mastery (U).
- Stats (SRC X1 and X4): Strength and Dexterity only to equip, rest Vitality. Classic habit: some Energy early (H2 says the Sorceress is the energy-hungry class).
- Gear (S, prose of X1 plus U): Spirit (shield and sword), Stealth, Lore, Ancients' Pledge, Insight on the mercenary; Fire/Cold resist from charms; FCR (63%, 105% breakpoints per X2 text) and FHR are the stats that matter. Teleport Staff for the climb to 18-24. `[D2R]` only: Hearth, Terror Zones and the Cold Rupture charm (Call to Arms exists in 1.14d).
- Strengths: wipes packs with single casts, freezes, strong in Hell. Weaknesses: cold-immune monsters (X1: "slow against cold immunes"), no real defences, needs kiting.
- Online at: clvl 24 (Blizzard 1) but a respec build is only comfortable around clvl 30-35 (S/U, no guide gives an hour number; X1 assumes clvl 75 as the entry point `[D2R]`).
- Respec: hold the Den respec (or use Maxroll-style planning at 24-26) and put everything into the cold tree at one go; SRC M3 respecs at 26.
- Mercenary: Act 2 Defiance or Prayer in Normal (SRC H2: Act 2 hirelings "great for getting the Sorceress through Normal"), Might Act 2 in Nightmare/Hell to help cold-immunes (SRC X1), Insight for mana (SRC X1).
- BOT SUITABILITY: 3. Needs point-targeted cast at a spot ahead of the enemy, kiting range control, mana potions and a teleport reposition; Blizzard is a stationary ground effect so the bot must not walk through it. No blocked skill; cold-immune handling needs a second damage type (Static Field is the SRC answer).

### S2. Fire Ball / Meteor (fire)

- Role: leveling and Act boss/clear; SRC X2 calls it a top ladder starter and "high skill cap".
- Core skills: Meteor (main), Fire Mastery, Fire Ball, Fire Bolt (synergy to Fire Ball and Meteor: +16% per level, V H1 text), Inferno, Enchant (mercenary fire), plus Static Field, Telekinesis, Teleport, Frozen Armor, Warmth (all SRC X2).
- Skill order, to clvl 30 (1.14d-consistent): Fire Bolt early (the Sorceress starts with a +1 Fire Bolt staff, V H1 text; "keep in mind Fire Ball is available at level 12"), Fire Ball from clvl 12, Static Field, Teleport at 18, Meteor at 24 (prerequisites Fire Ball and Fire Wall via Blaze and Inferno, so Fire Wall chain points are required, capabilities.json). Endgame (SRC X2): 1 each Warmth, Static Field, Telekinesis, Teleport, Frozen Armor; max Meteor, Fire Mastery, Fire Ball, Fire Bolt, Inferno, Enchant (20 in the tree "106 points" in its planner widget, D2R character level 99).
- Stats: Strength to wear gear, rest Vitality (SRC X2).
- Gear: 63% or 105% FCR and 60% FHR breakpoints (SRC X2 text); Ormus' Robes, Eschuta's Temper, the Stone of Jordan, Volcanic Amulet of Luck are the SRC damage list; Infinity on the mercenary pierces fire resistance and breaks some immunities (SRC X2). Flame Rift (`[D2R]` charm) is not available in 1.14d.
- Strengths: raw damage, short learning curve. Weaknesses: fire immune monsters ("limited farming locations" is in X2's own cons), squishy, Meteor delay.
- Online at: Fire Ball at clvl 12 is the first real attack skill; Meteor at 24 (V H1).
- Respec: no respec needed for a fire-only plan from clvl 12 (Fire Bolt points are synergy), which is why G1 and C1 list fire as the leveling path.
- Mercenary: Might Act 2 for fire immunes; Insight (SRC X2).
- BOT SUITABILITY: 3. Fire Ball is a straightforward ranged projectile (unit or point target), Meteor needs lead and delay handling; both need kiting and mana. Fire-immune packs need a second element or an avoid rule. Nothing blocked.

### S3. Lightning / Chain Lightning

- Role: Hell boss and Baal clearing, Arcane Sanctuary (SRC X3: "most versatile Sorceress"), top end damage but huge damage range; a pre-gear starter is limited by lightning immunes (SRC X3).
- Core skills: Lightning (main), Lightning Mastery, Chain Lightning, Charged Bolt (boss, in melee range), Nova, Static Field, Thunder Storm, Telekinesis, Teleport, Frozen Armor, Warmth (SRC X3). Lightning needs Charged Bolt, Chain Lightning needs Lightning (capabilities.json).
- Skill order to 30: Charged Bolt 1-4 (early), Static Field 6, Telekinesis, Lightning from 12, Chain Lightning from 18, Teleport 18, Thunder Storm and Energy Shield at 24 (prerequisites Nova and Chain Lightning), Lightning Mastery at 30 (V H1). The classic pairing is Lightning plus Chain Lightning with Charged Bolt as a cheap early skill (S, matches the H1 chart and the X3 order). Endgame (SRC X3): max Lightning, Lightning Mastery, Chain Lightning, Charged Bolt, Nova; 1 point each Telekinesis, Teleport, Static Field, Frozen Armor, Warmth, Thunder Storm.
- Stats: Strength and Dexterity to equip, rest Vitality (SRC X3).
- Gear: 117% FCR breakpoint (`[D2R]` breakpoint tables differ from 1.14d), Infinity on an Act 2 Might mercenary for lightning pierce (-85% conviction effect, SRC X3, applies in 1.14d), Griffon's Eye, Enigma for Teleport. `[D2R]` only: Crack of the Heavens (breaks lightning immunity), Silks of the Victor, Veil of Steel. In 1.14d lightning immunes remain a real gate (a wand with a Lower Resist charge is the classic answer, SRC X3 text).
- Strengths: ranged, high ceiling, no melee risk with Teleport. Weaknesses: lightning immunes in many areas, large damage variance, needs good gear (SRC X3 cons: "requires GG gear for true potential").
- Online at: Lightning clvl 12, Chain Lightning 18; real strength from the 30s onward (U, not sourced).
- Respec: a cold-to-lightning or Nova-to-lightning respec at the Den is the classic path (U); X3 itself assumes clvl 75 entry.
- Mercenary: Act 2 Might with Infinity (SRC X3).
- BOT SUITABILITY: 1. Both main skills are BLOCKED in the capability table (Lightning and Chain Lightning are known d2d deviations), so the bot has no damage skill for this build except Charged Bolt, Nova and Static Field; do not plan it until the d2d fix lands.

### S4. Frozen Orb (cold, FO)

- Role: endgame boss farmer and Hell clearer; SRC X4 calls it "top tier ladder starter" with high magic find. A clvl 30 skill (V H1: Frozen Orb [30], prerequisite Blizzard), so it is a late-leveling or endgame choice, not a leveling build.
- Core skills: Frozen Orb (main), Cold Mastery, Ice Bolt, Ice Blast, Blizzard (prerequisite, remainder), Static Field 10 (SRC X4 "10 points"), Teleport, Frozen Armor, Warmth; optional Fire Wall plus Fire Mastery for cold immunes (SRC X4 variant).
- Skill order: same cold route as S1 to the respec at 24-30; Blizzard 24 as the bridge (prerequisite chain Frost Nova, Glacial Spike, Blizzard); Frozen Orb 30 then all points in FO and Cold Mastery. SRC X4 max order: Frozen Orb, Cold Mastery, Ice Bolt, Ice Blast, remainder Blizzard (D2R synergy list; 1.14d has the same synergy shape, U).
- Stats: Strength to equip, Dexterity as needed, rest Vitality (SRC X4).
- Gear: Spirit, Stealth, Lore, Ancients' Pledge (SRC X4); mercenary Insight and Might Infinity Giant Thresher (SRC X4).
- Strengths: single button, pierces into groups; weaknesses: cold immunes (Static Field plus a Fire Wall variant, SRC X4), low survivability, "damage falls off with more players" `[D2R]`.
- Online at: clvl 30 (V H1) plus a point or two per level; real clear from the 30s.
- Respec: same as S1.
- Mercenary: Might Act 2 (SRC X4) or Defiance early.
- BOT SUITABILITY: 3. Aim and fire a long straight projectile, kiting and mana potions; the fewest decisions of the cold builds. Only reachable after clvl 30, so it needs the cold respec first.

### S5. Nova / Static Field (lightning, close range)

- Role: Hell mob clearing with a Static Field opener; in classic it is weak and is a leveling bridge, in D2R S16 an S-tier build after patch 2.4 (SRC X5).
- Core skills: Nova (main), Lightning Mastery, Static Field (damage synergy to Nova in D2R 2.4 `[D2R]`, SRC X5), Telekinesis, Energy Shield, Warmth, Teleport, Frozen Armor, Hydra hybrid (SRC X5). Nova needs Static Field (V capabilities.json). In 1.14d Nova's synergies come from Lightning-tree skills, not Static Field (U).
- Skill order to 30: the SRC M3 leveling path is Nova 12-26 with Static Field and Charged Bolt before it (see S1), which shows Nova is the accepted Normal-through-early-Nightmare attack for the lightning leveler (CONSENSUS with C1). Endgame (SRC X5): 1 each Frozen Armor, Warmth, Telekinesis, Teleport, Energy Shield; max Nova, Lightning Mastery, Static Field, Telekinesis, Energy Shield; rest Warmth.
- Stats (SRC X5): Strength to equip, rest Energy (the Nova build lives on a huge mana pool for Energy Shield); contrary to the other builds.
- Gear: Infinity scythe, Memory staff for Energy Shield, Magefist, Arachnid Mesh, Skin of the Vipermagi, Griffon's Eye, 105% FCR (SRC X5; the set is partly `[D2R]` text, Infinity and the unique list exist in 1.14d). Poison resistance is the stated priority because Energy Shield covers the rest.
- Strengths: tanky with Energy Shield, no aiming. Weaknesses: very high mana cost (SRC X5), lightning immunes, heavy item dependency, "non-hybrid bad for act bosses".
- Online at: Nova clvl 12 (V H1); a solid hybrid with Hydra by clvl 30 in D2R, not tested in 1.14d (U).
- Respec: Nova can be kept from clvl 12 to a respec at 24-30 (CONSENSUS C1).
- Mercenary: Might or Holy Freeze Act 2 with Insight (SRC X5); Act 5 (Plague) for lightning immunes `[D2R]` mod names, the mercenary exists in 1.14d (U).
- BOT SUITABILITY: 3. Self-centred cast (no aiming), but the bot must wade into packs and run an Energy Shield/mana plan (Energy Shield needs Teleport and Chain Lightning, the latter BLOCKED but only as a prerequisite point). The known d2d note that Chain Lightning and Lightning are broken does not apply to Nova itself.

Not counted: Hydra (clvl 30, stationary fire summon; a Maxroll guide `hydra-sorceress` exists, not fetched, U), Frost Nova, Fire Wall, Zeal Sorceress, Werebear Sorceress, Enchant Sorceress (supports, mostly `[D2R]` and multiplayer).

---

## PALADIN

### P1. Hammerdin (Blessed Hammer + Concentration)

Detail and sources are in C1 section 1; this entry only adds what that doc did not.
- Role: all-round Hell clear and boss killer from clvl 30 (C1 consensus). Solo-friendly, the most established Paladin build.
- Core skills: Blessed Hammer (main), Concentration (damage aura), Blessed Aim and Vigor (synergies), Holy Shield (needs Charge in the capability table, S), Vigor, Meditation optional (SRC R1 via C1).
- Skill order to 30: Might/Holy Fire/Zeal before 18 (C1), Blessed Hammer from 18 with every spare point (SRC P1), Concentration chain (Might 1, Blessed Aim 12, Concentration 18) and Holy Shield 24 (requires Charge, which is uncastable by the bot but a point is still a point). Endgame: Hammer 20 plus synergies, Concentration 20, Vigor 20, Holy Shield 20, Fanaticism or Salvation single points (S).
- Stats: Strength for gear, Dexterity for block, no Energy past clvl 13, rest Vitality (CONSENSUS C1).
- Gear: Insight, Herald of Zakarum and Spirit endgame (SRC M2, R1 via C1); Enigma for Teleport; Ral rune in the helmet before 20 (SRC M1).
- Strengths: ranged-melee hybrid hit with no aiming (hammers spiral out), strong defence with Holy Shield. Weaknesses: hammer damage is magic, so magic-immune monsters are a wall (U); hammers hit poorly outside the spiral; before clvl 18 it is a melee Paladin.
- Online at: clvl 18 (V H1: Blessed Hammer [18]); comfortable from about 24 to 30 (SRC P1 says spend all points in Hammer 18-23; C1).
- Respec: held at clvl 18-19 (SRC M1) or planned straight through (P1), DISAGREE in C1.
- Mercenary: Act 2 Defiance/Prayer in Normal, Nightmare Holy Freeze, later Insight (C1).
- BOT SUITABILITY: 4. Fast-click skill, stays in melee range, auras free; the Paladin proof row for Blessed Hammer and Concentration is RED (not learned in the run), and the plan table has the hammer at clvl 21. Blocked Charge only gates Holy Shield. The best-understood automation target after Zeal.

### P2. Zealot (Zeal + Fanaticism)

- Role: physical melee leveler and Hell/Uber clearer; SRC X6 "jack-of-all-trades", "easy to learn", no immunity issues except physical immune. The classic leveling choice from clvl 12 (SRC C1 G1, A1: Zeal [12] needs Sacrifice).
- Core skills: Zeal (main), Fanaticism (30, needs Concentration chain), Sacrifice (prerequisite and attack), Holy Shield, Smite 1, Charge 1, Cleansing 1, Vigor 1 (SRC X6). Pre-30 aura is Might (1) and Holy Fire (6) or Vengeance (18, elemental, U).
- Skill order to 30 (S, cross-checked): Might 1, Sacrifice (prereq), Zeal 12 with all points in Zeal, Holy Fire 6-9 in Normal, Blessed Aim/Concentration for the Fanaticism chain, Fanaticism at 30; Charge for mobility once learned. SRC X6 end allocation: 1 Smite, 1 Charge, 1 Cleansing, 1 Vigor, then max Zeal, Fanaticism, Sacrifice, Holy Shield, the rest into Defiance/Resist Lightning.
- Stats (SRC X6): enough Strength for gear, Dexterity for maximum block (75%) with Holy Shield on, rest Vitality.
- Gear: Butcher's Pupil or Unbending Will `[D2R]` names mixed, Oath and Shaftstop alternatives (SRC X6 text; Oath is a 1.14d runeword, Shaftstop a unique, both 1.14d); Smoke and a Crown of Thieves for resists and life leech (SRC X6); Enigma later.
- Strengths: strong sustain with leech, one button, immune-friendly (physical). Weaknesses: physical-immune monsters, "dangerous playstyle", bad density farmer (SRC X6 cons), weapon dependent.
- Online at: clvl 12 (Zeal). SRC C1 and G1: Zeal is the standard Normal-to-30 attack.
- Respec: usually none; the Den respec is used only to move out of a bad early plan (U).
- Mercenary: Act 2 Defiance/Prayer in Normal, Might in Nightmare; SRC X6 prefers Act 5 Frenzy/Bash with Lawbringer `[D2R]` text, Act 5 merc with Decrepify exists in LoD (U).
- BOT SUITABILITY: 5. Zeal is GREEN 3 of 3 in the Paladin proof; melee, no kiting, auras are free, one attack key; mana potions barely matter. Charge being BLOCKED costs mobility only. Ideal for an automated hero.

### P3. Smiter (Smite + Holy Shield + Fanaticism)

- Role: boss killer (SRC X7: "excels at killing bosses, especially Ubers"), tanky but slow. A late-game build; clvl 30 Hell start is thin.
- Core skills: Smite (single target, always hits; the shield bash), Holy Shield, Fanaticism, Zeal (packs), Resist Lightning, Cleansing, Vigor, Salvation (SRC X7). In 1.14d Smite scales with shield base and Holy Shield level (X6 text, SRC), the rest of the synergy table is U.
- Skill order to 30: Smite is a clvl 1 skill, Holy Shield 24 needs Charge and Blessed Hammer in the capability table (S); take the cheap chain (Holy Bolt for the hammer prerequisite) then Holy Shield, Zeal from 12, Fanaticism needs the Concentration chain at 30. SRC X7 end allocation: 1 each Cleansing, Vigor, Salvation; max Resist Lightning, Fanaticism, Holy Shield, Smite.
- Stats: Strength for the shield and weapon, Dexterity for 75% block with Holy Shield, rest Vitality (SRC X7).
- Gear: shield first (Rhyme Targe, Spirit shield or Hearth `[D2R]` only), Wand of Life Tap, Black Flail (SRC X7), Crushing Blow items, Cannot Be Frozen, Enigma (SRC X7).
- Strengths: tanky, no attack-rating dependency; weaknesses: single target only (SRC X7: "few skill actions", clunky early), physical immune mobs (X7 text: no real answer).
- Online at: Smite works from clvl 1 as a utility; real power with Holy Shield at clvl 24-30 and good gear (U).
- Respec: a "build for bosses" respec from Zealot at clvl 30 (U).
- Mercenary: Might Act 2 with Insight (SRC X7); Holy Freeze for control (SRC X7).
- BOT SUITABILITY: 3. Melee, target-lock, no kiting. Holy Shield itself (a self buff) is not castable because its prerequisite Charge is BLOCKED and Holy Shield is RED in the proof. The build needs aura/curse swapping (Fanaticism boss vs Zeal pack) and Life Tap wand swapping, which are hard to automate safely.

### P4. Fist of the Heavens (FoHdin)

- Role: Elite sniper with Holy Bolt, killer of undead and demons; SRC X8 says Patch 2.4 `[D2R]` buffed it; its prerequisite chain is long (Blessed Hammer, Conversion, Vengeance, Zeal chain, Holy Bolt, then Fist at clvl 30, V capabilities.json).
- Core skills: Fist of the Heavens (main), Holy Bolt, Holy Shock, Conviction (breaks lightning immunes), Holy Shield, Fanaticism for the merc, Vigor, Salvation (SRC X8).
- Skill order to 30: Zeal route to clvl 18, Blessed Hammer and Vengeance at 18, Conversion 24, Fist at 30. Endgame (SRC X8): 1 each Vigor, Salvation, Fanaticism, Holy Shield; max Fist of the Heavens, Holy Bolt, Holy Shock, Conviction (to -150%); Resist Fire/Lightning in pairs.
- Stats (SRC X8): Strength for gear, Dexterity for 75% block, rest Vitality.
- Gear: Insight mercenary, Andariel's Visage, Fortitude (SRC X8), 125% FCR breakpoint `[D2R]` table, Heaven's Light and Gore Rider (Tri-Brid, D2R-patch items).
- Strengths: range, lightning damage that breaks immunities with Conviction, kills magic immune undead with Holy Bolt. Weaknesses: "requires high APM", repetitive skill use, complicated mechanics (SRC X8 cons), animal lightning immunes need the mercenary.
- Online at: clvl 30 minimum (V). Realistic hours of play: clvl 40 and up (U).
- Respec: a prior Zealot or Hammerdin respec at 30 (U).
- Mercenary: Act 2 Might with Insight (SRC X8).
- BOT SUITABILITY: 2. Target selection with range, aura swapping (Conviction vs Fanaticism), Holy Shield, and the build is online only after the long prerequisite chain; none of Fist, Conversion, Holy Shock is in the proven list.

### P5. Holy Fire (Holy Fire + Zeal)

- Role: low-investment melee fire-aura build (SRC X9: "very tanky", "low investment to start", limited areas, struggles in Hell for a starter, D-tier in S16).
- Core skills: Holy Fire (aura), Zeal (attacks, fire from the aura), Resist Fire, Salvation, Sacrifice, Holy Shield, Vigor, Cleansing, Fanaticism (single point, for fire immunes) (SRC X9).
- Skill order to 30: Might 1 then Holy Fire at 6 (V H1, needs Might), Zeal from 12 (Sacrifice prerequisite), Holy Fire to 12-20 over clvl 6-30; this is also the classic Paladin leveling line (SRC M1 via C1: "Holy Fire 6-9 and 13, Zeal 12", and "Holy Fire to 19"). Endgame (SRC X9): 1 each Holy Shield, Vigor, Fanaticism, Cleansing; max Holy Fire, Resist Fire, Salvation, Zeal, Sacrifice.
- Stats (SRC X9): Strength for gear, Dexterity for 75% block, rest Vitality.
- Gear: Exile, Treachery (Fade), Spirit, Insight on the merc, Raven Frost for Cannot Be Frozen, Bulwark (SRC X9); Double Dragon plus Hand of Justice is the high end (SRC X9, 1.14d items).
- Strengths: aura damage even when the Paladin is not attacking, easy sustain; weaknesses: fire immune monsters (switch to Fanaticism, SRC X9), ranged attackers, high player counts.
- Online at: clvl 6 for the aura (V H1); strong in Normal and Nightmare, thin by Hell (SRC X9 cons).
- Respec: none needed for a Zealot-Fire plan; the build is the standard Paladin leveling path.
- Mercenary: Act 2 Might with Insight, or Prayer/Defiance in Normal.
- BOT SUITABILITY: 4. Melee with a free aura; Holy Fire is GREEN 2 of 3 in the proof (the third seed never learned it by clvl 14, a plan timing issue), Zeal is GREEN 3 of 3. Fire immune monsters need an aura swap rule (Fanaticism or Might) the bot would have to own.

Not counted (named for completeness): Avenger/Vengeance (Charge-Vengeance, Charge BLOCKED), Fanatic (Fanaticism + Charge/Zeal with a gloves item; this is the Zealot's endgame in 1.14d, U), Holy Freeze/Frozen Orb support (a group build, not solo), Dream Paladin and Zeal/Dream (D2R-heavy), "Charge" builds of all kinds.

---

## Summary table across the 10 builds

| Build | Class | Role | Online at | Bot suitability (1-5) | Why |
|---|---|---|---|---|---|
| Blizzard | Sorceress | boss and Hell clear | clvl 24 (30+ comfortable) | 3 | ranged, point cast ahead of the pack, kiting and mana; cold immune packs need Static Field |
| Fire Ball / Meteor | Sorceress | leveling, Act and Hell clear | clvl 12 (Fire Ball), 24 (Meteor) | 3 | simple projectile, no respec; fire immunes, kiting |
| Lightning / Chain Lightning | Sorceress | Hell boss, Baal | clvl 12 / 18 | 1 | both skills BLOCKED in didle.cap/2 (d2d deviation) |
| Frozen Orb | Sorceress | endgame boss | clvl 30 | 3 | one-key straight shot, needs the cold respec first; cold immunes |
| Nova / Static Field | Sorceress | leveling bridge, Hell mobs | clvl 12 | 3 | no aiming, but melee-range Nova needs Energy Shield and mana |
| Hammerdin | Paladin | all-round | clvl 18 | 4 | spiral hammer, free auras, no kiting; RED in the proof (not learned in the run) |
| Zealot | Paladin | leveling, melee clear | clvl 12 | 5 | Zeal GREEN 3 of 3, melee, free auras, one attack key |
| Smiter | Paladin | boss killer | clvl 24-30 | 3 | single target; Holy Shield needs Charge (BLOCKED), aura and wand swapping |
| Fist of the Heavens | Paladin | elite sniper | clvl 30 | 2 | long prerequisite chain, aura swapping, targeting; no proven skill |
| Holy Fire | Paladin | melee fire clear | clvl 6 (aura) | 4 | aura GREEN 2 of 3, Zeal GREEN, fire-immune swap rule needed |

## Which builds fit d.idle's goal (leveling, then farming)

The goal splits into two phases that the plan tables already treat as one skill ladder per class.
- Leveling to clvl 30 (CONSENSUS across C1, G1, X-guides): Paladin Holy Fire plus Zeal is the standard and also the best-proven for the bot (both GREEN in docs/probes/paladin-proof-2026-11-29.md), then the Hammerdin from clvl 18 as the farming endgame; the Zealot's Fanaticism is a clvl 30 add. Sorceress: Fire Bolt/Fire Ball (or Charged Bolt and Nova) to clvl 24-26, then a cold respec into Blizzard, or stay fire into Meteor; Frozen Orb needs clvl 30.
- Farming (clvl 30+): Hammerdin and Zealot for the Paladin; Blizzard (and later Frozen Orb) for the Sorceress. Lightning and Chain Lightning stay out of the plan until the d2d deviation is fixed (see docs/capabilities.md).
- First targets for the build tables: Zealot / Holy Fire Paladin (score 5 and 4, proven skills) and Fire Ball Sorceress (score 3, no blocked skill, no respec). Hammerdin is the natural second step once Blessed Hammer is learned and proven (currently RED because the run did not reach the clvl). Do not spend design effort on FoHdin or Smiter before the Charge driver exists (BLOCKED).

## Open questions
- Casting delays in 1.14d for Blizzard and Frozen Orb (the "cooldown" wording is `[D2R]`); read the Arreat Summit Casting Delays page or d2d/skills.txt (not read).
- Whether 1.14d Nova still gets any Static Field synergy (D2R 2.4 added one); check skills.txt on the build box.
- The Maxroll gear and skill-planner tabs are collapsed widgets; none of the build item lists above are from those tabs.
- The Hydra Sorceress and Holy Freeze Paladin were named but not read.
