# Act 2 monster fidelity, part C (late levels): every class that spawns in Canyon of the Magi, Ancient Tunnels, the Tal Rasha tombs, Duriel's Lair and Arcane Sanctuary in Normal, game.exe 1.14d vs d2d (card monfid2c, 2026-12-05)

> status: research, current (static audit). Owner request 2026-12-05: does d2d behave like game.exe 1.14d for every Act 2 monster family, so that no off-behaviour monster throws our numbers out of whack? This is part C of four (the later Act 2 levels). Docs and two read-only table scripts only: no game, no Wine instance, no d2d slot, no emulator job, no Go change, nothing pushed or posted. The method and the layer table are those of `docs/research/act1-monster-fidelity-2026-12-04.md` (the template); its Act 1 verdicts are not repeated here.

Tags: **V run** game.exe's own code run under the emulator against d2d's code (the count belongs to the cited trace, nothing is re-run here); **V read** read in the game.exe disassembly (address; this card read `FUN_005a4f50` and `FUN_005cc960` with `tools/emu/mai2_dis.sh`, a static disassembler, no emulation) or in the d2d source (file:line at the fork head); **D** derived from the MPQ tables (`tools/emu/mf2c_classes.py`, `am_env.sh table`); **S** an existing trace or upstream proof of ours (named); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else is a pointer.

d2d read for this card: the private fork, branch `didle/navtruth-20261204`, head `c8e3eeeab` (the line the lab binary family builds from; on the private fork remote), 5,929 commits, read with `git show` from a read-only checkout. The older Act 2 traces compared upstream `f8aab0e8` (2026-11-05); section 3 reconciles them with this head.

## 1. Answer in nine lines

1. **Class list (D):** 16 monster ids are named in the Normal `mon` columns of the ten populated Part C levels (Canyon of the Magi 46, Ancient Tunnels 65, the seven Tal Rasha tombs 66 to 72, Arcane Sanctuary 74), plus Duriel's Lair 73, which carries the same list as the tombs but has no population row (one boss, U whether anything else spawns). They fall into 14 behaviour families plus the bosses and uniques row (15 rows, section 5). The superuniques of the area (The Summoner, Ancient Kaa the Soulless, Dark Elder, Fire Eye) are classes of these families; where they stand is a DS1 preset the tables do not hold (U).
2. **The rule layers match, as in Act 1.** Base stats of every row: 242,220 cases and 85,213 real Normal units of Levels 2 to 74, 0 differ (V run, S monster-stats-trace). Wake radius and think cadence 141,088 and 55,268 cases, 0 differ (V run, S mon-wake-trace). Melee roll, to-hit and get-hit 100,000 / 100,000 / 100,672 cases, 0 differ (V run, S monster-attack-trace, monsterhit-trace). Velocity 122,646 cases x 2 seeds, 0 mismatches over every monster row (V run, S fid-monster-move). Mode rate 100,000 and get-hit length 110,836 cases, 0 differ (V run, S the Act 1 night run).
3. **The Act 2 thinks were run in game.exe and equal d2d:** Mummy, Greater Mummy, Sand Raider, Scarab, Panther Woman, Panther Javelin, Pin Head, Sand Maggot 1,500 cases each, 0 differ (V run, S covmonai2-trace, base `f8aab0e8`); Zombie, Brute, Wraith, Goatman 0 of 3,000 each at the fork head (V run, S the Act 1 night run). Two thinks are not clean: Vampire 11 of 1,500 differ, not isolated, and Skeleton Mage was never run (U). The think files of these AIs were moved and refactored after `f8aab0e8`, not changed in rule (V read, section 3); the head's `mon_ais_cases.inc` family holds recorded game.exe cases for these AIs (section 14 lists the counts per AI; S, not re-run).
4. **Verdicts (15 rows): 9 MATCH, 1 DEVIATES, 5 UNTESTED** (section 5). Weighted by the expected unit mix (I, section 4): about 62 percent of late Act 2 units sit in MATCH families, 19 percent in the DEVIATES family, 19 percent in UNTESTED ones.
5. **New deviation, V read on both sides: the mana drain of the Wraith rows.** game.exe's `FUN_005a4f50` writes an `El1 mana` side part of a melee swing into stats 0x3e / 0x3f (jump table `0x5a5444`, entry 6 at `0x5a53c7`), the same stats the Mana Burn mod fills and the melee gate consumes. d2d's loader turns the type into -2 "not damage" (`gamedata_load.cpp:210`) and `monster_blow` skips it (`combat.cpp:1226`), so the Specter and the Apparition (19.0 percent of the late units, every tomb and Arcane Sanctuary) drain no mana in d2d. Direction: d2d EASIER for any mana user. The same hole holds for the Act 1 Ghost and Wraith rows (the Act 1 doc's F14 stays MATCH for the think only).
6. **The risk that remains is in the layers nobody compared:** missile flight and aim (L6), the attack and cast frame loop (L7 integration), pack integration (L12: scarab rally, the Greater Mummy corpse reach, Arcane Sanctuary's 520 units), the Greater Mummy raise outcome, the Vampire casts, the poison and elemental side parts of swings (monsterhit D5), and the runtime effects of unique mods (Ancient Kaa carries Mana Burn, Extra Strong and Lightning Enchanted).
7. **Which monsters could make the late Act 2 easier or harder than the original (I, section 8):** easier on d2d, if anything, through the missing mana drain (D1) and through missile flight (if d2d's shots miss more); harder through packs that rally earlier (scarabs) or corpse searches that reach farther than the original room list. A guess at the size is a factor between 0.9 and 1.2 on hero damage taken, with a mana user's mana sustain the largest single term (I).
8. **No PR candidate** (section 10): D1 is read on both sides but no differential was run (no emulator allowed on this card), so "mismatches before > 0, after 0" is not met.
9. **Bot findings B1..B5** (described, not changed, section 9). **Glossary:** no missing term; "El side part" and "mana drain row" are used as in docs/data.md.

## 2. Scope and class list (D)

Levels.txt rows with Normal `mon`1..10 (`bash tools/emu/am_env.sh table levels`, `python3 -I tools/emu/mf2c_classes.py levels.txt monstats.txt`). Monster level in Normal is the MonStats `Level` column, not the area's (S monster-stats-trace D1; NM and Hell take the area level). Area level (`MonLvl1Ex`): 46 is 16, 65 to 73 are 17, 74 is 14.

| lid | area | Normal list (duplicates count twice in the room fill, I) | units per clear (V run, 12 seeds, S areaxp.csv) |
|---|---|---|---|
| 46 | Canyon of the Magi | brute4 sandmaggot3 pantherwoman4 scarab4 slinger4 | 171.3 |
| 65 | Ancient Tunnels | zombie5 sandraider3 mummy3 skmage_ltng4 | 102.2 |
| 66 to 72 | Tal Rasha's Tomb (seven rows, one list) | wraith4 scarab4 mummy4 unraveler3 unraveler3 vampire1 blunderbore2 | 214.2 / 160.8 / 189.8 / 186.6 / 142.8 / 190.9 / 123.8 |
| 73 | Duriel's Lair | the tomb list (Teleport 2 in Levels.txt) | no row (one boss, `areamon-act2.md`) |
| 74 | Arcane Sanctuary | wraith3 goatman4 vampire1 | 520.1 |

"Tal Rasha's Chamber" is the inner room of the one real tomb (the one the Horadric Staff opens), the same level row as the tomb it sits in; it has no list of its own (D). The seven tomb entrances in the Canyon of the Magi are level exits, not populated areas (I; the Canyon row above is the only list there).

Rows (D; Normal columns; res = physical / magic / fire / lightning / cold / poison, blank = 0; Vel / Run; aidel is 15 for every row, `aidist` is blank for every row so the wake radius is the default 35 subtiles, S mon-wake):

| id | name | AI | lvl | Vel / Run | res | regen | skills, missiles, El side part |
|---|---|---|---|---|---|---|---|
| zombie5 | Plague Bearer | Zombie | 17 | 1 / 5 | magic 50, poison 50 | 2 | El1 A1 poison 50 % |
| brute4 | Crusher | Brute | 19 | 5 / 5 | magic 60 | 2 | none |
| sandraider3 | Invader | SandRaider | 18 | 6 / 6 | none | 2 | Skill1 Fire Hit @3 (seq_firehit, S1 fire 100 %) |
| mummy3 | Embalmed | Mummy | 18 | 3 / 3 | poison 70 | 2 | El1 A1 poison 10 % |
| mummy4 | Preserved Dead | Mummy | 23 | 3 / 3 | poison 70 | 2 | El1 A1 poison 10 % |
| unraveler3 | Unraveler | GreaterMummy | 20 | 3 / 3 | poison 50 | 3 | MissA2 `mummy3`; Resurrect2, Bestow, UnHolyBolt (seq_mummyres); minion skeleton4, party 2 to 8; El1 A1 poison 25 % |
| skmage_ltng4 | Horror Mage | SkeletonMage | 17 | 5 / 5 | lightning 30, poison 50 | none | MissA1 `skmage4`; El1 A1 lightning 100 %; Skill SkeletonRaise (spawn skill, U) |
| wraith3 | Specter | Wraith | 19 | 6 / 6 | physical 40, poison 50 | 2 | El1 A1 **mana** 50 % (38 to 69) |
| wraith4 | Apparition | Wraith | 20 | 7 / 7 | physical 50, poison 50 | 2 | El1 A1 **mana** 60 % (46 to 84) |
| goatman4 | Hell Clan | Goatman | 19 | 9 / 9 | fire 40 | 2 | El1 A1 fire with no damage (no effect) |
| vampire1 | Ghoul Lord | Vampire | 19 | 6 / 6 | physical 30, cold 50 | 3 | VampireFireball, Firewall, Meteor, Missile (SC, @2); El1 A1 cold 60 % (38 to 115, 25 frames); `rangedtype` 1 |
| blunderbore2 | Gorbelly | PinHead | 20 | 4 / 4 | none | 4 | Skill1 Smite @1 (seq_pinheadsmite, A2 frames) |
| scarab4 | Steel Weevil | Scarab | 19 | 6 / 6 | none | 5 | Skill1 Jab @4 (seq_scarabjab); El1 A1 lightning 25 %; SetBoss 1, minion scarab4, party 4 to 5 |
| pantherwoman4 | Hell Cat | PantherWoman | 19 | 8 / 13 | none | 2 | El1 A1 fire with no damage |
| slinger4 | Hell Slinger | PantherJavelin | 19 | 5 / 10 | none | 2 | MissA1 `pantherjav4`; `rangedtype` 1 |
| sandmaggot3 | Devourer | SandMaggot | 19 | 4 / 4 | none | 2 | MissA2 `goospit3`; MagottUp, MagottDown, MagottLay (spawn maggotegg3) |

Superuniques whose class belongs to these families (D, superuniques.txt): The Summoner (hcIdx 18, class `summoner`, mods 5 6, Arcane Sanctuary), Ancient Kaa the Soulless (19, `unraveler3`, mods 25 5 17 = Mana Burn, Extra Strong, Lightning Enchanted, pack of 3), Dark Elder (17, `zombie5`, mods 6 8), Fire Eye (16, `sandraider3`, mods 9 6). The tables hold no level for them; the DS1 preset does (U which tomb or tunnel level, `ms_spawn.py` would show it).

## 3. What the head has that the older Act 2 traces did not (V read of the fork head)

The Act 2 traces (monster-ai, monsterai2, covmonai2, monsterskill, monster-missile) compared upstream `f8aab0e8`. Between that base and `c8e3eeeab` the think tables were moved (a file per act, `components/rules/ai/thinks/act1.hpp` and `act2.hpp`) and shared helpers merged; `git log --follow` on `act2.hpp` shows six commits, all moves or refactors (`fad2f6999`, `47a1885f2`, `1064d9824`, `b6c7db3ad`, `deb5f6232`, `22dcbc092`). I read the head's Act 2 think bodies (`act2.hpp:39-330`) and the Act 1 ones the late levels use (Zombie, Brute, Wraith, Goatman, Skeleton Mage, Vampire in `act1.hpp`) against the trace descriptions: no rule line changed (V read). That is a reading, not a re-run (rank 1, section 7).

| id | what the older trace said | head `c8e3eeeab` | tag |
|---|---|---|---|
| H1 | monster-missile D3: the row's own poison and fire on a MissA shot (Sand Maggot spit, Unraveler spit) missing | `monster_shot_stats` (`game/ai.cpp:3797-3846`): row poison added (`row_poison`), owner's dropped on a SrcDamage 0 row, enchant scaling by SrcDamage / 128; the comment cites a re-verifier oracle run with `goospit1` | closed, V read; V run per that comment (S, not re-run) |
| H2 | monster-missile D1, D2, C7 of the Act 1 doc: brackets, HitShift, can-block gate | `monster_shot_phys` (`ai.cpp:3778`): `(row + level bonus) << hitshift`; `unblockable = !(min > 0 && max > 0)` | closed, V read |
| H3 | monsterai2 D7 / Act 1 C1: monster base velocity 100 percent | `kMonsterVelocityPct = 75`; Part C rows covered by `walk_velocity.py` over every row (V run 122,646 x 2) | closed, V run |
| H4 | monster-stats D2: no regeneration | `monster_regen` at spawn (`monsters.cpp:303`), applied each frame to a hurt monster (`fight/strike.cpp:1031`); Part C rows DamageRegen 2 to 5 | closed, V read; V run for the summon formula (S) |
| H5 | monsterskill D1: Resurrect needs a corpse and a clear spot | `corpse_place()` (`game/ai/internal.hpp:118`): the corpse's spot open under mask 0x3c01 (`FUN_0064d910`) feeds `input.usable`; the Greater Mummy think reads it (`ai/act2.cpp:59`) | closed in rule, V read both sides; effect U |
| H6 | monsterskill Q: what a raise does | `ai.cpp:2473-2487`: full life, flags no experience and no drop, mode NU. Disassembly `FUN_005cc960`: stat 6 := stat 7 (`0x5cc981..0x5cc991`), flags `or 0xe`, and for a monster unit `or 0x4020000` then `FUN_00573780` (mode init) | equal, V read both sides (this card); delay, links and the line test U |
| H7 | Sand Maggot lay, hatch, burrow (MagottLay, MagottUp, MagottDown) | `ai.cpp:2397-2460`: ring step and direction table, eggs by `spawn_spot`, `calc1` larvae, `no_exp` | ported with game.exe addresses in the comments, V read (head); game side never differenced (U) |
| H8 | Mana Burn mod on a melee hit (the same stats 0x3e / 0x3f) | `ai.cpp:2999`, `rules::mana_burn_fine` (`uniques.cpp:346`), oracle `tools/emu/mana_burn.py` with `test_mana_burn --mana-burn-roll`, byte for byte | closed for the MOD, V run (S, fork tests); the El ROW is not wired (D1) |

## 4. Method and unit mix

1. **Class list (D):** section 2 (`mf2c_classes.py`, read only).
2. **Unit mix (I):** there is no Part C kill log (the bot has not played these levels; the Paladin plan holds `tal_rasha_tombs` back, `areamon-act2.md`), and no population run was allowed here. I weighted each list slot by Rarity x mean group size (duplicates twice) and each level by its `units_mean` (V run, 12 seeds, `areaxp.csv`): `python3 -I tools/emu/mf2c_mix.py levels.txt monstats.txt internal/levelplan/areaxp.csv`. It is a model of the room fill, not a replay of it; read the shares as the right order of size, not as counts.
3. Late Act 2 weight by id (I, percent of units over the ten levels): scarab4 17.7, mummy4 15.5, goatman4 12.1, vampire1 10.4, wraith4 10.3, wraith3 8.7, unraveler3 6.9, blunderbore2 6.9, brute4 2.4, zombie5 1.7, pantherwoman4 1.7, slinger4 1.7, skmage_ltng4 1.5, mummy3 1.0, sandraider3 0.9, sandmaggot3 0.7. Arcane Sanctuary alone is 520 units a clear (46.7 percent Hell Clan, 33.3 percent Specter, 20.0 percent Ghoul Lord in the model), the densest area of Normal.
4. Per family I used the stats, think and record traces named above and read the head; nothing was run. The disassembly reads of this card are `FUN_005a4f50` (`0x5a4f50`, jump table `0x5a5444`) and `FUN_005cc960`.

## 5. Per-family verdict rows

Columns: ids and weight (I); stats; think (what was run, at which d2d); skills and missiles; special mechanics; regeneration, speed, resists; verdict. MATCH means stats V run, think V run with 0 differences, and the head has the rule by V read (the Act 1 convention); the "think run at" is `f8aab0e8` where I say so, and rank 1 re-runs it at the head.

| # | family and weight | stats | think | skills, missiles | special mechanics | verdict |
|---|---|---|---|---|---|---|
| C1 | Zombie: zombie5 Plague Bearer (1.7 %; Dark Elder class) | V run | 3,000, pace corpus 649 before, 0 at head (V run, Act 1 night run); Vel 1 / Run 5, so the run pace matters | A1 / A2; El poison 50 % | hit or aware inside aip2 then runs | **MATCH** at head. Poison side part U (D5 of monsterhit) |
| C2 | Brute: brute4 Crusher (2.4 %) | V run | 3,000, 1,820 before, 0 at head (V run) | A1 / A2 | circles 4 in melee, runs with a pace | **MATCH** at head |
| C3 | Sand Raider: sandraider3 Invader (0.9 %; Fire Eye class) | V run | 1,500 / 0 differ (V run covmonai2, `f8aab0e8`); 133 cases in the head's corpus (S) | Fire Hit @3: the swing is the S1 damage and S1 fire at the skill's to-hit (head `ai.cpp:2955`, V read; no game side run) | walks to the nearest other monster below aip1 % life, overlay at aip5 thinks | **MATCH** rule; the Fire Hit hit chain is U (rank 6) |
| C4 | Mummy: mummy3 Embalmed, mummy4 Preserved Dead (16.5 %; the largest tomb family after scarabs) | V run | 1,500 / 0 differ (V run covmonai2); 36 corpus cases (S) | A1 / A2 | hit out of melee it walks in; El poison 10 % over 200 frames | **MATCH** rule. Poison U (rank 4) |
| C5 | Greater Mummy: unraveler3 Unraveler (6.9 %; Ancient Kaa class) | V run | 1,500 / 0 differ (V run covmonai2); 42 corpus cases (S) | MissA2 `mummy3` spit and UnHolyBolt (SQ, srvdofunc 85); records closed at head by V read (H1, H2), flight U | raises a low-undead corpse (aip2 %), heals a hurt one (Bestow), closes in with pace 50; raise outcome: life and flags equal by V read both sides (H6), delay and group links U; Resurrect2 reaches Mummies, Wraiths and Skeletons (low undead, not uniques) | **UNTESTED** (raise outcome, spit and bolt records never run on d2d's real code) |
| C6 | Skeleton Mage: skmage_ltng4 Horror Mage (1.5 %) | V run | **never run** (covmonai2 dead end 8: no hook set); the head's corpus holds 36 cases (S) | MissA1 `skmage4` (lightning, no physical, so unblockable, H2) | none; SkeletonRaise is a spawn skill the think does not cast (V read) | **UNTESTED** |
| C7 | Wraith: wraith3 Specter, wraith4 Apparition (19.0 %; every tomb, Arcane Sanctuary; also Act 1 Ghost and Wraith) | V run | 3,000: 1,500 old, pace corpus 0 at head (V run) | A1 | drifts up to 12 subtiles (`keep`); **El1 A1 mana 50 / 60 % drains mana: game.exe writes stats 0x3e / 0x3f, d2d drops it** (D1) | **DEVIATES** (D1, V read both sides, no run) |
| C8 | Goatman: goatman4 Hell Clan (12.1 %; Arcane Sanctuary) | V run | 3,000 / 0 differ at head (V run) | A1 only | none; El fire row has no damage (equal: both write nothing) | **MATCH** at head |
| C9 | Vampire: vampire1 Ghoul Lord (10.4 %; tombs and Arcane Sanctuary) | V run | 1,500: 11 differ, not isolated (7 casts where game.exe's slot is 0, 1 or 2 and d2d's 3; 4 idle vs none) (V run covmonai2, U cause); 126 corpus cases (S) | VampireFireball and Missile as missiles (`ai.cpp:2492`), Firewall and Meteor as plain SC casts (`ai.cpp:1708`); the four skill records never run | flees under 33 % life, casts every 11th think; El cold 60 % (25 frames) | **UNTESTED** (think residual, record of the four skills) |
| C10 | Pin Head: blunderbore2 Gorbelly (6.9 %) | V run | 1,500 / 0 differ (V run covmonai2); 24 corpus cases (S) | Smite @1 on A2 frames: A2 damage, stun `calc2` frames, knockback flag (head `ai.cpp:2948-2953`, V read of `FUN_005ce9f0`) | goes on after its first swing at aip1 % | **MATCH** rule; the Smite stun length and knockback on a player are U |
| C11 | Scarab: scarab4 Steel Weevil (17.7 %, the largest family; Beetleburst class) | V run | 1,500 / 0 differ (V run covmonai2; 32 double-counted rally effects were a harness label, fixed); 54 corpus cases (S) | Jab @4 (S1 damage + lightning side part 25 %, `ai.cpp:2955`, V read) | pack of 4 to 5 (SetBoss party, `objgroups.cpp:668`, V read), leader rally within 19 (aip5 %), charge at pace 100 | **MATCH** rule; the pack integration (rally reach, charge timing) is U (rank 5) |
| C12 | Panther Woman: pantherwoman4 Hell Cat (1.7 %; Canyon only; Vel 8 / Run 13) | V run | 1,500 / 0 differ (V run covmonai2); 30 corpus cases (S) | A1; fire side part has no damage | aip1 % runs in at pace 75, walks to the nearest kin past aip3, circles 3 | **MATCH** rule |
| C13 | Panther Javelin: slinger4 Hell Slinger (1.7 %; Canyon only) | V run | 1,500 / 0 differ (V run covmonai2); 30 corpus cases (S) | MissA1 `pantherjav4`; record closed by V read; flight U | backs off 16 under 8, throws at its second target | **MATCH** rule and record; flight U (L6) |
| C14 | Sand Maggot: sandmaggot3 Devourer (0.7 %; Canyon only) | V run | 1,500 / 0 differ (V run covmonai2); 42 corpus cases (S); the other think is unreachable (`stubs.md`) | MissA2 `goospit3` (poison is the attack, H1); MagottLay lays an egg (spawn maggotegg3), MagottUp, MagottDown | burrow under 25 % life, up to aip3 eggs; the eggs hatch larvae (`ai.cpp:2419`) | **UNTESTED** (lay, hatch and burrow ported from reading, never differenced) |
| C15 | Bosses and uniques of the area: The Summoner (Arcane), Ancient Kaa, Dark Elder, Fire Eye, champions and unique packs (weight not modelled; Levels `MonUMin 0 / MonUMax 2` in 65 to 73, 0 / 1 in 74) | V run (rows), mod inits V run 157,618 cases 0 differ after pr-mods (S matrix MA06) | Summoner think 3,000 / 0 differ (V run covmonai2); class thinks as above | Summoner: five SC skills (Glacial Spike, Frost Nova, Fire Ball, Vampire Firewall, Weaken); Kaa: Mana Burn, Extra Strong, Lightning Enchanted | runtime effects of mods (Mana Burn drain, Lightning Enchanted spark per hit) never compared; the Summoner fight belongs to `fidstatic` | **UNTESTED** at runtime (inits MATCH) |

Count: **9 MATCH** (C1, C2, C3, C4, C8, C10, C11, C12, C13), **1 DEVIATES** (C7), **5 UNTESTED** (C5, C6, C9, C14, C15). By expected unit weight (I): MATCH 61.6, DEVIATES 19.0, UNTESTED about 19.5 (C5 6.9, C9 10.4, C6 1.5, C14 0.7; C15 not weighted).

## 6. Layers that apply to every family (status for Part C)

Numbering follows section 5 of the Act 1 doc; L15 is new.

| id | layer | game.exe | d2d head | status for Part C |
|---|---|---|---|---|
| L1 | stats rows, level, life roll, exp | `FUN_00573cb0`, `FUN_006538a0` | `monster_stats` | V run, 0 differ (all 734 rows; R3 includes Levels 41 to 74) |
| L2 | wake radius, `aidel` | `FUN_005dd7f0` 35 subtiles, `FUN_005a73e0` | same | V run, 0 differ; no Part C row sets `aidist` (D) |
| L3 | think act and pace | `FUN_005b1740`, MonAI table | `rules/ai/thinks/*.hpp` | V run 0 differ for 12 of 14 families (8 at `f8aab0e8`, 4 at head); Vampire 11 of 1,500, Skeleton Mage never run |
| L4 | melee roll, to-hit, get-hit | `0057ec10`, `0057d9b0`, `0057cb00` | `combat.hpp` | V run 0 differ |
| L5 | monster missile record | `0064af20`, `005ad730` | H1, H2 | closed by V read; V run per the 213-launch table (S monster-missile) for Act 1 and 2 rows; Skeleton Mage, Vampire, Unraveler rows not in that table (U) |
| L6 | **missile flight, aim, collision** | `FUN_0064a930` family | `ai.hpp`, `fight/` | **U** (Horror Mage, Hell Slinger, Unraveler, Devourer, Ghoul Lord shots; Arcane Sanctuary holds 20 percent Vampires) |
| L7 | **attack and cast cadence**: action frame, mode length | `FUN_005a7c20`, `0062a710`, MonSeq | `npc_timing`, `monster_mode_rate` | mode rate (100,000) and get-hit length (110,836) V run 0 differ; action frame D; whole loop U (sequence rows: Smite, Jab, Fire Hit, Resurrect2 are MonSeq) |
| L8 | movement speed | stat 0x43 base 75 | C1 of the Act 1 doc | V run 122,646 x 2 |
| L9 | **path, door and crowd cases** | `FUN_005dec80`, `0x621360` | `ai.cpp` path | U (tombs are corridor maps; Arcane Sanctuary is a narrow platform maze) |
| L10 | hit recovery of a monster | `FUN_0057cb00` + GH mode | `rules::get_hit` | length V run; gate V run for players, monster as defender S |
| L11 | regeneration | stat 0x4a, `FUN_00580810` | H4 | V read; V run for pets (S); DamageRegen 2 to 5 here |
| L12 | **pack integration** | `FUN_00619790` near rooms, rally, corpse search | cell radius, `near_order` | U (scarab rally, Greater Mummy corpse reach `aip5` squared, 124 to 520 units a clear) |
| L13 | spawn population | room fill | generator | V run per room (S MA05); Levels 46, 65 to 72, 74 have rows; 73 none |
| L14 | status effects on monsters | freeze, chill, Static Field | merged | V run equal (S MA11); the put rule of curses differs in 54,685 of 100,000 sequences (not a bot tool); poison and stun not re-run; `coldeffect` -50 on every Part C row (D) |
| L15 | **El side parts of a swing** (new) | `FUN_005a4f50` jump table `0x5a5444` (fire, lightning, magic, cold, poison, life, mana, stamina, stun, burn) | `MonStats::elements`, only types fire / lightning / cold / poison / magic | **DEVIATES** for mana (D1); life, stamina, stun, random also dropped (-2) but no Part C row has them; poison and lightning rolls U (monsterhit D5) |

## 7. Deviations (d2d head vs game.exe) and the ranked top 10

Deviation list (rule on both sides; tag; differential):

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | El row of type `mana` (ElemTypes row 7) on a melee swing: `FUN_005a4f50` rolls the row's chance (`0x5a5223`, byte compare, a roll of `FUN_0045c390(..., 100)` when below 100), computes min / max at the monster's level (`FUN_006538a0`) and stores them in stats 0x3e / 0x3f (case at `0x5a53c7`, table entry `0x5a53c7`); the melee gate then adds the drain over stats 62 / 63 into the damage record (S mana_burn.py header: `FUN_0057b7d0`, `FUN_0057a8e0`, applied by `FUN_0057aa60`) | type -2 "not damage" at load (`gamedata_load.cpp:210`), `monster_blow` skips `element.type < 0` (`combat.cpp:1226`); only the Mana Burn MOD fills `mana_lo / mana_hi` (`ai.cpp:2999`) | V read both sides (this card); the unit of the stored value (points, as the table code pushes `edi` and `ebx` unshifted, against the mod's `<< 8`) U; effect size U | yes, partly built: `tools/emu/mana_burn.py` (fork tests `test_mana_burn --mana-burn`, game side is `FUN_0057dbf0` / `FUN_0057d4f0` on a monster attacker and a player with 60,000 mana). To extend: cases from the El rows of the wraith rows (chance, min, max at the monster level) instead of `lo hi seed`, run `FUN_005a4f50` mode A1 first. Oracle: the mana lost in 256ths. |
| D2 | Act 2 thinks at the head are the older ones moved (section 3) | same bodies | V read; replay at head not run | yes: `mon_ais.py` / `mai3_run.sh` (covmonai2) against the head's `rules::mon_think`, plus the pace generator `mon_ais_pace.py` for the AIs that set paces (Panther Woman, Scarab, Greater Mummy, Mummy) |
| D3 | Vampire think: 11 of 1,500 differ | `vampire()` (`act1.hpp:354`) | V run, cause U | yes: `mai3_ais.py Vampire`, then the residual list per case |
| D4 | Skeleton Mage think | `skeleton_mage()` (`act1.hpp:280`) | never run (U) | yes, to build: add the AI to the generator (covmonai2 dead end 8: "27 monstats rows no hook set") |
| D5 | Greater Mummy raise: game.exe `FUN_005cc960` (life := max, flags 0x4020000, `FUN_00573780`) and the usability gate `FUN_005fd470` mask 0x3c01 at the corpse | `ai.cpp:2473-2487`, `corpse_place()` | V read both sides equal; delay, links, who is raised U | yes, to build: run `FUN_005ccb10` / `FUN_005cc960` on a populated corpse, read stats and flags and the mode after `FUN_00573780`; oracle d2d's raise |
| D6 | missile flight, speed, collision, aim for `skmage4`, `pantherjav4`, `goospit3`, `mummy3`, UnHolyBolt, VampireFireball, firehead | `ai.hpp`, `fight/` missile step | U | to build (Act 1 doc item 3) |
| D7 | attack and cast frames, including MonSeq sequences (Smite, Jab, Fire Hit, seq_mummyres, MagottLay) | `npc_timing` + `monster_mode_rate` | rate and recovery V run; action frame D; loop U | to build (`mf1_frames.py` idea of the Act 1 doc, not built) |
| D8 | pack integration: room list reach for rally, corpse search, dying scan | cell radius | U | to build (Act 1 doc item 4) |
| D9 | El poison and lightning side-part roll (whole points inclusive in d2d, stat code in game.exe; poison length and per-frame rule) | `monster_blow` (`combat.cpp:1226-1234`) | U (monsterhit D5) | to build with D1's harness: Mummy 10 %, Unraveler 25 %, Zombie 50 % poison; Scarab 25 % lightning |
| D10 | unique runtime effects (Mana Burn drain, Lightning Enchanted spark) for Ancient Kaa and champion packs | mod bits and handlers in head | inits V run, effects U | to build (Act 1 doc item 9); the Mana Burn drain is V run (H8) |

Ranked by effect on late Act 2 kill rate, hero danger and the numbers a gate would carry (share from section 4, I). None has a fix branch.

| rank | item | why | closing step |
|---|---|---|---|
| 1 | **D2 re-run of the Act 2 think differentials at the head** (Mummy, Greater Mummy, Sand Raider, Scarab, Panther Woman and Javelin, Pin Head, Sand Maggot, Summoner) with fresh seeds and the pace generator | 8 families with 53 percent of the units rest on a run against a d2d from before the refactors (V read says the rules are unchanged); cheap: turns "S" into V run 0 | emulator, existing harness (`mon_ais.py`, `mai3_run.sh`, `mon_ais_pace.py`), 3,000 cases each; d2d side = head `rules::mon_think` |
| 2 | **D1 mana drain of the Wraith rows** | 19.0 percent of units, every tomb and all of Arcane Sanctuary; a Sorceress's mana is her only defence in Normal, so the gap is d2d EASIER and makes a mana-based sustain gate look better than it is | extend `mana_burn.py` (D1 above): game side = `FUN_005a4f50` then the melee gate for `wraith3` / `wraith4` at their levels; after the d2d fix (wire `El mana` into `mana_lo / mana_hi`-style drain) 0 mismatches expected; the unit (points against 256ths) is the first thing the run settles |
| 3 | **D3 and D6 Vampire think residual and the four skill records** | 10.4 percent of units (20 percent of Arcane Sanctuary), the biggest hit among tomb casters (fireball, meteor, firewall) | `mai3_ais.py Vampire` residual cases; `mon_missile.py` rows for vampirefireball, firehead and the meteor and firewall records |
| 4 | **D9 poison and lightning side-part rolls** | Mummy 16.5 percent, Unraveler 6.9, Zombie 1.7, Scarab 17.7: poison is the largest slow drain in Normal Act 2 for a hero without resist | `FUN_005a4f50` then the record builder `FUN_0057b7d0` for a poison row and a lightning row, 100,000 cases; oracle d2d `monster_blow` |
| 5 | **D8 pack integration** (scarab rally and charge, Greater Mummy corpse reach, Arcane Sanctuary 520 units) | scarab packs of 4 to 5 charge together; corpse reach decides how many raised mummies a fight has | `FUN_00619790` near-room list against `near_order` on populated rooms of Levels 66 and 74 (extend the mon-wake harness) |
| 6 | **D7 cadence of the sequence rows** (Smite, Jab, Fire Hit, seq_mummyres, MagottLay) | Pin Head Smite stuns a player; a one-frame error in a swing is 4 to 8 percent on the rate | `mf1_frames.py` idea of the Act 1 doc, now for MonSeq rows |
| 7 | **D6 missile flight and aim** | Horror Mage, Hell Slinger, Unraveler, Ghoul Lord shots; direction unknown | launch at fixed positions in a real room (mm_launch bring-up), frame by frame |
| 8 | **D5 Greater Mummy raise outcome** | raised mummies add kills and hits per clear; direction either way | `FUN_005ccb10` / `FUN_005cc960` on a corpse; mode and delay after `FUN_00573780` |
| 9 | **D4 Skeleton Mage think** (and Act 1's Skeleton Mage, same AI) | 1.5 percent of units, but the only Ancient Tunnels caster | add the AI to the generator, 3,000 cases |
| 10 | **D10 and the placement of Ancient Kaa, Dark Elder, Fire Eye** (and Duriel's Lair population) | Kaa carries Mana Burn (mod 25): the one mod that drains mana at x256 (H8 closed it as a mod); a population run says in which tomb they stand and whether the lair holds non-boss monsters | `ms_spawn.py` on levels 65, 66 to 72, 73 (the Part C row of `LIDS=...`), then the runtime effect differential |

## 8. Plainly: could a monster make the late Act 2 easier or harder than the original?

No Part C monster is known to be off at the think or the base rule in the head (V read plus the earlier V runs). What can differ (direction and size are guesses, I):

- **Easier on d2d:** the Specter and Apparition never drain mana (D1, V read both sides): a mana user in a tomb or in Arcane Sanctuary sustains better than in the original; size unknown until the unit is run, but the drain is a 50 to 60 percent chance per hit of 38 to 84 percent of the level's damage, so a tens-of-points effect per hit is plausible (U). Shooters (Horror Mage, Hell Slinger, Ghoul Lord fire) if d2d's shots miss more (L6, same aim comment as Act 1).
- **Harder on d2d, if anything:** scarab packs and mummies that rally or search with a cell radius larger than the original's room list (L12); a Greater Mummy that raises more often than the original's (corpse reach).
- **Either way:** L7 and L10 (frame loop and hit recovery) touch every family; the density of Arcane Sanctuary (520 units a clear) multiplies any per-monster error.
- **Overall (I):** a factor between 0.9 and 1.2 on hero damage taken and between 0.9 and 1.1 on clear time; the mana drain is the one term whose direction is known (easier), the rest is two-sided.

## 9. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/combat/hard.go:40`, `:63` (`hellCtx`, `manaBurnClose`) | the mana burn watch (back off, leave the game when the pool is empty) reads only the unique mod `AffixManaBurn` (mod 25). A plain Specter or Apparition row (El mana, D1) sets no affix, so on the original game.exe the bot would meet a mana drain it does not watch for; on d2d it never happens (D1). Ancient Kaa (mods 25 5 17) is covered | V read (bot) + D |
| B2 | `internal/combat/threat.go:163` `runnerAIs` | lists zombie, brute, bloodhawk, corruptrogue, corruptlancer, arach. Part C thinks that close on a retreating hero are missing: PantherWoman (pace 75 run, Vel 8 / Run 13), Scarab (command 1 charge at pace 100), Greater Mummy (approach at pace 50), Vampire (back-off pace 0 to 120). A step-back kite against them does not break contact | V read (bot) + V run (think, `f8aab0e8`) |
| B3 | `internal/data/monsters.go:98-112` `Shooter`, `linkMonsterShooters` | the old B1 of monsterskill (20 of 53 rows with blank `rangedtype` read as melee) is closed for Part C: `Shoots` is set from any missile slot or a skill that fires a missile, so Unraveler (MissA2 `mummy3`), Devourer (`goospit3`), Ghoul Lord (rangedtype 1) and Horror Mage count as shooters | V read |
| B4 | `internal/combat/threat.go:145-160` `ShooterPeak` | takes the largest of A1, A2, S1 and the El slots of the monstats row. For the Ghoul Lord and the Unraveler the real peak is a skill or missile record (vampirefireball, meteor, UnHolyBolt), not a column; the peak is probably an underestimate (record sizes not read: U) | V read (bot), I |
| B5 | `internal/combat/target.go:76` `killFirstNames` | contains "unraveler" (the Greater Mummy raiser): matches the rule that its raise adds undead mid fight (H6, D5). No other Part C raiser exists. The tomb slice is held back in the plan (`areamon-act2.md`), so none of B1 to B5 has fired live | V read |

## 10. PR candidates

**No PR candidate.** The rule needs a d2d deviation proven with the existing differential (mismatches before > 0, after the fix 0). D1 is read on both sides but the emulator was not allowed on this card, and the unit of the stored drain is open; D2 to D10 have no run at all. Nothing was written in the fork checkout.

## 11. Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

Lab binary only; it shows d2d's side. Each line says what to read and what d2d should show (the original's value comes from the differential, not the drill):

- **S1 mana drain (D1):** `debug goto 66`, `debug mana full`, `debug spawn wraith4 1 near`, `step 25` at a time, `dump stats` for the mana raw value after each landed hit: d2d should show NO loss from the Apparition (the deviation); then `debug spawn zombie1` with `unique mods 25` (Mana Burn mod) as the control: the mod must drain (H8).
- **S2 raise (D5, C5):** `debug goto 66`, `debug spawn unraveler3`, `debug spawn mummy4 3 near`, `debug kill` one mummy, `step 50` at a time, `monsters`: the corpse must stand up at full life, no experience (flag), a mode NU first; repeat with a wall behind the corpse (the spot test).
- **S3 scarab pack (C11, D8):** `debug goto 46`, `debug spawn scarab4 5`, hero 25 cells away, `step 25`, `monsters`: all five should charge together once one is within 19 and the roll `aip5` passes; log the frame of the first charge.
- **S4 Vampire casts (C9, D3):** `debug goto 74`, `debug spawn vampire1`, `step 25` at a time, `debug missiles`: count fireballs and firehead missiles per 100 steps; firewall and meteor appear as casts (`monsters` mode SC).
- **S5 Pin Head Smite (C10, D7):** `debug spawn blunderbore2` beside the hero, `step 5`, read the hero's stun ticks (`dump stats`) and the A2 frame count of the swing.
- **S6 poison rows (D9):** `debug spawn mummy4 1 near`, a hero with 0 poison resist, `step 25`, `dump stats` poison per tick and its length (200 frames in the row).
- **S7 Sand Maggot (C14):** `debug goto 46`, `debug spawn sandmaggot3`, `step 50` at a time, `monsters`: eggs and larvae counts, the burrow under 25 percent life (`debug mon set <id> life 20`).
- **S8 population (L13, D10):** `debug goto 73` then `monsters`: any non-boss unit in Duriel's Lair? `debug goto 74` and 65: compare the count and the class mix with section 2 (520 and 102 units a clear).
- **S9 regeneration (L11):** `debug spawn brute4`, `debug mon set <id> life 5`, `step 250`, `monsters`: life rises by about life x 2 / 4096 a frame (DamageRegen 2); a Scarab (5) rises 2.5 times as fast.

## 12. Matrix cell updates (proposed text; `fidelity-matrix.md` is not edited here)

- **MA01:** keep; add "Part C: the 16 late Act 2 Normal ids are in the R1 rows and the R3 populations (D, mf2c_classes.py)".
- **MA05:** add "Levels 46, 65 to 72, 74 have population rows (areaxp.csv, 12 seeds); Duriel's Lair 73 has none (U)".
- **MA06:** add "Ancient Kaa the Soulless (Mana Burn, Extra Strong, Lightning Enchanted), Dark Elder and Fire Eye classes: inits MATCH, runtime effects UNTESTED (act2-monster-fidelity-c-late-2026-12-05.md C15)".
- **MA08:** "AI types met in the late Act 2: 12 of 14 families V run 0 differ (Mummy, Greater Mummy, Sand Raider, Scarab, Panther Woman and Javelin, Pin Head, Sand Maggot at upstream f8aab0e8; Zombie, Brute, Wraith, Goatman at the fork head); Vampire 11 of 1,500 differ (cause U); Skeleton Mage never run; re-run at the head open (rank 1)".
- **MA09:** "melee roll V run 0 differ; the El side part of a swing: type mana (Specter, Apparition, Act 1 Ghost and Wraith) is dropped by d2d (V read both sides, DEVIATES); poison and lightning rolls U".
- **MA10:** "monster missile record closed at head (V read); Skeleton Mage, Vampire and Unraveler records not in the launch table; flight, aim and collision U".
- **MA12:** unchanged; add "Arcane Sanctuary 520 units a clear and the tomb corridors: path and crowd U".
- **MA13:** add "The Summoner think 3,000 / 0 differ (V run, f8aab0e8); his fight belongs to fidstatic".
- **New row proposal (MA14, El side parts):** "mana drain row dropped (DEVIATES, V read), stamina (Swarm, Mosquito), life, stun, random also dropped (-2); the Mana Burn mod is V run equal; owner: a differential extending mana_burn.py".
- `docs/coverage/ledger.tsv`: the monster.ai rows for Mummy .. SandMaggot are TESTED-0-DIFF at `f8aab0e8` (unchanged); add after rank 1 the head counts. Not edited here.

## 13. Dead ends and what stays U

- No emulator job could run (brief). Every "0 differ" count is from an earlier trace; the head replay (D2) is the cheapest way to turn S into V run.
- The unit mix is a data model (I), not a population run; the bot has no Part C kill log.
- Where The Summoner, Ancient Kaa, Dark Elder and Fire Eye stand is in DS1 presets, not in the tables (U).
- I did not read the game-side hit chain for Fire Hit, Jab and Smite on a player (only the head's port); `FUN_005cae40`, `FUN_005db2d0` and `FUN_005ce9f0` were not disassembled here.
- `FUN_005a4f50` was read for the jump table and the chance gate; the min / max computation (`FUN_006538a0` and the scaling at `0x5a5286..0x5a52d8`) was not traced, so the drain size of D1 is open.
- Canyon of the Magi's tomb entrances and Tal Rasha's Chamber have no population of their own (D); Valley of Snakes, Duriel (boss) and the Act 2 bosses outside this area belong to parts A, B and D and to `fidstatic`.

## 14. Reproduce

```
bash tools/emu/am_env.sh table levels   > levels.txt     # patched 1.14d tables (worker host / emulator image)
bash tools/emu/am_env.sh table monstats > monstats.txt
python3 -I tools/emu/mf2c_classes.py levels.txt monstats.txt            # class list, rows, per-level lists
python3 -I tools/emu/mf2c_mix.py levels.txt monstats.txt internal/levelplan/areaxp.csv   # unit mix (I)
bash tools/emu/am_env.sh table elemtypes                                # ElemTypes row order for D1
bash tools/emu/mai2_dis.sh 5a4f50 400                                   # FUN_005a4f50, jump table at 0x5a5444
bash tools/emu/mai2_dis.sh 5cc960                                       # FUN_005cc960 (the raise)
```

Fork reads: `git show c8e3eeeab:components/rules/ai/thinks/act2.hpp` (and `act1.hpp`), `components/game/ai.cpp`, `components/game/ai/act2.cpp`, `components/game/ai/internal.hpp`, `components/game/gamedata/gamedata_load.cpp`, `components/rules/combat/combat.cpp`, `tests/mon_ais_names.inc` and `tests/mon_ais_*_cases.inc` (case counts per AI index: PinHead 24, Mummy 36, PantherWoman 30, PantherJavelin 30, Scarab 54, SandRaider 133, GreaterMummy 42, SandMaggot 42, SkeletonMage 36, Vampire 126, Zombie 120, Brute 120).

Chart data: `docs/research/data/act2-c-fidelity-chart.json` (schema in its `schema` key: families x layers, cell value MATCH / DEVIATES / UNTESTED / NA, tag, count, note, kill-share weight, I).

## Shared-file lines for the merger

Generated from the card (title, result, boxes). No `backlog/merge-lines` file.
