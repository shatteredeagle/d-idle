# Draft (local, NOT posted): "Radament's search takes any undead in every difficulty and skips champions, uniques and superuniques outside Normal"

> status: draft r2, 2026-12-11 (card prnext4). On the private fork remote only (no branch name here), upstream `db6d9cb32` plus test and oracle `217060d4a`, fix `9a41ebc26`, test follow-up `71188c8c5` (to be squashed into the test commit before posting), authored under the owner's GitHub noreply identity with the trailer `Agent: Claude Code`. Independent verification r1: PASS WITH CHANGES (wording), changes applied in r2 (the oracle now calls the champion and unique makers; verification addendum in docs/probes). Nothing here is posted. Trace and the attack list: [../../research/prnext4-radament-search-2026-12-11.md](../../research/prnext4-radament-search-2026-12-11.md).

PR title: `Radament's search takes any undead in every difficulty and skips champions, uniques and superuniques outside Normal`

## What changes

`FUN_005f2b10` (the Greater Mummy think) sets the search block's class flag (`+0x14`) for class 0xe5 in every difficulty and its unique-test flag (`+0x18`) only while the difficulty byte is 0 (`0x5f2c4c..0x5f2c6e`). The callback `FUN_005f2a00` takes `FUN_0063e990` (any undead) when the class flag is set (`0x5f2a6e..0x5f2a7c`) and skips `FUN_005a0180(unit, 8)` (monster data `+0x16 & 8`: champion, unique, superunique) only while the unique flag is set (`0x5f2a90..0x5f2aa4`). d2d's `Act2Ai::greater_mummy` (`components/game/ai/act2.cpp:64-65`) had the two conditions swapped to one: any undead on Normal only (a low undead otherwise) and specials counted for Radament in every difficulty. So in Nightmare and Hell Radament raised and healed the unique and champion skeletons and mummies around him and ignored hUndead-only units. Two lines change, plus the comment; a test and its oracle output are added.

## Evidence

Differential (V run, the worker host): `tools/emu/radament_search.py` runs game.exe's own `FUN_005f2b10` from its first instruction in a booted game with the Sewers' third level up, real units from `FUN_00555230`, and reads the search block at `0x5f2c85`. Nothing in the search is hooked: the class flag, the unique flag and the reach are written by the game's code from the difficulty byte. 864 rows: Radament and an Unraveler x 3 difficulties x {a skeleton (low undead), a vampire (high undead only), a panther (not undead)} x {plain, champion, unique, superunique} x {full life, hurt, corpse, spent corpse} x {10 subtiles, the reach, the reach + 1}. `tests/game/test_radament_search.cpp` runs the same rows through d2d's `monster_update` and reads what the think did (raise, heal, close in, stand).

| tree | rows | rows that differ |
|---|---|---|
| upstream `db6d9cb32` plus the test | 864 | **48** (Nightmare and Hell, Radament only; 36 with a champion, unique or superunique skeleton, 12 with an hUndead-only unit) |
| plus the fix | 864 | **0** |
| `test_act2_search`, `test_radament_think_quest`, `test_monster_ai` after the fix | 16 rows, ok, ok | 0 |

The search draws no random number, so there is no per-seed comparison to make.

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cmake --build build --target test_radament_search
build/tests/test_radament_search      # expect: rows 864, mismatches 0 (48 on the parent of the fix)
```

The test needs no game data. To regenerate the rows (needs game.exe and the emulator image, see `tools/emu`): `uv run python tools/emu/radament_search.py --inc > tests/radament_search_cases.inc` (about two minutes).

## Limits (said plainly)

- The candidate's monster data word `+0x16` comes from game.exe's own makers where they run in the oracle's thin level: the champion maker `FUN_005a48c0` (leaves `0xd`) and the unique maker `FUN_005a4940` (leaves `0x9`, or `0xd` when its mod roll `FUN_005a0760` adds the champion bit) are called on the candidate. The top maker `FUN_005a43e0` aborts there, and the superunique maker `FUN_005a49b0` makes its own unit of a fixed class, so the superunique rows write `0xb`, the value that maker leaves. Bit 8, the only bit the callback reads (`FUN_005a0180(unit, 8)`), is written in the maker region only by `FUN_005a0320` (callers `0x5a48f4`, `0x5a496e`, `0x5a0b61`, `0x5a487b`).
- The control block the AI tick hands the think is built by the oracle (target, `+0x14 = 5`, the row). The think reads only `+0x1c`, `+0x14`, `+8` and `+0x18` of it (`0x5f2b2e..0x5f2b8f`) and zeroes and fills its own search block (`0x5f2bf2..0x5f2c10`, `0x5f2c69`, `0x5f2c6e`), so it can change how often the search is reached, never what it counts (read in the disassembly).
- A frozen hurt unit (state group `0x150`) is not a row: d2d has no matching state. A minion-flagged candidate (flags `0x10`) is not a row (both sides count it).
- Live game: not verified. Two players: not run. The input is the same by construction: game.exe reads one difficulty byte per game (`game + 0x6d`, `0x5f2c4c`), and d2d gives every player in a game the first player's difficulty on join, and monsters take the game's difficulty (read, not run).

## How this could be wrong (the verifier attacks first)

1. The flag values: checked. The champion, unique and superunique makers run in the oracle's level and leave bit 8 (above); the real search then drops those units outside Normal.
2. The control block: checked in the disassembly (above); not run with a real AI tick.
3. The difficulty byte: same input by construction (above); a two-player game was not run.
4. The state of the 48 rows: counted by the harness; the 36 and 12 split is derived, and sums to the measured 48.
5. Behaviour observed through `monster_update` with certain chances (aip 100): a regression in the think's order of checks would show as a different row, not as a different search. The rows check what the think does, which includes the search.
