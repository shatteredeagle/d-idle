# Community builds for Amazon, Assassin and Barbarian (about 5 per class), with bot suitability

> status: research, 2026-11-30, decides nothing, applies nothing, changes no data. Author: Claude (Sonnet 5.5), internal agent run, card `builds-ama-ass-bar`. Docs only. Consumers: the plan tables (`internal/plandata`), `docs/sme/class-amazon.md`, `docs/sme/class-assassin.md`, `docs/sme/class-barbarian.md`. Companion to `docs/research/guides-paladin-barbarian-2026-11-30.md` (Barbarian leveling to clvl 30), `docs/research/community-builds-2026-11-30.md` and `docs/research/sorc-guides-2026-11-30.md`. User direction: D2 LoD is a solved game; use the community answer.

Tags: SRC (url) = one fetched page says it, paraphrased. CONSENSUS = two or more independent sources agree. DISAGREE = they differ. UNVERIFIED = memory or inference, no source found. REPO = a statement from this repo's own docs or data (its own tag applies). All pages accessed 2026-11-30. D2R-only facts carry `[D2R]`. Target is classic 1.14d single player, offline, non-ladder.

## 0. How to read this (limits)

- Sources. Maxroll Season 16 build guides (all D2R, Teo1904 / MacroBioBoi / Jymnasium era, updated 2026-11-13), read through a summarizing fetch for the Maxroll pages (a small model extracted the skill, stat, merc and gear sections; treat numbers as one reading, not a transcript) and with the Chrome extension (full page text) for Lightning Fury and the Arreat Summit Amazon page. Arreat Summit Amazon strategy (Wayback 2010-12, Blizzard text): https://web.archive.org/web/20101230120607/http://classic.battle.net/diablo2exp/classes/amazonstrat.shtml. Arreat Assassin and Barbarian strategy pages: Wayback "not archived" for the Assassin URL (tried two timestamps), the Barbarian page is covered in the companion doc.
- Not reached (blocked or skipped, no claim made from them): Icy Veins (403 to fetch; only search snippets, tagged S where used), Diablo Wiki (403), Fextralife, Fandom, Reddit, PureDiablo forum (snippets only), Almar's (not fetched this run), d2runewizard (not fetched).
- Maxroll's endgame gear and a clvl 75 assumption do not transfer. Each Maxroll guide "assumes a character at clvl 75" and is written for D2R Season 16. Almost every key item in them is either `[D2R]`-only (Sunder charms Crack of the Heavens, Flame Rift, Cold Rupture, Rotting Fissure, Bone Break; Terror Zones; /players farming; Mania/Hustle/Sigil items from the 2.x/3.x patches; "ethereal Titan's Revenge persists at 0 quantity", which the guide itself says was not always so) or a ladder-only runeword (next point). So this doc takes from them: the skill allocation, the stat split, the merc type, the role and the playstyle; it does not take their endgame gear.
- Ladder-only runewords are off offline 1.14d (REPO `docs/sme/builds-gear.md` section 0, V from this install's runes.txt flag and an Almar page; I did not re-fetch it). That table flags Spirit, Insight, Fortitude, Infinity, Faith, Harmony, Ice, Phoenix, Oath, Obedience, Pride, Dragon, Dream, Edge, Brand, Death, Destruction, Last Wish, Lawbringer, Rift, Wrath and others. So the Maxroll merc "Insight polearm", "Infinity Giant Thresher" (Conviction), "Faith bow" and a Spirit sword are unavailable. Available per that file: Stealth, Ancient's Pledge, Lore, Rhyme, Smoke, Treachery, Enigma, Heart of the Oak, Plague, Chains of Honor and Call to Arms (the last three UNVERIFIED in that file's table; check before planning on them). Where a build below leans on a flagged word, the "1.14d fit" line says what replaces it.
- The sibling check done for "d.idle fit" reads `docs/capabilities.md` and the `didle.cap/2` table (`data/capabilities/capabilities.json`, 2026-11-30): the only rows with `blocked: true` in the whole file are Lightning, Chain Lightning and Charge. No Amazon, Assassin or Barbarian skill is blocked. But "unsupported" (no driver) and "experimental" (driver but no green Proving Ground row) still bind: `data/capabilities/proven.json` has green rows only for Attack, Charged Bolt, Frost Nova, Frozen Armor, Holy Fire, Ice Blast, Ice Bolt, Might, Prayer and Zeal. So every skill of these three classes is at best EXPERIMENTAL today (REPO). Barbarian rows with no driver (UNSUPPORTED): Whirlwind, Leap, Leap Attack, Double Throw, War Cry, Battle Cry, Battle Command, Grim Ward, Find Item, Find Potion (REPO `docs/process/barbarian-support.md`). Amazon and Assassin skills have drivers (projectile and melee `attack`, `ground` trap delivery, `summon`, `buff`) but none has run live (REPO capabilities table, `class` rows are S).

Skill clvl and prerequisites (REPO tables; Amazon and Assassin are S, Barbarian is V from skills.txt): Amazon Magic/Fire/Cold Arrow 1/1/6, Multiple Shot 6, Poison Javelin 6, Exploding Arrow 12, Lightning Bolt 12, Charged Strike 18, Plague Javelin 18, Guided Arrow 18, Strafe 24, Immolation Arrow 24, Decoy 24, Freezing Arrow 30, Valkyrie 30, Pierce 30, Lightning Fury 30. Assassin Fire Blast and Dragon Talon 1, Shock Web 6, Wake of Fire 12, Charged Bolt Sentry 12, Dragon Tail 18, Blade Fury 18, Fade 18, Lightning Sentry 24, Wake of Inferno 24, Dragon Flight 24, Death Sentry 30, Blade Shield 30, Phoenix Strike 30. Barbarian Double Swing 6, Double Throw 12, Concentrate 18, Frenzy 24, Whirlwind 30, Berserk 30, War Cry 30.

## 1. Amazon (5 builds)

Classic frame. SRC (Arreat Summit): Critical Strike, Avoid and Dodge are the near-universal passives; Dexterity is her main stat (it also raises bow damage, and Strength raises thrown and melee damage); she does not need Energy and relies on % mana steal and life steal; "Bowazons" aim for Strength about 95-125 and Dexterity, Strafe 10-20 or Multishot 6-10, Valkyrie and Decoy to hold monsters off; "Javazons" use Poison then Plague Javelin then Lightning Fury plus a shield (Sigon's Guard, Twitchthroe, Goblin Toe crushing blow boots), with Jab and a javelin for melee; Spearazons use Jab and a Lance. This matches the modern guides in shape and is the classic anchor. The old pages predate the 1.10 runewords and Windforce-era gear, so use them for allocation, not gear.

### A1. Javazon: Lightning Fury and Charged Strike (clear and boss)

- Role. Clear (Lightning Fury) and single target (Charged Strike), strongest from mid Nightmare (SRC https://maxroll.gg/d2/guides/lightning-fury-amazon-guide). The best-known build of the class (CONSENSUS Maxroll and Arreat Javazon line).
- Skills. Points, 1 each: Jab, Pierce (enough for the Pierce chance wanted), Dodge, Avoid, Evade, Slow Missiles, Decoy, Valkyrie; maxed in order: Lightning Fury, Charged Strike, Lightning Strike, Power Strike, Lightning Bolt (SRC Maxroll). Before the respec: Fire Arrow to clvl 5, Poison Javelin 6-10, Multiple Shot 11, Exploding Arrow 12-31, Fire Arrow 32-38 (SRC https://maxroll.gg/d2/guides/amazon-leveling-guide `[D2R]` pacing). Respec at clvl 38 at the earliest into Pierce 5, Dodge, Avoid, Evade 1 each, Lightning Fury 9, Charged Strike 19 (same page; its own summary says "32+", DISAGREE inside the guide, body wins).
- clvl 1 to 30 under the community line. Fire Arrow then Exploding Arrow (clvl 12) carry her to the respec; the Lightning line is not touched before the respec, so at clvl 30 she is still a fire bow Amazon (SRC Maxroll leveling). The pure Javazon route (Arreat: Poison Javelin to Plague Javelin to Lightning Fury) has Lightning Fury at clvl 30 only (REPO table), Charged Strike at 18, and Valkyrie at 30; DISAGREE with Maxroll's bow-first route on how to spend clvl 6-30, both SRC. Online as Javazon: Charged Strike clvl 18 (needs Power Strike, Lightning Bolt; REPO S), full build clvl 38 plus.
- Stats. clvl 2-11 Vitality, a few Dexterity/Strength at 12-13, Energy 14-16 (Maxroll leveling), then Vitality; after the respec Strength for gear, Dexterity for 50% block (SRC Maxroll leveling). Arreat adds Dexterity beyond that (hit chance, defense). Maxroll endgame: enough Strength and Dexterity for gear, rest Vitality, Dexterity for max block with a shield.
- Gear. Titan's Revenge or Thunderstroke javelins (uniques, available 1.14d; REPO S), Goblin Toe and Sigon's pieces for the classic line (SRC Arreat). `[D2R]` Crack of the Heavens, Razortail, ethereal-persists. Spirit Monarch / Insight merc are ladder-flagged (see section 0).
- Mercenary. Act 2 Desert (Might) polearm merc is the standing answer (SRC Maxroll, leveling and endgame; CONSENSUS with the repo SME). Early Act 2 hire after entering Act 4 with a Pike from Halbu (SRC Maxroll leveling).
- Strengths. Fastest clear of the class and top single target from Charged Strike (SRC Maxroll). Weaknesses. Lightning immunes are common in Hell; physical backup is Jab; high mana cost; javelin quantity and repairs (SRC Maxroll: carry spare javelins).
- Respec point. clvl 38 (Maxroll `[D2R]`; free respec rules in 1.14d are in `docs/research/community-builds-2026-11-30.md`, UNVERIFIED trigger).
- BOT SUITABILITY 3 of 5. Lightning Fury is a thrown projectile (`attack` driver) and Charged Strike melee (`attack`), both EXPERIMENTAL (REPO). Positive: melee Charged Strike reuses the Paladin melee loop; Valkyrie and Decoy are `summon` rows; no trap bookkeeping. Negative: the plan has no respec (REPO `docs/sme/class-amazon.md`), so the damage line arrives at clvl 38; thrown-weapon quantity needs an ammo and repair rule that does not exist (UNVERIFIED); Hell lightning immunes (Infinity is ladder-only here) mean skips; kiting with Decoy is a positioning job.

### A2. Poison and Plague Javelin (clear, cow farmer)

- Role. Clear and safe damage-over-time; "excellent cow farmer", multiple damage types (SRC https://maxroll.gg/d2/guides/poison-javelin-amazon).
- Skills. 1 each Dodge, Avoid, Evade, Impale; maxed in order Plague Javelin, Poison Javelin, Pierce, Penetrate, Lightning Fury, Lightning Bolt (Standard). Starter: 1 each Valkyrie, Impale and one of Dodge/Avoid/Evade, then Plague, Poison, Pierce, Penetrate. Arreat: Poison Javelin 1 then Plague Javelin 1-20 then Lightning Fury (SRC; CONSENSUS on the order).
- clvl 1 to 30. Poison Javelin from clvl 6 (REPO table) and Plague Javelin at clvl 18, so it is online as a leveling line much earlier than Lightning Fury (clvl 30). Maxroll's own leveling does not use it past clvl 10 (SRC leveling page: Poison Javelin at 6-10 only). I found no guide that levels a Normal Amazon on Poison Javelin to 30: UNVERIFIED, though Arreat describes exactly that order for Javazons.
- Stats. Enough Strength and Dexterity for gear, the rest Vitality; a damage variant takes Dexterity for 50% block (SRC Maxroll).
- Gear and merc. Maxroll uses an Act 5 Barbarian merc with Plague (Cleansing, Lower Resist chance) and Enigma `[D2R]` items in the endgame; early an Insight merc (ladder-flagged here). For 1.14d: Act 2 Defiance or Prayer merc in Normal (SME, REPO). 
- Strengths. Damage over time, kite through the cloud, little melee exposure. Weaknesses. Poison immunes (few in classic: UNVERIFIED), repetitive, limited farm areas (SRC Maxroll).
- Respec point. None needed for the basic line; Lightning Fury as the secondary is a late add (SRC).
- BOT SUITABILITY 3 of 5. Projectile skill with a cloud (`attack` driver, EXPERIMENTAL). Cloud damage means the best play is to cast into a pack and retreat so the pack walks through it (SRC Maxroll: kite through the cloud), which is a positioning problem the bot lacks; if it only stands and throws it is simply a ranged attack. Quantity and repair rule needed as in A1. Few poison immunes in classic is a plus (UNVERIFIED).

### A3. Multiple Shot Bowazon (clear)

- Role. Screen clear with a fast bow; "very gear-dependent" (SRC https://maxroll.gg/d2/guides/multiple-shot-amazon).
- Skills. 1 each Dodge, Evade, Avoid, Valkyrie (Standard) or Inner Sight (Starter); max Pierce (69%), Multiple Shot (to 24 arrows from total skill levels), Critical Strike, Penetrate, Guided Arrow, Magic Arrow, Strafe (SRC). Arreat: Multishot 6-10, Critical Strike 3-6, Valkyrie 20, Pierce 3-14, Dodge/Avoid 1-3 (SRC; CONSENSUS on the shape, DISAGREE on levels because Maxroll assumes high-level gear).
- clvl 1 to 30. Multiple Shot is clvl 6 (REPO); it appears in Maxroll leveling at clvl 11 as a prerequisite of Exploding Arrow, so the build is online as a leveling line only after Buriza-class gear. UNVERIFIED how a Normal Amazon plays Multiple Shot before clvl 30.
- Stats. Strength for gear, rest Dexterity (SRC Maxroll); Arreat: Strength about 95-125, no Energy, rest Dexterity and Vitality.
- Gear. Buriza-Do Kyanon (unique crossbow, 100% pierce, SRC Maxroll Starter, available 1.14d REPO S), Death's Hand and Death's Guard, Angelic set, Treachery armor. `[D2R]` Mania, Sigil items, Eternity bow, Protector's Stone.
- Merc. Act 2 Might (SRC), Pride and Insight are ladder-flagged here.
- Strengths. Screen-wide clear. Weaknesses. Gear dependent, no mobility, key gear hard to get (SRC Maxroll); arrows are finite (SRC Arreat: stacks of 350, refill in town, Cube recipes between arrow and bolt quivers).
- Respec point. None (a straight build).
- BOT SUITABILITY 2 of 5. Projectile `attack` (EXPERIMENTAL). Needs an ammo rule (carry stacks, refill from a vendor, REPO SME says UNVERIFIED which NPC), the Maxroll trick of using only the two central arrows for on-hit effects is irrelevant to a bot, and survival depends on Valkyrie, Decoy and kiting, which the bot does not do; gear gate is high before it is any good.

### A4. Strafe Bowazon (clear and boss)

- Role. Ranged physical, "safe ranged combat", "expensive to gear", "low top-end damage" (SRC https://maxroll.gg/d2/guides/strafe-amazon).
- Skills. 1 each Valkyrie and Pierce (to 69%); max Strafe, Guided Arrow, Multiple Shot (24 arrows), Critical Strike, Penetrate (SRC). Arreat: Strafe 10-20 (SRC).
- clvl. Strafe is clvl 24 and needs Guided Arrow (clvl 18, needs Cold Arrow and Multiple Shot; REPO table), so the earliest it is online is clvl 24. Not a community leveling line (UNVERIFIED how it plays at clvl 24-30).
- Stats. Strength for gear, most remaining into Dexterity, the rest Vitality (SRC Maxroll).
- Gear. Buriza for Starter, Windforce, Faith or Eternity bows (Faith and Eternity are ladder-flagged or D2R-shaped), Death's Hand, Angelic set (SRC). Windforce is a unique and fits 1.14d.
- Merc. Act 2 Might, Insight Partizan (ladder-flagged here).
- Strengths. Easy to play, gears early; weaknesses physical only, long animations (SRC).
- BOT SUITABILITY 2 of 5. Strafe auto-targets nearby monsters while the Amazon moves (UNVERIFIED mechanics), so it needs the walker and attack to be coupled; ammo as A3; physical-immune pack skips. Maxroll: "move between each use" which is a pattern the bot does not have.

### A5. Fire, Exploding, Cold and Freezing Arrow elemental bow (leveling and mana-light single target)

- Role. Leveling line (Fire to Exploding Arrow) and, with cold, a crowd-control bow (SRC https://maxroll.gg/d2/guides/freezing-arrow-amazon-guide and the leveling page).
- Skills. Leveling: Fire Arrow 2-5, Exploding Arrow from 12 (Fire Arrow added at Radament 14 and Izual about 20), Exploding Arrow to 31, Fire Arrow 32-38 (SRC leveling `[D2R]`). Freezing Arrow endgame: 1 each Dodge, Evade, Avoid, Valkyrie, Strafe; max Pierce (69%), Freezing Arrow, Cold Arrow, Immolation Arrow, Exploding Arrow, Fire Arrow (SRC). Arreat: Freezing Arrow 1-10, Immolation 0-10, Guided Arrow 1 as situational (SRC).
- clvl 1 to 30. CONSENSUS (Maxroll leveling and REPO SME) for Fire Arrow then Exploding Arrow; REPO SME order: Fire Arrow 4, Magic Arrow 1, Multiple Shot 1 at clvl 6, Fire Arrow 9, then Exploding Arrow to 20 by about clvl 32.
- Stats. Strength and Dexterity for gear, Energy about 98-124 in the Freezing Arrow build, rest Vitality (SRC); leveling: Vitality first, Strength at 13, Energy at 14-16 (SRC).
- Gear. A socketed Hunter's Bow with rubies for Exploding Arrow, Stealth armor, Rhyme on a Bone Shield, Lore helm (SRC leveling; Stealth, Lore and Rhyme are non-ladder, REPO).
- Merc. Act 2 Desert hire; Normal Defiance or Prayer (REPO SME) rather than Insight.
- Strengths. Real damage from clvl 1, few fire immunes before Hell (REPO SME T: 1 type in Nightmare Acts 1-4), mana is the cost. Weaknesses. Ammo, fire immunes in Hell, heavy mana (SRC Maxroll and REPO).
- Respec point. clvl 38 into Lightning Fury and Charged Strike (that is A1) `[D2R]`.
- BOT SUITABILITY 4 of 5. Best fit of the Amazon builds because it is one targeted ranged skill with the simplest spend order, fits the no-respec plan (REPO SME names it the safest line), and Fire Arrow / Magic Arrow give a fallback when mana runs out (REPO). Needs the ammo rule, a mana belt column and a merc, none built; EXPERIMENTAL drivers.

## 2. Assassin (5 builds)

No classic Blizzard Assassin strategy page could be read (Wayback has not archived it at either timestamp). All Assassin guidance below is Maxroll `[D2R]` plus REPO tables; no classic-era Assassin source was verified. Traps in 1.14d: Maxroll states a cap of 5 per type and that Teleport does not carry traps (SRC https://maxroll.gg/d2/guides/lightning-sentry-assassin); the cap and the trap damage model in classic are UNVERIFIED (REPO SME also lists them as S/U).

### S1. Lightning Sentry and Death Sentry Trapsin (clear and boss, late)

- Role. Top trap damage; "very durable, high mobility, low complexity", needs Infinity for full damage, "slow to build up damage, weak early on for Act bosses", lightning immunes (SRC lightning-sentry page).
- Skills. Standard: 1 each Burst of Speed, Fade, Cloak of Shadows, Mind Blast, Death Sentry, Weapon Block; max Lightning Sentry, Shock Web, Charged Bolt Sentry, Death Sentry, Fire Blast. Starter: 1 each Burst of Speed, Cloak, Mind Blast; max Lightning Sentry, Death Sentry, Shock Web, Charged Bolt Sentry (SRC). Icy Veins (snippet, S `[D2R]`): 20 each into Lightning and Death Sentry. 
- clvl 1 to 30. Lightning Sentry is clvl 24 and needs Charged Bolt Sentry (12), Shock Web (6), Fire Blast (1); Death Sentry is clvl 30 (REPO). Maxroll levels with Fire Blast and Wake of Fire to clvl 38 and respecs there into Lightning Sentry 15, Death Sentry 9, Charged Bolt Sentry 10 plus Burst of Speed 3, Cloak 1, Mind Blast 1 (SRC https://maxroll.gg/d2/guides/assassin-leveling `[D2R]`). So it is online at clvl 38 (SRC), earliest clvl 30 for the first Death Sentry.
- Stats. clvl 2-3 Energy, 4-10 Vitality, 11 Strength, then Vitality; Strength 18 at clvl 22-25 for a Spirit base `[D2R]` (ladder-flagged here); post-respec Strength for gear, rest Vitality (SRC assassin-leveling).
- Gear. Wand/staff with trap skills, Stealth armor at clvl 17, Lore, Magefist, Arachnid Mesh; `[D2R]` Crack of the Heavens, Infinity merc. About 102% FCR is the Maxroll breakpoint, 48% FHR (SRC).
- Merc. Act 2 Desert hire with Holy Freeze early; Infinity (Conviction) late is ladder-flagged here, so the merc is a Defiance or Holy Freeze tank (REPO SME).
- Strengths. Durable, mobile, damage at range. Weaknesses. Lightning immunes (REPO SME T: 8-15 per Hell act), Hell without Conviction, mana, slow ramp.
- Respec point. clvl 38 `[D2R]`.
- BOT SUITABILITY 2 of 5. Sentry rows are `ground` delivery with `attack` driver, EXPERIMENTAL (REPO). Trap placement is a planning problem (REPO SME: where to stand, when to lay, "traps need time to place"); the community play of stacking five sentries on a target and dropping one or two Death Sentries after the first corpses is a script the bot lacks. Needs a respec the bot does not have, and lightning immunes need a second element.

### S2. Wake of Fire and Fire Blast Trapsin (leveling and clear)

- Role. The community leveling line to clvl 38 and a clear build with Wake of Fire and Wake of Inferno (SRC https://maxroll.gg/d2/guides/wake-of-fire-assassin; Fire Blast variant: S snippet only, not fetched).
- Skills. Starter: 1 each Death Sentry, Cloak of Shadows, Mind Blast, Shadow Master, Fade; max Wake of Fire, Fire Blast, Wake of Inferno, Burst of Speed. Standard adds Burst of Speed 1 and ends Death Sentry, Lightning Sentry (SRC). Leveling: Fire Blast 2-5 and 8, Burst of Speed 6-11, Wake of Fire from 12 (SRC assassin-leveling).
- clvl 1 to 30. Wake of Fire is clvl 12 and Wake of Inferno clvl 24 (REPO), matching the plan the repo already ships (`assassin_fireblast_normal30.json`, REPO SME). The community line is therefore the no-respec line to clvl 30 and through Nightmare.
- Stats. Strength and Dexterity only for gear, rest Vitality (SRC wake page); the leveling tab gives early Energy then Vitality (SRC).
- Gear and merc. Cunning or Plague claws, Spirit Monarch (ladder-flagged), Insight merc (ladder-flagged) `[D2R]`; for 1.14d use Stealth, Leaf staff, a Defiance or Holy Freeze Act 2 merc (REPO SME).
- Strengths. Fast and ranged-safe, strong early to Nightmare (REPO SME). Weaknesses. Fire immunes (REPO SME T: 16 in Act 1 Hell, 13 in Act 2 and so on), mana (13 per Wake of Fire, 20 per Inferno), "needs Infinity" late (SRC).
- Respec point. clvl 38 into the lightning line (SRC) or stay fire to Nightmare.
- BOT SUITABILITY 3 of 5. The shipped no-respec trap line for the class (REPO). Wake of Fire is set-and-forget (REPO SME), but it still shares trap-placement and mana problems of S1 and its fire-immune skips need a second element (REPO SME: "not recommended in Hell without a second element or a respec").

### S3. Dragon Talon Kicksin (boss and single target)

- Role. Melee, "very tanky, beginner friendly, fast Uber boss kills", "no area clear" (SRC https://maxroll.gg/d2/guides/dragon-talon-assassin). Maxroll calls it the best Assassin Uber killer (S snippet).
- Skills. Early: 1 each Cloak of Shadows, Mind Blast, Weapon Block, Cobra Strike; max Dragon Talon, Tiger Strike, Fade, Weapon Block (to 61%), Claw Mastery; Budget: Dragon Talon, Fade, Venom, Death Sentry (SRC). Classic 1.11 form (PureDiablo, S snippet): 20 Talon, 20 Venom, 20 Death Sentry.
- clvl 1 to 30. Dragon Talon is clvl 1, no prerequisite (REPO table), so it is online from clvl 1 as a pure melee kick; Icy Veins (S snippet `[D2R]`) takes Dragon Talon with Claw Mastery at 5 and Burst of Speed at 6-10. Dragon Talon itself is a physical kick that uses the boot, not the weapon, damage (UNVERIFIED in the fetched text). Real power needs the charge-ups (Tiger and Cobra Strike) and Mosaic or similar gear.
- Stats. Strength for gear, Dexterity for 75% block (Budget) or gear (Standard), rest Vitality (SRC).
- Gear. Mosaic (claws, in the guide), Guillaume's Face, Duriel's Shell and Chains of Honor, Enigma; Mosaic availability offline is UNVERIFIED (not in the repo ladder list, but the repo SME also does not list it). Cheap alternative is high-damage boots.
- Merc. Act 3 Fire Iron Wolf from Asheara with Enchant (SRC), not an Act 2 merc.
- Strengths. Tank, boss damage. Weaknesses. No clear, low mobility, specific gear (SRC).
- Respec point. None needed.
- BOT SUITABILITY 4 of 5. The only Assassin line that is plain melee with an `attack`-driver row (Dragon Talon, melee, REPO), so it reuses the Paladin melee approach; no trap bookkeeping. Concern: Dragon Talon's kick cadence and charge-up management in the community play (use Talon every few seconds to keep charges, SRC) is skipped by the bot at some damage cost, and the merc is an Act 3 choice outside the standing Act 2 flow.

### S4. Blade Fury and Blade Shield Bladesin (clear)

- Role. Dense-pack clear with passive damage (SRC https://maxroll.gg/d2/guides/blade-assassin).
- Skills. Standard: 1 each Fade and Fire Blast (up to 6 total for the Death Sentry synergy); max Blade Fury, Blade Shield, Blade Sentinel, Claw Mastery, Death Sentry. Starter: Blade Sentinel first (SRC).
- clvl. Blade Sentinel clvl 6, Blade Fury clvl 18 (needs Blade Sentinel and Wake of Fire), Blade Shield clvl 30 (REPO table); the Wake of Fire prerequisite adds a point detour. Not a leveling line. UNVERIFIED which clvl it is competitive.
- Stats. Strength for gear, Dexterity for 75% block, rest Vitality (Standard); some extra Dexterity for attack rating (SRC).
- Gear. Claws (Plague Scissors Suwayyah `[D2R]`, not available as such offline), Death's Hand and Death's Guard, Angelic Halo and Wings.
- Merc. Act 2 Might with The Reaper's Toll (Decrepify) (SRC).
- Strengths and weaknesses. Tanky, passive damage; low magic find, "needs very high Attack Rating", Blade Shield has a small radius (SRC) and needs repairable or indestructible weapons.
- BOT SUITABILITY 2 of 5. Blade Fury is a self-buff row in the table (REPO, shape `self`, driver `buff`), Blade Sentinel and Blade Shield `ground` or melee rows; the loadout line is nonstandard and the community play (Blade Shield at point blank, Blade Fury cast then position) needs positioning logic. Blade Shield also needs weapon durability management. Not recommended before the melee driver is proven.

### S5. Phoenix Strike and Dragon Tail martial arts caster (late elemental melee)

- Role. Physical and elemental martial arts; Maxroll has Dragon Tail and Dragon Talon pages (search result titles seen, https://maxroll.gg/d2/guides/dragon-tail-assassin, not fetched), Icy Veins a Dragon Tail page (snippet). Evidence is thin: titles and snippets only.
- Skills. UNVERIFIED allocation; the REPO table gives Dragon Tail clvl 18 (needs Dragon Claw), Phoenix Strike clvl 30 (needs Cobra Strike and Blades of Ice), Dragon Flight clvl 24. A forum snippet (Icy Veins, S) argues for Tiger Strike points over Dragon Talon in a Phoenix build, untested.
- clvl, respec, merc, gear. UNVERIFIED (not read).
- BOT SUITABILITY 2 of 5, UNVERIFIED: charge-up skills (Tiger, Cobra, Phoenix) are "melee" rows with a driver (REPO) but the bot has no charge-up bookkeeping.

## 3. Barbarian (5 builds)

Leveling to clvl 30 (Double Swing first, Frenzy at 24, War Cry only after the respec) is in `docs/research/guides-paladin-barbarian-2026-11-30.md` section 3; it is not repeated. All endgame lines below are Maxroll `[D2R]`; a classic Blizzard Barbarian page (warcry stacking, thin) is in that companion doc. The Maxroll Barbarian page for Whirlwind and Frenzy share a Standard Dual Grief Phase Blade gear core (Grief is ladder-flagged by Almar and not by this install's table, DISAGREE, REPO), which is not offline-safe.

### B1. Whirlwind (clear)

- Role. Clear, "durable, easy to learn, gear dependent, slow against physical immunes" (SRC https://maxroll.gg/d2/guides/whirlwind-barbarian-guide).
- Skills. Standard: 1 each Find Item, Grim Ward, Battle Command, Battle Cry, Increased Speed, Natural Resistance, Leap, Leap Attack; max Whirlwind, Blade Mastery, Battle Orders, Find Potion, Berserk; Starter takes Polearm Mastery and Obedience (ladder-flagged) (SRC).
- clvl. Whirlwind is clvl 30 and needs Leap Attack (18) and Concentrate (18) (REPO V skills.txt), so not before clvl 30. Maxroll's own leveling is Double Swing then War Cry, not Whirlwind (REPO companion doc). Respec at clvl 18 and clvl 30 pattern (companion doc `[D2R]`).
- Stats. Strength and Dexterity only for gear, rest Vitality (SRC); 63% FCR and 27% FHR breakpoints `[D2R]`.
- Merc. Act 2 Might, Reaper's Toll (Decrepify), Insight (ladder-flagged) (SRC).
- Notes. You cannot drink potions while spinning (SRC), the build "cuts around the edge of crowds" (SRC).
- BOT SUITABILITY 1 of 5. Whirlwind, Leap and Leap Attack are UNSUPPORTED rows (movement attacks, no driver); the repo review says "needs the movement-attack driver, do not start here" and d2d's Whirlwind radius deviates (REPO `docs/process/barbarian-support.md`). Potion lock during the spin is a hard bot hazard.

### B2. Frenzy (single target and clear)

- Role. High mobility melee; Frenzy builds attack-speed stacks; Uber variant exists (SRC https://maxroll.gg/d2/guides/frenzy-barbarian).
- Skills. 1 each Battle Cry, Find Item, Grim Ward, Shout, Battle Command, Increased Speed, Natural Resistance, Leap, Leap Attack; max Frenzy, Double Swing, Blade Mastery (or the weapon mastery), Battle Orders, Berserk (SRC).
- clvl 1 to 30. Frenzy is clvl 24 and needs Double Throw (12) which needs Double Swing (6) (REPO V), so the community leveling is Double Swing to clvl 24 and Frenzy after (REPO shipped `barbarian_frenzy_guide`); online at clvl 24, full at 30 plus.
- Stats. Gear only, rest Vitality (SRC). Merc. Act 2 Might, Reaper's Toll; Insight early (ladder-flagged here).
- Gear. Oath and Treachery `[D2R]` Budget; Oath is ladder-flagged, Treachery is not; Dual Grief standard.
- Strengths. Mobile, fast, good single-target. Weaknesses. Heavily gear dependent, slow against physical immunes (SRC).
- BOT SUITABILITY 4 of 5. Frenzy is a melee `attack`-driver row that reuses the Paladin melee loop (REPO `barbarian-support.md`: B1 Frenzy first). Barbarian mana is cheap (REPO V: Frenzy 3) and there is no rage, and only buff bookkeeping (Battle Orders, Shout) is extra. Frenzy stacks vs single cast is fine for a bot. Best Barbarian fit.

### B3. Double Throw (ranged elite hunter)

- Role. "Strong at range, solo Elite hunter" (SRC https://maxroll.gg/d2/guides/double-throw-barbarian-guide).
- Skills. 1 each Increased Speed, Iron Skin, Natural Resistance, Howl, Shout, Battle Command, Grim Ward, Frenzy; 10 each Find Item, Battle Orders; max Throwing Mastery, Double Swing, Double Throw, Find Potion (SRC).
- clvl. Double Throw is clvl 12 (needs Double Swing) (REPO V). Online early as a skill, but strong only with good throwing weapons (SRC; the guide's gear is `[D2R]` uniques, rare and crafted throwing weapons).
- Stats. Strength for gear, 200-300 Dexterity (Standard), rest Vitality (SRC).
- Merc. Act 2 Might with Hustle early; Act 1 Fire Rogue with Faith (ladder-flagged) at standard.
- Ammo. The guide says quantity "is no longer a concern" because Throwing Mastery can avoid consuming it `[D2R]`; in 1.14d throwing weapons are stacks and are consumed (REPO SME S); UNVERIFIED how Throwing Mastery behaves in 1.14d.
- Notes. Double Throw is stationary (SRC); avoid cold damage on gear because it shatters corpses needed for Find Item.
- BOT SUITABILITY 2 of 5. Double Throw is UNSUPPORTED (no driver, kind K15 throwing; REPO). Ammo needs, stationary casting and Find Item corpse logic make it a poor first target.

### B4. War Cry (stun clear, magic find)

- Role. Stun nova clear, "among the highest magic find options", "inefficient against act bosses", high APM (SRC https://maxroll.gg/d2/guides/war-cry-barbarian).
- Skills. 1 each Find Item, Grim Ward, Increased Speed, Iron Skin, Natural Resistance, Leap, Leap Attack; max War Cry, Battle Cry, Battle Orders, Taunt, Howl; MF variant ends with Find Potion (SRC).
- clvl 1 to 30. War Cry is clvl 30 and needs Battle Cry (18) and Battle Orders (24) (REPO V). Maxroll's leveling uses it after the clvl 30 respec (companion doc), so it is not a clvl 1-30 line. Stats: Strength for gear, Vitality (SRC); Energy only in the MF variant (SRC).
- Merc. Act 2 Might, Reaper's Toll; Insight early (ladder-flagged here).
- Notes. High FCR drains mana quickly; the Starter variant is limited to easy areas because War Cry is costly (SRC).
- BOT SUITABILITY 2 of 5. War Cry and Battle Cry are UNSUPPORTED novas ("stun and curse novas, no loop, no positioning", REPO); mana is the bot's constraint; and the build avoids bosses, which the bot must kill.

### B5. Concentrate and Berserk melee (Hammerdin-like single target) (thin evidence)

- Role. A single-target melee build around Concentrate (clvl 18, needs Stun) and Berserk (clvl 30, needs Concentrate; REPO V). No dedicated Maxroll page was found in the build list; Berserk appears only as a late secondary point in Whirlwind and Frenzy (SRC). UNVERIFIED as a community build: no fetched source gives a Concentrate or Berserk allocation, stat split or respec; Icy Veins and PureDiablo were not reachable.
- Skills (design inference, UNVERIFIED). Bash 1, Stun and Concentrate to max, Berserk after the clvl 30 gate, Battle Orders and Shout as buffs.
- BOT SUITABILITY 3 of 5, UNVERIFIED. Concentrate and Berserk are `attack`-driver melee rows (REPO capabilities) and Concentrate keeps the player uninterrupted (no hit recovery interrupt, UNVERIFIED), so the movement-free melee shape fits; no source backs a build around them yet.

## 4. Summary table

Scores: 1 = very hard to automate safely, 5 = easy; "why" cites the capability table and bot facts of this repo.

| Class | Build | Role | Online at clvl | Bot 1-5 | Why |
|---|---|---|---|---|---|
| Amazon | A1 Javazon (Lightning Fury, Charged Strike) | clear and boss | skills 18 / 30, build 38 plus | 3 | melee Charged Strike easy, thrown ammo and repair rule missing, no respec |
| Amazon | A2 Poison and Plague Javelin | clear, DoT | 6 / 18 | 3 | simple ranged, kiting through the cloud and quantity unhandled |
| Amazon | A3 Multiple Shot bow | clear | 6, gear dependent | 2 | ammo, gear gate, kiting and Decoy |
| Amazon | A4 Strafe bow | clear and boss | 24 | 2 | movement-coupled skill, ammo |
| Amazon | A5 Fire and Exploding / Cold and Freezing Arrow | leveling, mana-light | 1 / 12 | 4 | one targeted ranged skill, SME no-respec line, ammo and mana belt needed |
| Assassin | S1 Lightning and Death Sentry | clear and boss | 38 (24 / 30 skills) | 2 | trap planning, respec needed, lightning immunes |
| Assassin | S2 Wake of Fire and Fire Blast | leveling, clear | 12 / 24 | 3 | shipped no-respec line, trap placement and mana, fire immunes |
| Assassin | S3 Dragon Talon Kicksin | boss | 1 | 4 | plain melee driver, no traps, Act 3 merc |
| Assassin | S4 Blade Fury and Blade Shield | clear | 18 / 30 | 2 | positioning, durability, self-buff row |
| Assassin | S5 Phoenix Strike / Dragon Tail (thin) | melee elemental | 18 / 30 | 2 | charge-up bookkeeping, evidence thin |
| Barbarian | B1 Whirlwind | clear | 30 | 1 | no movement-attack driver, potion lock |
| Barbarian | B2 Frenzy | single target | 24 | 4 | melee driver reuse, cheap mana, project's chosen line |
| Barbarian | B3 Double Throw | ranged elite | 12, gear dependent | 2 | unsupported row, ammo, stationary |
| Barbarian | B4 War Cry | stun clear, MF | 30 | 2 | unsupported nova, mana, avoids bosses |
| Barbarian | B5 Concentrate / Berserk (thin) | melee | 18 / 30 | 3 | attack-driver melee, no community source |

## 5. Which fit d.idle best

- First choices. Barbarian Frenzy (B2) is the clearest: its driver is the Paladin melee loop, its mana is cheap, the plan table and profile already exist (REPO), and the only blockers are the clvl 24 gate and buff handling. Amazon Fire and Exploding Arrow (A5) is the best ranged line; the missing pieces are an ammo rule, a mana potion belt column and a merc, and it has no respec need. Assassin Dragon Talon (S3) is the only Assassin line that avoids trap management, but it needs the Act 3 Fire merc and is a boss build with no area clear.
- Second wave. Javazon (A1) and Wake of Fire (S2) are the community's default lines for their classes and the repo already ships the fire-trap table; both want a respec before the damage arrives (A1 at 38, S2 optional), so they stay behind the respec work.
- Avoid for now. Whirlwind (B1), War Cry (B4), Double Throw (B3), the Strafe and Multiple Shot bows (A3, A4), Blade Fury (S4), and Lightning/Death Sentry (S1) hit unsupported rows, ammo logic, positioning, or an unavailable respec.
- Cross-cutting. (1) The community merc answer (Act 2 Might with Insight or Infinity) leans on ladder-only runewords that are off offline 1.14d; the offline merc is a Defiance, Prayer, Holy Freeze or Might hire with Smoke, Treachery or Stealth-class gear (REPO SME). (2) Every one of these guides assumes `[D2R]` features (Terror Zones, /players, Sunder charms, Cube recipes of the later patches); take the skill allocation and stat split, not the gear. (3) The Arreat Amazon page confirms the classic core (Critical Strike, Avoid, Dodge, no Energy, mana steal, Valkyrie, Decoy) and is the only classic source read.

## 6. Open questions

1. Classic Assassin: no classic source read; the trap cap and trap placement behavior in 1.14d need an Arreat or PureDiablo page or a live probe (UNVERIFIED).
2. Is Mosaic, Call to Arms and Chains of Honor available offline 1.14d? The repo ladder-flag table does not list them; confirm in runes.txt.
3. How does Throwing Mastery behave for quantity in 1.14d (D2R text says it can avoid consumption)? Needed before any thrown build.
4. The free respec trigger and count in 1.14d (open question inherited from `community-builds-2026-11-30.md`).
5. B5 and S5 have no real source; read Icy Veins and PureDiablo (blocked here) before relying on them.
