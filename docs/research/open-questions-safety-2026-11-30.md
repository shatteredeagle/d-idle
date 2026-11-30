# Surviving and routing a solo Normal hero, clvl 1 to about 30: what veterans do vs what our data does

Author: Claude (research agent, internal run, card oqsafety), 2026-11-30. Docs only: no data, code or live game touched.
Target: classic LoD 1.14d, offline single player. D2R-only facts are flagged **[D2R]**.

Tags (one per claim, access date 2026-11-30 for every URL): **SRC** one source I read, URL given; **CONSENSUS** two or more independent sources agree; **FORUM** player opinion (Blizzard forum, Reddit via the Arctic Shift archive), needs a guide to count; **DISAGREE** sources differ; **UNVERIFIED** memory or inference, nothing read.

Sources (short names):
- ARR-BOSS / ARR-SUP / ARR-Qn / ARR-GAM / ARR-POT / ARR-RW = Arreat Summit classic mirror, `https://classic.hiveworkshop.com/diablo2exp/` + `monsters/act1-andariel.shtml`, `act1-smith.shtml`, `act1-griswold.shtml`, `act2-summoner.shtml`, `act2-duriel.shtml`, `act3-mephisto.shtml` (ARR-BOSS); `monsters/act{1,2,3}-superuniques.shtml` (ARR-SUP); `quests/act1.shtml` (ARR-Q1); `basics/gambling.shtml` (ARR-GAM); `items/potions.shtml` (ARR-POT); `quests/rewards.shtml` (ARR-RW). Blizzard's own strategy text, 1.1x era.
- HC1 = Blizzard forum "Hardcore - How to survive ACT I - Normal" https://us.forums.blizzard.com/en/d2r/t/hardcore-how-to-survive-act-i-normal/5494 (FORUM, with replies; also cited in docs/sme/play-safety.md as FOR).
- HC2 = https://us.forums.blizzard.com/en/d2r/t/hardcore-guide-for-act-ii-normal/118929 (FORUM; D2R-era thread, Legacy content).
- HC3 = https://us.forums.blizzard.com/en/d2r/t/hardcore-guide-for-act-iii-normal/119412 (FORUM).
- ZAX-D / ZAX-M = https://us.forums.blizzard.com/en/d2r/t/how-to-beat-duriel-normal-on-hardcore-as-sorceress-guide-by-zax/100019 and `.../how-to-beat-mephisto-normal-on-hardcore-as-sorceress-guide-by-zax/100128` (FORUM).
- ALM = https://almarsguides.com/Computer/Games/Diablo2/Leveling/ (classic route table, SRC).
- RDT-1 = Reddit r/diablo2 posts 5lpbfn and 5cd3uq (Arctic Shift API, FORUM; multiplayer ladder advice, little use solo).
- GEN = docs/research/guides-general-2026-11-30.md (agent/guides-general: Maxroll, Almar, DiabloBytes, PureDiablo routes, potion economy). I cite it, I did not redo it.
- PS = docs/sme/play-safety.md (modifier numbers from the Arreat bonus page, corpse rules, Kolbot thresholds), POT = docs/sme/potion-policy.md, SP = docs/research/sorc-clvl16-plateau.md, PAL12 = docs/research/pal-seed12-deaths-2026-11-30.md.

Not reached: Maxroll `/d2/resources/act-1` and `act-2` (404 by plain fetch and by the headless browser on the worker host), Fextralife and Fandom (blocked, skipped, no workaround), Reddit search by free text returned mostly off-topic posts (listed in section 9). **No source I read gives a per-clvl danger map for solo Normal. Section 1 assembles one from area levels, super unique tables and the HC threads; the clvl numbers inside it are my EXP read unless a source is named.**

## 1. Route and farm windows, with danger by area

### 1.1 What the sources print (SRC unless noted)
- Route skeleton, CONSENSUS (ALM, GEN's three guides): Den of Evil first (clvl 1 to 4, +1 skill point and a free respec: ARR-RW SRC), then Blood Raven or Cain, Tristram as the clvl 4 to 15 field, Andariel at 15 to 17, Act 2 quests 17 to 25 then Tal Rasha tombs, Duriel about 25, Act 3 at 25 to 26, Mephisto at 26 to 28 (ALM). All of these are party and ladder routes (RDT-1: join full 8-player Tristram games; FORUM). **Solo offline you get 1x XP, and the Tristram route needs Cain (Rakanishu, Griswold, a champion pack): treat the printed clvl windows as an optimistic floor, not as a safe entry level.**
- Area levels, Normal (PD-Q via GEN, SRC): Blood Moor 1, Den 1, Cold Plains 2, Cave 1 2, Burial Grounds 3, Stony Field 4, Dark Wood 5, Black Marsh 6, Tristram 6, the Countess area 7 or so, Outer Cloister 9, Barracks 9, Jail 10, Cathedral 11, Catacombs 11 to 12, Andariel monster level 12 (ARR-BOSS). Act 2: Sewers 13 to 14, Halls of the Dead 12 to 15, Duriel monster level 22 (ARR-BOSS). Act 3: Mephisto monster level 26 (ARR-BOSS). Champion and unique packs are +2 and +3 levels over the area (PS section 2, SRC from the Arreat bonus page).

### 1.2 Danger by area (my assembly; sources named per row)

| Area | Danger and why | Source and tag |
|---|---|---|
| Blood Moor, Den (clvl 1 to 4) | Fallen packs are weak singly; Fallen Shamans revive Fallen, kill shamans first; the Den has Corpsefire (Spectral Hit zombie); outside the Den the Fallen have no shaman | Web search snippets of gamerguides and diablowiki (S); Arreat Corpsefire row (ARR-SUP, SRC) |
| Cold Plains (area level 2), the clvl 4 trap | Danger is not the area level. Bishibosh (Fallen Shaman, Fire Enchanted, Magic Resistant) roams Cold Plains; Coldcrow (Cold Enchanted, archer pack, cold nova on death) sits in the Cave; the Burial Grounds door is here | ARR-SUP SRC, HC1 FORUM. Why clvl 4 dies: a 60-mana caster has about 1 spell per pack and 4-slot belt (UNVERIFIED reading of our logs: docs/earlygame.md shows Fresha out of mana in 13 percent of clvl 4 to 6 time). Veterans do not sit in Cold Plains at 4: they stay in the Blood Moor until Den is done (ALM: clvl 1 to 4 Den and Cain) |
| Burial Grounds (Blood Raven) | Blood Raven (Fire Arrow, raises zombies) is the first ranged elite; clear the surroundings, dodge arrows | ARR-SUP SRC, HC1 FORUM |
| Stony Field, Underground Passage, Dark Wood | Rakanishu (Lightning Enchanted, Extra Fast) at the Tristram road: each hit on him releases bolts, do not melee in a crowd; Treehead Woodfist (Extra Strong, Extra Fast) guards the Inifuss tree, kill minions first | ARR-SUP SRC, HC1 FORUM |
| Black Marsh, the Countess area | goatmen, ghosts that drain mana, dark rangers; the Countess is a Dark Stalker, Fire Enchanted | ARR-SUP SRC, HC1 FORUM |
| Tristram | Griswold (Cursed: Amplify Damage, immune to knockback); Cain cage pack | ARR-BOSS Griswold row, SRC (level 5, damage 2 to 6 in Normal) |
| Outer Cloister, Barracks | crowded rooms, "surround risk"; Barracks has Black Rogues (archers), Death Clan Berserkers, Devilkin shamans, The Smith (Extra Strong, level 10, damage 7-9 per hit as printed) | HC1 FORUM; ARR-SUP and ARR-BOSS SRC |
| Jail 2 | Pitspawn Fouldog (Cursed, Cold Enchanted) and a pack: cold slows, curse doubles damage | ARR-SUP SRC, HC1 FORUM |
| Cathedral | Bone Ash (Extra Strong, Cold Enchanted, Magic Resistant), "unlikely to kill you" | ARR-SUP SRC, HC1 FORUM |
| Catacombs | tainted and spider packs with Fanatic or Extra Fast, retreat to town on sight | HC1 replies FORUM; modifiers in PS SRC |
| Act 2 Sewers | Burning Dead archers in packs (fire arrows, pull small groups); Radament (Extra Fast, resists cold and poison, revives skeletons) on level 3 | HC2 FORUM, ARR-SUP SRC |
| Act 2 poison | many monsters apply long poison; super poison cannot be out-healed by potions, one Antidote kept at all times, else town | HC2 FORUM |
| Act 2 lightning | Lightning Scarabs release charged bolts when hit, near town too; lightning resist is the first Act 2 priority | HC2 FORUM |
| Maggot Lair, Claw Viper Temple, Tombs | Coldworm (Cold Enchanted, nova with poison); Fangskin (Lightning Enchanted, Extra Fast, vipers charge and always hit); Greater Mummies revive; Blunderbores stun and crush when surrounded | ARR-SUP SRC, HC2 FORUM |
| Arcane Sanctuary | Summoner platform: clear monsters first, he casts Fire Ball, Glacial Spike, Fire Wall, Frost Nova | ARR-BOSS SRC |
| Act 3 | Fetish Shaman Inferno, Flayers and Soul Killers in groups, Sszark (Extra Strong, Cursed, Spider Cavern), Stormtree (Extra Fast, Lightning) at Lower Kurast, Gloams, Vampire Lords (Meteor), Council in Travincal never together, Bremm (Aura plus Lightning Enchanted) in Durance 3 | HC3 FORUM, ARR-SUP SRC |

Terms in the brief that I could not confirm: "Dried Corpses" as a Normal killer (no source; Burning Dead Archers and Greater Mummies are the named ones), "Sand Maggots" (only Coldworm and the Maggot Lair in HC2; the brief's maggot danger is the room filling up, kill the large ones fast), "Dark Stalkers" (the Countess is the Dark Stalker; no pack of them in Normal in any source I read), "Blood Hawks" (HC3 says the Act 3 bat unique is Icehawk Riftwing and no hawk is a danger in Normal), "Flayer shamans" (Fetish Shamans and Soul Killer shaman Endugu: Fire Enchanted, Magic Resistant, HC3 and ARR-SUP). UNVERIFIED for the rest.

### 1.3 Modifier threats that matter in Normal (numbers in PS section 2, SRC Arreat bonus page)
Extra Fast (+100 move, cannot outrun, fight in a corridor), Extra Strong (+135 percent unique damage), Cursed (Amplify), Fire Enchanted (explosion on death, Normal 11 to 19 percent of a normal monster's max life), Cold Enchanted (slow, nova on death), Lightning Enchanted (8 bolts when hit), Mana Burn (drains small caster pools), Fanatic champion (+100 move, +90 percent damage). Magic Resistant is not selectable in Normal for random packs (PS), but super uniques carry it. Immune packs are a Hell problem (PS, FORUM). CONSENSUS between PS (Arreat) and HC1 replies: elemental champions kill more characters than anything else.

## 2. Boss notes, Normal, 1.14d

Numbers are copied from the Arreat boss pages (SRC) as printed in their table; where the table columns look odd I say so. "Level" is monster level.

| Boss | Level | HP (Normal) | Damage | Resists (fire, cold, lightning, poison) | Notes |
|---|---|---|---|---|---|
| The Smith | 10 | table prints 101 (looks too low, U) | 7 to 9 per hit | 0, 0, 0, -50 | Extra Strong, in a crowded Barracks (ARR-BOSS) |
| Blood Raven | not read | not read | Fire Arrow | not read | ARR-SUP lists the skill only |
| Andariel | 12 | 1,024 | 6 to 19, AR 169 | -50, 50, 50, 80 | Poison Strike and Cloud; chills barely (chill effectiveness 25 percent); Arreat: fight from range, portal first, circle the lake at the lair doors to heal (ARR-BOSS SRC) |
| Radament | not read | not read | | | Extra Fast, resists cold and poison, revives skeletons, Sewers 3 (ARR-SUP, HC2) |
| Summoner | 18 | 82 to 110 | | 50, 50, 50, 0 | "life is fairly low", rush him, dodge projectiles, lead blockers away first (ARR-BOSS SRC) |
| Duriel | 22 | 3,995 | melee 19 to 25, Smite stuns 1.8 s, Jab | 20, 50, 20, 20 | Holy Freeze lvl 5 adds 30 to 35 cold and slows 42 percent; open a portal in or by the lair; Arreat advises Static Field, minions and Valkyries to distract; hirelings do 50 percent in Normal (ARR-BOSS SRC) |
| Mephisto | 26 | 6,036 | melee 50 to 75 | 33, 25, 33, 50 | Lightning, Charged Bolt, Poison Nova, Frost Nova, Blizzard; clear the Council first, or lure and portal them away (Arreat trick, ARR-BOSS SRC) |

Per-class tricks, all FORUM unless a table row says SRC:
- **Andariel** (all classes): Antidotes before (3 to 5 is the usual advice: Icy Veins snippet, S; HC1 replies FORUM), portal open before the fight (ARR-BOSS SRC), ranged classes kite around the lake, melee drinks potions and runs the lake when low (ARR-BOSS SRC). 80 percent poison resist and -50 fire: fire damage kills her fastest (S snippet, CONSENSUS with the table).
- **Smith**: not required to kill him; quest completes by reaching the Malus (S snippet). Lure him away after dropping a portal near the Malus (S). Tools of the Trade requires clvl 8 (ARR-Q1 SRC) and imbues one item to rare. Charsi's imbue is the Act 1 quest "Tools of the Trade" (quest 5, given after the Countess-area quest or on entering the Inner Cloister; ARR-Q1 and ARR-RW SRC). Larzuk's socket quest is Act 5 (Siege on Harrogath, ARR-RW SRC), not Act 1; our `campaign.imbueMinLevel` 20 is therefore a choice, not a game rule.
- **Blood Raven**: veterans clear zombies first, then fight in a line of sight where cover blocks arrows (HC1 FORUM). **No source gives potion counts.**
- **Radament**: pull his skeletons out of his range and kill them there, Antidotes, Sewers 3 (HC2 FORUM). +1 skill point and a 10 percent price drop (ARR-RW SRC: the brief's second point is wrong).
- **Summoner**: clear the platform stairs, Fire Ball and Glacial Spike hit hard in Normal, fire resist helps (ARR-BOSS SRC, HC2 FORUM).
- **Duriel**: the one point every source agrees on: **portal inside the lair or just outside** (ARR-BOSS, S snippets). HC advice: Thawing potions before (ZAX-D, HC2, ARR-POT: Thawing gives +50 cold resist for 30 s per PS), block chance helps because most of his damage is melee, several Rejuvenations, a merc as bait (PS says merc damage to act bosses is 50 percent in Normal). HC2 says clvl 20 to 24; one search snippet quotes a Paladin at 26 as "a piece of cake" and a Barbarian at 22 killed on the first try (S). **DISAGREE on clvl 20 vs 26; our entry 26 is the cautious end.**
- **Mephisto**: the Council in Durance 3 is the real fight (Bremm Sparkfist worst: Aura plus Lightning Enchanted; use range), then Mephisto: bait with the merc and use Static Field and range, or kill across the moat while he is stuck (ZAX-M, HC3 FORUM; the moat trick is S). Cold resist and Antidotes help. ARR-BOSS adds the Council-lure portal trick (SRC).

## 3. Retreat rules, potions and thresholds

What the sources give (no single source gives a complete rule):
- Veteran rule: keep life above 50 percent; drink before 50; never fight with no potion and no portal (PS section 5, HC1 FORUM). Healing potions heal over time, so run out of the fight before they pay out; drinking several does not speed it up (ARR-POT SRC). Rejuvenation is instant (ARR-POT SRC).
- Kolbot defaults, community bot (PS section 8, SRC): drink healing 75, Rejuv 40, mana 30, chicken 30, merc heal 75, belt refill when a column has fewer than 3. Our current numbers: heal 55, rejuv 35, mana 25, chicken 25 (docs/knobs.md).
- Potion values (ARR-POT SRC): Minor Healing 30 for a Sorceress, Necromancer and Druid, 45 for Amazon, Paladin, Assassin, 60 for Barbarian; Light 60 / 90 / 120; Healing 100 / 150 / 200. Minor Mana for a Sorceress is 40, Light 80, normal 160. A clvl 15 Sorceress with about 190 life needs 3 Minor or 2 Light healing potions per half bar: kit sizes below Light are mostly noise.
- Town portal: Arreat says open a portal before Andariel and Duriel so a death costs nothing (ARR-BOSS SRC). Portals can fail when you are surrounded (HC3 FORUM), so open them before the pack arrives, not at 20 percent life.
- Boss kit size: **no source gives a number.** Common sense anchors: Andariel 8 healing plus 3 to 5 Antidotes (our kit already uses 8: boss_levels.go comment), Duriel several Rejuvenations plus Thawing (ZAX-D). UNVERIFIED for counts.
- Exits in order of use (PS section 5): drink, back off or close a door, portal, waypoint, game exit.

## 4. Monster modifiers and resists to avoid (Normal)
- Never melee Mana Burn or Cursed uniques with a small pool or low life; leave the area or kill the curser first; the town healer clears curses and poison (PS, HC1 FORUM).
- Physical builds vs Stone Skin (Toorc), Ghostly champions (80 percent physical reduction, PS); casters vs Magic Resistant: Bishibosh, Bonebreaker, Bone Ash, Wyand, Beetleburst, Coldworm, Dark Elder (ARR-SUP SRC); fire is wasted on Fire Enchanted (+75 fire resist, PS) and Countess.
- Immunities: Normal has none worth routing around apart from super unique resist combos above; physical immune packs appear from Nightmare (PS section 2). 1.14d: Normal never lowers your resists; Nightmare -40, Hell -100 (PS, SRC Arreat difficulty).

## 5. Waypoints, portals and the Cold Plains clvl 4 trap
- Waypoint first, always: the standard Normal order is town, Blood Moor, Den, Cold Plains WP (a 5-minute detour that saves every later walk), then Stony Field, Dark Wood WP, Black Marsh WP, Outer Cloister WP (Monastery), Jail WP and Catacombs 2 WP (ALM and GEN, SRC for the waypoint list). Waypoints and portals are free; the cost is walking into the next hostile pack before you reach one.
- Portal habit: drop a portal at the start of any elite or boss approach, not on arrival at the pack (ARR-BOSS SRC); return by the portal after restocking.
- The "Cold Plains at clvl 4" trap is **our own observation, not a printed rule**: area level 2 is easy, but Cold Plains has a super unique shaman roaming, the Cave archers, and an open field with many Fallen and Quill Rats arriving together; with a 4-slot belt and 4 levels a caster has under 100 life (UNVERIFIED mix of our earlygame.md and the sources above). Our data already says melee enters at 4 and others at 5 (`progression-normal.json`). The veteran fix is the same: finish the Den, use the free respec only later, and do not enter a field until you can survive 3 hits from its packs. **No printed clvl for Cold Plains exists.**

## 6. Corpse recovery and what to do after an offline death
All of this is in PS section 6 (SRC Arreat characters page, not re-read here); the points that matter for our bot:
- Normal: no XP loss on death (SRC Arreat difficulty page via PS). Death costs time and the gold share (clvl percent of carried gold, capped at 20 percent in the page), plus a corpse run.
- Open (offline) characters keep only the OLDEST corpse (SRC Arreat characters, quoted in PS). Ours assumes newer bodies may exist: still an open question in PS (needs a live two-death test).
- Human routine: heal and restock first, then portal back, kill or lure the pack at the body, pick up in a safe order. Do not pick up gear you cannot equip yet (strength restrictions, PS).
- ALM and HC1: "do not leave the game before looting the corpse"; on exit the corpse is in town next game (SRC, PS).

## 7. Shopping and gambling at low level
- Gambling (ARR-GAM SRC): stock is item level clvl -5 to +4 (minimum 5), quality of the base item depends on that, 89.85 percent magic, 10 percent rare, 1 in 1,000 set, 1 in 2,000 unique. Rings and amulets can be gambled for rares from the start; Diadem or other high quality-level bases can roll high affixes even at low clvl (page says so). Chance for an Exceptional base is max(0, (ilvl - qlvl) x 0.9 percent + 1 percent) (page).
- Veteran opinion on low-clvl gambling is mixed: FORUM thread says gambling rings and amulets at very low level wastes gold; another says circlets and tiaras; D2R guides suggest boots, gloves and belts (S snippets, **[D2R]** pages, DISAGREE). Our plan: spend on potions, tome, belt, then 2-socket helms and armor at Charsi (GEN, Maxroll SRC); gamble only with spare gold.
- Where: Gheed gambles in Act 1; Elzix in Act 2; Alkor in Act 3 (S snippet). Charsi repairs and sells armor (S snippet). Akara sells potions, Tome of Town Portal and Identify (first buys; S snippets, tomes about 350 each [D2R], U for 1.14d). Fara repairs and sells 3-socket armor and shields in Act 2; Lysander sells better potions than Akara; Drognan sells staves (HC2 FORUM, S snippets). Act 3: Ormus sells stronger potions and a teleport staff (HC3 FORUM).
- **Imbue**: Charsi's reward for Tools of the Trade (kill the Smith, get the Horadric Malus, clvl 8 minimum). It makes a rare out of any base; clvl sets which affixes; best used on an Exceptional or Elite base (ARR-RW and ARR-Q1 SRC). Larzuk (Act 5, clvl irrelevant) adds sockets; he is **not** Act 1.
- Our shop data: Minor potions only at clvl 16 (SP), caster kit 2 mana potions, 4 healing. Buying Light potions as soon as clvl allows and a bigger belt are the shopping upgrades; both are already in the potion policy code (POT).

## 8. Extras a bot developer needs (numbered)
1. **Link-waits are not a game rule.** PAL12 shows 8 Barracks deaths on one seed at one spot, 50 to 60 s after arriving, all during a lab d2d 60 s link-wait while the hero stood in the entrance with hostiles around; the other two seeds, whose neighbours linked, had no deaths. SP's seed 12 shows the same seed, same spot, same count. So "casters die in Cloister and Barracks at clvl 15 to 16" partly measures the link-wait artifact, not game danger. Seeds with immediate links show Barracks lifeLost 43 to 193 per visit in SP seed 11 (V in SP), so real danger exists too, but the entry-18 rule lacks a control run on a seed without a wait. UNVERIFIED how much of SP's deaths were link waits.
2. In real 1.14d a human takes the first Barracks room with a door fight: back out to the door, fight in the doorway so only 1 to 2 can reach (PS section 5 point 2, SRC Arreat). A bot that stops moving in the entrance to wait for a world model is the worst posture.
3. Fallen Shamans resurrect Fallen, Greater Mummies and Radament's skeletons revive: kill the reviver first (PS, SRC Arreat basics; HC2 FORUM). Cold shatters corpses so they cannot be raised (PS).
4. Poison: the first Antidote use is Radament, not Andariel (HC2 FORUM); if none, town (HC2).
5. Act 2 needs lightning resist before Sewers scarabs and Arcane (HC2). Fire resist for Act 3 Fetish Shamans, cold for Mephisto, lightning for Gloams and Bremm (HC3). All FORUM, consistent with the resist-floor files in docs/sme/resist-floors.md (not re-read).
6. Mercenary: hire the Act 2 Desert Mercenary with Prayer (HC2 FORUM); GEN covers the table.
7. Act 3 Lam Esen (+5 stat points), Golden Bird (+20 life): ARR-RW SRC. Radament skill +1: SRC.
8. Rite of Passage gives one level at most, needs clvl 20 in Normal, best near 24 (ARR-RW SRC).
9. Free respec after Den of Evil (ARR-RW SRC): our bot never uses it (GEN).
10. Hellforge: reward Classic 4 gems, Expansion adds one rune per difficulty, Normal El to Amn (ARR-RW SRC). GEN's "El to Sol" is the other source: DISAGREE stays.
11. Reddit coverage: free-text search in Arctic Shift returned off-topic posts for six queries; useful hits were two ladder guides (RDT-1) that assume 8-player Tristram or Cow rushes and tell nothing about solo safety. I did not use Reddit for any number above.

## 9. Our data vs the sources

Files read (read-only): `internal/plandata/progression-normal.json`, `internal/plandata/boss_levels.go`, `internal/plandata/levelplan-normal.json` (header only; sorceress class is `active: false`, SP section 4), `docs/knobs.md` lines named in section 3, the two research docs, PAL12, docs/sme/play-safety.md and potion-policy.md. Recent change: commit 52c13cd58 (`sorcfloor`): casters enter Outer Cloister and Jail 1 at clvl 18, melee keep 12 and 13, one more Frost Nova at clvl 15 (data only).

| Item | Ours | Sources | Verdict |
|---|---|---|---|
| Blood Moor 1 to 4, Den 2 to 6 | enter 1/2, leave 4/6 | ALM Den first, clvl 1 to 4 | agrees |
| Cold Plains | enter 5, melee 4, kit_clvl 4, early_gap 1 | no printed number; super unique shaman and archers, HC1 | agrees (data is the better source here, not sources) |
| Burial Grounds (Blood Raven) | enter 6, melee 8 | Blood Raven is a ranged elite; clear first (HC1) | plausible; melee 8 is later than caster 6, odd: ranged enemies punish melee more, but archers punish casters more (EXP) |
| Stony, Dark Wood, Black Marsh | 8/7, 9, 10 | area levels 4, 5, 6; Rakanishu and Treehead in the way | agrees, windows are 4 to 5 clvl above area level |
| Countess area | enter 10 but not farm | veterans do it for runes at clvl 12 to 15 | agrees |
| Cloister, Jail 1 (casters 18) | enter 18, leave 18 | no source; area level 9 and 10 (SRC) | **measured by link-wait deaths too (section 8.1)**: no source says casters need 18; the Andariel floor is 11 (Boss 12 level) |
| Catacombs 2 to 4 | 13/14/14 to 17/18 | Andariel 15 to 17 (ALM), HC thread says clvl 12 min | ours earlier than ALM, consistent with the 2026-11-24 user decision |
| Andariel | floor 11, 10 with merc, recommended 14, 13 | ALM 15 to 17; human kills her at 9 to 10 (user) | keep (user decision) |
| Imbue | skipped below clvl 20 and without a merc | Imbue needs clvl 8; Smith 7 to 9 damage per hit, level 10 | quest is cheap value; gate is conservative; the real risk is the Barracks walk, not the Smith |
| Act 2 Sewers | enter 18 | Radament level about 14; Sewers area 13 to 14 | safe |
| Duriel | enter 26 | HC2 clvl 20 to 24; Almar 25 | cautious by about 2 |
| Mephisto, Durance 2 | 28 | ALM 25 to 26 | cautious by 2 |
| Drink 55, rejuv 35, mana 25, chicken 25 | | Kolbot 75, 40, 30, 30; PS EXP 60 to 65 | already flagged (GEN, POT); effective drink about 45 in our soaks |
| Town trip at 2 potions | | Kolbot 3 | already flagged |
| Antidote and Thawing not shopped | | Radament, Andariel, Duriel, Mephisto: SRC and FORUM | gap known (POT); HC2 adds Radament and Act 2 poison generally |
| Free respec, Golden Bird | not done | ARR-RW SRC | gaps, GEN item 4 and 5 |

## 10. Ranked changes (proposals only; nothing applied)

1. **Run a control Barracks test on a seed with no link wait before raising any more caster entry levels.** Section 8.1: SP's 18 may be a treatment of a lab artifact. Expected: avoids losing 3 clvl of caster XP at windows 15 to 17 for a problem the lab causes, or confirms the 18. Cost: one soak.
2. **Make the entrance posture safe during a link wait:** while linking, back to the arrival door or stand in the doorway and fight; never idle at the entrance with hostiles within sight (section 8.2). Expected: removes the 8-death cluster in PAL12 and SP seed 12. Data/rule change: a hold rule in the world waiter (owner d2dworld).
3. Buy and drink **Antidote before Radament** and for Act 2 poison (HC2): extend the pre-boss list in POT to Radament, Andariel, Duriel (Thawing), Mephisto (Antidote and Thawing). Expected: removes the long-poison dying loop in Act 2 sewers.
4. Raise `combat.drinkLifePct` to 60 to 65, `combat.drinkManaPct` to 30 (GEN item 1, POT, Kolbot 75/30). Expected: fewer deaths at clvl 8 to 16 from late drinks; needs an A/B. Minor Healing is 30 life for a Sorceress (ARR-POT SRC), so a drink at 55 percent of 100 life is a 30-life heal on a 45-life bar.
5. Add a **Minor to Light potion upgrade rule** at clvl 8: Light Healing is 60 for casters (ARR-POT SRC); at clvl 15 minor potions cannot keep up with 100 to 190 damage per Barracks visit (SP).
6. Do not enter Cold Plains below clvl 5 for casters and below 4 for melee (already so). Add a belt/mana condition: 2 mana potions or 60 mana, otherwise stay in the Blood Moor and finish the Den first. The data already has `kit_clvl 4`; make the kit a hard check (POT Imbue skipping suggests the same pattern works).
7. Treat the Duriel floor 26 and Mephisto 28 as caution, not need: sources say 22 to 24 for Duriel with Thawing and a portal, 24 to 26 for Mephisto. Lower by 1 or 2 only after items 3 and 5 land. Expected: about 2 clvl of Act 2 and 3 time saved. Risk: our gear is thin; EXP.
8. Take the free respec (Akara after Den, once per difficulty) and the Act 3 Golden Bird: both SRC (ARR-RW), both low risk (GEN items 4 and 5).
9. `campaign.imbueMinLevel` 20: the quest is clvl 8 and the reward is the first rare for any class; gate by Barracks safety (item 1), not clvl 20, once item 2 lands.
10. Lower the Andariel floors by nothing; keep. The sources print 12 to 17 and the user decision of 2026-11-24 stays.

## Open questions
- Does a clvl 15 to 16 caster survive the Barracks on a seed with an immediate link? (item 1)
- Does the Cold Plains clvl 4 trap come from mana or from the Cave pack? No source; our death logs (docs/earlygame.md) are the only evidence.
- Radament and Blood Raven potion counts: no source I could read; Kolbot has none either.
- Maxroll area pages (404) and Fextralife (blocked) would add per-area monster lists; skipped, not worked around.
