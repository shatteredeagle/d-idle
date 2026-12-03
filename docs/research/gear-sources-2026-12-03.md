# Normal leveling gear: player practice, sourcing, breakpoints (Paladin and Sorceress)

> status: research, 2026-12-03 (card gearresearch). Advice only: no code, no game. Companion data: `data/research/gear-candidates.json` (82 rows). Consumer: the fixed-tier work in `docs/research/fixed-loadouts-2026-12-02.md` (agent loadouts2 revises the tier tables; this page is the player-practice and sourcing evidence).

Author line is not needed (maintainer run). Target: classic LoD 1.14d, offline single player, Normal. Maxroll, Icy Veins and most Reddit threads are written for D2R; D2R-only facts are marked `[D2R]`.

## Tags and sources
- V = read this run from the real 1.14d tables (`go run ./cmd/mpqcat /tmp/d2mpq data\global\excel\<file>.txt`: uniqueitems, setitems, runes, armor, weapons, levels, monstats, treasureclassex, hireling, belts, charstats, properties, skills) or a page actually fetched this run (URL given).
- S = a fetched source or a search snippet, secondary or D2R. U = unverified or reasoning of mine. Short quotes (under 15 words) are verbatim.
- Sources (all fetched this run unless "snippet"):
  - [MXP] https://maxroll.gg/d2/guides/paladin-leveling and [MXS] https://maxroll.gg/d2/guides/sorceress-leveling (D2R Season 16, Nov 2026; speedrunner authors)
  - [MXH] https://maxroll.gg/d2/guides/blessed-hammer-paladin, [MXM] https://maxroll.gg/d2/resources/mercenary, [MXB] https://maxroll.gg/d2/resources/bosses (D2R)
  - [AFCR] https://almarsguides.com/Computer/Games/Diablo2/Misc/GameMechanics/Breakpoints/FasterCastRate/ and [AFHR] .../FasterHitRecovery/ (classic-era tables; matches the 1.1x breakpoints; no page states "1.14d" explicitly, U)
  - [QLVL] https://web.archive.org/web/2023/https://diablo2.diablowiki.net/Qlvl (item level / unique level rule)
  - Reddit through Arctic Shift (API, not reddit.com): [R-PAL] 1ddpftz "Best gear to run through normal? (Paladin)", [R-SOCK] 1ro75d5 "Gear for power levelling through normal", [R-SORC5] 11rvfhv "lvl 27 sorc entering act 5", [R-SORCM] 1nsjxf1 "Sorceress Act 2 merc choice", [R-MERC] qivmxa and pw495f (Act 2 merc gear), [R-DIA] m7iu0e, [R-BN] 1qip7cp, [R-SORC1] q1rm3k. Thread URL form: `https://www.reddit.com/r/diablo2/comments/<id>/`.

## 1. Headline findings
1. **Almost no one wears uniques in Normal; they wear a few sets, Stealth, and shop whites.** [R-PAL] top comments: "Just put all your points in holy fire and run" (76 votes), "Could basically go naked through normal". The detailed answers are twink lists (Sigon's, Hsarus', Death's, Angelic, Civerb's) that assume mule-diving. [MXP]/[MXS] ship almost no named Normal gear: Scepter, shop belt, 2-socket armor and helm (Stealth, Ral/Tir), Eye of Etlich as an option (V/S).
2. **Only five cheap runewords are reproducible in Normal: Stealth, Steel, Leaf, Malice, Nadir.** The Normal Countess (group `Runes 4`) drops El..Ral at most (V, section 2). Spirit, Insight, Lore, Ancient's Pledge, Rhyme all need Thul/Ort/Amn/Sol/Shael, which in Normal only roll from the rare `Act 4/5 Good` treasure classes (<= 2.2% Ort, 1.5% Thul, 0.5% Amn, 0.33% Sol per Good pick, V). Maxroll makes them in Nightmare ("Farm at The Countess in Nightmare", [MXP]). Insight at T30 and Spirit-style plans in the fixed-tier doc are not reproducible.
3. **Build gap, Sorceress: strength 10 until clvl 30 means no body armor at all.** Lowest body-armor requirement: Quilted 12, Leather 15, Hard Leather 20 (V armor.txt); Sorceress start str 10 (V charstats); plan `build-sorceress_normal30.json` adds 13 str only at clvl 30 (V, summed rows). So no Stealth base, no Skull Cap (str 15), no Heavy Boots (18), no Belt(M) (25), no Tarnhelm until the plan gives str. [MXS] puts "All into Strength" at clvl 11-13 and 22 points at clvl 17-21, the opposite of the plan.
4. **Stealth is the one item every guide agrees on**, made at clvl 17 ([MXP], [MXS] "Create and equip your Stealth at Level 17"; [R-BN] "Stealth, Nadir and Malice ... carry you to about act3 nightmare"). Countess median 3 kills to get Tal+Eth (simulated, V).
5. **Normal bosses need no resist threshold** (section 6): Andariel poison is the only real hole (cheap fixed answers: Death's Hand, Snakecord, Iratha's Collar, antidotes); Duriel's cold is negligible.
6. **FCR breakpoints (Almar, S):** Paladin 0/9/18/30/48/75/125, Sorceress 0/9/20/37/63/105/200 (spell frames 15..9 and 13..7). Stealth alone puts both on the 18 (Pal) and 20 (Sorc) breaks.

## 2. Item generation and runes in Normal (V, tables)
Rule [QLVL]: a monster drops an item as unique/set only if its item level >= the unique's own level (`lvl` in uniqueitems.txt), and it must also be able to roll the base item (base `level` in armor/weapons.txt). Normal monster level = area level (`MonLvl1` in levels.txt, V). Champion and unique packs get a level bump (a search snippet says +2 and +3, U). The JSON column `first_normal_area` is the lowest-mlvl Normal area with mlvl >= max(unique ilvl, base level); `first_area_champ_unique_plus3` assumes the +3 (U).

Normal area monster levels (V levels.txt): Act 1 1-12 (Blood Moor 1, Den 1, Black Marsh 6, Forgotten Tower 7, Pit 7, Jail 10, Catacombs 11-12), Act 2 12-18 (sewers 13, Tal Rasha's tombs 17), Act 3 21-25 (Spider Forest 21, Upper Kurast 23, Travincal 24, Durance 25), Act 4 26-28, Act 5 24-43 (Bloody Foothills 24, Nihlathak's Temple 32, Halls of Vaught 36, Throne 43). Cow level mlvl 28 and opens only after Baal on that difficulty [MXP] (S; 1.14d condition U).
Bosses (V monstats base columns = Normal): Andariel 12, Duriel 22, Mephisto 26, Diablo 40, Izual 29, Blood Raven 10 (Maxroll lists Andariel 13, D2R).

**Which monsters can drop runes in Normal (V treasureclassex.txt).** Rune groups appear only in `Countess Rune` and the four `Act N Good` classes (reached through the monster, chest and champion classes `Act N H2H/Cast/Chest...`); there are no rune quest rewards in the tables (the Act 5 rune rewards Maxroll relies on are `[D2R]`).

| source (Normal) | group | runes reachable | per-pick chance |
|---|---|---|---|
| Countess (3 picks, 75% each = 2.25 runes/kill) | Runes 4 | El Eld Tir Nef Eth Ith Tal Ral | Tal 25%, Ral 17%, Eth 17.5%, Ith 12%, Tir 12.5%, Nef 8%, El 5%, Eld 3.3% |
| Act 2 Good | Runes 1-2 | El Eld Tir Nef | El 5.5%, Tir 3.1% |
| Act 3 Good | Runes 3-4 | to Tal, Ral | Eth 3.4%, Tal 1.8%, Ral 1.2% |
| Act 4 Good | Runes 5-6 | to Sol | Ort 2.2%, Thul 1.5%, Amn 0.5%, Sol 0.33% |
| Act 5 Good | Runes 7 | to Dol, Shael | Shael 0.6%, Amn 1.0%, Sol 0.65%, Dol 0.4% |

Countess kills (runs) needed for each recipe, 20,000 simulated draws of the table (V, my simulation): Stealth Tal+Eth median 3 (p90 6); Leaf Tir+Ral median 4 (p90 9); Nadir Nef+Tir median 6 (p90 14); Steel Tir+El median 8 (p90 21); Malice Ith+El+Eth median 8 (p90 21). Maxroll agrees on El: "el rune is fairly rare" ([MXP]). A Reddit poster: "you can't get Dol or Io runes until nightmare" ([R-DIA]), V. Reddit on Sol: "Sol rune will be tough to find in normal" ([R-SORC5]), V.

Runeword stats (V runes.txt, rune order r07 r05 = Tal Eth etc.):
- Stealth (tors, Tal Eth): 25 FCR, 25 FRW, 25 FHR, +6 dex, +15 stamina, 3 physical->magic reduction.
- Steel (sword/axe/mace, Tir El): +25 IAS, +3 min/max dmg, open wounds 50, +20% ED. Malice (melee, Ith El Eth): open wounds 100, -100 target defense, +33% ED, no heal. Leaf (staff, Tir Ral): +3 fire skills, cold res 33. Nadir (helm, Nef Tir): +50% def, -3 light radius.
- Not Normal-reproducible: Spirit Tal Thul Ort Amn (25-35 FCR, +2 skills), Insight Ral Tir Tal Sol, Ancient's Pledge Ral Ort Tal, Lore Ort Sol, Rhyme Shael Eth.

## 3. Paladin (hammerdin-leaning plan v2)
Plan stats (V, summed rows + start 25/20/25/15): clvl 10 = 42 str / 21 dex; 18 = 53/21; 24 = 59/31; 30 = 65/43. Blessed Hammer comes at clvl 18 (Concentration at 20 in the plan).

**What practice says.**
- Early (clvl 1-17): shop Scepter, "Hsarus, cathans, death and cleglaw sets" (twink list, [R-PAL]), Holy Fire at clvl 6 and fire resist points; rings/amulets checked for +10 FCR ([MXP]).
- Maxroll's gear steps (D2R, magic items excluded here): Steel at 13, Stealth at 17, Ral runes into a 2-socket helm at 19, Fara belt, respec at 19, Spirit/Lore only in Nightmare. [MXP] "Gear Options: Until Level 18": Blood Crescent (alt to Steel), Death's Hand + Death's Guard (30% IAS, 15 res all, cannot be frozen), "Bloodfist is a great option for the entire leveling procress", Hsarus' Iron Heel and Sander's Riprap for FRW (Sander's = McAuley's in the 1.14d table, V names), Magefist for FCR "if a Breakpoint is achieved", Eye of Etlich, Stone of Jordan.
- [MXH] Starter hammerdin: "Lore, Stealth, Spirit Crystal Sword, and Spirit Targe are easily obtainable" (D2R, Nightmare runes). FCR target 75/125 for the endgame build (D2R, Season 16, not Normal).
- [R-PAL] set/unique picks: Sigon's pieces (but they need str 60-80: heavy; Sigon's Gage str 60 is the first fit at T30), Hsarus' Iron Heel/Stay, Death's Hand/Guard, Angelic ring+amulet (all-AR, regen), Civerb's Cudgel, Kinemil's Awl "+6 Holy Fire", Raven Claw bow (Amazon-only item, ignore), Eye of Etlich, Manald Heal, Steelclash, Tarnhelm "switch out tarn helm at 15" ([R-SOCK]).

**Candidate tiers.** `code` = base. Req str from the plan is fine unless noted. Realism: S shop/guaranteed, R farmable on purpose (Countess), L lucky named drop (not reproducible; use at most one per tier), X not realistic in Normal.

| band | slot | item | req (clvl/str/dex) | where in Normal (V) | realism | stat tag |
|---|---|---|---|---|---|---|
| 10 | weapon | Scepter `scp` white | 0/25/0 | Akara stock [MXP] | S | V |
| 10 | weapon | Knell Striker (unique `scp`) | 5/25/0 | ilvl 7: Pit/Act 1 | L | V |
| 10 | shield | Pelta Lunata (`buc`) | 2/12/0 | ilvl 3, any Act 1 area | L | V |
| 10 | shield | white Rondache `pa2` / Paladin shield | 6/26/0 | drops | S | V |
| 10 | body | Hard Leather `hla` white (2 socket) for Stealth | 0/20/0 | Charsi 2-socket check [MXP] | S | V |
| 10 | boots/belt | Hsarus' Iron Heel / Iron Stay (set) | 3/30 and 25 | ilvl 4, Act 1 | L | V |
| 10 | gloves | Bloodfist (`vgl`) | 9/0/0 | ilvl 12: Catacombs 3 or champs Act 1 | L | V |
| 10 | helm | Cap/Skull Cap, 2 socket, Ral inside | 0/0 or 15 | Charsi; Ral from Countess | S+R | V |
| 18 | weapon | Steel (Tir El) in 2-socket scimitar | 0/-/21 dex | Countess, median 8 runs | R | V |
| 18 | weapon | Blood Crescent (`scm`) | 7/0/21 | ilvl 10: Jail/Act 1 end | L | V |
| 18 | body | **Stealth** in `hla`/`chn` | 0/20 or 48 | Countess, median 3 runs | R | V |
| 18 | body | Blinkbat's Form (`lea`) | 12/15 | ilvl 16: Act 2 | L | V |
| 18 | helm | Tarnhelm (`skp`, +1 all skills) | 15/15 | ilvl 20: Act 3 Spider Forest (champs Act 2 Lost City) | L | V |
| 18 | amulet/ring | Eye of Etlich, Manald Heal | 15 | ilvl 20 same as above | L | V |
| 18 | jewelry | Angelic ring/amulet (set) | 12 | ilvl 17: Act 2 | L | V |
| 18 | gloves | Death's Hand (set `lgl`) | 6/0 | ilvl 8: Act 1 | L | V |
| 24 | shield | Steelclash (`kit`, +1 pal skills, res all 15) | 17/47/0 | ilvl 23: Upper Kurast (Act 3); champs Spider Forest | L | V |
| 24 | weapon | Rusthandle (`gsc`) | 17/37 | ilvl 23 same | L | V |
| 24 | helm | Duskdeep (`fhl`, res all 15) | 17/41 | ilvl 23 same | L | V |
| 24 | belt | Heavy Belt white (12 slots) | 0/45 | Fara/Charsi | S | V |
| 30 | gloves | Magefist (`tgl`, 20 FCR) | 23/45 | ilvl 31: Act 5 Nihlathak's Temple, Act 4 champs/bosses | L | V |
| 30 | weapon | Kinemil's Awl (`gis`, +6 Holy Fire) | 23/56/34 dex | ilvl 31 same; dex 34 > plan until 30 | X/L | V |
| 30 | merc | Insight (needs Sol) | - | Act 4/5 Good only, 0.3% per pick | X | V |

Notes:
- **Steelclash at T18 (loadouts doc) is too early for a median player:** unique ilvl 23 means Act 3 (V). T24 is the honest band (Maxroll's pace reaches Act 3 at clvl 18-19, Act 4 around 20-24).
- Cheap runewords for the shield slot do not exist in Normal: Rhyme (Shael Eth) and Ancient's Pledge (needs Ort) fail the table test; a `pa2`/`pa3` white shield or Steelclash is the shield.
- Skill-wise the Paladin Normal plan needs no weapon: hammers are magic damage ([MXH]: "deals Magic Damage"), so the weapon slot is for Holy Fire/Zeal phases and the +skill scepter [MXP] (a magic re-roll, excluded).
- Death's Hand and the Cow King set farm are post-Baal in Normal (Cow level); [R-PAL] "6 runs" is Nightmare-era advice (S). For a median Normal player Death's Hand is L, not R.

## 4. Sorceress (energy plan, Charged Bolt then Blizzard)
Plan stats (V, summed rows + start 10/25/10/35): str 10 until clvl 30 (23 at 30), dex 25, vit 45/85/115/132 at 10/18/24/30 (`build-sorceress_normal30.json`; the `_energy` variant adds 12-24 energy).

**What practice says.**
- [MXS] (D2R): Short Staff with +2/+3 Charged Bolt from Akara "about 3,400 Gold" (magic, excluded); check rings/amulets for +10 FCR then buy a Wand of the Apprentice; Stealth at 17; a "Belt" from Fara ("More Potion slots = more Good"); Gemmed Cap (Ral) at 19; Teleport at clvl 18; Wand of the Magus (Ormus, 63 FCR break) at 23+; Spirit Crystal Sword and Lore in Nightmare. [MXS] stat plan: all vitality 2-10, all strength 11-13, 22 strength + 3 vit at 17-21 (D2R guide; contradicts the bot plan).
- Gear in [MXS] "Gear Options": Skin of the Vipermagi is the best caster body armor [MXP]. It needs str 43 and ilvl 37 (V): Act 5 late or bosses only, X here.
- [R-SORC5] (clvl 27, Act 5 Normal): "Lore runeword in helmet", "Get a spirit sword", "Rhyme shield at level 29"; the top reply warns Sol is hard in Normal; another: "Just put on some really good music and farm tombs or diablo". [R-SORC1] (18 votes for CB): put 1 point in Frozen Armor, "blast 20/20 Charged Bolt (get teleport on lvl 18)", respec near clvl 24-26 (S).
- [R-SORCM] (Act 2 merc): "Prayer by far", "honestly it doesn't matter, your merc will die".
- Normal Teleport staff at Ormus (clvl 18+) is a speedrunner trick ([R-DIA], [MXP]); magic, excluded.

**Candidate tiers.** Because of the str gap (finding 3), only slots with str 0 are wearable at T10-T24.

| band | slot | item | req | where in Normal | realism | tag |
|---|---|---|---|---|---|---|
| 10 | weapon | Short Staff `sst` white | 0/0 | start | S | V |
| 10 | helm | Cap `cap` (0 str), 2 socket for Tir/Ral | 0 | Charsi | S | V |
| 10 | gloves/boots | Gloves(L) `lgl`, Heavy Gloves `vgl`, Leather Boots `lbt` | 0 | shop | S | V |
| 10 | belt | Sash/Light Belt, 8 slots | 0 | Fara | S | V |
| 10 | body | none: Quilted `qui` needs str 12 | 12 | - | X | V |
| 18 | weapon | Maelstromwrath (`ywn`, 30 FCR, ltng res 40) | 14/0 | ilvl 19: Act 3 Spider Forest, Act 2 champs | L | V |
| 18 | weapon | Lazarus Spire (`cst`, +1 sorc, +3 Static, +2 Lightning, +1 Chain) | 18/0 | ilvl 24: Act 3 Kurast Causeway | L | V |
| 18 | amulet/ring | Eye of Etlich (+1 all), Manald Heal | 15 | ilvl 20 | L | V |
| 18 | belt | Lenymo Cord (`lbl`, mana 15, mana regen 30) | 7/0 | ilvl 10: Act 1 | L | V |
| 24 | body | Stealth: not wearable until a str source | 12/15/20 | Countess | X until str | V |
| 24 | helm | Tarnhelm: `skp` str 15 | 15 | - | X | V |
| 30 | body | Stealth in `hla` (str 20 <= 23) | 20 | Countess | R | V |
| 30 | gloves | Magefist needs str 45 | 45 | - | X | V |
| 30 | weapon | Iron Jang Bong (+2 sorc, 20 FCR), ilvl 38 | 28 | Baal/Worldstone | X | V |

Str sources that exist but are not "fixed": Gravenspine (`bwn`, +10 str +10 dex, req 20, ilvl 27: Act 4), The Mahim-Oak Curio (+10 all stats, ilvl 34), Hsarus' Iron Fist (`buc`, +10 str). None solves T10-T24 reliably; the only dependable fix is +2 to +10 strength points (build change, not a loadout choice).

## 5. FCR and FHR breakpoints (1.14d, S unless noted)
Frames from [AFCR], [AFHR]. 1.14d-specific proof (animation tables in `d2data.mpq`) not run: U for the exact 1.14d numbers; the same tables hold in D2R.
- **Paladin FCR:** 0/9/18/30/48/75/125 -> 15/14/13/12/11/10/9 frames. **Paladin FHR:** 0/7/15/27/48/86/200 -> 9/8/7/6/5/4/3.
- **Sorceress FCR:** 0/9/20/37/63/105/200 -> 13..7. (Lightning/Chain Lightning have their own: 0/7/15/23/35/52/78/117/194.) **Sorceress FHR:** 0/5/9/14/20/30/42/60/86/142/280 -> 15..5.
- Fixed-affix FCR in Normal (V): Stealth 25, Maelstromwrath 30, Magefist 20, Iron Jang Bong 20, Irice's Shard (`bld`, req 25, ilvl 34) 50 (table `cast3 50`). FHR: Stealth 25, Bloodfist 30, Blinkbat's Form 40, Twitchthroe 20, Cow King's etc. N/A. `cast1/2/3` are all `item_fastercastrate` (V properties.txt).
- **Worked sums (V arithmetic, items real):**
  - Paladin Stealth 25 = FCR 18 break (13 frames), 5 short of 30. + Magefist 20 = 45 (still 30 break, 3 short of 48). Blessed Hammer cadence in Normal would sit on 13 frames for T18-T24, 12 at T30 only if a 10 FCR ring/amulet is found (magic, excluded). Maxroll's targets (75/125) are Nightmare+ (Spirit shield, Spirit sword) `[D2R]`.
  - Paladin FHR: Stealth 25 + Bloodfist 30 = 55 -> the 48 break (5 frames); with Blinkbat's instead of Stealth, 40+30 = 70 also 48.
  - Sorceress: Stealth 25 -> 20 break (11 frames); + Maelstromwrath 30 = 55 -> 37 break (10 frames) but only with the wand (no staff): Charged Bolt then casts at 10 frames; Magefist would add 20 = 75 -> 63 break but needs str 45 (X). [MXS] gets 37 with Stealth + Wand of the Apprentice (+10 FCR jewelry) and 63 only in Nightmare with Spirit.
- Does FCR matter for hammerdin in Normal? [MXH]: hammer speed "is based on Cast Rate"; Normal bots don't need 75/125 (the plan has 1 point at clvl 18, 7 at 24, 13 at 30). Treat 18 (Stealth) as the Normal floor and 30/48 as bonuses (U).

## 6. Boss thresholds (Normal)
- **Resist cap and Normal penalty:** a snippet of the classic page says base resistance on Normal is 0 ([battle.net resistances page](https://classic.battle.net/diablo2exp/basics/resistances.shtml), S). Normal resist caps at 75 as always (U).
- **Andariel** (V monstats, Normal): fire -50, cold 50, lightning 50, poison 80; skills `AndrialSpray`, `AndyPoisonBolt`; poison element 33 dmg, duration 30 frames table (units unclear, U). [MXB] (D2R): Poison Spray "7 to 10 + 50 to 100 over 16s", Poison Sting "100 to 200 over 32s", melee 6-19 + 6 poison. No guide gives a numeric resist threshold; common answer: antidote potions + a poison-res item. Fixed-affix items (V): Death's Hand (poison res 50, length -75%), Snakecord (res 25, length -50%), Iratha's Collar (res 30, length -75%), Venomsward (`brs`, res 90, req 20, ilvl 27: Act 4+, too late for Andariel), Wormskull (res 25). At clvl 20-24, Hammerdin life ~ (plan 70 vit) so a 200-damage sting is survivable (U, no check run).
- **Duriel** (V): cold 50 on the monster; his Holy Freeze is "2 to 3 + 10 to 15" cold with 30% slow ([MXB], D2R). The damage is physical (Jab 140-180 in table is Hell? the Normal base columns show 140-180, but [MXB] shows Normal Jab 19-25: table columns A1MinD for Normal are per-level scaled, do not read raw). So **no cold-res threshold in Normal**; Arctic Binding (cold 40), Sigon's Sabot (cold 40) and Hsarus' Iron Stay (cold 20) are optional.
- **Mephisto** Normal fire 33 / cold 25 / lightning 33 / poison 50 (V). Frost Nova 40-60, Blizzard 120-159, Lightning 15-180, Poison Cloud 66 [MXB] D2R. The fixed tier's lightning/fire res items: Lazarus Spire (ltng 75), Duskdeep/Steelclash (all 15), Hsarus' (fire 25), Hotspur (fire 45, `lbt`, req 5, ilvl 7).
- **Diablo** Normal level 40, fire/cold/lightning 33, poison 50 (V); [R-DIA]: gets "a bonemancer to Diablo with Stealth and relative ease" but dies to him at clvl 30; advice is more vit, an FCR 30 break, and fire/lightning resist.

## 7. Strength, dexterity, belts, potions, charms
- **Belt sizes (V belts.txt):** sash 8, light belt 8, belt 12, heavy belt 12, girdle 16. Item bases (V armor.txt): `lbl` Sash str 0, `vbl` Light Belt str 0, `mbl` Belt(M) str 25, `tbl` Heavy Belt str 45, `hbl` Girdle str 60. Maxroll buys "a Belt from Farah" at the Act 2 entry. Paladin gets 12 slots from T10 (str 25 <= 42); Sorceress is stuck at 8 until str 25 (plan str 23 at 30: even then Belt(M) is just out of reach, 2 points short, V).
- **Potions** [MXP]/[MXS]: Life and Stamina from Akara, "lots of Mana" for the Sorceress, Tome of Town Portal and Identify. The Sorceress plan's 8 slots means 2 per column; Reddit Sorc posts favour Prayer so the belt can hold more mana ([R-SORCM]).
- **Charms:** the twink answer is "small charms of strength" ([R-PAL]); they are magic items (excluded). A median Normal player has none beyond a few Small Charms of Life.
- **Dex:** Paladin needs dex only for Scimitar (21) and Gaunlets/Falchion; the plan reaches 21 at T10 so Blood Crescent (dex 21) is wearable. Block does not matter for Normal bosses.
- **Strength sources:** points; Hsarus' Iron Fist (+10), Sigon's Gage (+10, base str 60), Civerb's Cudgel (str 37), Rusthandle; Paladin plan 42/53/59/65 clears everything in the table above except Kinemil's Awl dex and Sigon's Guard/Tower (str 75).

## 8. Mercenary
- **Paladin:** Rogue Scout Ice/Fire from Kashya (clvl 8 or quest, [MXM]) is the free starter (V hireling Id 0/1: Fire Arrow or Cold Arrow, Inner Sight). **Act 2 Desert Mercenary** from Greiz, hire level 9, 350 gold (V Id 6/7/8, Version 100): Normal auras are only Prayer (Id 6, Combat), Defiance (Id 7, Defensive) and Blessed Aim (Id 8, Offensive) ([MXM], V). Might/Holy Freeze/Thorns only from Nightmare.
- Which aura: Prayer is the Reddit favorite for casters ("by far", [R-SORCM], S); Defiance "only benefits you when you're walking"; Blessed Aim "the worst choice" for a hammerdin that needs no AR (same thread, S). **No source gives a hammerdin-specific Normal merc aura; Prayer is my pick (U).**
- **Merc gear (S):** Malice in any 3-socket weapon (spear/polearm), "Sigon's armor+Helm" for life leech and thorns ([R-MERC]); a second Stealth for armor; "Bosses do extra damage against hirelings" ([R-MERC2]); "a merc dies to Mephisto" even with Malice+Stealth. A Desert merc polearm/spear options by name (V): Steelgoad `vou` (req 14, all res 5), The Dragon Chang `spr`. Insight is the endgame answer but not Normal (section 2). Desert merc wears helm, body armor and a two-hander only (V hireling Weapon 2 / Shield 0).
- **Sorceress:** Act 2 Prayer; from Act 3, Ironwolf Cold (hireling Id 16, hire level 15, 1,500 gold, Glacial Spike/Frozen Armor/Ice Blast, V): [MXM] "terrible mercenary" (D2R text; the Lightning Ironwolf is the one it likes). Iron Wolf FCR breaks 0/8/15/26/39/58/86/138 ([MXM], D2R).

## 9. Conflicting advice
| topic | side A | side B | my call |
|---|---|---|---|
| Sigon's set | many posters ("Sigons+ holy fire--> see you in hell") | "Sigs is a noob trap imo. Hsarus, cathans, death and cleglaw sets are all better" (same thread) | Sigon's pieces need str 60-80 (V); Hsarus/Death's fit the Pal plan better |
| Holy Fire vs hammers in Normal | "Just put all your points in holy fire and run" | [MXP] respec to hammers at 19; "hammers when twinked with dual spirits at 25 is still significantly stronger" (twink) | the plan v2 is hammers at 18; Holy Fire is the leveling phase |
| Stat plan | [MXP]: all vitality at 14-19, 18 str after respec | bot plan: 17 str by clvl 10, 28 by 18 | table plan is for gear; Stealth/Steelclash/Chain Mail need it (V) |
| Sorc strength | [MXS] 25 str at clvl 13, 47 at 21 | bot plan 0 str until 30 | build gap (finding 3) |
| Sorc FCR to chase | [MXS]: 37, then 63 | reddit [R-DIA]: "the 30% FCR breakpoint will make fighting Diablo easier" (that is a Necromancer table) | use the Sorceress table [AFCR] |
| Hammerdin FCR | [MXH]: 75 or 125 | a D2R seller blog: "63 FCR ... 105 FCR" (Sorceress numbers) | 63/105 are Sorceress, wrong for Paladin |
| Merc aura | Prayer | Defiance, Blessed Aim | Prayer; unresolved for hammerdin |
| Insight for the merc | [R-MERC2]: "insight runeword weapon and treachery" | Sol is Act 4/5 Good only in Normal | not reproducible in Normal |
| Cow level | Reddit "target farm normal cow king" | opens after Baal ([MXP]) | irrelevant before clvl 30 |
| Quest bug at Andariel | [R-DIA]-adjacent thread (l4tnfa): bugged Andariel "2-3 times higher chance" for items | "Contradicts every instruction set I've ever seen" (same thread) | U; do not rely |

## 10. What this changes in `fixed-loadouts-2026-12-02.md` (for the loadouts2 agent)
1. **Sorceress T10-T24 body armor is not wearable** (str 10): the doc's `lea` T10, `hla` T18 and Stealth T24 fail unless the plan gives str. Same for Skull Cap/Tarnhelm (str 15), Heavy Boots (str 18), Belt(M) (str 25), Magefist (str 45), Heavy Gloves are fine (str 0).
2. Sorceress T18-T24: Maelstromwrath (30 FCR) is a real fixed item with no str gate; Lazarus Spire +1 sorc; Lenymo Cord; Stealth only at T30.
3. Paladin Steelclash T18 -> T24; Magefist belongs at T30 (ilvl 31); Kinemil's Awl needs 34 dex (plan T30 dex 43 ok, T24 dex 31 not).
4. Paladin T18 Stealth is right (Maxroll says clvl 17); fixed shield below T24 is a `pa2`/`pa3` white or Pelta Lunata (L), not a runeword.
5. T30 merc Insight is not Normal-reproducible (Sol 0.33% per Act 4 Good pick, V).
6. Countess odds are an input for "farmable" runewords: Stealth ~3 runs, Steel/Malice ~8, Leaf ~4, Nadir ~6 (median, V).
7. Boss ordering by clvl in the doc matches the practice: [MXP] has "Andariel" fought around clvl 13-19 and Mephisto at clvl 19 (D2R, Maxroll says use the Hammer respec before Mephisto).

## 11. Open questions / UNVERIFIED
- 1.14d FCR/FHR frames proven from `d2data.mpq` animation tables (U; Almar tables are classic-era).
- Champion/unique monster level bump (+2/+3) and the effect of Normal quest-boss item levels (U, one snippet).
- Per-kill chance of a specific unique/set (no table run; qualitative L).
- Vendor stock of 2-socket whites at Charsi per Normal visit ([MXP] says to check; not table-verified).
- Whether the Normal Act 5 rune rewards exist in 1.14d: none found in treasureclassex (V absence), so `[D2R]`.
- Hammerdin-specific Normal merc aura.
- Act 5 Siege socket quest (Larzuk): used by [MXP]/[MXS] for Spirit CS/Spirit shield; available in Normal 1.14d (S), but the runes behind it are not reproducible in Normal.
