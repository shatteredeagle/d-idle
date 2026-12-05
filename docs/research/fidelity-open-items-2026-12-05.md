# Fidelity open items, Acts 1 and 2: ranked deviations, bot findings, night plan

> status: research, 2026-12-05, card `act2matrix` (docs only: no game, no emulator job, no Go change). Integrates the Act 1 audit (`act1-monster-fidelity-2026-12-04.md`, with its night run) and the four Act 2 parts: `act2-monster-fidelity-a-desert-2026-12-05.md` (A), `-b-dungeons-` (B), `-c-late-` (C), `-d-bosses-` (D). Matrix rows: [fidelity-matrix.md](fidelity-matrix.md) (MA18 to MA24, ME07 are new). Chart data: [data/fidelity-chart-act1-2.json](data/fidelity-chart-act1-2.json), validated by `tools/research/check_fidelity_chart.py`.
> Tags: **V run** game.exe code run against d2d (count cited by the part), **V read** read on both sides, **S** secondary or an earlier trace, **I** inferred, **U** unverified. Target is classic 1.14d. Effect sizes are guesses (I) from the parts, not measurements.

## 1. Where the two acts stand

85 family rows: 35 MATCH, 6 DEVIATES, 44 UNTESTED (V run for the counts in the chart; the verdict rule is the Act 1 one: MATCH needs stats and think run and no family mechanic left unrun).

| group | families | MATCH | DEVIATES | UNTESTED | weight basis |
|---|---:|---:|---:|---:|---|
| Act 1 | 23 | 15 | 3 | 5 | kill share from 31 lab logs (V run) |
| Act 2 desert (A) | 16 | 4 | 1 | 11 | spawn model (I) |
| Act 2 dungeons (B) | 16 | 6 | 1 | 9 | spawn model (I) |
| Act 2 late levels (C) | 15 | 9 | 1 | 5 | spawn model (I) |
| Act 2 bosses, mods, merc (D) | 15 | 1 | 0 | 14 | none |
| total | 85 | 35 | 6 | 44 | not summable across groups |

The weights are normalised per group. Act 1 is a measured kill share, the Act 2 weights are model shares (I); the file says so in `weight_basis` and the validator checks each group on its own. Many rows repeat one monster behaviour in two parts (Zombie, Brute, Skeleton, Mummy, Scarab), so the 85 rows are not 85 distinct behaviours.

The six DEVIATES rows are five distinct deviations:

| # | deviation | rows | tag | state |
|---|---|---|---|---|
| 1 | Foul Crow Nest ends with mode 0 and flag 0x20000, d2d with `die` | Act 1 F6, desert D3 | V run 521 of 1,500 (old), 1,018 of 3,000 (head) | effect I; fix is a one-field change, flag meaning U |
| 2 | Fetish asks one more back-off than game.exe | Act 1 F16 | V run 14 of 3,000 at the head | about 0.5 percent of cases |
| 3 | Arach charge is a run, Spider Lay casts at no unit | Act 1 F17 | V run 923 of 3,000 at the head; fork branch before 923, after 101 | 101 residual unexplained, so not a PR |
| 4 | Black Locust stamina drain dropped (El type `stam`) | dungeons F9 | V read d2d, game side I | d2d easier on the Maggot Lair |
| 5 | Wraith, Specter, Apparition mana drain dropped (El type `mana`) | late C7 | V read both sides | d2d easier for mana users, 19.0 percent of late Act 2 units |

No part found a PR candidate: the rule is mismatches before above 0 and after the fix 0 with an existing differential, and only Arach ran a before and after. Deviations 4 and 5 and the El side part roll (item 1 below) are one harness family and the best next result.

## 2. Open items ranked by estimated effect

Effect is the share of kills or spawn weight a layer touches, times how much of a fight it carries (I). "Differential" is the emulator job that would close it; names are the files in `tools/emu` (ours, or the fork's tree where stated). A fork fix needs before above 0 and after 0, goes to the private fork remote the same day, and is never posted.

| rank | item (matrix row) | acts, families | effect (I) | closing step | who or what |
|---|---|---|---|---|---|
| 1 | El side part roll: poison, lightning, fire, cold rows, points against 256ths, chance, length (MA19) | A: 9 of 27 desert ids (K 27, S 36 percent); B: 18 of 24 rows, about 70 percent of dungeon weight; C: Mummy 16.5, Unraveler 6.9, Zombie 1.7, Scarab 17.7 percent; Act 1 rows | the largest unrun layer: the side part can equal the physical swing | emulator differential `mf2a_el.py` (to write from `monster_damage.py`): FUN_005a4f50 then the record builder FUN_0057b7d0 per El row, 100,000 cases, oracle d2d `monster_blow` through a `test_combat` entry | emulator job; fork fix candidate only if before above 0; bot card 1874 follows |
| 2 | Poison conversion for long El1 rows (MA20) | D: Radament, Kaa; C and B mummies, Zombie; Andariel static B2 | every Act 2 mummy and two bosses poison the hero; the Q14 arithmetic gives thousands of life points for long rows, which cannot be right (I) | same harness as rank 1 with the real Act 2 rows loaded: read stats 0x39 to 0x3b and the record | emulator job; first real fork-fix candidate of the Act 2 audit |
| 3 | Mana and stamina drain El types (MA18) | C: Wraith, Specter, Apparition (19.0 percent of late units, every tomb and Arcane Sanctuary); Act 1 Ghost and Wraith; B: Black Locusts (3.5 percent); A: Itchies | d2d EASIER for mana and stamina users: a mana sustain gate looks better than it is | extend `mana_burn.py` (fork tests `test_mana_burn --mana-burn`): FUN_005a4f50 mode A1 first, oracle mana lost in 256ths; stamina through the same runner with a player defender | emulator job, then fork branch `didle/monfid2b-locust` and a mana twin (one-field type mapping in `gamedata_load.cpp:210` plus a take in `combat.cpp:1226`) |
| 4 | Head replay of the Act 2 think differentials (MA08) | A 12 of 15 desert AIs, B 14 AIs plus Skeleton Mage, C 8 families (53 percent of late units), D every boss AI, Act 1 leftovers | turns "text identical, old run 0 differ" into V run at the head; cheap | `mon_ais.py` / `mf2b_gen.py` / `mon_ais_pace.py`, 3,000 cases each, seed 20261205, head `rules::mon_think`, count with `mf1_count.py` | emulator job, about 25 minutes; any count above 0 is a new finding |
| 5 | Vampire think residual (11 of 1,500) and Skeleton Mage never run (MA08) | C: Vampire 10.4 percent of late units (20 percent of Arcane Sanctuary); A1 F15, F18; B F3 8.4 percent | the largest caster hit in Catacombs 3 and the tombs | `mai3_ais.py Vampire` residual cases; add Skeleton Mage (address 5f96c0) to the replay | part of the rank 4 batch, plus a residual read |
| 6 | Action frame and fight loop, sequence skills (SQ one frame on the Andariel spray: 19 against 18, 215 of 226 windows) (MA09, MA22) | every melee family; Fallen alone 41.5 percent of Act 1 kills; Run 10 to 13 runners; Duriel, Fangskin, Beetleburst, Fire Eye, Radament, Coldworm sequences | a one frame error in a 12 frame swing is 8 percent of damage rate | `fids_modes_gen.py` plus `mode_rates.py` rates (expect 0 differ, rates only), then the sequence length oracle FUN_005a7c20 to 5539b0 to 5a8030; `mf1_frames.py` was never written | emulator job; fork fix only after a before and after |
| 7 | Monster missile flight, aim, collision, pot clouds (MA10) | Act 1 about 15 percent of kills; B shooters 38 percent of spawn weight; A slingers and pots; C Horror Mage, Hell Slinger, Unraveler, Vampire | direction unknown; the d2d aim comment (`ai.cpp:2202`) suggests it misses more, EASIER | `mm_launch` Blood Moor bring-up: launch from fixed spots in a real room, compare position per frame and hit frame | emulator job after a harness build (about 1.5 agent-days) |
| 8 | Pack integration: room list reach, rally, dying scan, corpse search (MA24) | Fallen 41.5 percent of Act 1 kills; Scarab, Panther, Greater Mummy; Arcane Sanctuary 520 units | decides how a pack arrives and how many raised mummies a fight has | FUN_00619790 near-room list against `near_order` on populated rooms (extend `mon-wake`, `near_rooms.py`) | emulator job after a harness build |
| 9 | Population and layout of Act 2 (MA04, MA05) | A lids 41 to 46 (lid 45 gave 1.1 units on 7 of 12 seeds), B 47 to 64, C 65 to 74; Duriel's Lair holds any non boss monster? | every area based number: areaxp rows, clear time, gate slices | `LIDS=45 bash tools/emu/am_batch.sh POP45.txt 1 12 3`, then `ms_spawn.py` per level and `ms_spawn_cmp.py`; layout oracle for ids 41 to 74 | emulator job (game side exists); d2d side through `test_room_*` |
| 10 | Boss mechanics of Act 2 (MA22, MA21, ME07) | D: Duriel Holy Freeze and stun (D6, D7), Summoner carried skills (D5), Bestow and raise (D11, D9), Cursed (D10), family mods scarab 20 and mummy 10 (D1, D2), merc boss damage (D13) | Duriel and the Summoner are the Act 2 gate bosses; D13 halves the merc on a boss row | `aura_list.py` with a monster owner, FUN_0057aae0 with a player, covmissiles2 recipe C4, hooked 59fa30 for the mods, `monster_damage.py` with the FUN_0057c060 stub removed | emulator jobs, D13 cheapest (0.5 agent-day) |
| 11 | Skill gates and effects with a corpse or line test (MA23) | Act 1 shaman Resurrect (7.7 percent of kills), Greater Mummy raise (11.2 percent of dungeon weight), Leaper start spot and knockback (24 percent of desert kills), Serpent Charge, maggot loop, Fire Hit, Jab, Smite | direction either way; the corpse reach decides pack length | `FUN_005fd470` with a real collision scene, `leap_land_wait.py` rig, FUN_005cc960 on a corpse | emulator jobs, each small |
| 12 | Unique and champion runtime effects | Act 1 D8, A D13, C D10 (Ancient Kaa Mana Burn), D D8 | rare kills, the dangerous ones | one unique per mod with a hooked missile harness (shared with rank 10 mods) | emulator job |
| 13 | Path, crowd and door mazes (MA12) | A flyers and Leapers; B door chains on Halls 1, Claw Viper Temple 1, Maggot Lair 1 | kill rate is bounded by reaching the monster | `walk_speed.py` family, FUN_005dec80; layout oracle for B | emulator job; bot side: stall watchdogs |
| 14 | Monster hit recovery gate (L10) | Act 1 item 7 | how often bolts flinch a pack | FUN_0057cb00 with a monster defender; length is V run (110,836 cases 0 differ), gate is S | emulator job |
| 15 | Blood Raven arrow damage, Countess firewall | Act 1 D10, items 10 | gate adjacent bosses | CountessFirewall cast records, Blood Raven weapon damage per launch | emulator job |
| 16 | Foul Crow Nest label, Arach residual 101, Fetish 14 | Act 1 and desert | under 1 percent, I | classify with `mai3_mm.py`; fix only when the residual is explained | fork branches `didle/monfid1-arach` and a nest one-fielder |

Not an open item: base stats, wake radius, think cadence, melee roll, to-hit, get-hit, velocity, mode rate and get-hit length are class wide and 0 differ in every Act 2 part (V run, counts in the chart).

## 3. Bot findings of the five audits and their cards

Act 1 B1 to B5, Act 2 A B1 to B4, B B1 to B6, C B1 to B5, D B1 to B6. A card marked CREATED was written by this card (To Do, in `backlog/tasks`, reserved ids 1871 to 1879).

| audit | finding | card | state |
|---|---|---|---|
| Act 1 B1 | `rangedtype` blank for 20 of 53 shooters, so they are kited as melee | 1732 monrange | Verify (Shooter() derives from the missile and skill rows; B B1 and C B3 confirm it is closed in the code) |
| Act 1 B2 | `StandOK 0` drops a standing Fallen | 1733 monstand | To Do |
| Act 1 B3 | kite and step back assume monsters that can be out-walked | 1734 monkite | To Do |
| Act 1 B4 | `areaXPPerKill` uses area level, not per class XP | 1735 monxp | To Do |
| Act 1 B5 | boss retreat rows and early kit values are against d2d only | 1736 monretreat | To Do |
| A B1 | `runnerAIs` lists Act 1 AIs only (Panther Woman, Leaper, Claw Viper, Scarab, Vulture missing) | 1872 act2threat (CREATED); overlaps 1734 | To Do |
| A B2 | no areaxp row for Valley of Snakes (lid 45) | 1873 act2xp (CREATED); formula is 1735 | To Do, waits for night step 3 |
| A B3 | damage model reads no El side part (9 of 27 desert ids) | 1874 elsidedmg (CREATED) | To Do, waits for MA18 and MA19 |
| A B4 | `ShooterPeak` reads A1MaxD in percent units, pot cloud missing | 1872 act2threat (CREATED) | To Do |
| B B1 | the Act 1 B1 is stale: `Shoots` is set from MissA and skill columns | 1732 monrange | closed in code, note only |
| B B2 | `killFirstNames` matches Hollow One and Guardian, not Radament | 1875 act2targets (CREATED) | To Do |
| B B3 | no code models a buried Sand Maggot | 1875 act2targets (CREATED) | To Do |
| B B4 | no code reads stamina drain from a monster hit; kite rules will meet it after the fork fix | 1874 elsidedmg (CREATED) | To Do |
| B B5 | areaxp rows missing for Harem 2 and Palace Cellar 1 to 3 (51 to 54) | 1873 act2xp (CREATED) | To Do |
| B B6 | quest drill deaths in Sewers, Palace Cellar, Maggot Lair 3 are with stand in heroes | none | note: not evidence of an off monster until the El layer and flight are compared; re-read after ranks 1 and 7 |
| C B1 | mana burn watch reads only the unique mod, not a plain Specter or Apparition | 1874 elsidedmg (CREATED) | To Do |
| C B2 | `runnerAIs` misses Panther Woman, Scarab, Greater Mummy, Vampire | 1872 act2threat (CREATED) | To Do |
| C B3 | blank `rangedtype` for Unraveler, Devourer, Ghoul Lord, Horror Mage | 1732 monrange | closed for Part C by V read |
| C B4 | `ShooterPeak` underestimates skill and missile records (Ghoul Lord, Unraveler) | 1872 act2threat (CREATED) | To Do |
| C B5 | `killFirstNames` has "unraveler"; tomb slice is held back | 1875 act2targets (CREATED) | note, no fire live yet |
| D B1 | Duriel life 4,757 (HP percent column) against the unit's 3,995 at `internal/boss/act2.go:101` | 1871 durielhp (CREATED, HIGH) | To Do, one line data fix with a test |
| D B2 | `ColdAura` step away fires below a life percent within 7 subtiles; the aura is on from the first think | 1876 durielaura (CREATED) | To Do, after 1871 (same file) |
| D B3 | merc gates count a living merc as one flat level; game.exe halves its damage on boss rows | 1877 mercboss (CREATED) | To Do, waits for D13 |
| D B4 | Radament's raised skeletons give no experience or drop | none | tuning note, both engines agree |
| D B5 | Coldworm and Fangskin immunities may not be detected (`AffixResists` rule differs) | 1878 bossimmune (CREATED) | To Do |
| D B6 | the Summoner is a caster with no melee yet may be treated as a melee target | 1879 summonercaster (CREATED) | To Do, may be stale since 1732 |

Conflicts to know: 1872 and 1732 both own `internal/combat/threat.go` (1732 is in Verify: land it first); 1871 and 1876 both own `internal/boss/act2.go` (1871 first); 1734 owns `fight.go` and the kite knobs, 1872 owns only the runner list and the peak. The cards say so in their text.

## 4. Night plan (23:00 to 07:00 EST, worker host, at most 2 jobs at once)

Rules of the window (`AGENTS.private.md`, docs/process/worker-capacity.md): check `TZ=America/New_York date` and `labrun <worker host> -- top -bn2 -d1` first; admission through `tools/capacity.sh --add 1` per job; everything as `labrun <worker host> -- nice -n 19 ...` started through `tools/agentrun.sh <agent> --ttl 3600 -- ...`; no game instance is needed; do not run beside another emulator job when load is above 60; reap before the report. Minutes are estimates (U).

**Daytime builds first** (no window needed, they are writes of Python or C++ in `tools/emu`): `mf2a_el.py` (rank 1, 2 and 3 share it: the El row runner with a monster attacker and a player defender, reading stats 0x39 to 0x3b, 0x3e / 0x3f and stamina, about 1 agent day), the D13 variant of `monster_damage.py` with the stub removed (0.5 day), and the sequence length oracle for rank 6 (1 day). Ranks 7, 8, 11 and 12 need harness builds of 1 to 2 agent days each and come later.

Existing tools only (nights 1 and 2):

| job | what | commands | minutes | closes |
|---|---|---|---:|---|
| N1 | head replay of all Act 2 and leftover Act 1 AIs | fresh cases: `python mon_ais.py Zombie,Brute,BloodHawk,FoulCrowNest,SandRaider,SandMaggot,MaggotEgg,ClawViper,SandLeaper,PantherWoman,PantherJavelin,Swarm,Scarab,Mummy,GreaterMummy,Vulture 3000 20261205 --dump WORK/desert` (PYTHONPATH the fork's `tools/emu` plus the upstream emulator's); `python3 -I tools/emu/mf2b_gen.py all 3000 20261205 WORK/act2` (adds Skeleton Mage and the dungeon AIs); Vampire and the pace AIs through `mon_ais_pace.py`; replay with the `mf1_replay.sh` recipe (test source edited as its header lists, link `librules.a`); count with `python3 -I tools/emu/mf1_count.py` in WORK | 25 (generation 10, compile 3, run under 1, counts 5) | rank 4, 5 |
| N2 | mode rate and hit length for the 31 dungeon ids and the 27 desert ids | `mode_rates.py` and `hit_len.py` with the case file restricted to the ids of `mf2a_classes.py` and `mf2b_classes.py` | 5 | MA09 per row |
| N3 | Act 2 populations | `LIDS=45 bash tools/emu/am_batch.sh POP45.txt 1 12 3` (game side, about 3 minutes), then `LIDS=73` and the tomb levels 65 to 72, 74 in one batch; dump rooms with `dungeon_rooms.py` if units stay near 1 | 15 | rank 9, card 1873 |
| N4 | spray rate differential, first half of the SQ question | `python3 tools/emu/fids_modes_gen.py > andy.cases` (567 cases); in the fork's `tools/emu`: `uv run python mode_rates.py game < andy.cases > andy.game`; `<fork build>/tests/test_mode_rates --mode-rates < andy.cases \| grep ' \| ' > andy.d2d`; `uv run python mode_rates.py compare andy.game andy.d2d` | 10 | rank 6 (expected 0 differ: the oracle compares rates, not the end tick, so a clean result does not explain the frame) |

Built harnesses (night 3 onward):

| job | what | commands | minutes | closes |
|---|---|---|---:|---|
| N5 | El row family: side part roll, poison conversion, mana and stamina drain | `python3 -I tools/emu/mh_rows.py monstats.txt monlvl.txt --el --only zombie5,sandraider2,clawviper2,clawviper3,swarm1,scarab1,scarab2,scarab4,mummy3,unraveler2` for the desert rows, the same for the dungeon, Wraith, Radament and Kaa rows; then `mf2a_el.py` per row, 100,000 cases; d2d side `test_combat --monster-damage` with side parts added; mana rows through `mana_burn.py` with `wraith3` and `wraith4`, stamina through the player defender runner on `swarm2` mode A1 | 40 | ranks 1, 2, 3 |
| N6 | sequence length of SQ on the Andariel spray, then Duriel and the other sequence skills | game.exe FUN_005a7c20 to 5539b0 to 5a8030 with the AndrialSpray sequence (18 rows), tick of the end event, against the fork's `set_mode` sequence branch (`ai.cpp` about 346) | 30 | rank 6 |
| N7 | merc boss damage (D13) | `monster_damage.py` / `merc_absorb.py` without the `{0x57c060: 0}` stub, defenders radament, summoner, duriel, andariel and a plain row | 10 | ME07, card 1877 |
| N8 | Summoner carried skills (D5) | covmissiles2 recipe C4: FUN_0059fa30 and FUN_0064b860 with a monster owner, skill ids 47, 55, 44 at level 5 and 6 | 15 | MA22 |

Recommended order, two slots:

| night | slot A | slot B | note |
|---|---|---|---|
| 1 | N1 (25), then N2 (5) | N3 (15), then N4 (10) | all existing tools; about 40 minutes of work each slot; write the counts into the parts' section 4 and the chart |
| 2 | N5 (40) | N7 (10), then N8 (15) | after the daytime builds; N5 first because ranks 1 to 3 are the largest and a before above 0 there is the first real fork fix |
| 3 | N6 (30) | fork fix branches for the N5 result, then re-run N5 for the after count (about 15 each) | a fix is kept only if after is 0; push to the private remote the same day |
| 4 onward | flight (rank 7), pack integration (rank 8), skill gates (rank 11) as their harnesses are built | unique runtime effects (rank 12) | one harness build per day |

After each night: update the family verdicts in `data/act2-*-fidelity-chart.json`, rerun `python3 -I tools/research/build_fidelity_chart.py` and the checker, and move the matching matrix rows. The ledger lines proposed by the parts (`docs/coverage/ledger.tsv`: head counts for the Act 2 AIs, monster.el side parts UNTESTED, FoulCrowNest TESTED-DEVIATION) are written at that point, not before: `rule-coverage.md` is generated from the ledger.

## 5. Dead ends and limits

- No emulator or game run is part of this card; every count is quoted from the parts and their sources.
- The combined chart repeats shared families in two parts; do not read 85 as a count of different behaviours.
- Act 2 weights are model shares (I) with no Act 2 kill logs behind them; when logs exist, replace them and keep the per group normalisation.
- The effect guesses (0.85 to 1.2 on damage taken for the desert, 0.9 to 1.2 for the late levels, 0.9 to 1.15 for Act 1) come from the parts and are not measurements.
