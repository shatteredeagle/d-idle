# Open questions: gear, loot, cube and economy for a solo offline hero, clvl 1 to 30, Normal (classic 1.14d)

Author: research agent oq-gear (Claude), 2026-11-30. Status: research, docs only. No Go change, no data change, nothing verified in a live game.
Consumer: the loot rules, the cube recipe book, the vault filters and the plan tables. Companion docs read first and not repeated: `docs/sme/economy-data.md`, `docs/sme/mechanics-items-drops.md`, `docs/sme/builds-gear.md`, `docs/sme/early-gear-policy.md`, `docs/sme/merc-auras.md`, `docs/research/merc-gear.md`. This doc adds new sources and a data-versus-source reading.

## How to read this

Tags (every web source accessed 2026-11-30): SRC = one fetched source says it (id and URL below); CONSENSUS = two or more independent fetched sources agree; DISAGREE = fetched sources conflict (both given); FORUM = forum claim (none used, see "Blocked"); UNVERIFIED (U) = my memory of 1.14d or a search snippet, nothing fetched; REPO = read in this repo (V for what the code or data says, not for the game). `[D2R]` = D2R-only or D2R-flavoured source.

Sources actually fetched (page text read):

| Id | Page | Version |
|---|---|---|
| B-Tal, B-Eth, B-Ral, B-Ort, B-Sol, B-Thul, B-Tir | Basin wiki rune pages `https://www.theamazonbasin.com/wiki/index.php?title=Tal_Rune` (same pattern for Eth, Ral, Ort, Sol, Thul, Tir): Normal drop odds per source and a ladder flag per runeword, LoD and D2R columns | LoD, "drop chance not updated for 1.13" |
| B-Cnt, B-And, B-Smith | Basin `?title=Countess`, `?title=Andariel`, `?title=The_Smith` (treasure class listings; the Smith page is two lines) | LoD |
| B-Larz | Basin `?title=Siege_on_Harrogath` (Larzuk sockets) | LoD plus D2R notes |
| B-Imb | Basin `https://www.theamazonbasin.com/wiki/index.php?title=Tools_of_the_Trade` (imbue) | LoD |
| B-Cube | Basin `?title=Horadric_Cube` (recipes) | LoD plus D2R tags |
| B-Hire, B-Des | Basin `?title=Hireling`, `?title=Desert_Mercenary` | LoD (aura table), D2R notes |
| B-Stl | Basin `?title=Stealth` | LoD |
| B-Gold | Basin `?title=Gold` (gold treasure class multipliers only) | LoD |
| H-Magic, H-Rune | Arreat Summit mirror `https://classic.hiveworkshop.com/diablo2exp/items/magic.shtml`, `.../items/runes.shtml` | LoD |
| A-Gamble, A-MF | Arreat Summit `https://classic.battle.net/diablo2exp/basics/gambling.shtml`, `.../items/magic/magicfind.shtml` | LoD |
| AL-Beg, AL-MF, AL-Lad | Almar's Guides `https://almarsguides.com/Computer/Games/Diablo2/Misc/Runewords/Lists/Beginner/`, `.../Farming/MagicFind/`, `.../Misc/Runewords/LadderOnlyInSinglePlayer/index.cfm` | 1.1x era |
| RW | d2runewizard `https://d2runewizard.com/articles/lists/runewords/low-level-runewords` (patch tag per runeword) | mixed, `[D2R]` flavoured |
| MX-Cube, MX-Quest | Maxroll `https://maxroll.gg/d2/resources/horadric-cube-recipes`, `.../important-quests` | `[D2R]` |

Blocked or not reached (listed, not bypassed; no User-Agent spoofing): diablowiki.net and purediablo.com (Cloudflare "security verification" in the browser tab), web.archive.org (the fetch tool refuses it; in the browser the page text came back empty), Arctic Shift (the public API answered HTTP 422 to the two query forms I tried, so no Reddit claim is used anywhere), Fandom and Fextralife (not attempted), Maxroll runeword, item-generation and mercenary pages (404 at the URLs I guessed), hiveworkshop runeword listing sub-pages (404). The repo companion docs carry the diablowiki numbers (via Wayback) that I could not re-fetch; I cite them as REPO and keep their tags.

## 1. What experienced players pick up, keep, sell and gamble at clvl 1 to 30 in Normal

Honest state: no fetched source gives a ranked "keep vs sell" list for Normal. What follows is built from fetched mechanics plus the veteran advice already in the repo (`docs/sme/early-gear-policy.md`, tags SRC = user and the d2-sme agent, EXP). Everything in the "experienced players" column is therefore EXP/U, not a web claim.

| Slot or item | Rule that follows from fetched facts | Tag |
|---|---|---|
| Runes (any) | Keep all. They are not affected by MF (A-MF, AL-MF) and a rune is the scarce input of every runeword and of the cube rune chain (section 3). | CONSENSUS (MF); EXP (keep) |
| White (normal or superior) bases with sockets | Keep only the exact base and socket count a reachable runeword needs (table in section 2). Runeword bases must be normal or superior ("gray") with exactly as many sockets as runes (RW, REPO builds-gear.md). | SRC RW; CONSENSUS with REPO |
| Low-quality (cracked, crude) items | Sell or drop; they cannot become runewords (REPO builds-gear.md). | REPO |
| Magic and rare gear | Wear if better and usable, sell the rest. A vendor buys at the same price in every act and repairing first does not raise it (REPO economy-data.md, Arreat vendors page). Per-item sale cap in Normal: Act 1 5,000, Act 2 10,000, Act 3 15,000, Act 4 20,000, Act 5 25,000. | REPO (V there, not re-fetched) |
| Rings, amulets, circlets | Keep identified ones with life, resists, FCR or skills; sell the rest. A circlet or wand adds "magic level" to affix level (Circlet +3, Coronet +8, Tiara +13, Diadem +18, wands, staves and orbs +1 in REPO mechanics-items-drops.md section 5; H-Magic confirms circlets, staves, wands and orbs carry magic level). | SRC H-Magic; REPO |
| Unique and set items | Identify and compare. In Normal below clvl 30 almost none beats a good rare except a few pieces (U list below). Tal Rasha's set pieces are not for this range: their required levels are in the 50s and 60s (U, memory) and the set is a Nightmare/Hell goal. | U |
| Gems | Chipped to flawed gems feed rune upgrades from Amn on (3 Thul + chipped topaz = Amn, and so on up the chain, B-Cube) and the 3-to-1 gem chain; keep one of each type and the surplus until the cube is in hand. | SRC B-Cube |
| Charms | Not needed (section 6). | CONSENSUS |
| Potions | Keep the best the belt can use; Act 1 vendors sell only minor potions, light potions come from Act 2 vendors (REPO economy-data.md). | REPO |
| Gamble | Skip in Normal (section 4 numbers). | SRC A-Gamble; REPO |

Candidate uniques and sets worth a look under clvl 30 (U, memory of 1.14d; nothing fetched, so use only to seed a filter and check against the loaded tables): Stone of Jordan and Nagelring (rings; the repo notes SoJ drops from mlvl 39 and up, REPO mechanics-items-drops.md section 6, so it is a Nightmare item in practice), Wirt's Leg (Cow level only, not reachable in Normal by clvl 30), the cheap Normal-level set pieces (Civerb's, Cleglaw's, Hsarus', Sigon's, Berserker's, Angelic, Cathan's; mixed value, U). The real "keep" signal for a bot is not the name but the base fit for a class: the repo's equip-if-better rule already does this (`internal/loot/wear.go`).

DISAGREE, gambling at clvl 15 to 30: one forum-style snippet says gambling at 15 to 30 is still wasteful, another says it is worth it; neither has numbers. The fetched Arreat page and the repo prices settle it for a bot (section 4): rings 50,000 and amulets 63,000, other types 3,000 to 31,000 at clvl 1 to 12 per roll, with about 89.85% magic quality.

## 2. Runewords realistically available by clvl 30 (Normal, offline 1.14d)

### 2.1 Ladder status (the gating fact)

The runeword rows in the game table `Runes.txt` carry a ladder flag. On 1.14d single player the "Ladder Only" runewords do not work unless the player edits the table (launch flags `-direct -txt` plus a replaced `Runes.txt`); PlugY does not help on 1.14d (SRC AL-Lad). The repo's own table read agrees: 23 rows are flagged (REPO `docs/sme/builds-gear.md` section 0, `docs/open-findings.md`), and ADR 0024 plus knob `items.ladderRunewords` (default 0) turn them on in d.idle mode only (REPO `docs/knobs.md`, `docs/adr/0024-ladder-runewords-in-didle-mode.md`). `internal/loot/loot.go` line 90 still calls this "UNVERIFIED"; the web side is now SRC (one page, AL-Lad) plus REPO data. It has never been tried in a live game (U).

Per-rune Basin pages flag these as ladder-only in LoD (SRC B-Tal, B-Ort, B-Sol, B-Thul, B-Tir; the same pages mark every one `No` for D2R): Spirit, Insight (polearm and staff), Edge, Grief, Harmony, Dragon, Fortitude, Death, Obedience. Marked not ladder on the same pages: Stealth, Leaf, Lore, Ancient's Pledge, Holy Thunder, Honor, King's Grace, Zephyr, Rhyme, Malice, Black, Heart of the Oak, Peace, Treachery, Memory, Radiance. Steel, Strength and Nadir were not on a page I could read as a row; Tir and Eth pages list every Tir or Eth runeword that is ladder and none of these is among them, so they are not flagged (SRC B-Tir, B-Eth; weak because it is by absence). Smoke (Nef, Lum) and Hustle I did not fetch: Smoke is a required-level 37 word in REPO builds-gear.md (U for the flag); Hustle is a D2R runeword (U, REPO builds-gear.md line 144).

### 2.2 The usable list (no ladder flag, required level 30 or less)

Required levels come from the rune levels (H-Rune: El 11, Eld 11, Tir 13, Nef 13, Eth 15, Ith 15, Tal 17, Ral 19, Ort 21, Thul 23, Amn 25, Sol 27, Shael 29) and agree with the runeword lists (AL-Beg, RW).

| Runeword | Runes (order) | Base, sockets | rlvl | Notes |
|---|---|---|---|---|
| Steel | Tir El | sword, axe, mace; 2 | 13 | melee; 2-socket weapon, not covered by the current pickit (section 7) |
| Nadir | Nef Tir | helm; 2 | 13 | RW only (U for flag) |
| Malice | Ith El Eth | melee weapon; 3 | 15 | the repo notes it hurts the wearer (REPO builds-gear.md line 44) |
| Stealth | Tal Eth | body armor; 2 | 17 | patch 1.07 / 1.09 SP, not ladder (SRC B-Stl) |
| Leaf | Tir Ral | staff; 2 | 19 | fire casters only |
| Holy Thunder | Eth Ral Ort Tal | scepter; 4 | 21 to 24 | DISAGREE on rlvl: RW 21, AL-Beg 23, B-Tal 24; the highest rune is Tal 17 and Ort 21, so the table value is what counts (U which) |
| Zephyr | Ort Eth | missile weapon; 2 | 21 | bows |
| Ancient's Pledge | Ral Ort Tal | shield; 3 | 21 | resist word; its three runes are the Act 5 "Rescue on Mount Arreat" reward in the repo notes (REPO builds-gear.md line 40, S there), a snippet repeats it (U) |
| King's Grace | Amn Ral Thul | sword or scepter; 3 | 25 | |
| Strength | Amn Tir | melee; 2 | 25 | |
| Honor | Amn El Ith Tir Sol | melee; 5 | 27 | 5 sockets: needs Larzuk or a rare drop |
| Lore | Ort Sol | helm; 2 | 27 | caster helm |
| Rhyme | Shael Eth | shield; 2 | 29 | |
| Peace | Shael Thul Amn | body armor; 3 | 29 | |

Not available offline without the table edit: Spirit (Tal Thul Ort Amn, 25), Insight (Ral Tir Tal Sol, 27), Edge (25), Harmony (39, B-Sol), Grief (59, U), Fortitude (59), Dragon (61), Obedience (41), Death (55). So "Spirit sword or shield" and "Insight merc polearm" from most online guides are off the table for a vanilla offline hero; the repo already has a substitution table (REPO builds-gear.md section 6). Pattern (claw) and Bulwark are D2R additions (RW tags 2.4 and 2.6, `[D2R]`).

### 2.3 Are the runes obtainable? (Normal, per kill, one source at a time)

From the Basin per-rune pages (SRC B-Tal, B-Eth, B-Ral, B-Ort, B-Sol, B-Thul, B-Tir; every page says "not updated for 1.13", so treat as order of magnitude; the Countess row is the only source that is not a long shot):

| Rune | Countess (N) | Andariel (N) | Mephisto/Diablo/Baal (N) | Radament (N) |
|---|---|---|---|---|
| Tir | 1 in 4.0 | 1 in 246 | about 1 in 296 | 1 in 346 |
| Eth | 1 in 5.5 | 1 in 351 | about 1 in 422 | 1 in 493 |
| Tal | 1 in 6.6 | 1 in 422 | about 1 in 506 | 1 in 592 |
| Thul | 1 in 13.6 | 1 in 903 | about 1 in 1,085 | 1 in 1,268 |
| Ort | 1 in 9.2 | 1 in 602 | about 1 in 723 | not listed |
| Ral | 1 in 9.6 | 1 in 632 | about 1 in 760 | 1 in 888 |
| Sol | 1 in 22.1 | 1 in 1,477 | about 1 in 1,775 | 1 in 2,075 |

Reading (C = computed from the table, U where an assumption is added): per Countess run the chance of at least one specific mid rune is about 15% (Tal), 18% (Eth), 25% (Tir), 10% (Ral, Ort), 7% (Thul), 4.5% (Sol); a run yields about 0.9 runes of those seven (sum of the reciprocals, C). So the Countess is the only realistic Normal source of Tal plus Eth for Stealth (both in one run about 2.8% by product, C; over repeated runs plus the cube chain much better), and Ral Ort Tal for Ancient's Pledge. Bosses are 1-in-hundreds per rune: not a plan. The Countess's TC: "Countess Item" and "Countess Rune", equal weight, no NoDrop (B-Cnt), monster level 11 (B-Cnt); its quality columns are Unique 883, Set 883, Rare 883, Magic 1024 (B-Cnt). The Basin Countess page lists only the codes r01 to r08 in its expansion and does not name the runes, so the per-rune pages above are the better source; the two do not contradict each other but do not prove the Sol row either (U).

Andariel's rune codes r01 to r04 are 1 in 46, 68, 209 and 313 (B-And TC listing; the page does not name them; r01 to r04 are El, Eld, Tir, Nef by table order, U). Andariel's TC: 7 picks, NoDrop 19 of weight 67, quality columns 983/983/983/1024 (B-And).

The cube chain makes lower runes into higher ones: 3 El = Eld, 3 Eld = Tir, 3 Tir = Nef, 3 Nef = Eth, 3 Eth = Ith, 3 Ith = Tal, 3 Tal = Ral, 3 Ral = Ort, 3 Ort = Thul; from Thul on a gem is added (B-Cube, MX-Cube agree: CONSENSUS). Cost in raw El for one Tal: 3^6 = 729 El (C), so the chain is a trickle top-up, not a source.

Answer for a solo hero by clvl 30: Stealth (Tal Eth) is realistic from the Countess and the cube; Leaf and Ancient's Pledge need Ral and Ort in numbers (Act 5 quest runes if they apply, U); Lore needs Sol (rare); Rhyme needs Shael (clvl 29, a gem step); Steel, Malice and Nadir are easy but weak. This matches the REPO builds-gear.md order (Stealth at clvl 17, AP next).

## 3. Cube recipes while leveling, and the quest items

Recipe text is SRC B-Cube and CONSENSUS with MX-Cube where both state it.

| Group (bot book group) | Recipe | Use at clvl 1 to 30 |
|---|---|---|
| Runes | 3 of rune N = 1 of N+1 up to Thul; from Thul a chipped, flawed, normal, flawless or perfect gem joins the three runes (3 Thul + chipped topaz = Amn, 3 Amn + chipped amethyst = Sol, 3 Sol + chipped sapphire = Shael, 3 Shael + chipped ruby = Dol, 3 Dol + chipped emerald = Hel, 3 Hel + chipped diamond = Io; Lum, Ko, Fal, Lem, Pul use flawed gems; Um and up use 2 runes) | the only upgrade path for Sol and Shael (Lore, Rhyme); Hel and up work offline (REPO builds-gear.md section 4, A2 there) |
| Gems | 3 of a grade and type = 1 of the next, chipped to flawless to perfect | feeds the rune chain and socketing |
| Upgrades | Normal to exceptional armor: Ral + Thul + perfect amethyst; weapon: Ort + Amn + perfect sapphire; exceptional to elite: Ko + Pul + perfect amethyst (armor) and Fal + Um + perfect sapphire (weapon); unique and set versions with other runes; "Ladder" noted on the unique elite step | not for Normal; needs perfect gems |
| Upgrades | Repair: armor + Ral rune, weapon + Ort rune; with a chipped or flawed gem it recharges | worse than gold at this level |
| Crafting | "magic reroll" and "rare reroll" with perfect gems or skulls and the Stone of Jordan, 3 rings to an amulet, 3 amulets to a ring | needs perfect gems, out of reach |
| Runeword-related | "Add sockets" to a normal item with a rune pair and a perfect gem (helm Ral + Thul + perfect sapphire, body Tal + Thul + perfect topaz, weapon Ral + Amn + perfect amethyst, shield Tal + Amn + perfect ruby); remove the contents of a socketed item: Hel + town portal scroll + the item | DISAGREE on version: B-Cube tags the add-sockets rows "(LoD)", MX-Cube is D2R and its socket counts (1 to 4, 1 to 6) are D2R style; U for 1.14d. The loaded game table decides: the bot's book reads `cubemain` as loaded and groups rows whose description has "socket"; check them there before relying on them |
| Quest | Horadric Staff, Khalim's Will, Tristram and Moo Moo recipes (Wirt's Leg + Tome of Town Portal; needs the Baal quest of that difficulty, MX-Cube) | quest path only |
| Other | Rejuvenation: 3 health + 3 mana (page says, with gem variants), then 3 rejuvenation = full rejuvenation; arrows and bolts swap | a bot could use the rejuvenation recipe, but the base potions cost 30 to 125 each (REPO), so a rejuvenation at 400 buy value is a drop, not a recipe target (U) |

Town portal scroll tricks: in the fetched recipe list a scroll appears only as the input of the socket-clearing recipe (B-Cube). I found no leveling trick with scrolls (SRC; U for 1.14d beyond the list).

Quest items and rewards (SRC where stated):
- Horadric Malus and imbue (Charsi, Act 1, "Tools of the Trade"): the player must be clvl 8 or more (B-Imb, MX-Quest). One imbue per difficulty (search snippet, U); optional and may be done later as long as the item has not been imbued (B-Imb). Takes a normal, low or superior item with no sockets (B-Imb) and makes it rare. DISAGREE on the item level: B-Imb says clvl + 4; H-Magic says imbued rares roll "at character level +6" (that page may mean the gamble-style roll). Skill affixes are always picked for eligible items and extra skill affixes need a high roll plus the item level: two bonuses when 70 < rand(99) + (clvl+4) < 91, three above 90 (B-Imb). What it means for a class: the best targets are class-specific bases that carry a skill affix in the rare pool (Sorceress orb or circlet, Druid pelt, Necromancer head, Amazon spear or bow, Barbarian primal helm, Paladin shield or circlet; per B-Imb and MX-Quest, "Diadems, circlets, coronets, pelts, primal helmets, belts, boots") and not items that can be gambled (B-Imb "exceptional, elite, ethereal, class-specific"). A diadem or tiara is not a Normal-vendor base (stock qlvl is bounded by act, REPO economy-data.md), so the Normal imbue is realistically a circlet or a class base at ilvl about clvl + 4. Since ilvl scales with clvl, imbuing late in Normal (clvl 25 to 30, ilvl 29 to 34) beats imbuing at clvl 8 (ilvl 12), at the price of carrying the Malus through the game (U on timing; the Malus is dropped by the Smith, B-Smith: "drops items from its TC and the Malus"). Not implemented in the bot: the repo says the imbue item choice is not done (REPO `docs/actbot.md` line 91).
- Larzuk, Act 5 "Siege on Harrogath" (kill Shenk): Larzuk sockets one non-socketed item, even an ethereal one, and the offer stays open until used (B-Larz). Socket count by item level for low, normal and superior items (B-Larz): helm 2, 2, 3 (ilvl under 26, 26 to 40, over 40); circlet 1, 2, 3; pelt and primal helm 2, 3, 3; body armor 3, 4, 4; shield 3, 3, 4; staff 5, 6, 6; sword 3, 4, 6; bow 3, 4, 6; scepter 3, 5, 5; wand 2, 2, 2; dagger and claw 2, 3, 3; axe 4, 5, 6. Magic items get 1 or 2, rare, set, unique and crafted get 1 (B-Larz). Consequences: Larzuk gives the maximum, so a 2-socket Stealth base cannot come from Larzuk on body armor (3 or 4 sockets, which suits a 3-socket Peace but not Stealth); AP (3, shield) and Lore (2, helm) can. MX-Quest agrees on the rule and that it is the most valuable item reward (CONSENSUS).
- Cube, Staff and Amulet (Act 2): the Cube is a chest item deep in the Halls of the Dead, the Staff is the Shaft (Maggot Lair) plus the Viper Amulet top (Claw Viper Temple) combined in the Cube (U, memory; not fetched, and not needed for this doc's questions; the repo's act 2 plan owns it). Radament: +1 skill point, a skill book, and cheaper Act 2 vendor prices (MX-Quest, S).

## 4. Economy

- Gold income: no source gives gold per hour for clvl 1 to 30 (SRC REPO economy-data.md section 1, repeated here, not new). The only measured numbers are the repo's own d2d replays: about 0.3 to 0.4 gold per kill, gross 150 to 200 gold per hour at clvl 1 to 5, net about 20 to 40 (REPO `docs/d2d-economy.md`, V there). The wiki-snippet formula for a pile (about 1 to 5 gold per monster level, REPO) gives an order of 200 to 4,700 per hour for mlvl 1 to 6 at 600 to 900 kills per hour (U, 10x uncertain). Selling gear is worth 5 to 10 times piles (REPO, U). Gold TC multipliers: Normal bosses and champions use "gld,mul=1280" (B-Gold, SRC), 1536 and 2048 for Nightmare and Hell (B-Gold).
- Potions (REPO economy-data.md, V from table data there): minor healing 30, minor mana 60, light healing 75 and light mana 150 from Act 2 vendors, healing 125 from Act 3, scroll of town portal 100, identify 80, tome of town portal 250 base (450 seen live at clvl 3, V there), key 45. Rejuvenation is never sold. Act 1 vendor stock item level in Normal is clvl + 5, capped at 12 in Act 1, 20 in Act 2, 28 in Act 3, 36 in Act 4, 45 in Act 5 (REPO mechanics-items-drops.md, V there from the 1.09 page).
- What to buy by stage (REPO economy-data.md section 7, EXP): scrolls until the tome (about 450), minor healing 8 to 12, a sash or light belt (64 or 192), a cap and buckler if slots are empty, the Act 2 merc, a belt at Fara. Not a web claim; matches the veteran order in `docs/sme/early-gear-policy.md`.
- Repair cost: no fetched formula (U), as in REPO. Merc revive cost is capped at 50,000 gold (SRC B-Hire).
- Gold and stash caps: pocket gold is 10,000 per clvl (REPO, V there from the diablowiki Gold page), so 300,000 at clvl 30. The same repo doc gives a level-tiered stash cap (50k at clvl 1 to 9, 100k at 10 to 19, 150k at 20 to 29, 200k at 30). My memory is that 1.13 and later use one flat stash cap (U) which would differ; it does not matter below clvl 30 (gold is far below both). Not fetched this session.
- Death: the repo's live G1 run lost all carried gold (1125 to 0) while the cited wiki page says single player exempts 500 gold per clvl (REPO knobs.md `town.stashGoldBase`, economy-data.md). DISAGREE, and the live observation wins for the bot (keep little in the pack).
- Gambling: Arreat page (A-Gamble): item level is clvl minus 5 to plus 4, minimum 5; quality about 10% rare, 89.85% magic, 0.10% set, 0.05% unique; exceptional chance `max(0, (ilvl - qlvl) * 0.9% + 1%)`, elite `max(0, (ilvl - qlvl) * 0.33% + 1%)`; an item type appears only when clvl is at least its qlvl minus 4 (exceptional at 5 below, elite at 7 below); the stock is regenerated by leaving and re-entering the screen. Prices rise with clvl; rings 50,000 and amulets 63,000 (search snippet, REPO from table data). Verdict for a bot at clvl 1 to 30 in Normal: negative expected value (REPO conclusion, CONSENSUS with the fetched odds).

## 5. Item level and drop quality

- Item level of a monster drop equals the monster level (SRC H-Magic: "for monsters, item level equals monster level"). Normal monster level equals area level, champion plus 2, unique and boss pack plus 3 (SRC AL-MF). The Countess is monster level 11 (B-Cnt), Andariel 12 (B-And); REPO area levels (V in economy-data.md from the tables): Blood Moor 1, Cold Plains 2, Burial Grounds 3, Stony Field 4, Dark Wood 5, Black Marsh 6, Tristram 6, the Forgotten keep (level 7), Blood Raven 10, Andariel 12.
- Affix choice: an affix can appear when its qlvl is at most item level plus 2 (SRC H-Magic). The datamined formula in REPO (`ilvl`, qlvl and the "magic level" of circlets and staves) is the better description and is not contradicted (U for the exact rounding).
- Magic item shape: prefix and suffix 25%, prefix only 25%, suffix only 50% (SRC H-Magic). Rare items have 2 to 6 properties (SRC H-Magic).
- Quality order: unique, then set, then rare, then magic, then white; MF acts in that roll only (AL-MF, A-MF, REPO). MF: effective chance = base x (1 + MF/100) (SRC A-MF). Diminishing returns: A-MF says above 10% MF for rare, set and unique, with magic items unaffected; AL-MF says from about 200%. DISAGREE on where it starts; REPO carries a formula with factors 250 (unique), 500 (set), 600 (rare) (S). Not important below clvl 30 where a hero carries 0 to 50 MF.
- Runes and charms: MF does not change runes (SRC A-MF); charms and jewels are magic by default so MF does not raise their drop count, only their rarity roll (SRC AL-MF).
- What the early bosses give: Countess has a rune TC and an item TC, unique, set and rare columns 883 (better than a normal monster; REPO reads lower as better, S). Andariel's columns 983 (act-boss class). Smith: a super unique that guards the Malus, drops from its TC plus the Malus (B-Smith, brief). Radament: super unique, drops items and rune chances above (B-Tal etc.), plus his skill book (MX-Quest). Blood Raven: monster level 10 (REPO). None of these drops is documented by a fetched table of uniques; for those use the loaded TC data.

## 6. Charms, early MF and GF: not needed (confirmed)

- MF: only changes unique, set, rare and magic odds, not runes, gems or white bases (SRC A-MF, AL-MF; CONSENSUS). A hero at clvl 1 to 30 has no MF source beyond rare gear (U), and the runeword bases the bot wants are white, for which one source says to use as little MF as possible (AL-MF). Confirmed not needed.
- GF: multiplies gold amounts only (REPO, V there); no relevant source at this level. Confirmed not needed.
- Small charms (life, resist, FCR) are the only "early" charm with a use; they cost pack cells. Not a requirement. Confirmed: skip as a goal; a pickup rule that costs no travel is harmless.

## 7. Merc gear, cheap options (Act 2 Desert Mercenary)

- Auras in Normal: Prayer (combat), Defiance (defensive), Blessed Aim (offensive); Thorns, Holy Freeze and Might are Nightmare only in LoD (CONSENSUS: B-Des, B-Hire, REPO merc-auras.md; Hell goes back to the Normal set). The repo's Act 2 quest data already hires Defiance (`internal/quest/act2.go` lines 223 to 229, row choice U). So any plan that says "Holy Freeze or Might merc" is a Nightmare item, not Normal.
- Slots and legal gear: helm or circlet, body armor, polearm or spear; Amazon-only spears and javelins are excluded (SRC B-Des). DISAGREE: B-Des says javelins use one-hand damage doubled; the repo notes treat javelins as illegal (REPO merc-gear.md line 53, "probe it"). The B-Hire note that medium and heavy armor slow every merc is unverified for 1.14d (SRC B-Hire, `[D2R]` flavoured, U).
- Hire window: a merc is within 5 levels of the hero and keeps pace since 1.11; the 1.10 range for Act 2 Normal was 9 to 13 (SRC B-Hire).
- Cheap options (U, EXP): any vendor spear, pike or polearm with more damage than his starting weapon; a helm and body armor from Fara or Charsi (a cap is 64 gold, quilted armor 140, REPO); an open-socket rare polearm from the ground; no runeword (Insight and Obedience are ladder-flagged, section 2). With Larzuk, a polearm gets 4 to 6 sockets (not in the fetched table, "weapon (selected)" there); Honor or Steel on a spear is U and unusable as a merc weapon unless the type is a polearm or spear (Honor, Strength, Malice and Steel allow melee types, U which).

## 8. Extras for a bot developer

1. Vendors pay every act's price per item, so sell where you stand; hold an item that would hit the act cap for the next act (REPO, V there).
2. Cain identifies for free once rescued, otherwise 100 gold per item (REPO mechanics-items-drops.md, V there). The `town.identifyTome` default 0 matches that.
3. Stock: gamble stock regenerates when the window is re-opened; ordinary vendor stock is reset on leaving town or after 4 to 5 minutes idle (REPO, V there; one source says 4, another 5).
4. A failed unique roll becomes a rare with triple durability, a failed set a magic item with double (REPO, V there): a "rare" that is very durable is a missed unique.
5. Sockets drop on about one third of white items; Larzuk covers the rest (REPO, V there).
6. Cow level, the cube-to-Hel socket removal and the Cube recipe book unlock (`cuberecipesnow` after 5 recipes discovered, REPO data/vault/recipebook.json) are not relevant to a clvl 30 Normal plan.
7. PlugY does not work on 1.14d (SRC AL-Lad); the only ladder unlock is the `-direct -txt` table edit, which is what the fork flag does (REPO ADR 0024).

## 9. Our data versus the sources

Read read-only: `internal/loot/pickit_starter.json`, `internal/loot/potionfloor.json`, `data/vault/value.json`, `data/vault/recipebook.json`, `internal/cuberecipes/*`, `docs/knobs.md` (loot, town, items groups), `docs/townshop.md`, `docs/d2d-economy.md`, `docs/lootrules.md`.

| Item | What the repo does | Source verdict |
|---|---|---|
| Runes: stash, prio 90; runes never sold or dropped | `pickit_starter.json` rule "runes"; engine floor "sell or drop of runes, gems, charms, jewels is ignored" (`docs/lootrules.md` section 2.4) | MATCHES (A-MF: runes unaffected by MF; scarce) |
| Runeword base rules, 2, 3, 4 sockets | 2: tors, helm, shld, staf; 3: tors, shld; 4: tors, helm, shld, weap; comments name "Stealth, Lore, Rhyme, Leaf", "AP, Enigma", "Spirit, Insight, Fortitude" | PARTLY WRONG: the 4-socket comment lists three ladder-only words; with `items.ladderRunewords` 0 (the vanilla default) a 4-socket base has only Holy Thunder (scepter, non-ladder, rlvl 21 to 24) as a use below clvl 30. 2-socket weapons (Steel, Strength, Zephyr bows) and 3-socket weapons (Malice, King's Grace) and 3-socket body armor (Peace) are not covered. |
| `loot.go` comment "ladder runewords UNVERIFIED offline" | line 90, `NoRunewords` doc | SRC AL-Lad plus REPO data say blocked by default; still no live proof |
| `town.sellLowGems` 1 | sells chipped and flawed gems until the cube is held | MATCHES the cube chain need (B-Cube): the gems become useful from Amn on, so after the cube the "cube gems" rule keeping needed gems is right; keep one of each type |
| Charm rules (stat 7, 39 to 45, 80, 83, 99, 105, 127, 188) | stash good small, large, grand charms; "to id" rules keep unidentified ones | NOT NEEDED below clvl 30 (section 6); costs pack cells; harmless at prio 70 |
| Unique and set: stash prio 85 | all unique and set non-charm items stashed | OK; matches "identify and compare" |
| Magic and rare: sell prio 5 | sold unless a rule says keep | MATCHES (sale cap 5,000 in Act 1 Normal is never reached) |
| `potionfloor.json` Normal rows (tier 1 from clvl 1, tier 2 from 13, tier 3 from 26) | lowest potion tier worth picking up | PLAUSIBLE: Act 1 vendors sell only minor, light from Act 2 (REPO economy-data.md); no fetched source contradicts |
| `town.tpTomeMinGold` 450, `town.minGoldReserve` 100, first potions then scroll | prices as in REPO table data (tome 450 live) | MATCHES |
| `loot.vaultPoorPickup`, `poorGoldBelow` 300, `poorMinSell` 20 | poor mode picks sellable junk | MATCHES (selling gear is the main income, REPO) |
| Gamble | no rule, no knob | MATCHES (negative EV, A-Gamble) |
| Imbue | not implemented (`docs/actbot.md` line 91) | A GAP: one free rare per difficulty; section 3 |
| Merc hire: Defiance row (`quest/act2.go`) | Prayer, Defiance, Blessed Aim set for Normal | MATCHES (B-Des, B-Hire) |
| `value.json` quality weights: magic 10, set 60, rare 40, crafted 50, unique 80, ilvl x 5, socket 150 | vault trim value | NOT CONTRADICTED; "set above rare" may rank early Normal sets above a good rare; low effect, no source |
| Cube book groups (Gems, Runes, Upgrades, Crafting, Runeword-related, Other) | rows are the loaded table; the group of an add-socket row depends on "socket" in the description | OK; verify in the loaded table that the "add sockets" rows exist in 1.14d (DISAGREE in section 3) before the book advertises them |
| `town.repairBelowPct` 30 | repair under 30% durability | no source; repair cost formula unknown (U) |

## 10. Ranked data and rule changes (at most 10; nothing was changed)

Expected effect is a judgement (EXP/U), no live measurement.

1. Add runeword base rules for 2-socket and 3-socket weapons and 3-socket body armor (Steel, Malice, King's Grace, Peace), and note that 4-socket bases are only for Holy Thunder when `items.ladderRunewords` is 0. Effect: the stash fills with useful bases instead of dead ones; high for a melee hero, nil for a Sorceress.
2. Make the 4-socket and ladder comments in the pickit data-driven: gate the 4-socket rules on `items.ladderRunewords` (or on the loaded Runes.txt flag). Effect: removes 4-socket white items from the stash in vanilla runs; medium.
3. Implement the imbue choice (Charsi) as a rule: take a class base (circlet or class-specific head or weapon) at the latest clvl before leaving Normal, not at clvl 8; per class data, not code. Effect: one free rare per difficulty, likely the best early upgrade for casters; medium to high, but item-level rules are DISAGREE (clvl +4 vs +6) so test it.
4. Larzuk plan: record the socket table (section 3) in data and choose Lore helm (2), AP shield (3) or a polearm for the merc; never body armor for Stealth. Effect: prevents wasting the Act 5 reward; medium.
5. Cube-book hygiene: keep one chipped or flawed gem of each type after the cube is found; mark the add-sockets rows "check 1.14d" until read from the loaded table. Effect: avoids selling the gem that the Sol, Shael, Dol, Hel, Io steps need; medium.
6. Countess as the planned Normal rune source: add a farm goal weight for her (Tir, Eth, Tal, Ral, Ort, Thul are about 4 to 14 runs per drop each). Effect: the Stealth word by clvl 17 to 25 becomes likely; medium.
7. Drop the small-charm "to id" pickup below clvl 30 (or keep at prio below 50). Effect: pack cells; low.
8. Normal-difficulty sanity row: merc plan says Defiance or Blessed Aim only; reject any "Might" or "Holy Freeze" hire requirement in Normal data. Effect: avoids an unfillable goal; low (already right in `act2.go`).
9. Record the Normal vendor ilvl caps (12, 20, 28, 36, 45) in data so buy rules know a magic vendor item never appears in Act 1 Normal. Effect: removes dead searching; low.
10. Add the sale caps per act (5,000 and so on) as data for the vault sell prompt (hold an item that would cap out). Effect: rare at clvl 30; low.

## 11. Open questions for a live check

1. Does a ladder-flagged runeword refuse on 1.14d offline (insert Tal Thul Ort Amn in a 4-socket shield)? Never tried live (REPO builds-gear.md).
2. Do the "add sockets" cube rows exist in the loaded table (read `cubemain` rows with "socket")?
3. Imbue item level: clvl +4 or +6 (imbue a base at a known clvl, read ilvl on the result).
4. Stash gold cap and repair price: read once and record.
5. Holy Thunder required level (21, 23 or 24): read the game table.
