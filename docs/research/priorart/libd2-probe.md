# libd2 drlg and monpop as an oracle for Act 2 population (card libd2probe)

> status: research, 2026-12-17, card TASK-2085 (docs only: no game, no Go, nothing built or run). Follow-up of `engine-knowledge-2026-12-05.md` row 5. Tags: **V** I read the cited lines of the local clone, **UNVERIFIED** not run or not checked against game.exe or d2d by us, **J** my judgment. No game bytes and no libd2 code are copied here; only names, addresses and paraphrase. Licence: GitHub API says NOASSERTION, the LICENSE file says MIT (jaenster) (V, engine-knowledge section 1).

## 0. Result

1. libd2 has no package called monpop. The monster population lives in `packages/drlg/src/drlg/monpop.zig` (1,179 lines) inside the drlg package (V). The drlg package generates levels and objects; monpop sits on top of it and is re-exported as `drlg.monpop` (`src/lib.zig:23`, V).
2. **Layout (MA04): plausible oracle, UNVERIFIED by us.** libd2 states cell-exact collision for every level of all five acts against engine dumps (README, `docs/VERIFICATION.md`), per-cell only for Nightmare and 5 seeds plus 2 blind holdouts, and a per-level CRC over 200 seeds in all three difficulties. That covers lids 41 to 74. Its claim, not ours (UNVERIFIED).
3. **Population counts and positions (MA05): not an oracle today.** The port documents five residuals, and its own harness for positions is report-only and checked one level of Act 1 (V). Roster (which monster types a level gets) is the only part that is close to usable, and only for the first monster-bearing level of a seed.
4. Nothing was run: no Zig toolchain on this box (V, `which zig` empty), so every statement is from reading.

## 1. Files read

Clone `~/d2d-lab/priorart/libd2` at 00004e6 (V, `git log`): `README.md`, `docs/VERIFICATION.md`, `packages/drlg/README.md`, `packages/drlg/src/drlg/monpop.zig` (header, tables, `populateMonsterTypes`, `buildAllRegions`, `rollRandomMonsterType`, `checkSpawnDensity`, `spawnRoomMonsters`, `SpawnColl`, `findRandomPosition` head), `packages/drlg/src/monpop_verify.zig`, `packages/drlg/src/lib.zig` (grep), `packages/game/src/world.zig` (grep of the callers), `packages/drlg/src/golden/monpop_seed1_act1_maze.json` (keys and level list). Our side: `docs/research/fidelity-matrix.md` rows MA04 and MA05, `docs/research/act2-monster-fidelity-a-desert-2026-12-05.md` (D9, L13), `docs/research/act2-monster-fidelity-2026-12-04.md` (L9), `docs/research/fidelity-cards.md`.

## 2. What each package computes

**drlg** (V, `packages/drlg/README.md`): a seed and a difficulty give rooms, tiles, collision, roads, level adjacency and placed objects and monster presets for each level of acts 1 to 5. Entry points `generateActFull` (one generation covers a whole act), a C ABI (`src/capi.zig`) and a render JSON (README of the repo, rooms, presets, adjacents, collision grid). Inputs: act, seed (u32), difficulty. Outputs: per-room rects and collision cells. The preset monsters here are DS1 placed units, not the random population.

**monpop** (V, `monpop.zig:1-57`): the server side random population, three seed streams:
- region seed `{gameSeedLow, 0x29A}` runs once over all levels (`AllocMonsterRegion` 0x5479c0): `populateMonsterTypes` (0x5475e0, line 483) picks up to NumMon (cap 13) distinct class ids from `mon[]` (Normal) or `nmon[]` (Nightmare, Hell) with removal, re-roll of the first pick on `rangedspawn` levels (up to 20), keeps isSpawn rows with their Rarity.
- game seed `pGameSeed`, advanced in place once per density slot in `spawnRoomMonsters` (0x54ec90, line 670): slot count is `(y_size/3) * (x_size/3)`, gate `seed mod 100000 <= MonDen` (density clamped to 10000), then a type roll off the room seed (`rollRandomMonsterType` 0x5bde80, weighted by Rarity, optional spawn replacement), `checkSpawnDensity` (0x5be020: unique pack against MonUMin/MonUMax and 6 percent, else normal group), fallen and scarab as singles, `sparsePopulate` skip.
- room seed: type roll, unique gating, leader position (`findRandomPosition` 0x54dc40, up to 20 tries, 5 room-seed advances each).
Inputs: seed, difficulty, the loaded Levels, MonStats, MonStats2, MonLvl tables, the per-room seed and rects, and (optionally) a room collision view. Outputs: `MonSpawn` per hit (class id, x, y, count, unique flag). `packages/game/src/world.zig:317-374` and `:711-754` call it per room (V grep).

## 3. Residuals the port itself states (V, `monpop.zig:30-57`)

| # | residual | effect on an Act 2 comparison |
|---|---|---|
| R1 | champion pack roll (0x5bdb20) skipped: needs MonStats2 components; advances the region seed | roster exact only for the first monster-bearing level; later levels differ. Act 2 desert levels come after Act 1, so every lid 41 to 46 roster is suspect (J) |
| R2 | position needs room collision; without it placeholder = room centre and the room-seed advances are not replayed | per-room seed stream drifts after the first spawn in a room |
| R3 | minion count rolled off the new unit's own seed: only the guaranteed MinGrp is emitted | group sizes under-counted by the random extra up to MaxGrp |
| R4 | unique pack internals and SetMinionsForBoss not replayed | boss minion counts missing |
| R5 | coord list sub-rects approximated by one rect per room | density slot count differs from the engine, so the game-seed stream differs |

Verification state (V, `monpop_verify.zig:1-27, 80-155`): the harness replays each room with the engine's per-room game seed from a golden (seed 1, Hell, levels 8 to 13 only: Act 1; 27 rooms for level 8). Its own header says byte-exact match "is NOT yet reached", cause suspected as room processing order and region counters; the test only asserts that rooms pair and that spawns are emitted, it does not assert a match (report-only). The golden has no Act 2 level (V, level key list 8 to 13).

## 4. Verdicts per Act 2 question (lids 41 to 74)

| q | question (source) | verdict | tag |
|---|---|---|---|
| Q1 | Layout oracle for lids 47 to 64, dungeon door and path mazes (act2 L9; MA04 "no layout oracle for ids 47 to 64") | libd2 drlg is the best available independent layout source: it claims zero differing cells over all levels of all acts. Use it as second opinion next to d2d's own port, after we reproduce one level ourselves | UNVERIFIED, J |
| Q2 | Layout of desert lids 41 to 46 and the Lut Gholein tile mismatch (L13, MA04) | same: compare d2d rooms and tiles to libd2 render JSON for a seed. A difference that game.exe confirms is a d2d deviation; libd2 alone does not decide it | UNVERIFIED, J |
| Q3 | Population counts per room for lids 41 to 46 (L13, D9, MA05) | NO. R1 to R5 mean counts, groups and positions do not reproduce the engine; its own harness did not reach a byte match on Act 1 | V (read) |
| Q4 | Roster per level (which monster types) | partial: the algorithm is read from 0x5475e0 and matches our expectation of a distinct draw with Rarity. Only the first level of a stream is exact (R1). Our game.exe emulator runs remain the oracle; libd2 can predict a roster for the first monster-bearing level of a seed as a cross check | V (read), UNVERIFIED (not run) |
| Q5 | Valley of Snakes (lid 45) yielding 1.1 units on 7 of 12 game.exe seeds (D9) | libd2 does not explain it by reading: density, roster and slot gate are generic. A test would be: roster and MonDen for lid 45 from its tables (does `mon[]` resolve to isSpawn rows, is MonDen small). That needs its table load, not run | UNVERIFIED |
| Q6 | Act 2 populations lids 41 to 74 without a game.exe side (51 to 54, 73) | libd2 gives nothing: no golden for them, and the game-seed stream depends on the room processing order it has not reproduced | V (read) |

## 5. Could it serve as an oracle for our population checks (MA04, MA05)?

- MA04: yes as a second layout opinion, cheap to try (J): generate seed N act 2 with the render JSON, compare room rects and collision to d2d's level layout for the same seed. UNVERIFIED because nobody here has built it. Our existing differential for layout stays game.exe first; libd2 only widens coverage to levels where we have none.
- MA05: not now. The part our check needs, equal counts per room on the same seed, is exactly what libd2 lists as unfinished (R2, R3, R5) and its harness does not close. Its useful content is as a reading aid: the order of rolls (region seed, game seed per slot, room seed per type and position) and the addresses cited, which can be checked against `spawn-density-trace.md` and the d2d `objgroups` generator (J).
- If libd2 closes R1 to R5 later, re-run this read; the card for that is "libd2 monpop golden Act 2" and needs the engine dump with per-room game seed for lids 41 to 74.

## 6. Proposed matrix text (not applied)

- MA04: add "libd2 drlg claims cell-exact layouts for all acts (its docs, UNVERIFIED by us); candidate second opinion for lids 41 to 74, see priorart/libd2-probe.md".
- MA05: add "libd2 monpop is not a counts oracle (5 stated residuals, Act 1 position harness report-only); roster of the first level only".

## 7. Drill recipe (for later, not run)

On a box with Zig 0.17: build `packages/drlg`, `zig build run -- help` for the rng and table dumps, generate seed N for act 1 (act index 1) and write the render JSON for lid 41 to 46; diff room rects against the d2d room list for the same seed. For Q5, load `monpop.Tables` and print `buildAllRegions` for lid 45 and the MonDen.
