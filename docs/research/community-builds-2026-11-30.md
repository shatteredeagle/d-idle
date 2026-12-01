# Community build answers for 1.14d Normal to clvl 30 (Hammerdin, Sorceress, Zealot)

> status: research, 2026-11-30. Consumers: the plan tables (`internal/plandata`), `docs/research/class-early-game.md`. Docs only; no Go changes.

Tags: SRC = one source says it (paraphrase). CONSENSUS = two or more independent sources agree. DISAGREE = they differ. UNVERIFIED = no source found. Facts were read on 2026-11-30 unless a date says otherwise. D2R-only facts are marked `[D2R]`. Most 2020s guides are written for D2R, which shares the 1.14d skill tree, so the skill levels carry over; patch-specific numbers (Maxroll's clvl 19/20 respec) do not.

## Sources (all accessed 2026-11-30)

| Id | Source | Version | How read |
|---|---|---|---|
| A1 | Arreat Summit mirror, Paladin skill chart: https://classic.hiveworkshop.com/diablo2exp/skills/paladin-combat.shtml | LoD (Blizzard text) | fetched |
| A2 | Arreat Summit, Quest Rewards (Wayback 2010-12 snapshot): https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/quests/rewards.shtml | LoD pre-1.13 | fetched |
| A3 | Arreat Summit, Sorceress and Paladin strategy (Wayback 2011): https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/classes/sorceressstrat.shtml and `.../paladinstrat.shtml` | LoD | fetched |
| M1 | Maxroll, Paladin leveling: https://maxroll.gg/d2/guides/paladin-leveling | D2R S16 | fetched |
| M2 | Maxroll, Blessed Hammer Paladin: https://maxroll.gg/d2/guides/blessed-hammer-paladin | D2R | fetched |
| M3 | Maxroll, Sorceress leveling: https://maxroll.gg/d2/guides/sorceress-leveling | D2R S16 | fetched |
| M4 | Maxroll, Leveling strategies: https://maxroll.gg/d2/resources/general-leveling | D2R | fetched |
| P1 | PureDiablo, "Max Damage Hammerdin" (Rush, 2005-02-04): https://www.purediablo.com/?p=1085 | 1.09/1.10 | fetched |
| R1 | d2runewizard Hammerdin: https://d2runewizard.com/guides/hammerdin | D2R | fetched |
| G1 | Almar's Guides, Leveling: https://almarsguides.com/Computer/Games/Diablo2/Leveling/ | LoD, undated | fetched |
| W1 | Diablo Wiki, Blessed Hammer and Respec (diablo2.diablowiki.net/Blessed_Hammer, /Respec) | 1.13+ | search snippets only (S); the site returned 403 / Cloudflare to fetch |
| W2 | Icy Veins Hammerdin and Paladin leveling pages (icy-veins.com/d2/...) | D2R 2026 | search snippets only (S); fetch returned 403 |
| W3 | PureDiablo mercenary guide https://www.purediablo.com/?p=1133, Windows Central Paladin guide | LoD / D2R | search snippets only (S) |

Not reached: Fandom and Fextralife (blocked), Reddit (no fetch), PureDiablo wiki (Cloudflare). No Reddit claim below.

## 1. Hammerdin

**Skill rules.** CONSENSUS (A1 plus W1): Blessed Hammer is a plain clvl 18 skill whose only prerequisite is Holy Bolt (clvl 6, no prerequisite). A1 table: Holy Bolt 6, Zeal 12 (needs Sacrifice), Charge 12 (needs Smite), Vengeance 18, Blessed Hammer 18 (Holy Bolt), Holy Shield 24, Fist of the Heavens 30. Blessed Aim (clvl 12, prerequisite Might, per a search snippet, S) and Vigor are synergies (+14% magic damage per level each, A1 and W1), not prerequisites; one Gamerguides table (S, D2R) calls Aim a prerequisite, DISAGREE, A1 wins. Maxroll M1/M2 and R1 list no prerequisite beyond clvl. No guide gates Blessed Hammer behind a boss or quest (CONSENSUS across A1, M1, M2, P1, R1, W2: all say "at clvl 18").

**Before clvl 18.** CONSENSUS on melee: Might aura plus Zeal (from clvl 12) or Holy Fire (R1, M1, W2 snippet "Holy Fire, or Smite with a strong weapon"). M1 detail: Might 2, Sacrifice 3, Resist Fire 4-5, Holy Fire 6-9 and 13, Smite 10, Charge and Zeal 12, save the point at 11, then Holy Fire to 19. P1 (classic, 2005) differs: one point each in Might, Prayer, Smite, Holy Bolt, Defiance, Charge, Blessed Aim, Cleansing, save the rest, put points in Blessed Aim at clvl 13-17, then spend at 18-19 (DISAGREE on shape, SRC each; all spend nothing on Hammer before 18, which is impossible anyway). Hammer has no use before 18.

**Respec.** SRC A2 (Blizzard text): the Den of Evil quest gives +1 skill point and one free respec (reset stat and skill points). SRC W1 (snippet, S): since 1.13 one free respec per difficulty via Den of Evil, turned in to Akara and keepable until wanted. Nothing found ties a respec to Act 4. A "Token of Absolution" for extra respecs is `[D2R]` (S, snippet; U for 1.14d, treat as absent). Where the respec lands DISAGREE: M1 respecs at clvl 19 (Hammer 2, Charge 1, Concentration 1, Aim 8, Vigor 2, then every point into Hammer from 20), R1 says respec once at clvl 30, Windows Central (S) says a respec is optional once Hammer is available. P1 uses no respec at all (save points, then spend). So both "plan without respec, save points" and "hold the Den respec until about 18-19" are community-valid.

**When the Hammer comes online.** SRC P1: Hammer gives more damage per point than the synergies until about clvl 20, so pump it every level 18-23; SRC M1 (D2R): every point into Hammer from 20 to 36, Concentration on before casting. SRC R1: switch to Hammer plus Concentration at 18-29, max Hammer and synergies at 30. How strong 1 point at clvl 18 is: UNVERIFIED (no guide gives numbers; M1 says it "takes some getting used to").

**Stats.** CONSENSUS (P1, R1, M1): Strength only for gear, Dexterity only for block (R1) and 1 point at clvl 6 (M1), no Energy beyond clvl 13 (P1 none, M1 Energy at 12-13), everything else Vitality. P1: Strength about 30 by clvl 15, 60 by 29. M1: 18 Strength points in the 20-36 band.

**Mercenary.** SRC A3: Act 2 mercs are the choice for casters through Normal; W3 (S): Normal Act 2 offers Defiance (defensive), Prayer (combat), Blessed Aim (offensive); Holy Freeze, Might and Thorns mercs exist only in Nightmare. P1 and R1: Nightmare Holy Freeze, later Insight (Meditation) for mana. Normal-difficulty ranking Prayer vs Defiance vs Might: UNVERIFIED (no source ranks them; one old forum opinion calls a leveled Normal Act 2 merc "not that bad", S).

**Gear.** UNVERIFIED for Normal under clvl 30: M2 and R1 give endgame lists only (Insight, Herald of Zakarum at 103 Strength). M1 at clvl 19: Ral rune in the helmet (Gemmed Cap) and Stealth at 17. A1 (Paladin strategy): one-handed weapon plus a good shield.

**Mana.** SRC P1: expect early shortages, drink blue potions, at clvl 18 a belt of one row red and three rows blue. M1 at clvl 12: fill the inventory with potions for Charge's mana cost. A3: "fewer mana needed" than a Sorceress since auras are free (Prayer excepted).

## 2. Sorceress (cold, fire)

**Leveling path.** SRC M3 (D2R, lightning-first): Charged Bolt 2-4, save 5, Frost Nova and Static Field 6, Static Field 7-9, Telekinesis 10, Frozen Armor 11, Nova 12-26, Teleport at 18, respec at 26 into Static Field 5, Teleport 1, Frozen Armor 1, Ice Blast 7, Glacial Spike 9, Blizzard 3, Blizzard 27-35 with Cold Mastery at 30. SRC W2 snippets (D2R): a cold Sorceress is "not very effective until level 24", leveling is fire (Fire Bolt/Fireball to 18) or Charged Bolt first; GamerGuides: Ice Bolt, Ice Blast, Glacial Spike are free to invest in Normal. A3 (Blizzard): develop Warmth and Static Field, take cold spells for damage and slow, and do not neglect a melee backup. CONSENSUS: no one levels pure cold from clvl 1; they use Charged Bolt or Fire Bolt early and Static Field/Nova until the cold respec or plan point at 24-26. Teleport at 18 is CONSENSUS across M3 and the 1.14d progression (it is a clvl 18 skill; Teleport is not needed to reach Andariel, repo note).

**Where to farm clvl 12-20.** CONSENSUS (G1, M3, M4 plus snippets): Den of Evil (1-5), Tristram or Countess runs (5-15), kill Andariel at 15-17, then Act 2 quests and Tomb runs (17-25 per G1, 13-20 per M4 `[D2R]`; M4 also says Tristram needs Cain saved). M3 names only Den, Black Marsh/Forgotten Tower (Countess), Catacombs 4 (Andariel). None of G1, M3, M4 recommends Cold Plains, Stony Field, Cloister, Barracks, Jail or Cathedral as XP farms at clvl 12-20: UNVERIFIED either way, they are simply not on the veteran route. When to enter the Cloister, Barracks, Jail, Catacombs: UNVERIFIED (no source gives a clvl; only the route order is known: Catacombs 4 is entered to kill Andariel at about 15-17, G1).

**Mana potions.** SRC W3/segmentnext (S): "buy lots of mana potions" (M3: "Life, lots of Mana and Stamina potions from Akara"); a belt from Farah in Lut Gholein at about clvl 22-26. A3: the Sorceress "must supplement mana with items". No source gives a count: UNVERIFIED. Starting kit of 2 mana potions is SRC (GOG forum snippet).

**Act 2 merc.** SRC A3: "Act II hirelings (Defensive) are great for getting the Sorceress through Normal until she starts to become more powerful at level 30; best choices are Defiance or an Act V hireling that does significant damage." CONSENSUS with W3 that Normal Act 2 offers Defiance and Prayer (and Blessed Aim), Holy Freeze only in Nightmare.

**Fire.** SRC (W2 snippet): Fire Bolt/Fireball to clvl 18 then Blizzard at 18 or 24. Fire farm areas: UNVERIFIED.

## 3. Paladin Zealot, Smiter

SRC M1 (also the repo's source): Might 2, Sacrifice 3, Resist Fire 4-5, Holy Fire 6-9 and 13, Smite 10, Charge and Zeal 12, Holy Fire to 19, Vitality stats, Energy at 12-13 (Charge mana). A3 (Blizzard): Paladin is item-dependent; Might plus Prayer are the key auras; Strength for gear, Dexterity for block, Vitality later. Zeal is clvl 12 (A1, needs Sacrifice). Smiter is an endgame Smite+Holy Shield build; no Normal-to-30 source found: UNVERIFIED. Farming for a Zealot: same route as the Sorceress (Den, Countess, Andariel, Act 2 tombs); no melee-specific area advice found.

## 4. What this means for d.idle

"Our value" read from `internal/plandata` and `docs/plan/data` on this tip (origin/main after the hammerorder and sorcfloor merges).

| Topic | Our value | Source value | Verdict |
|---|---|---|---|
| Hammer plan order | Holy Bolt 1 at clvl 11, Hammer from clvl 18 (`build-paladin-normal30-v2.json`), no respec (`respec.enabled` false) | A1 and W1: Hammer needs Holy Bolt (6) plus clvl 18; P1: saves points, no respec; M1/R1: respec at 18-30 | AGREES (CONSENSUS on the prerequisite; no-respec plan is a valid P1 line) |
| Andariel gate on Blessed Hammer (`unlocks-paladin.json`: `Blessed Hammer` event `boss:andariel`, tag S "veteran schedule") | gated until Andariel dies | No source gates it; A1 plus 6 guides say a plain clvl 18 skill. Andariel gives no skill in A2 (the Blizzard rewards list shows skill points only for Den of Evil, Radament and the Fallen Angel) | DISAGREES with every source. The gate is a d.idle design choice, not vanilla. Not a game fact; the project rule "when unclear, do what the original game does" argues for removal or for flagging it as a deliberate meta unlock. Doc for the decider only, not changed here |
| Zeal at clvl 12 to 15, Holy Fire 16-17, Charge 16 | `build-paladin-normal30-v2.json` | M1: Holy Fire to 19, Zeal and Charge 12 | MINOR DIFFERENCE (Zeal-heavy vs Holy Fire; both are SRC lines) |
| Den respec | Documented, not used | A2 yes; W1 per difficulty since 1.13 (S) | AGREES (an unused free resource) |
| Sorceress Outer Cloister, Jail 1 entry | clvl 18 casters, 12-13 melee (`progression-normal.json`) | No guide gives any clvl for these areas | NO SOURCE (UNVERIFIED); 18 comes from the d2-sme experiment, not community data |
| Sorceress Catacombs 2 entry | clvl 13 | G1: Andariel at 15-17 | NO SOURCE, plausible |
| Sorceress Teleport | clvl 18 (`build-sorceress_normal30.json`) | M3: Teleport at 18 | AGREES |
| Sorceress cold plan | Warmth 1 (clvl 2), Charged Bolt 3-10 (7 points), Frozen Armor 5, Frost Nova 6, Ice Blast 13+ (to 23), Glacial Spike 24, Blizzard 30 | M3: lightning-first, Static Field 6-9, Nova 12-26, cold only after a respec at 26; W2: cold weak until 24 | DISAGREES in shape (we are cold from 12, community is lightning/Nova first, A3 also says Static Field). Our table never takes Static Field or Nova |
| Mana potion kit | 4 belt columns, one mana column through clvl 30 (`docs/plan/data/potions-belt.json`), P1 (Hammerdin) carries 1 row red, 3 rows blue | W3 only "lots"; P1: 1 red row, 3 blue rows at clvl 18 | UNVERIFIED for the Sorceress; P1 suggests our 1-of-4 mana column is small for a Hammerdin at 18 (single source, 2005) |
| Charged Bolt / Static Field | Charged Bolt 7 points to clvl 10, Static Field none | M3 and A3: Static Field recommended; Charged Bolt only to 4 | DISAGREES: Charged Bolt is over-invested, Static Field missing (CONSENSUS M3, A3) |
| Act 2 merc | Not checked in this doc | A3: Defiance or Prayer for casters in Normal | CONSENSUS |

## Open questions

- No 1.14d-specific source for "when to enter Cloister/Barracks/Jail". Needs a veteran or a Reddit thread (not reachable by this agent).
- The 1.13 respec-per-difficulty line is a search snippet (S); confirm from the 1.13 patch notes.
- Normal merc ranking (Prayer vs Defiance vs Blessed Aim) has no source.
- Strength of 1 Hammer point at clvl 18 (damage, mana cost) is unmeasured; a headless damage calc from `skills.txt` would settle it.
