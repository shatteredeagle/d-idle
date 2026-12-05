# Act 2 monster fidelity, part A (outdoor desert): game.exe 1.14d vs d2d (card monfid2a, 2026-12-05)

> status: research, current (static audit). Owner request 2026-12-05: does d2d behave like game.exe 1.14d for every Act 2 monster family, so that no off-behaviour monster throws our numbers out of whack? This is part A of four: the outdoor desert levels (Levels.txt ids 41 to 46: the Lut Gholein surroundings, Rocky Waste, Dry Hills, Far Oasis, Lost City, Valley of Snakes, Canyon of the Magi). Docs only: no game, no Wine instance, no d2d slot, no Go change, nothing pushed or posted. No emulator job was run: the session ran in daytime (about noon EST), outside the 23:00 to 07:00 EST window; the exact night commands are in section 12 and in the handoff file. Method and layout follow `docs/research/act1-monster-fidelity-2026-12-04.md` (card monfid1, branch `agent/act1matrix`, not yet on main).

Tags: **V run** game.exe's own code run under the emulator against d2d's code (counts in the cited trace; nothing re-run here); **V read** read in the d2d source (file:line or file and symbol, fork head below) or, where stated, in a disassembly address quoted by a trace; **D** derived from the MPQ tables (`tools/emu/mf2a_classes.py`, `mh_rows.py`, `am_env.sh table`); **S** an existing trace or upstream proof of ours (named); **I** inferred; **U** unverified. A claim a PR or a gate could rest on needs V run; everything else here is a pointer.

d2d side: the fork checkout, branch `didle/navtruth-20261204`, head `c8e3eeeab` (private fork remote; the newest line the lab binary family builds from; `didle/monfid1-arach` sits one commit beyond it for Act 1 and is not Act 2 code). The older Act 2 traces compared upstream `f8aab0e82`; the 123 commits between them that touch `components/rules/monsters*`, `components/rules/ai` or `components/game/ai*` were scanned by subject: none names a desert AI think; the Leap landing wait (`9b322601f`), mode rates (`f8ec8bb9f`), stat init on the unit seed (`47b2c72bc`) and the missile record fixes do (section 3).

## 1. Answer in nine lines

1. **Class list (D):** 27 monster ids are named in the Normal `mon` columns of Levels 41 to 46 (28 with `foulcrow3` Black Raptor, which is a Hell column id and in Normal comes out of the Black Vulture Nest), plus 6 spawned ids (`maggotegg1/3`, `maggotbaby1/3`, the nest's raptors) and the two desert superuniques Beetleburst and Dark Elder (class match D, area I). They fall into 15 behaviour families (16 chart rows, section 4).
2. **The shared rule layers match and cover Act 2 (S, V run):** base stats incl. Act 2 populations 242,220 row cases and 85,213 Normal units (levels 2 to 74), 0 differ; wake and think cadence 141,088 and 55,268 cases, 0 differ; melee roll, to-hit, get-hit 100,000 / 100,000 / 100,672 cases, 0 differ; velocity 122,646 cases x 2 seeds, 0 mismatches; mode rate 100,000 and get-hit length 110,836 cases, 0 differ.
3. **Every desert AI think was run in game.exe (V run):** 15 AIs, 1,500 cases each (3,000 for Zombie, Brute, Blood Hawk), 0 differ against upstream `f8aab0e82` for 13 of them. At the fork head the night run of 2026-12-04 re-ran Zombie, Brute and Blood Hawk (0 differ) and found the Foul Crow Nest label difference. The other 12 were NOT replayed against the head (think body by I: no commit names them; CI corpus S). That replay is the first night step (section 12).
4. **Verdicts, 16 chart rows: 4 MATCH, 1 DEVIATES, 11 UNTESTED.** MATCH: Crusher, Panther women, Vultures, javelin Slingers. DEVIATES (small): the Black Vulture Nest end label. UNTESTED means a family-specific piece was never differenced: nine ids carry a melee elemental side part (poison, lightning, fire, stamina), six families carry a skill whose effect has no differential (leap, serpent charge, maggot lay and burrow, Fire Hit, Jab, Resurrect, pots).
5. **Open deviations (section 6):** one proven and small (nest label, D1); the rest are U by construction: the elemental side part roll (9 of 27 ids, D2), skill gates and effects (D3 to D5), flight (D6), action frame and fight loop (D7), pack scan reach (D8), Act 2 desert layout and population (D9).
6. **Population is the thinnest layer:** game.exe's own populations for lids 41 to 44 and 46 exist (12 seeds, 137 to 194 units per clear, S areamon-act2); no d2d per-room comparison exists for Act 2 (the Act 1 one covers 4 levels), the outdoor level generator is "0 verified of 102 ported" (matrix MA04), and Valley of Snakes (lid 45) made 1.1 units on 7 of 12 seeds in the game.exe run, cause U (D9).
7. **Which monsters could make Normal Act 2 easier or harder than the original (I, section 7):** the Leapers (24 percent of desert kills in the logs), Vultures (20), Slingers and pot throwers (16), Panther women (10) and Scarabs (10) carry the weight; each has a layer nobody compared (leap and flight, pots, run-in cadence, pack rally). A guess for hero damage taken: a factor between 0.85 and 1.2, wider than Act 1 because eleven families hold an unrun piece (I).
8. **No PR candidate** (section 9): no d2d deviation was proven with the existing differential in this card.
9. **Bot findings B1..B4** (described, not changed, section 8). **Glossary:** no missing term.

## 2. Class list (D)

`python3 -I tools/emu/mf2a_classes.py levels.txt monstats.txt` (the script of this card; levels 41 to 46 are called Desert 1 to 5 and Valley of the Kings in the patched table). Per level, the Normal `mon` ids (every level has `MonDen` 880, `NumMon` 3, wandering allowed; the table's `rangedspawn` is empty):

| lid | area | Normal ids | clear population (V run, S areamon-act2) |
|---|---|---|---|
| 40 | Lut Gholein | none (town: NPCs only, out of scope) | n/a |
| 41 | Rocky Waste | sandleaper1, pantherwoman1, scarab1, vulture1, slinger1 | 136.7 units |
| 42 | Dry Hills | sandleaper2, pantherwoman2, vulture2, slinger5 | 135.9 |
| 43 | Far Oasis | sandmaggot1, swarm1, scarab2, vulture2, crownest3 | 194.4 |
| 44 | Lost City | zombie5, sandraider2, sandleaper3, pantherwoman3, slinger6 | 152.0 |
| 45 | Valley of Snakes | clawviper2, clawviper3, mummy3, unraveler2 | no usable row (1.1 units on 7 of 12 seeds, U why) |
| 46 | Canyon of the Magi | brute4, sandmaggot3, slinger4, pantherwoman4, scarab4 | 171.3 |

Nightmare and Hell columns: the same ids per level except `foulcrow3` (Hell only, level 43) and `crownest3` (Normal and Nightmare only); Nightmare and Hell were not audited here (monster-stats-trace D1 NM / Hell level stays open and is not Normal).

Names and rows (D, from `monstats`; AI, level, Velocity / Run): zombie5 (Plague Bearer; Zombie, 17, 1/5); brute4 Crusher (Brute, 19, 5/5); crownest3 Black Vulture Nest (FoulCrowNest, 15, spawns foulcrow3 Black Raptor, BloodHawk, 16, 5/5); sandraider2 Marauder (SandRaider, 17, 5/5, Skill1 Fire Hit); sandmaggot1 Sand Maggot and sandmaggot3 Devourer (SandMaggot, 16 / 19, 4/4, MagottUp, MagottDown, MagottLay, MissA2 goospit1 / 3; spawn maggotegg1 / 3, which hatch maggotbaby1 / 3); clawviper2 Claw Viper and clawviper3 Salamander (ClawViper, 15 / 18, 4/10 and 5/12, SerpentCharge); sandleaper1 Sand Leaper, 2 Cave Leaper, 3 Tomb Creeper (SandLeaper, 14 / 15 / 17, 10/10, 8/8, 8/8, Leap); pantherwoman1..4 Huntress, Saber Cat, Night Tiger, Hell Cat (PantherWoman, 14 to 19, Vel 5 to 8, Run 10 to 13); swarm1 Itchies (Swarm, 16, 5/5, Swarm Move, 60 percent physical resist); scarab1 Dung Soldier, scarab2 Sand Warrior, scarab4 Steel Weevil (Scarab, 14 / 16 / 19, Jab); mummy3 Embalmed (Mummy, 18, 3/3, poison 70); unraveler2 Guardian (GreaterMummy, 18, 2/2, Resurrect2, Bestow, UnHolyBolt, MissA2 mummy2, minion skeleton3); vulture1 Carrion Bird, vulture2 Undead Scavenger (Vulture, 14 / 15, 4/4); slinger1 Slinger (pantherjav1), slinger4 Hell Slinger (pantherjav4), slinger5 Spear Cat (pantherpotorange), slinger6 Night Slinger (pantherpotgreen) (PantherJavelin, 14 / 19 / 15 / 17, 5/10). Resist columns (Normal): Marauder none, Claw Viper cold 20 / 40, Tomb Creeper magic 40, Itchies physical 60, Crusher magic 60, Plague Bearer, Salamander poison 50 or fire, Embalmed poison 70, Guardian poison 50, Black Raptor poison 60 (D; V run equal for the 123 rows the Act 1 and 2 populations hold, S monster-stats-trace Q7).

Superuniques (D, `superuniques.txt` class column): Beetleburst is a scarab2 row (Far Oasis is the only desert level that places scarab2: area I from that match), Dark Elder is a zombie5 row (Lost City: same reasoning, I). Bloodwitch, Radament, Fangskin, Fire Eye, Coldworm are in the caves and the sewers (parts B to D). No unique mod of these is compared at runtime (row F15 below).

Kill mix (D plus logs, I): `python3 -I tools/emu/mf2a_killmix.py monstats.txt LIST` over the 1,348 lab bot logs under the lab tree, 56 of which hold a desert-class kill (12,301 kills, 5,346 of desert classes). Act 2 data is thin and the logs mix difficulties and the clvl 11 to 25 slice runs: shares of desert kills: Leapers 24.2, Vultures 19.6, Slingers 15.8 (pot throwers 12.5), Panther women 9.9, Scarabs 9.8, Itchies 7.4, Plague Bearer: 6.8, Raptors 3.0, Marauder 2.1, Maggots 0.9, Claw Vipers 0.5, Guardian 0.2, Crusher and Embalmed 0. The second weight is a spawn model (I): per level the Normal ids weighted by `Rarity` x mean pack size, times the clear population above (Valley of Snakes left out): Scarabs 15.9, Panthers 15.0, Vultures 11.8, Leapers 10.8, Itchies 9.8, Slingers 7.4, Plague Bearer: 7.3, pot throwers 6.2, Crusher 6.0, Maggots 3.4, nests 3.3, Marauder 3.1. The two weights disagree for Scarabs and Crusher (the bot logs hold few Canyon visits), so I rank with both.

## 3. What the head already does, and what the old Act 2 traces said (reconciliation, V read)

| id | earlier statement | d2d head `c8e3eeeab` | tag |
|---|---|---|---|
| C1 | Act 1 doc C1, C2: base velocity 75 percent, paces of Zombie, Brute, Blood Hawk | shared with Act 1 (`kMonsterVelocityPct = 75`, `rules/ai/thinks/act1.hpp` paces); Zombie, Brute, Blood Hawk 0 of 3,000 differ at head (V run, night run) | closed, V run |
| C2 | monster-missile D1..D4: brackets, HitShift, element, can-block gate | `monster_shot_phys` / `monster_shot_stats` (`game/ai.cpp:3773-3840`): brackets, `<< hitshift`, row element, poison units (`ai.cpp:3816-3836`), unblockable when physical is 0 | closed, V read (0 of 120,000 on the local branch `local/missilediff-record`, S missilediff) |
| C3 | monsterskill D1: Leap needs a spot, Resurrect a corpse and a clear line, Serpent Charge a clear path | Leap start: the landing is the free spot nearest (`ai.cpp:1763-1830`), "none: the start fails"; Serpent Charge: `ctx.set_off(true, target, false, 0x14)` false means idle (`ai.cpp:1743`); Resurrect needs `corpse >= 0` (`ai.cpp:1748`) but no line test; `usable` is fed only for two AIs | partly closed, V read; the line test is open (D3) |
| C4 | Leaper landing wait (FUN_005da120) | `leap_wait` (`rules/monsters/leap_wait.hpp`), commit `9b322601f`; oracle `leap_land_wait.py` (game.exe's own code, d2d answers diffed) | closed, S (upstream oracle; not re-run) |
| C5 | Leaper knockback and get-hit (sk-zero-hit item 2) | knockback 10 subtiles for class 0x4e else 5; a Leaper thinks 15 frames on (45 stunned) instead of GH (`fight/strike.cpp:972-975`, `ai.cpp:2038`) | V read both sides; U for the play effect |
| C6 | monsterai2 C5: regeneration | `monster_regen` applied each frame (`fight/strike.cpp:1031`); rows 2 / 3 / 5 per 2048 life | closed, V read |
| C7 | sandmaggot lay, burrow heal, egg hatch | `ai.cpp:1749-1760` (Up / Down), `2398-2460` (Lay, Egg, Down heal), citing FUN_005cb170 / 005cb270 / 005cb300 / 005cb3c0 / 005cafa0 | ported from the decompile, V read; no run |
| C8 | gas pot sub-missile | `HitSubMissile1` handled in `fight/missiles.cpp:1396-1423` (rancidgascloud is the Night Slinger's `HitSubMissile1`, D) | V read; the cloud's damage record U |

Commits between `f8aab0e82` and the head that touch desert AIs by subject: none (the Act 2 think bodies in `rules/ai/thinks/act2.hpp` were moved there by the file split `22dcbc092`). Token check of the Leaper, Claw Viper and Panther think bodies (old header against `act2.hpp`): one aip index count differs in my crude diff (cause: my line window, not a rule), so the claim is I, and the replay (section 12 step 1) turns it into V run.

## 4. Per-family rows

Columns: ids and share (kills I, spawn model I); stats; think (AI, game.exe address, V run counts); skills and missiles; special mechanics; regeneration, velocity, resists; verdict. Stats for every row: V run, 0 differ (R3 includes Act 2 levels 41 to 74), shown once. Regeneration: `DamageRegen` 2 for most rows, 3 for Sand Warrior and Guardian, 5 for Steel Weevil (D), applied by `fight/strike.cpp:1031` (V read). Velocity: V run 122,646 x 2 seeds (all rows), head base 75 percent. "Old d2d" is upstream `f8aab0e82`.

| # | family | think | skills / missiles | special mechanics | verdict |
|---|---|---|---|---|---|
| D1 | Plague Bearer, row zombie5 ( Lost City; kills 6.8 / spawn 7.3; Dark Elder's row) | Zombie `5efe20`: 3,000 at head, 649 before, 0 after (V run) | A1, A2; melee poison side part (chance 50, 400 frames) | wakes inside aip2 (10) or when hit, then runs (Vel 1, Run 5) | **UNTESTED**: the side part roll (D2) |
| D2 | Crusher (brute4; Canyon; 0 / 6.0) | Brute `5efb80`: 3,000 at head, 1,820 before, 0 after (V run) | A1, A2 | runs with a pace (100 minus life percent, 0 to 60), circle 4 in melee | **MATCH** |
| D3 | Black Vulture Nest and Black Raptor (crownest3 and its foulcrow3; Far Oasis; 3.0 / 3.3) | BloodHawk `5f00e0` 0 of 3,000 at head (V run); FoulCrowNest `5f6650`: 1,018 of 3,000 at head (521 of 1,500 before), the act label only (V run) | Nest@1 lays raptors every aip1 frames while a spot is free, then ends | nest ends with mode 0 + flag 0x20000, d2d `die` (effect I: equal if the flag means no loot or exp) | **DEVIATES** (small, D1) |
| D4 | Marauder (sandraider2; Lost City; 2.1 / 3.1) | SandRaider `5f0700`: 1,500 0 differ (V run, old d2d); corpus 133 (S) | Fire Hit (Skill1, srvstfunc 42, FUN_005cae40: the S1 hit, S1 cold side part chance 100) | counts thinks, shows an overlay at aip5, state 0x5a / 0x5b on, walks to the nearest ally under aip1 percent life | **UNTESTED**: Fire Hit effect and S1 side part never run |
| D5 | Sand Maggot, Devourer, eggs, young (sandmaggot1 / 3 + maggotegg + maggotbaby; Far Oasis, Canyon; 0.9 / 3.4) | SandMaggot `5f1800` (search type 4), MaggotEgg `5f6530`: 1,500 each, 0 differ (V run, old d2d); corpus 42 (S) | MagottUp / Down / Lay, MissA2 goospit1 / 3 (record closed, C2) | burrow heals calc1 percent of life; lays an egg two subtiles toward the target; egg hatches into a young one and dies | **UNTESTED**: the lay, burrow and hatch loop, spit flight |
| D6 | Claw Viper, Salamander (clawviper2 / 3; Valley of Snakes; 0.5 / not modelled) | ClawViper `5f1b60`: 1,500 0 differ (V run, old d2d); corpus 66 (S) | SerpentCharge@1; A1 lightning (clawviper2) or fire (clawviper3) side part | charges inside aip2 at Run 10 / 12 with the state 0x5a / 0x5b; the cast is gated by a clear path in game.exe (mask 0xc01, monsterskill D1) | **UNTESTED**: charge gate and speed, side part |
| D7 | Leapers (sandleaper1..3; Rocky Waste, Dry Hills, Lost City; 24.2 / 10.8) | SandLeaper `5f20a0`: 1,500 0 differ (V run, old d2d); corpus 36 (S) | Leap@1..3 (srvstfunc 40 FUN_005d9d50, do 77 and 78, leapknockback record) | within 5 aip1 percent leaps, lands at twice the target's spot less its own on the free spot nearest; bounds about the target past 10 (pace 75); knockback of a leaper 10 vs 5; get-hit replaced by a 15-frame think | **UNTESTED**: only the landing wait is V run (S upstream) |
| D8 | Huntress, Saber Cat, Night Tiger, Hell Cat (pantherwoman1..4; 41 to 44, 46; 9.9 / 15.0) | PantherWoman `5f22b0`: 1,500 0 differ (V run, old d2d); corpus 30 (S) | none; no side part on any row | runs in at pace 75 (Run 10 to 13), walks to its nearest kin past aip3, circles 3 at 25 percent | **MATCH** (think head by I) |
| D9 | Itchies (swarm1; Far Oasis; 7.4 / 9.8) | Swarm `5f2460`: 1,500 0 differ (V run, old d2d); corpus 18 (S) | Swarm Move never cast by the think; A1 stamina drain side part (chance 40) | physical resist 60 | **UNTESTED**: the stamina drain |
| D10 | Dung Soldier, Sand Warrior, Steel Weevil (scarab1 / 2 / 4; 41, 43, 46; 9.8 / 15.9; Beetleburst's row) | Scarab `5f2540`: 1,500 0 differ after the double-count artifact was fixed (V run, old d2d); corpus 54 (S) | Jab (do 7, FUN_005db2d0: the S1 hit), A1 lightning side part (chance 20 to 25) | the pack leader within 19 sends the group charging (command 1, pace 100) | **UNTESTED**: Jab, side part, rally reach (D8) |
| D11 | Embalmed (mummy3; Valley of Snakes; 0 / not modelled) | Mummy `5f2850`: 1,500 0 differ (V run, old d2d); corpus 36 (S) | A1 poison side part (chance 10, 200 frames) | none; poison resist 70 | **UNTESTED**: side part |
| D12 | Guardian (unraveler2; Valley of Snakes; 0.2) | GreaterMummy `5f2b10`: 1,500 0 differ (V run, old d2d); corpus 42 (S) | Resurrect2, Bestow, UnHolyBolt (MissA2 mummy2, unholybolt2 record closed C2), A1 poison side part (chance 20, 1,100 frames); minion skeleton3 | raises a corpse (Skill1), heals a hurt one (Bestow), bolts the second target | **UNTESTED**: raise outcome and line test (D3), side part, flight |
| D13 | Carrion Bird, Undead Scavenger (vulture1 / 2; Rocky Waste, Dry Hills, Far Oasis; 19.6 / 11.8) | Vulture `5f3170`: 1,500 0 differ after the y-label artifact (719 cases) was fixed (V run, old d2d); corpus 72 (S) | none | flyer path and collision U (L9) | **MATCH** (think head by I) |
| D14a | Slinger, Hell Slinger (slinger1 / 4; Rocky Waste, Canyon; 3.3 / 7.4) | PantherJavelin `5e1080`: 1,500 0 differ (V run, old d2d); corpus 30 (S) | MissA1 pantherjav1 / 4: record V run before the fixes, closed at head (C2); Pierce 1, speed 20, range 80 | backs off 16 under 8, moves 4 about the target past aip6 minus 6, throws at aip2 | **MATCH** on rule and record; flight U (L6) |
| D14b | Spear Cat, Night Slinger (slinger5 / 6; Dry Hills, Lost City; 12.5 / 6.2) | PantherJavelin, same | MissA1 pantherpotorange (fire, client explosion), pantherpotgreen (poison, `HitSubMissile1` rancidgascloud) | pots arc to 96 subtiles, range 128 | **UNTESTED**: the cloud's own record and the pot flight |
| D15 | Beetleburst, Dark Elder, champions and uniques of the rows above (rare) | their class think | Lightning, Fire, Cold Enchanted, Extra Fast, Teleport, Multishot, Spectral Hit | inits V run (157,618 and 184,064 cases, 0 differ, S); runtime effects not compared | **UNTESTED** |

Count (16 rows): **4 MATCH** (D2, D8, D13, D14a), **1 DEVIATES** (D3), **11 UNTESTED**. MATCH means stats V run, think V run, no family-specific piece open; the think at the head is by I for D8, D13, D14a (replay pending). The shared layers L6, L7, L9, L12, L13 (section 5) are not in the verdict, as in the Act 1 doc, but D8 (Panther women, cadence of a Run 10 to 13 runner) and D13 depend on them most.

## 5. Layers that apply to every family (status)

| id | layer | game.exe | d2d head | status for Act 2 desert |
|---|---|---|---|---|
| L1 | stat rows, level, life roll, exp | `FUN_00573cb0`, `FUN_006538a0` | `monster_stats` | V run, 0 differ incl. Act 2 populations |
| L2 | wake radius, think cadence | `FUN_005dd7f0`, `FUN_005a73e0` | same | V run, 0 differ |
| L3 | think act, pace | the MonAI table (addresses in section 4) | `rules/ai/thinks/act2.hpp` | V run for all 15 (old d2d), head V run for 3, I for 12 |
| L4 | melee physical roll, to-hit, get-hit | `0057ec10`, `0057d9b0`, `0057cb00` | `combat.hpp` | V run, 0 differ |
| L4b | **elemental side part of a swing** (El1..3) | `FUN_005a4f50`, record builder, `FUN_0057b7d0` | one roll per matching row, whole points (`monsterhit` Q7, D5) | **U**: 9 of 27 desert ids carry one (D2); Act 1 had almost none |
| L5 | monster missile record | `0064af20`, `005ad730` | C2 | V run before, V read now |
| L6 | **missile flight, aim, collision** | `FUN_0064a930` family | `fight/missiles.cpp` | **U** (matrix MA10: 371 of 684 missile rows untested) |
| L7 | **action frame, fight loop** | `FUN_005a7c20`, `0062a710` | `npc_timing`, `anim_rate_pct` | mode rate and recovery V run (100,000 and 110,836, 0 differ); action frame D; loop **U** |
| L8 | movement speed incl. Run 8 to 13 | stat 0x43 base 75, `FUN_00623f50` | C1 | V run 122,646 x 2 seeds |
| L9 | **path finding, crowd, flyers, leaper collision, the 77 cap** | `FUN_005dec80`, `0x5deb60` | `ai.cpp` path | **U** (MA12; the live drill note "nav stuck for 5+ minutes inside the cave-like packs" of Far Oasis to Valley of Snakes is the bot's, docs/act2.md nav3) |
| L10 | hit recovery as the defender | `FUN_0057cb00`, GH length | `rules::get_hit` | length V run (kind 1 monster, 110,836 cases), gate S |
| L11 | regeneration | stat 0x4a, `FUN_005a6920` | C6 | V read |
| L12 | **pack integration**: room scan reach, rally, kin walk, ally walk | `FUN_00619790`, `FUN_005b0d00` | cell radius, `near_order`, `kin_near` (`game/ai/act2.cpp:26`) | **U**; Scarab rally, Panther kin walk, Marauder ally walk, Guardian heal all depend on it |
| L13 | **spawn population and layout** (Act 2 outdoor DRLG) | room fill | generator | game.exe side V run (12 seeds); **d2d side U** for lids 41 to 46; layout MA04 NONE; Lut Gholein tile mismatch noted by the riskmap |
| L14 | status effects on monsters | freeze, chill, Static Field | merged | V run equal (S MA11); poison, stun not re-run; the curse put rule differs |

## 6. Deviations and the top 10 ranked

Deviation list d2d vs game.exe at the head (rule on both sides; tag; does a differential exist or could one be built):

| id | game.exe | d2d head | tag | differential |
|---|---|---|---|---|
| D1 | Foul Crow Nest ends with mode 0 and flag 0x20000 (`FUN_005ddfc0(0,0,0)`) | `die` (`thinks/act1.hpp`) | V run 521 of 1,500 (old), 1,018 of 3,000 (head, pace corpus); effect I | yes: `mon_ais_pace.py FoulCrowNest` plus the head replay; the oracle is the act label and the effect list |
| D2 | El side part of a swing: `FUN_005a4f50` writes each El row of the mode as stats (poison times 10, length stat); the record builder rolls it; unit points or 256ths U | `rng.range(min, max)` whole points, inclusive, one roll per matching row with its chance | V read both; U effect (monsterhit D5) | could be built: run `FUN_005a4f50` and the record builder for each of the 9 desert rows (list from `mh_rows.py --el`), 100,000 cases of the physical plus side roll, compare with d2d's `monster_blow` through a `test_combat` entry like `--monster-damage` (`monster_damage.py` is the template: it already runs `FUN_0057b420` / `FUN_0057c1e0`) |
| D3 | Resurrect and Resurrect2 usable only with a corpse target and a clear line (`FUN_005fd470` branch `0x5fd4b9..0x5fd4f5`, mask 0x3c01) | corpse test only, no line test; `usable` fed for two AIs | V read both (monsterskill D1); effect U | could be built: the `mon_shaman_corpse.py` harness (upstream) with a real collision scene; oracle act and seed after |
| D4 | Leap needs a free landing spot at the usable gate (`0x5fd6e9`) and again at the start (`FUN_005d9d50`); Serpent Charge a clear path (`0x5fd5fd..0x5fd668`) | landing found at the start (`ai.cpp:1763`), charge `set_off` result decides (`ai.cpp:1743`); the gate itself is not asked by the think | V read both; U whether the roll sequence differs | could be built: `FUN_005fd470` per scene with the `leap_land_wait.py` rig (it already runs `FUN_005da120`); oracle = skill chosen and seed after |
| D5 | Leaper knockback: record flag 8 set by `FUN_005a54f0` for class 0x4e, 10 subtiles; get-hit replaced by a 15-frame think (45 if stunned) | same numbers in `fight/strike.cpp:972-975` and `ai.cpp:2038` (read), reach comment "2 vs 1" in sk-zero-hit | V read both; U effect | could be built from `FUN_0057cee0` with a Leaper defender (extend `hit_len.py`, kind 1) |
| D6 | **L6** flight of pantherjav (Pierce 1), pots, goospit, mummy2, unholybolt2 | `fight/missiles.cpp` | U | to build (Act 1 item 3 harness `mm_launch` bring-up reused) |
| D7 | **L7** action frame inside a mode and the fight loop of Run 10 to 13 runners | `npc_timing` | U (rate and recovery V run) | to build (Act 1 item 2: `mf1_frames.py`, never written) |
| D8 | **L12** room scan reach for Scarab rally, kin walk, ally walk, Guardian heal | cell radius | U | to build (extend `near_rooms.py` over populated desert rooms) |
| D9 | **L13** the populated rooms and counts of lids 41 to 46 | `objgroups.cpp` generator on the outdoor level generator | game side V run, d2d side U; lid 45 anomaly U | partly exists: `ms_spawn.py` (game side, our areamon run) and `tools/emu/ms_spawn_cmp.py`, the upstream `spawn_density` per-room test (Act 1, 20 seeds x 4 levels): extend to lids 41 to 46 |
| D10 | pot clouds: `rancidgascloud` as `HitSubMissile1` of `pantherpotgreen`, own record and lifetime | `fight/missiles.cpp:1396-1423` | V read; U record | to build with D6 |
| D11 | Maggot loop (up, down heal, lay, hatch) | `ai.cpp:1749-1760, 2398-2460` | V read | to build: run `FUN_005cb170`, `005cb270`, `005cb300`, `005cb3c0`, `005cafa0` on a populated egg scene (as `ai_spawner_lay.py` does for `FUN_005fb410`) |
| D12 | Fire Hit and Jab hits (`FUN_005cae40`, `FUN_005db2d0`) the S1 damage and S1 side part | `ai.cpp:3852` | V read | to build with D2 (same record builder) |
| D13 | unique and champion runtime effects | handlers in the head | U | to build (Act 1 item 9) |

Ranked by effect on Act 2 kill rate, hero danger and the gate numbers. Weights: share of kills (K, logs) and spawn model (S); both I. Each has a closing step. None has a fork fix branch (no differential was run).

| rank | item | weight | closing step |
|---|---|---|---|
| 1 | **Head replay of the 15 desert AIs** (turns "head by I" into V run for 12 families) | all 16 rows | emulator, existing harness: fresh `mon_ais.py` cases for the 15 AIs, 3,000 each, replayed through the head's own `rules::mon_think` (recipe of `mf1_replay.sh`); oracle: act, pace, effects, seed after. Cheap (about 10 minutes of compile and run) |
| 2 | **L4b El side part** (D2, D12) | 9 of 27 ids: K 27, S 36 percent | emulator: new `mf2a_el.py` from `monster_damage.py`: `FUN_005a4f50` then the record builder for each row, 100,000 cases; d2d `test_combat` entry; a fork fix only if before > 0 and after 0 |
| 3 | **L13 population of lids 41 to 46 and the lid 45 anomaly** (D9) | every area-based number (areaxp rows, clear time, Paladin slices) | emulator: re-run `ms_spawn.py` for lid 45 on 12 seeds (is the 1.1 a hook failure or a real preset?), then the per-room generator compare; d2d side through `test_room_*` / `objgroups` |
| 4 | **L7 cadence for the fast runners** (Panthers Run 10 to 13, Leapers 8 to 10, Claw Vipers 10 / 12) | K 36, S 26 | emulator: `mf1_frames.py` as in the Act 1 item 2 (action frame, mode length, next think per class and mode); oracle `npc_timing` and `anim_rate_pct` |
| 5 | **Leaper mechanics** (D4, D5): start spot, knockback, GH replaced by a think | K 24, S 11 | emulator: `FUN_005d9d50` and `FUN_005fd470` on a Rocky Waste scene (`leap_land_wait.py` rig), `FUN_0057cee0` with a Leaper defender |
| 6 | **L12 pack integration** (D8): Scarab rally, Panther kin walk, Marauder ally walk | K 22, S 34 | emulator: `FUN_00619790` and `FUN_005b0d00` on populated rooms vs `near_order` / `kin_near` |
| 7 | **L6 flight and the pot clouds** (D6, D10) | slingers K 16, S 14 | emulator: launch from fixed spots in a real room, compare position per frame and hit frame; the rancidgascloud record |
| 8 | **Maggot loop** (D11) | K 1, S 3 (Far Oasis and Canyon egg fields stall the bot, docs/act2.md T1 and nav3) | emulator: the five maggot functions on an egg scene |
| 9 | **Claw Viper charge gate and speed, Guardian raise, Marauder Fire Hit** (D3, D4, D12) | K 3, S 3, high danger per kill in Valley of Snakes | emulator: as D3 and D4 |
| 10 | **Unique and champion runtime** (D13) and status effects (poison, stun) on desert rows | rare kills, the dangerous ones (Beetleburst's pack, Dark Elder's raise) | emulator: one unique per mod, Act 1 item 9; poison and stun differential of `monster_foe_poison.py` family |

## 7. Plainly: could a monster make Normal Act 2 desert easier or harder than the original?

No desert monster is known to be off at the rule level (stats, wake, melee roll, velocity are V run equal; every desert think was run in game.exe and equal against the older d2d). What remains is how the rules play out, and the direction is not known for any family (I):

- **Harder on d2d, if anything:** the nest label D1 changes nothing for play unless 0x20000 grants loot; the El side part (D2) differs by at most one point per hit and a different poison length if the unit differs (poison and stat drain would matter for Plague Bearer, Embalmed and Guardian at Normal clvl 20); a pack scan reaching farther than the room list (D8) makes Scarab packs charge sooner.
- **Easier on d2d, if anything:** missile flight (D6): the Act 1 doc's quarter-turn aim comment applies to javelins and pots too; Leaper leap or knockback differences (D5) could make d2d Leapers less sticky.
- **Either way:** L7 cadence and L13 population: a Run 10 to 13 runner reaches the hero in a different frame count, and a different pack count per room moves every XP per hour figure derived from `areaxp.csv`.
- **Overall (I):** a factor between 0.85 and 1.2 on hero damage taken and 0.9 to 1.15 on clear time; the weights are the Leapers, Vultures, Slingers, Panthers and Scarabs (together about 80 percent of the logged desert kills).

## 8. Bot findings (described, NOT changed)

| id | where | finding | tag |
|---|---|---|---|
| B1 | `internal/combat/threat.go:162-164` `runnerAIs`, `fight.go:772` step back, `RunnerGuard` | the runner list holds only Act 1 AIs (zombie, brute, bloodhawk, corruptrogue, corruptlancer, arach). The desert runners are missing: PantherWoman (Run 10 to 13 with pace 75), SandLeaper (leaps and bounds), ClawViper (charge at Run 10 / 12), Scarab (charging pack), Vulture (not flagged flying in the table). `Runs` therefore returns false for them, so the step back and the walk away rules treat them as outwalkable | V read (our code) + D |
| B2 | `internal/levelplan/areaxp.csv` and `internal/bot/recoveryxp.go:53-55` `areaXPPerKill` | Valley of Snakes (lid 45) has no areaxp row (game.exe run gave no usable population); the fallback is 10 x monster level, 0.45 to 1.15 of real means (monster-stats-trace B1). The Claw Viper Temple route and the Amulet of the Viper quest cross it | S + D |
| B3 | `internal/resource/sim.go`, `internal/combat/safety.go` (monsterhit B5) | the incoming damage model reads no El side part: poison from Plague Bearer, Embalmed, Guardian (chance 10 to 50, 200 to 1,100 frames), lightning from Claw Viper and Scarabs, fire from Salamander, stamina drain from Itchies. 9 of 27 desert ids, about a quarter to a third of the kills | S (carried) |
| B4 | pot throwers: `ShooterPeak` (`internal/combat/threat.go:148`) | Spear Cat and Night Slinger are shooters now (`Shooter()` covers any missile row, so monsterskill B1 is closed), but `ShooterPeak` reads the `A1MaxD` column in percent units (monsterskill B2) and the poison cloud sub-missile is not in the peak; the Night Slinger's pot is unblockable (no physical part) | V read + D |

## 9. PR candidates

**No PR candidate.** A candidate needs mismatches before > 0 and after the fix 0 with the existing differential, and this card ran no emulator job (daytime). The one proven deviation (D1, nest label) was proven in Act 1 work and its game-side flag meaning is U; it is not proposed.

## 10. Drill recipe for the fork verbs (docs/forkdbg.md, docs/d2d-fork.md, docs/forkcheats.md); NOT run

Lab binary only; it shows d2d's side. Each line says what to read and what d2d should show:

- **S1 Leaper (D4, D5):** `debug goto 41`, `debug spawn sandleaper1`, `step` 5 at a time, `monsters`: the leap from within 5 lands at the mirror point of the hero's spot on a free subtile; hit it with a knockback source and read the slide length (10 for a Leaper); the get-hit mode should not appear (15-frame think).
- **S2 Panther cadence (D7, rank 4):** `debug spawn pantherwoman2` 20 cells off, `step 1`, `monsters` per tick: cells per second while running in (Run 11, pace 75 percent of the 75 percent base) and ticks between the A1 start and its hit.
- **S3 El side part (D2):** `debug spawn zombie5` next to a hero with known poison resist, `step` per swing, read the poison length and the damage per frame; repeat with `scarab2` (lightning) and `swarm1` (stamina).
- **S4 Maggot loop (D11):** `debug goto 43`, `debug spawn sandmaggot1`, `step 200`: it must bury at under 25 percent life with the second target within 7, heal while buried, lay an egg two subtiles toward the target; read the egg count and the hatch time.
- **S5 Claw Viper charge (D4):** `debug goto 45`, `debug spawn clawviper2`: place a pillar between; game.exe's gate (path mask 0xc01) would stop the charge, d2d's `set_off` may still start it.
- **S6 Pots (D6, D10):** `debug spawn slinger6` at 8 cells, `step 200`, `missiles`: count pots launched, clouds created and their lifetime; compare with the record (poison 28.1 / 84.4 / 159.4 per second by difficulty, monster-missile-trace).
- **S7 Guardian (D3):** `debug spawn unraveler2` with a corpse behind a wall within 24 subtiles: game.exe (U) refuses, d2d raises it.
- **S8 population (D9):** `debug goto 45` five times with fresh seeds, `monsters` count on arrival: game.exe gave 1.1 units on 7 of 12 seeds; d2d should show a normal pack count if its generator differs.

## 11. Matrix cell updates (proposed text; `fidelity-matrix.md` is not edited here)

- **MA01:** keep; add "R3 includes the 27 Act 2 desert ids (D, `mf2a_classes.py`)".
- **MA04:** add "Act 2 desert outdoor layouts (lids 41 to 46) not compared; Lut Gholein tile mismatch; lid 45 yields 1.1 units on 7 of 12 game.exe seeds (U why)".
- **MA05:** "spawn density per room compared for 4 Act 1 levels only; Act 2 desert populations exist on the game.exe side (areamon-act2) and have no d2d comparison (L13, act2-monster-fidelity-a-desert D9)".
- **MA08:** "Act 2 desert AIs: all 15 run in game.exe (V run, covmonai2, 1,500 each, 0 differ for 13, FoulCrowNest label open), at the fork head replayed for Zombie, Brute, Blood Hawk only; 12 desert AIs UNTESTED at head until the replay (act2-monster-fidelity-a-desert section 12)".
- **MA09:** "melee roll V run 0 differ; Act 2 elemental side parts (9 of 27 desert ids) and the action frame UNTESTED (L4b, L7)".
- **MA10:** "pantherjav, pantherpot, goospit, mummy2, unholybolt2 records closed at head (V read); flight, pot clouds UNTESTED".
- **MA12:** "velocity V run for Run 8 to 13 rows (all rows, 122,646 x 2); flyer, leaper and crowd path UNTESTED".
- **MA13:** unchanged; add "Beetleburst and Dark Elder runtime mods UNTESTED".
- `docs/coverage/ledger.tsv`: Zombie, Brute, BloodHawk rows TESTED-0-DIFF at head (Act 1 night run); the 12 Act 2 desert AIs stay TESTED-0-DIFF on upstream `f8aab0e82`; FoulCrowNest TESTED-DEVIATION; add a row "monster.el Act 2 desert side parts: UNTESTED" after D2 is built. Not edited here.

## 12. Night run commands (NOT run: daytime), and the integrator's list

Window 23:00 to 07:00 EST, one emulator job at a time, worker host, `labrun <worker host> -- nice -n 19 ...`, `tools/capacity.sh` admission, `TZ=America/New_York date` first. Start every process with `tools/agentrun.sh monfid2a --ttl 3600 -- ...`.

1. **Head replay (rank 1).** In the fork worktree for the head (src checkout of `didle/navtruth-20261204`), with `PYTHONPATH` = the fork's `tools/emu` plus the upstream emulator's: `python mon_ais.py Zombie,Brute,BloodHawk,FoulCrowNest,SandRaider,SandMaggot,MaggotEgg,ClawViper,SandLeaper,PantherWoman,PantherJavelin,Swarm,Scarab,Mummy,GreaterMummy,Vulture 3000 20261205 --dump WORK/desert` (fresh seed 20261205; the harness labels of covmonai2 apply: `mai3_fix.py` rally rule, `keep` y zeroed only for Wraith and Skeleton Archer, scene skill ids made distinct). Then the replay of `mf1_replay.sh` steps 2 and 3 with the generated `mon_ais_cases.inc` in place of the Act 1 corpora; count with `mf1_count.py` adapted to the `desert` directory. Expected: every AI 0 but FoulCrowNest (label) and the harness artifacts of covmonai2 dead ends 1, 2, 7. Closing: write the counts into section 4 and the chart.
2. **Lid 45 population (rank 3).** `LIDS=45 bash tools/emu/am_batch.sh POP45.txt 1 12 3` (game side, about 3 minutes), then read the first lines of the unit table; if units stay near 1, dump the room list (`dungeon_rooms.py`) for lid 45 to see whether the rooms are populated at all.
3. **El side part (rank 2).** Write `tools/emu/mf2a_el.py` from `monster_damage.py` (per row: `FUN_005a4f50` for the mode, then the roll of the record builder for El1; cases: the nine rows from `python3 -I tools/emu/mh_rows.py monstats.txt monlvl.txt --el --only zombie5,sandraider2,clawviper2,clawviper3,swarm1,scarab1,scarab2,scarab4,mummy3,unraveler2`); d2d side `test_combat --monster-damage` with side parts added.

The same three steps are in `monfid2a/HANDOFF.md` of the lab tree for the next session.

## 13. Dead ends

- The old Act 2 traces (covmonai2) compared upstream `f8aab0e82`; the head's CI corpus counts (133, 66, 42 ...) are the upstream corpus replay, not a fresh run: S only.
- `act2drill*` logs are Duriel drills, not desert; the 56 logs with desert kills come from the Sorceress and Paladin slice sweeps and the seed-twin runs; their difficulty is not split (kill lines carry no difficulty), so shares are I.
- I did not disassemble anything in this card (no emulator window): every game address is quoted from a named trace; the head's comments cite addresses I could not re-check here.
- The table's Hell-only `foulcrow3` and `crownest3` Normal-and-Nightmare rows needed care: the nest is the Normal source of raptors.
- Levels 47 and up (sewers, tombs, palace, Arcane Sanctuary, Halls, Maggot Lair, Claw Viper Temple) belong to parts B to D.

## 14. Reproduce

```
bash tools/emu/am_env.sh table levels   > levels.txt     # worker host / emulator image (read only)
bash tools/emu/am_env.sh table monstats > monstats.txt
bash tools/emu/am_env.sh table monlvl   > monlvl.txt
python3 -I tools/emu/mf2a_classes.py levels.txt monstats.txt          # section 2
python3 -I tools/emu/mf2a_killmix.py monstats.txt LIST.lst            # LIST.lst = bot log paths, one per line
python3 -I tools/emu/mh_rows.py monstats.txt monlvl.txt --diff 0 --def 100 --clvl 20 --only zombie5,brute4,...
python3 -I tools/emu/mf2a_chart.py > docs/research/data/act2-a-fidelity-chart.json
```
