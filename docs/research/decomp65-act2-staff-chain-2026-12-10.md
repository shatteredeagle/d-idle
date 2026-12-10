# decomp65: the Tainted Sun and the Horadric Staff fetch legs (Fangskin, Maggot Lair, the three chests), game.exe vs d2d vs bot (2026-12-10)

> status: current, 2026-12-10 (card decomp65, Sonnet; docs and `tools/emu/d65_*` only: no game, no Go change, no fork change, nothing pushed or posted). Continues the Act 2 road series after [decomp60](decomp60-summoner-skills-2026-12-10.md) and [decomp64](decomp64-duriel-gate-2026-12-10.md) (the Summoner and the Duriel gate); inputs: [act2-monster-fidelity-a/c/d](act2-monster-fidelity-d-bosses-2026-12-05.md), upstream `docs/research/re/quests-act2.md`. Data: `data/decomp65-*`.

Tags: **V run** game.exe's own code run under the emulator (the upstream tools/emu checkout of decomp52..64, scripts `tools/emu/d65_*`, local, 10 to 15 s each, no game); **V read** disassembly or upstream's read of it; **S** shown by an existing proof; **D** MPQ tables; **I** inferred; **U** unverified. d2d side = upstream main as built in the shared act1refresh scratch build (`32caac44`); the fork head and the shipped line were NOT run (U for them). Oracles start at the real entry `FUN_005dead0(game, unit, mode, skill, x, y)` (the call every think makes, per decomp58c / decomp60), on a unit made by `FUN_00555230`, then the event runner `FUN_005414d0` frame by frame; nothing is written to the unit.

## 0. Answer

1. **The brief's premise is wrong in one place: Fangskin has no poison.** His class `clawviper3` ("Salamander", AI ClawViper) has an El1 of **fire** (pct 100, A1 mode), and the sibling `clawviper2` lightning. Only `clawviper4` (not in this chain) and the Maggot Larva carry poison. There is no overlay-poison trap for Fangskin (D, section 1 Q1).
2. **Claw Viper melee side parts: game.exe equals d2d in 10 of 10 cases** from the real entry: fire 6..10 / 18..21 / 45..53 (Fangskin's class, Normal / Nightmare / Hell at the harness levels 18 / 36 / 67), lightning 0..12 / 1..37 / 3..91, plus Maggot Larva poison. The overlay does not stack (second A1 start writes the same stats) and is gone after the mode ends (V run, both sides).
3. **Maggot Larva poison: game.exe equals d2d in 4 of 4 (NM, Hell, two rows)** and the chance is 5 percent: the stats appear in 16 of 300 starts (5.3 percent). It is **zero in Normal** (blank table cells; none written in 600 Normal starts). Value NM 40 per frame in 256ths for 100 frames (about 15.6 life), Hell 110 for 100 (about 43) at zero resist (stats V run; life arithmetic I).
4. **Sand Maggot / Devourer spit (MissA2 `goospit1` / `goospit3`): game.exe equals d2d in 6 of 6** through the real entry (mode A2, one missile on frame 2): physical 2..6 / 20..24 / 44..48 (goospit1), 4..8 / 22..26 / 46..50 (goospit3), poison 8 / 26 / 50 and 12 / 30 / 54 per frame in 256ths, length 200 and 400, missile level 1 / 4 / 8 (= Sk lvl 1 plus 0 / 3 / 7). d2d's real `monster_shot_stats` gives the same 6 lines (V run both sides).
5. **Superunique Fangskin's class and Coldworm's class stats equal d2d: 150 of 150** (clawviper3 and maggotqueen1 as superunique, 25 seeds x 3 difficulties each, the existing `boss_level.py` harness, level, life, defence, experience, to-hit, damage). The Queen has no A1 and no A2 damage: nothing attacks in melee (V run: 0 stats, 0 missiles from mode A2).
6. **The chests and the altar give their quest items with no quest-word bit of their own** (V read upstream, S): word 10 (Horadric Staff) bit 0 is the staff in the orifice, bits 4 / 5 / 6 / 10 are "shown to Cain"; word 11 (Tainted Sun) bit 1 is set by the altar, bit 0 only when a town NPC says a thanks line. The bot's item-proxy design for the three fetch legs is therefore the only way to see them without talking (section 3).
7. **No PR candidate.** Not run: SerpentCharge (sequence skill, U as in decomp60), the egg hatch and the Queen's lay (U), Fangskin's Lightning Enchanted bolts (U), the chest and altar `OperateFn` (read upstream, not re-run here).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | What are the melee side parts of the chain's monsters? | MonStats: `clawviper2` El1 `ltng` 5..120, `clawviper3` El1 `fire` 50..91 (NM / Hell 60..70), both A1, 100 percent, no duration. `maggotbaby1..` El1 `pois`, A1, **blank in Normal**, 5 percent in NM / Hell, 15 / 15, length 50. `sandmaggot1/3`, `maggotegg`, `maggotqueen1`: no El. Fangskin's own skills: Skill1 `SerpentCharge` (`seq_serpentcharge`, lvl 1), aip1 / aip2 Normal 50 / 8, no ranged attack | [rows](data/decomp56-el-rows.txt), `monstats.txt` | D |
| Q2 | What stats does the real entry write for those rows? | clawviper3 (class level 18 / 36 / 67 in this harness): fire 0x30 / 0x31 = 6 / 10, 18 / 21, 45 / 53; clawviper2: lightning 0x32 / 0x33 = 0 / 12, 1 / 37, 3 / 91; maggotbaby1 and 3 poison 0x39 / 0x3a / 0x3b = 40 / 40 / 100 (NM), 110 / 110 / 100 (Hell) when the 5 percent roll passes. Physical 0x15 / 0x16 untouched by the overlay | [game](data/decomp65-el-game.txt), `d65_el_game.py`, `d65_chance.py` | V run |
| Q3 | Does it stack, does it end? | Second A1 start through `FUN_005dead0` writes the same numbers; after 40 frames the unit is in NU and the El stats are 0 again (all 7 rows, 3 difficulties) | [game](data/decomp65-el-game.txt) | V run |
| Q4 | d2d on the same rows? | `monster_stats` at the same levels, via the existing decomp56 probe: clawviper3 6..10 / 18..21 / 45..53, clawviper2 0..12 / 1..37 / 3..91, maggotbaby 4 / 11 points (x 10 a frame = 40 / 110) with length 50 (x 2 = 100) | [d2d](data/decomp65-el-d2d.txt) (rows of `d56_el_d2d`) | V run |
| Q5 | The spit: what does `FUN_005dead0(A2)` make? | One missile (`FUN_0059fa30`, frame 2): id 70 `goospit1` / 72 `goospit3`, level 1 / 4 / 8, physical and poison as in section 0 item 4, length 200 / 400. The owner's A2 stats are 0 / 0, so the missile row carries everything | [game](data/decomp65-spit-game.txt), `d65_spit_game.py` | V run |
| Q6 | d2d on the spit? | Real `monster_shot_stats` and `monster_shot_phys` through `test_monster_missile --monster-missile` (cases: row, level 1 / 4 / 8, owner 0): `2 6 P 8 8 200`, `20 24 P 26 26 200`, `44 48 P 50 50 200`, `4 8 P 12 12 400`, `22 26 P 30 30 400`, `46 50 P 54 54 400` = the game's numbers | [d2d](data/decomp65-spit-d2d.txt) | V run |
| Q7 | Fangskin and Coldworm as superuniques: spawn stats? | The `boss_level.py` harness (real `FUN_00573cb0`, `FUN_005a2120`, `FUN_005a4f50`) on class 75 (clawviper3) and 284 (maggotqueen1) as kind `s`, 25 seeds x 3 difficulties each, against d2d's `make_boss`: 150 of 150 equal. Game values: clawviper3 level 21 / 49 / 80, defence 90 / 810 / 1,887, experience 965 / 25,255 / 201,615, damage 7..12 / 24..32 / 54..72; queen level 14 / 49 / 84, no damage. Life varies with the seed (252 to 276 Normal) | [cases](data/decomp65-boss-cases.tsv), [game](data/decomp65-boss-game.txt) | V run. The mapping of these classes to superunique row 12 / 15 is I (the harness takes the class, not the SuperUniques row, so the row's own mods are not in it) |
| Q8 | What does the quest side do when the player takes the items? | Upstream's read of `a2q2.cpp` / `a2q3.cpp` (quests-act2.md): chests 355 / 356 / 354 (OperateFn 40 / 41 / 39): once each, the part for each player who wants it (shaft identified; Cube only when none carried), act chest class forced magic, rand(5) + 5 gold piles; **no quest bit is written by the chest**. The Tainted Sun altar (object 149, InitFn 20, OperateFn 24 `FUN_0059a7e0`): refused when the player has bit 0 / 1 and quest 10 done or an amulet / staff; else once: sun back, state 4, the operator's bits 1 and 13 (14 off), a Viper Amulet `vip` for each player without one, staff or quest 10 done, chest roll, gold, a 10 tick timer to log 3. **No kill is required**; Fangskin is a guard only. Bit 0 comes only when a thanks line (362 to 372) is heard with bit 1 set; the chain then opens the Arcane Sanctuary. The Staff assembled in the Cube also opens it (`FUN_0059e5c0` -> `FUN_0059b660`) | upstream `quests-act2.md` lines 132-232; `rules::TaintedSunQuest`, `HoradricStaffQuest` (`quests.hpp:1179`) | V read (upstream), live-checked there 2026-10-11 (S); not re-run here |
| Q9 | Which words does the bot's reader map? | `internal/saves/progress.go:51-52`: word 10 `horadric_staff`, word 11 `tainted_sun`; these equal upstream's quest ids (record 9 / word 10, record 10 / word 11) | | S (word 10 also V live per progress.go comment) |

## 2. Deviation list (d2d vs game.exe)

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Claw Viper and Maggot Larva El1: none found (10 of 10, 4 of 4 equal). The chance is rolled at the mode start in game.exe, at the hit in d2d (decomp56 D-item 4, same rate: 5.3 percent measured) | V run, I for the draw timing | exists (this run) |
| D2 | Spit: none found (6 of 6) | V run | exists |
| D3 | Fangskin / Coldworm spawn stats: none found (150 of 150) | V run | exists (`boss_level.py`) |
| D4 | Egg hatch and Queen lay: d2d puts the larvae on the nearest free spots, game.exe on rings 1 to 4 (act2-fidelity D12, read) | V read, not run | build: run `FUN_005cb170`, `005cb270`, `005cb300`, `005cb3c0`, `005cafa0` and `005b23c0` on an egg scene (as `ai_spawner_lay.py` does for `FUN_005fb410`); oracle d2d `ai.cpp:2397-2460` |
| D5 | SerpentCharge frames and path gate (mask 0xc01), Lightning Enchanted bolts on Fangskin (`5a37d0`, `5a29a0`, `5a2ba0`) | U | build: the frame oracle for a sequence skill (decomp60 section 2.3 found `FUN_005dead0` refuses mode byte 0x10 or above: the think's own byte for a sequence skill must be read first, `FUN_005f85c0` / the ClawViper think `5f1b60`) |
| D6 | The Queen's spit: mode A2 makes no missile on a bare Queen (no A2 row); her think `5f9cf0` picks MagottUp / Down / Lay; whether she ever spits is open | U | build: run `5f9cf0` first, then the skill it picks |

No D is a proven deviation, so there is no fix and no before / after count.

## 3. Bot findings (described, not changed)

- **B1** `internal/quest/act2.go:197-201` (`Act2Proxy`): the shaft and Viper proxies read true only while `msf` / `vip` / `hst` are in the pack. Once the staff is placed in the orifice it leaves the pack (I: the orifice takes it; not re-checked here), so the legacy quest-layer handler would walk to the chest and altar again in a later game. The task layer already covers this (`internal/task/act2.go:131-138`, `staffMade`), so this matters only if the old runner is still used (`internal/quest/act2_env.go:59`).
- **B2** `internal/saves/progress.go:51` (word 11) with `Done = bit 0 or bit 15`: after the altar the word is bit 1 (reward due) plus 13, not done; bit 0 follows only when the player hears a thanks line from a town NPC (Q8). A reader that waits for Done on word 11 stalls until any NPC talk, while the amulet is already in the pack. The task layer does not wait (item proxy).
- **B3** `data/questboard/act2.json:334` ("softAfter tainted_sun is a guess"): S, not a guess. The Arcane Sanctuary opens from the Tainted Sun's done (chain) or from the Staff being made in the Cube; the guard stands aside on quest 11 done or quest 10 done. So the Sanctuary has two openers; `softAfter` is correct but not required.
- **B4** `internal/quest/act2.go:144` makes the kill of Fangskin a handler step with the note "guards the altar". The altar needs no kill (Q8). For a Sorceress or Paladin at the floor `act2plan` quotes (clvl 18 / 20) the kill is an optional risk; the questspec `killed(fangskin)|has_item(vip)` (`data/questspec/act2.json:529`) is the right shape. (I: skipping is only possible if the pack of Claw Vipers lets the walk through, F2 in docs/act2.md says it blocked `GoToUnit`.)
- **B5** `internal/quest/act2.go:136-141` tags "V super unique 12, clawviper3": the class V run above does not identify the superunique row (Q7), so the row number stays S/I. Fangskin's damage type is fire (Salamander), not poison; Coldworm's cold immunity (B5 of act2-fidelity-d) is unchanged.

## 4. Drill recipe (docs/forkdbg.md verbs, lab binary; not run)

1. **Altar word (U -> V live).** `debug goto 61`, `debug spawn clawviper3` far from the altar, walk to object 149; read the quest block with the quest verb before and after: expect word 11 bits 2, 4 (dark, in the temple) before, 1 and 13 after the altar, amulet `vip` in the pack, and no word change from the chest legs. Talk to any town NPC: bit 0 appears.
2. **Chest words.** `debug goto 64` / `60`, open objects 356 / 354: expect no word 10 bit; talk to Cain with the part: bits 3, 5 / 6 (see Q8).
3. **Fangskin melee.** `debug spawn clawviper3`, let it swing at a throwaway with 0 fire resist: expect fire hits in the 6..10 (Normal) band at the harness level; check the lightning bolts (Lightning Enchanted) only on the superunique, not the spawn.
4. **Larva poison.** `debug spawn maggotbaby1` in Nightmare: about 1 swing in 20 poisons (15 life over 4 s).
5. **Spit.** `debug spawn sandmaggot1`, stand in range, read a hit: physical 2..6 plus poison 6 life over 8 s at Normal level 1 missile (200 frames at 8 / 256).

## 5. Matrix cells proposed (act2-monster-fidelity, rows R3, R6, D5, D6, D9)

- R3 Fangskin: El1 fire (not poison), class stats and the 150-case superunique run: **MATCH (V run)**; still UNTESTED: SerpentCharge frames, Lightning Enchanted bolts.
- R6 Coldworm: class stats 150 of 150 **MATCH**; spit D5 below; still UNTESTED: mod 23 poison hit, rings, QueenDeath.
- D5 Sand Maggot / Devourer: spit **MATCH 6 of 6 (V run both sides)**; larva poison **MATCH 4 of 4**; still UNTESTED: lay, burrow heal, hatch (D4 above).
- D6 Claw Viper: A1 side part **MATCH 6 of 6**; charge gate and speed still UNTESTED (D5 above).
- D9 (any quest-chain row): the chests and altar write no word bit (V read upstream).

## 6. Not run, and what a verifier must re-run (no PR candidate)

No PR candidate exists, so no independent verification is requested. If a later card turns D4, D5 or D6 into a PR, the verifier must start each oracle at the think's real entry (`FUN_005f85c0`-style: for the Claw Viper `5f1b60`, for the Maggot `5f1800`, for the Queen `5f9cf0`), include the calls the think makes before the start, and use the same harness scripts (`tools/emu/d65_*.py`, `d60_run.sh`, `d56_el_d2d`, `test_monster_missile --monster-missile`). Harness caveat: the bare spawn takes the classic MonStats level (Nightmare 36, Hell 67, decomp64's "classic columns"), not the expansion `Level(N)` (46 / 77 for clawviper3); the rule equality holds at the same level on both sides, the level choice itself is decomp64's and the `boss_level.py` area case's.

## 7. Method

`tools/emu/d65_el_game.py OUT` (A1 through `FUN_005dead0(mode 4)`, twice, then 40 event frames, per row and difficulty, 15 s); `d65_chance.py OUT 300` (poison appearance rate over 300 spawn spots, 25 s); `d65_spit_game.py OUT 5` (mode A2, event runner 59 frames, hook on `FUN_0059fa30`, the missile read back with `FUN_00625480`); run with `tools/emu/d60_run.sh SCRIPT OUT_ABSOLUTE_PATH [args]`. The d2d side: `/tmp/d56-out/d56_el_d2d` (built by `d56_build.sh`), `tests/test_monster_missile --monster-missile` of the act1refresh build, `test_boss_level --boss-level` of the same build with `boss_level.py compare`. Cases for the last: `data/decomp65-boss-cases.tsv` (the tab-separated `id class row difficulty kind mods seed`).

## 8. Report lines for the merge (generated from the card; nothing to add by hand)

Glossary: "Super unique row index (SuperUniques.txt hcIdx)" is used for Fangskin's 12 and has no GLOSSARY entry (proposal only).
