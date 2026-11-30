# Open mechanics questions for classic 1.14d, answered from sources (2026-11-30)

> status: research, docs only. Nothing in `internal/` or `data/` was changed; section 14 lists proposed changes for the coordinator.

Author: Claude (d2lod-bot research agent, run oq-mechanics). Access date of every fetch: 2026-11-30. Target: classic Diablo II LoD 1.14d (offline single player). D2R-only facts are flagged `[D2R]`.

## 0. How to read this

Tags: `SRC` (one primary or reliable page I fetched, URL given), `CONSENSUS` (two or more independent sources agree), `FORUM` (forum claim, never used alone), `DISAGREE` (sources conflict, both given), `UNVERIFIED` (no source; reasoning or memory only), `REPO` (read from this repo, read-only).

Sources (short names used below):
- `ARR` = Arreat Summit, Blizzard's own LoD guide (classic.battle.net), read through a 2013 Wayback snapshot in the browser or through the fetch tool. Version 1.1x to 1.13 era; skill numbers may predate the 1.13 balance changes (section 12, E4).
- `DW` = Diablo Wiki, diablo2.diablowiki.net (browser read; the host rate-limits fast requests with a challenge page, which I did not bypass, so I slowed down and stopped).
- `FD` = Diablo Wiki on Fandom (diablo-archive.fandom.com, read in the browser).
- `MX` = Maxroll D2 pages, which are `[D2R]` pages.
- `ALM` = Almar's Guides.
- Fetch-tool pages (marked "summarised") were condensed by a small model, so I treat their numbers as `SRC` but lower confidence than pages I read in full. Where it matters I say so.

Reddit through the Arctic Shift archive was tried (public API, polite pace). The post search timed out or ignored the query, and the comment search returned unrelated noise, so no `FORUM` claim is used anywhere in this doc. A browser tab belonging to another session was in the shared tab group; I used only my own tab and closed it.

Pages that blocked me and were skipped: PureDiablo wiki (Cloudflare verification page), web.archive.org through the fetch tool (blocked there, but fine in the browser), Fextralife (not tried, known blocked).

## 1. Free respec (Q1)

Answer: yes. In 1.13 and later (so 1.14d), finishing Den of Evil in a difficulty gives the +1 skill point and one free respec for that difficulty, once per difficulty, and it can be kept unused. Token of Absolution is not D2R-only: it exists since 1.13, but its reagents only drop in Hell.

| Claim | Evidence | Tag |
|---|---|---|
| Patch 1.13 notes: "Completing the 'Den of Evil' quest will now additionally reward 1 free respec which can be saved. Players who have already completed this quest should receive 1 free respec in Hell difficulty." (printed under 1.13a and 1.13c) | DW https://diablo2.diablowiki.net/Diablo_2_Patch_Notes_1.13 | SRC |
| Quest rewards page: "Den of Evil: +1 Skill Point, 1 Free Respecialization (reset stat points/skill points)" | ARR https://web.archive.org/web/2013/http://classic.battle.net/diablo2exp/quests/rewards.shtml | SRC |
| Rewards are paid once per difficulty: "You only get your quest rewards once per difficulty level" | DW https://diablo2.diablowiki.net/Quests | SRC |
| Therefore one free respec per difficulty (3 per character in a full playthrough) | DW Respec page via search summary, MX "once per difficulty" `[D2R]`, REPO `internal/plandata/quest-points.json` ("every reward is paid from the active difficulty's quest log") | CONSENSUS |
| Exact trigger: kill every monster in the Den (champions and uniques too; the quest button appears at 5 left), talk to Akara; the reward line is "training in the skill of your choice"; afterwards a menu line "Reset Stat/Skill Points" appears on Akara's list, usable at any time | DW Den_of_Evil page (read in full); menu line from the PureDiablo/MX summaries and REPO `docs/quest.md` line 75 (live: the menu gets a 4th line) | SRC + REPO live |
| The reset returns every skill point and stat point to the unspent pool (totals kept) | REPO `data/legit/facts.json` respec (fork rules, V) | REPO |
| Token of Absolution: "Added in Patch 1.13 ... grants one stat/skill reset ... infinite respecs"; cubed from Twisted Essence of Suffering (Andariel, Duriel), Charged Essence of Hatred (Mephisto), Burning Essence of Terror (Diablo), Festering Essence of Destruction (Baal), all from Hell act bosses | FD https://diablo-archive.fandom.com/wiki/Token_of_Absolution_(Diablo_II) | SRC (the DW 1.13 patch notes do not list it; single source) |

Unsettled sub-questions (UNVERIFIED): whether a respec earned in Normal can be used while standing in Nightmare's Rogue Encampment (Akara exists per difficulty, "saved" is not defined further); whether the menu line disappears after use (REPO `docs/quest.md` open U). Practical rule for the bot: one free respec exists in a Normal-only run, from the moment Den is turned in; no other respec source exists in Normal.

## 2. Normal-difficulty mercenary (Q2)

Hire levels per act (SRC DW Mercenary Guide v1.10, https://diablo2.diablowiki.net/Guide:Mercenary_Guide_v1.10, read in full): Rogue 3-7, Desert Warrior 9-13, Iron Wolf 15-19, Barbarian 28-32 in Normal (NM 37-40, 44-47, 49-53, 59-62; Hell 67-71, 75-79, 79-83, 80-84). If you arrive earlier than the top of the range, only mercs at your own level are offered (same page). A merc cannot exceed your level and stops gaining XP at your level.

| Act | Normal facts | Tag |
|---|---|---|
| 1 Rogue (Kashya) | Hire at clvl 8, or take the free one after Blood Raven (a Rogue is free only if you have no merc). Fire Arrow or Cold Arrow plus Inner Sight, bow only, fragile, "wanders". Cold chills and is the popular early pick; fire and cold damage are "equivalent" for the Iron Wolf, and the wiki says the Rogue's element "makes little difference". | SRC DW Mercenaries https://diablo2.diablowiki.net/Mercenaries ; ARR hirelings (summarised) |
| 2 Desert (Greiz) | Normal auras: Combat = Prayer, Defense = Defiance, Offense = Blessed Aim (Nightmare Thorns / Holy Freeze / Might; Hell back to Prayer / Defiance / Blessed Aim). Aura level in LoD Normal: 3 at hlvl 9, +7 per 32 levels, cap 18. Jab, spear or polearm; "the most used mercs in the game". | SRC DW Mercenaries (read in full) |
| 3 Iron Wolf (Asheara) | Casters (fire, cold, lightning); "very rarely hit anything with their weapon"; MX calls the cold variant "a terrible Mercenary" `[D2R]`. | SRC DW, MX |
| 5 Barbarian (Qual-Kehk) | Hireable once Rescue on Mount Arreat is done; Bash and Stun; no free one. Hardest to level (EXP/level factor 120 vs Rogue 100 / Desert 110). | SRC DW Mercenaries; DW Mercenary Guide |
| 4 | No merc to hire; Tyrael revives any merc (for a fee). | CONSENSUS DW, ARR |

What experienced players do (the sources give a pattern, not a per-class table; a per-class table could not be settled):
- Rogue as a ranged decoy from clvl 8 to the Act 2 arrival, then swap to the Act 2 Desert merc (Greiz) and keep him and level him through Normal. `CONSENSUS` DW Mercenary Guide ("Act II mercs ... possibly the most used", leveling a Normal merc beats re-hiring in a later difficulty, because later-difficulty mercs have lower stats at equal level) and MX `[D2R]` ("the most frequently used one"). REPO `docs/sme/mercenary.md` section 6 already encodes the same pattern.
- Aura pick (DW guide text): Defiance for survivability and for a Necromancer's minions; Prayer for characters with no life leech (the guide itself adds "it is probably better to just drink a potion"); Blessed Aim for builds that struggle with attack rating (melee sorceress, bow Paladin, Werebear; MX says the same for "attack builds"). `SRC` for the wording; the mapping to our builds is judgment.
- Switching: only Nightmare Act 2 offers Might / Holy Freeze / Thorns; Hell has no Might. Swap for the aura, not for stats (DW: at hlvl 80 a Normal Rogue has 1290 life, a Nightmare one 1256). A Normal-only run never needs to switch after the Desert hire except to replace a dead, unaffordable merc.
- Merc damage vs act bosses is 50 percent in Normal (35 NM, 25 Hell) and bosses hurt mercs hard, so the merc is a decoy for the first Andariel/Duriel kills (`SRC` ARR hirelings, DW guide).

Revive cost:
- Cap and trend: "It will never cost more than 50,000 Gold"; cost rises with merc level; the DW guide says the peak is reached "around level 80". `SRC` ARR hirelings https://classic.hiveworkshop.com/diablo2exp/basics/hirelings.shtml (summarised) and DW guide.
- Formula `gold = min(int(hlvl * hlvl / 2) * 15, 50000)` with the example hlvl 57 = 24,360 (MX https://maxroll.gg/d2/resources/mercenary, `[D2R]` page). I recomputed it: hlvl 20 = 3,000, 30 = 6,750, 40 = 12,000, 57 = 24,360, 81 = 49,200, 82 = 50,000 (capped); the cap level agrees with "around 80". `S`, plausible for 1.14d, not confirmed in a classic source (the REPO `docs/sme/mercenary.md` section 3 holds the same S).
- MX says Act 3 and Act 5 also give a free merc after quest 2 `[D2R]`; DW says only Kashya does (Qual-Kehk "does not reward you with a free barbarian merc"). DISAGREE, assume classic = Act 1 only.

## 3. Death penalty (Q3)

| Rule | Normal | Nightmare | Hell | Source |
|---|---|---|---|---|
| XP loss | none | 5 percent of the XP between your level and the next | 10 percent | `SRC` ARR https://classic.battle.net/diablo2exp/basics/difficulty.shtml (summarised: "You do not lose experience when dying on Normal") and the experience page. `CONSENSUS` with MX `[D2R]` (same percentages, Normal none) |
| You never lose a level | yes | yes | yes | ARR, MX |
| Corpse retrieved in the same game | n/a | restores 75 percent | restores 75 percent | ARR ("Retrieving your corpse where you died ... restores 75%"); Save and Exit before the corpse gives 0 percent back |
| Resistances | 0 | -40 (player and merc) | -100 | ARR difficulty page |

Gold (DISAGREE on scope, agreement on the single-player shape):
- ARR experience page: "In Nightmare and Hell, a character who dies suffers a loss of gold and experience points" (wording suggests gold loss only there). MX `[D2R]`: gold loss in every difficulty. UNSETTLED whether Normal loses gold in 1.14d; plan for loss.
- Single player: the stash is not touched and loss is capped; ARR FAQ (summarised, https://classic.battle.net/diablo2exp/faq/general.shtml): "Single Player has a reduced gold penalty on death ... stash is not affected ... capped at Character Level x 500". MX: below clvl 21 the loss is cLVL percent of gold, from 21 up 20 percent; inventory gold up to 500 x cLVL is exempt, the rest drops at the corpse. `CONSENSUS` on the 500 x clvl exemption; the percent formula is MX only (`[D2R]` page).
- Corpse (MX `[D2R]`, UNVERIFIED for 1.14d): gear stays on the corpse, belt potions move to the inventory, a second death before retrieval makes a second corpse; merc and summons die with you.
- REPO note: `docs/contracts/death-rule.md` section "Gold carry and corpse" sets a carry cap of about `50 x clvl + 300` and says death gold is V on d2d only. Section 13 compares.

## 4. Charged Strike and javelin quantity (Q4)

- Charged Strike is a melee attack ("A melee attack that sends out Charged Bolts"; lvl 18, prerequisites Jab, Poison Javelin, Power Strike, Lightning Bolt) `SRC` DW https://diablo2.diablowiki.net/Charged_Strike . It needs a spear or javelin in the hand (REPO `docs/gear.md`: javelin satisfies the `spea` melee skills).
- Does it use up the javelin quantity? No external source answers it (ARR javelin page and the Path of Diablo wiki are silent; a Blizzard forum post `[D2R]` only implies melee skills are a good fallback when javelins run out, `S`).
- Decompiled game.exe evidence from this repo (REPO `docs/research/durability-trace.md` section 6.1 Path B, "V read + self-check", not yet watched live): for a stackable weapon used in melee the per-hit durability roll (4 or 10 percent) lowers the stat 72 sub-counter; only when that reaches 0 does the stack quantity (stat 70) go down by 1 and durability reset. So a Charged Strike swing does NOT take one javelin per cast; the stack shrinks slowly, one javelin per full durability cycle. `REPO`, not `CONSENSUS`.
- Thrown skills (Poison Javelin, Lightning Bolt, Plague Javelin, Lightning Fury): "consumed per throw" is UNVERIFIED; REPO `docs/classes/amazon-gap-2026-11-28.md` keeps it as an open live read (read the stack size after 20 casts).

## 5. Nova family re-hit behaviour (Q5)

- Poison Nova: "does not overwrite itself, and its duration is always 2 seconds"; recasting does not extend the poison on monsters already affected, so casting faster than once per 2 seconds adds almost nothing. `SRC` ARR https://classic.battle.net/diablo2exp/skills/necromancer-poison.shtml (summarised; numbers there predate the 1.13 change "Poison Nova base damage +15 percent", DW 1.13 patch notes). Mana 20 flat in that page (`S`; UNVERIFIED for 1.14d).
- Lightning Nova and Frost Nova: ARR and DW give no statement about hitting the same monster twice with one cast or with consecutive casts. UNVERIFIED. Static Field text: "Subsequent castings do less damage" (it removes a percentage of current life), which is why repeat casts are weaker (ARR lightning page, summarised).
- Conclusion: a single ring/cast hitting one monster once is the natural reading but no source states it; repeated casts of Lightning Nova are plain repeated damage with the cast delay. A decomp trace would settle it (suggested, not done).

## 6. Synergies, Blizzard, Fissure, Hammerdin (Q6)

Synergy lists in 1.14d (the 1.10+ system), from ARR https://classic.battle.net/diablo2exp/skills/sorceress-lightning.shtml (summarised):

| Skill | Receives from | Gives to |
|---|---|---|
| Static Field | nothing | nothing |
| Nova | nothing | Lightning +8 percent per level, Chain Lightning +4 percent per level |
| Charged Bolt | nothing | Lightning, Chain Lightning |
| Lightning | Charged Bolt, Nova, Chain Lightning | Chain Lightning |
| Chain Lightning | Charged Bolt 4, Nova 4, Lightning 4 percent per level | nothing |
| Lightning Mastery | passive, +12 percent per level, 50 percent at level 1 to 278 percent at level 20 | all lightning spells |

- Static Field does NOT boost Nova in 1.14d. The synergy "Nova receives Static Field +5 percent per level" is D2R patch 2.4 `[D2R]` (S: Fextralife snippet, https://diablo2.wiki.fextralife.com/Nova; I did not fetch the page). Nova only needs Static Field as a prerequisite (DW https://diablo2.diablowiki.net/Nova: "Synergies: None", prerequisite Static Field).
- DISAGREE (version drift): the DW 1.13a patch notes list "Lightning Mastery - Reduced overall effect by 15%" but the 1.13c list omits it; the Lightning Mastery numbers above are from the older ARR page. Treat the exact percentages as S.

Cast timing (ARR cold page https://classic.battle.net/diablo2exp/skills/sorceress-cold.shtml and druid page, summarised; word is "casting delay", not "cooldown", which is D2R wording):

| Skill | Mana at slvl 1 / 10 / 20 | Delay | Duration / notes |
|---|---|---|---|
| Blizzard | 23 / 32 / 42 | 1.8 s | 4 s; overlapping Blizzards stack damage |
| Frozen Orb | 25 / 29 / 34 | 1 s | cold length 8 / 17 / 27 s |
| Frost Nova | 9 / 18 / 28 | none listed | chills; cold length as above |
| Fissure (internal name Eruption) | 15 (one value given) | 2 s | fire 3.2 s; synergies Firestorm and Volcano +12 percent per level; Volcano delay 4 s |

Blessed Hammer: mana 5 / 7.2 / 9.7 at slvl 1 / 10 / 20, prerequisite Holy Bolt, +50 percent vs undead (ARR paladin page, summarised, https://classic.battle.net/diablo2exp/skills/paladin-combat.shtml; FD https://diablo.fandom.com/wiki/Blessed_Hammer_(Diablo_II) lists clvl 18, 5 mana, synergies Vigor, Blessed Aim and Concentration). CONSENSUS that those three feed the hammer. What Hammerdin "needs" from Concentration: the per-level percentage was not given on any page I could read and Concentration's own page did not load; UNVERIFIED. (Arreat Hammer text gives Blessed Aim and Vigor +14 percent magic damage per level each.)

## 7. Ladder-only runewords in 1.14d (Q7)

"The following Rune Words will only work on the Battle.net Realms for Ladder Characters only. They will not work for single or open characters": 23 names, `SRC` ARR https://classic.battle.net/diablo2exp/items/runewords-110.shtml (fetch, summarised): Brand, Death, Destruction, Dragon, Dream, Edge, Faith, Fortitude, Grief, Harmony, Ice, Infinity, Insight, Last Wish, Lawbringer, Oath, Obedience, Phoenix, Pride, Rift, Spirit, Voice of Reason, Wrath. The 1.11 additions (Bone, Enlightenment, Myth, Peace, Principle, Rain, Treachery) work in single player.

Your list: Insight, Spirit, Infinity, Fortitude, Grief, Rift are ladder-only (offline unavailable). Enigma, Call to Arms, Chains of Honor, Chaos are not on the list (available offline); Mosaic did not appear on the 1.10 page at all (UNVERIFIED, later runeword). The ALM page says the 1.14d/1.14c workaround is launching with `-direct -txt` and a hand-made `Data\Global\Excel\Runes.txt` (PlugY does not work on 1.14d); runewords made before the switch stop working (https://www.almarsguides.com/Computer/Games/Diablo2/Misc/Runewords/LadderOnlyInSinglePlayer/index.cfm, SRC, summarised).

DISAGREE inside the repo and sources: REPO `docs/sme/builds-gear.md` lists the install's `runes.txt` server flag on 23 rows that include Widowmaker and Winter but NOT Grief and Voice of Reason; `docs/sme/builds-open-questions.md` Q3 says Grief and Voice of Reason are flagged. ARR 1.10 flags both. Re-read the install file once; until then treat Grief and Voice of Reason as ladder-only (the safe side). Our `internal/plandata/ladder_runewords.go` gives Spirit and Insight to Paladin and Sorceress: consistent with every source.

## 8. Quest rewards, Normal Acts 1-5 (Q8)

Each reward repeats once in Nightmare and Hell (DW Quests page). Source column: ARR = rewards page https://web.archive.org/web/2013/http://classic.battle.net/diablo2exp/quests/rewards.shtml (read in full) plus the act pages; MX = https://maxroll.gg/d2/resources/full-story-progression `[D2R]` (summarised).

| Act | Quest | Reward | Tag |
|---|---|---|---|
| 1 | Den of Evil | +1 skill point and 1 free respec | ARR `SRC` |
| 1 | Sisters' Burial Grounds | free Rogue merc if you have none | `CONSENSUS` DW Mercenaries, MX, REPO |
| 1 | Search for Cain | none in ARR; MX lists a magic ring from Akara | DISAGREE; ring `[D2R]` UNVERIFIED |
| 1 | Forgotten Tower | none | ARR |
| 1 | Tools of the Trade | Charsi imbue (rare item from a base; clvl 8 minimum) | ARR `SRC` |
| 1 | Sisters to the Slaughter | none | ARR |
| 2 | Radament's Lair | +1 skill point (Book of Skill); ARR also prints "10% reduction in prices", MX says lower Act 2 vendor prices | `CONSENSUS` skill point; price effect S, UNVERIFIED in game |
| 2 | Horadric Staff, Tainted Sun, Arcane Sanctuary, Summoner, Seven Tombs | none | ARR, MX |
| 3 | Golden Bird | Potion of Life, +20 life, permanent | ARR `SRC` |
| 3 | Blade of the Old Religion | none in ARR; MX lists a rare ring from Ormus and a free Iron Wolf | DISAGREE, `[D2R]` UNVERIFIED |
| 3 | Lam Esen's Tome | +5 stat points | `CONSENSUS` ARR, MX |
| 3 | Khalim's Will, Blackened Temple, Guardian | none | ARR |
| 4 | Fallen Angel (Izual) | +2 skill points | `CONSENSUS` ARR, MX |
| 4 | Hell's Forge | 4 gems (1 normal, 2 flawless, 1 perfect, random incl. skulls) plus one rune | ARR; rune cap below |
| 5 | Siege on Harrogath | Larzuk adds sockets (max the item allows; magic 1-2; rares/sets/uniques/crafted +1) | ARR `SRC` |
| 5 | Rescue on Mount Arreat | none in ARR; MX lists Tal, Ral, Ort runes | DISAGREE, UNVERIFIED |
| 5 | Prison of Ice | Scroll of Resistance, +10 all resistances, and a rare class item from Anya, same in every difficulty | ARR `SRC` |
| 5 | Betrayal of Harrogath | Personalize an item | ARR |
| 5 | Rite of Passage | fixed XP: Normal 1,400,000 (NM 20M, Hell 40M), needs clvl 20 / 40 / 60 for credit, worth at most one level-up; the usual XP rules do not apply | ARR `SRC` |
| 5 | Eve of Destruction | none | ARR |

Hellforge rune band (expansion): ARR gives Normal El to Amn, Nightmare Sol to Um, Hell Hel to Gul. MX `[D2R]` gives Normal El to Sol, Nightmare Sol to Um, Hell Hel to Gul. DISAGREE on the Normal cap; I take ARR for 1.14d (Normal cap Amn, rune number 11). Lam Esen's Tome and the Anya scroll are paid per difficulty. Anya in Hell: the quest is the same Prison of Ice (the rare item level equals your character level, MX).

## 9. Den of Evil rewards and respec requirements (Q9)

Den of Evil is Act 1, Blood Moor, given by Akara. Rewards: +1 skill point (Akara: "training in the skill of your choice") and 1 free respec (1.13+), both once per difficulty (section 1). The respec needs no specific act: it is a menu line on Akara, who stands in Act 1 only, so the reset is used in the Rogue Encampment. Hell Den monsters include cold- and fire-immune ones (MX `[D2R]`), irrelevant for Normal. Clearing needs every monster, "usually around 50" (DW).

## 10. XP formulas (Q10)

Per-kill XP (`CONSENSUS` ARR https://classic.battle.net/diablo2exp/basics/experience.shtml and DW https://diablo2.diablowiki.net/Experience, both read; the DW page was read in the browser in full):

| monster level minus clvl | clvl under 25 | clvl 25 to 99 |
|---|---|---|
| -5 to +5 (within 5) | 100 percent | 100 percent |
| +6 / +7 / +8 / +9 / +10 / above | 88 / 68 / 36 / 15 percent, then 5 (DW) or 2 (ARR) percent at +10 and above | monster higher: exp times (player level / monster level), no extra cut |
| -6 / -7 / -8 / -9 / -10 / below | 81 / 62 / 43 / 24 / 5 / 5 percent | 81 / 62 / 43 / 24 / 5 / 5 percent |

DISAGREE (small): the under-25 row for +10 and higher is 5 percent in DW and 2 percent in ARR; irrelevant above clvl 25. Both agree on "monsters more than 10 levels below are worth 5 percent". Above clvl 70 a second penalty applies after the normal calculation (DW, "figures apply to v1.10+"): 70 95.31 percent, 75 71.88, 80 48.44, 85 25.00, 90 5.96, 95 1.46, 98 0.59, 99 none (a Normal run does not get there).

Party rule (`CONSENSUS` ARR and DW): total XP is +35 percent when a party member of the killer is in the same named area; it is split by level share (member level over the sum of levels), then multiplied by the level-difference percentage above; only members within about 2 screens share. Per-player-count multipliers (the "players 8" setting) were not fetched: UNVERIFIED. Rite of Passage ignores all of it (section 8).

Level-up grants (REPO `data/legit/facts.json`, fork rules, V): 1 skill point and the class StatPerLevel stat points per level (the value is 5 in vanilla charstats for every class, UNVERIFIED here).

## 11. Potions, belt, tomes (Q11)

Healing (instant bar, filled over time), SRC DW https://diablo2.diablowiki.net/Potions (read) and ARR potions page (summarised), CONSENSUS on the numbers: Minor / Light / Healing / Greater / Super.
- Amazon, Paladin, Assassin: 45 / 90 / 150 / 270 / 480.
- Barbarian: 60 / 120 / 200 / 360 / 640.
- Necromancer, Sorceress, Druid: 30 / 60 / 100 / 180 / 320.
- Fill time (DW): 7.68 / 6.4 / 6.84 / 7.68 / 10.24 s. REPO `docs/d2d-fidelity.md` row 1d measured a Sorceress Minor Healing as +30.16 life over 7.68 s (d2d), so the table matches for that cell; the doubling chance mentioned in the ARR summary is UNVERIFIED.

Mana: Minor / Light / Normal / Greater / Super.
- Amazon, Paladin, Assassin: 30 / 60 / 120 / 225 / 375.
- Barbarian: 20 / 40 / 80 / 150 / 250.
- Sorceress, Necromancer, Druid: 40 / 80 / 160 / 300 / 500.
- Fill time listed only for Minor (5.12 s); other tiers UNVERIFIED.

Rejuvenation 35 percent, Full Rejuvenation 100 percent of life and mana, instant. Antidote and Thawing: 30 s of +50 resist and +10 max resist, durations stack. Stamina potion: stamina refilled, then 30 s of super recovery. Prices: the ARR potions page gave none; REPO `docs/sme/economy-data.md` has the item-table prices (TP scroll 100, ID scroll 80, Minor Healing 30, Minor Mana 60, key 45, Tome of Town Portal 250 and Tome of Identify 200 base; live tome price 450 at clvl 3 unexplained).

Belt: no belt gives 4 slots (one row of the four columns); belts hold up to 16 items in rows of 4 (8, 12, 16 slot belts); same-type potions stack into a column and the rows above drop down when you drink; hotkeys 1 to 4 drink the bottom row; shift plus hotkey gives the potion to the merc (`SRC` ARR items FAQ https://classic.battle.net/diablo2exp/faq/items.shtml summarised; DW Potions and Mercenary Guide). REPO `docs/combat.md` line 112: 4 columns verified against the real tables. Tomes: "Tomes of Identify and Town Portal can hold 20 scrolls each" (ARR FAQ, `SRC`).

## 12. Extra questions a bot developer needs (E1 to E8)

- E1 Gold limits: inventory gold cap is 10,000 per clvl (ARR basics, S via search) and the stash cap became a flat 2,500,000 in 1.13 ("Modified the gold bank limit to be a flat cap not bound by level", DW 1.13 notes, `SRC`; the 2,500,000 figure is S).
- E2 Hireling damage and resists: hirelings take the same -40 / -100 resistances as the player in NM/Hell (ARR difficulty).
- E3 Merc XP: a merc cannot exceed your level; mercs lose no XP on death in 1.09+ (DW guide). XP-per-level factor by merc type is in the DW guide table.
- E4 Version drift of Arreat numbers: the 1.13 balance changes (DW) include Poison Nova +15 percent damage, Hydra +15 percent per rank, Fire Wall and Blaze synergy changes; the ARR skill pages predate them, so use ARR for structure (synergy lists, delays, mana) and not for damage.
- E5 Mercenary hire price: ARR gives none; REPO has the table factor and one live value (factor 350, price 360 at clvl 13). No formula found (UNVERIFIED).
- E6 Merc heals: Rejuvenation potions given by shift-click are the only reliable heal (DW guide); a merc's life regenerates slowly (about 47 s to full for non-Barbarians, 12.7 s for the Barbarian merc).
- E7 Rogue skill use: at level 25 the Rogue uses her normal shot 75 in 154, Inner Sight 10 in 154, fire or cold arrow 69 in 154 times (DW guide, `SRC`; older 1.09/1.10 text).
- E8 Desert merc aura activation is probabilistic (the chance falls toward about 2.5 percent at level 90+, so he only turns the aura on when he has to pick an attack), so an aura merc that never fights gives no aura (DW guide, `SRC`).

## 13. Our data vs the sources

Read-only against the repo at origin/main (access 2026-11-30).

| Repo item | Value now | Source says | Verdict |
|---|---|---|---|
| `quest-points.json` den_of_evil | "1 skill point" | +1 point AND 1 free respec per difficulty (ARR, DW) | INCOMPLETE: respec missing |
| `quest-points.json` skip_in_hell_note | "Den of Evil in Hell rewards respec/scroll" | The Hell respec in the patch note is a compensation for characters that finished Den before 1.13 (DW); Den pays its respec in Hell like every difficulty | UNCLEAR wording, harmless |
| `quest-points.json` radament, izual, lam_esen, golden_bird | +1 pt, +2 pts, +5 stat, +20 life | same (ARR, MX) | OK |
| `quest-points.json` scroll_of_resistance | +10 all res, "Malah/Anya" | ARR: Prison of Ice gives the scroll plus Anya's rare; MX: scroll from Malah | OK |
| Missing quest rows | none for Hellforge, Rite of Passage, Larzuk, Charsi imbue | gems plus rune cap Amn (Normal), 1.4M XP (Normal, clvl 20 needed, one level), sockets, imbue | GAP |
| `ladder_runewords.go` | Spirit, Insight for Paladin and Sorceress | both ladder-only (ARR 23-name list) | OK |
| `docs/sme/mercenary.md` | Rogue at 8, Desert in Act 2, Defiance default for casters, revive formula S | same pattern (DW, MX); formula S | OK, formula still S |
| `docs/sme/mercenary.md` free Rogue | yes | yes (DW) | OK |
| `docs/contracts/death-rule.md` gold carry | about `50 x clvl + 300` | single player exempts inventory gold up to 500 x clvl and never touches the stash (ARR FAQ, MX) | CONSERVATIVE by about 10x if the exemption holds in d2d; needs one d2d check |
| Death XP | no XP-loss model in Normal | Normal: none | OK; Nightmare 5 percent and Hell 10 percent are not modelled yet |
| Plan builds with a respec (paladin v2 at clvl 19) | "NOT implemented in the bot" | one free respec is available in Normal from Den | OPEN: usable now |
| `supply/profiles.json` tier floor | tier names only | heal amounts differ by class (Barbarian 2x Sorceress) and Minor takes 7.68 s | OK for tiers; per-class amounts unused |
| `chores-defaults.json` javelins | no restock trigger | melee skills use the durability sub-counter; thrown skills unknown | OK to wait, needs one live read |
| tome price (`economy-data.md`) | base 250, live 450 | no classic source | UNEXPLAINED |
| Revive reserve (`mercenary.md` 1.5x cost) | uses the S formula | cap 50,000, formula S | OK |

Ranked data changes (not made; the coordinator decides):
1. `quest-points.json` Den of Evil: add "1 free respec per difficulty, kept until used". Effect: every build table with a respec step (paladin v2 at 19, Amazon/Sorceress plans) becomes legal in Normal; it fixes the open question in `docs/quest.md`.
2. Implement one Normal respec for the paladin Hammer plan (clvl 19) after change 1. Effect: the Hammerdin plan stops being a no-respec compromise.
3. Death gold carry: test on d2d whether inventory gold up to 500 x clvl survives a death; if yes raise the carry cap from `50 x clvl + 300`. Effect: fewer bank trips, less poverty after a death.
4. Add Rite of Passage as a quest row (1.4M XP in Normal, needs clvl 20, one level at most): take it at the clvl where 1.4M gives exactly one full level to avoid wasted XP. Effect: a free level in Act 5.
5. Add a Hellforge reward row: 4 gems and a rune no higher than Amn. Effect: the loot planner stops expecting higher runes from the Forge.
6. Add the Act 5 Barbarian and Iron Wolf rows to the merc policy as "not Normal defaults" with the hire level ranges (28-32 and 15-19). Effect: the policy knows when a hire is unavailable.
7. Use per-class potion amounts in supply decisions. Effect: a Barbarian needs about half as many potions as a Sorceress for the same heal.
8. Model Nightmare and Hell death XP loss (5 and 10 percent of the level gap, 75 percent back with the corpse, Save and Exit gives 0). Effect: corpse-recovery value becomes correct once the bot leaves Normal.
9. Javelin restock only for thrown skills; skip it for Charged Strike and Jab (after one live read). Effect: no wasted restock for melee javelin builds.
10. Re-read the install `runes.txt` for Grief and Voice of Reason and fix the contradiction between `docs/sme/builds-gear.md` and `builds-open-questions.md`. Effect: the ladder list in docs becomes single-valued.

## 14. Status per question

Settled: Q1, Q2 (pattern, no per-class table), Q3 (XP; gold scope for Normal disagrees), Q7, Q8 (three reward lines disagree), Q9, Q10, Q11 (MP fill times and tome prices missing).
Partly: Q4 (melee settled by decomp, thrown not), Q6 (synergies and delays settled, Concentration's hammer bonus not).
Unsettled: Q5 (Lightning and Frost Nova re-hit behaviour; Poison Nova no-stack is settled).
