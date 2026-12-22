## What changes

`FUN_00535ab0` (the death penalty, called from `FUN_00580ec0`) runs the gold half (`FUN_005357d0`) for every death but the experience half (`FUN_005359f0`) only when the killer is not a player unit and not a monster a player owns: a null killer, or a killer whose type word is not 0 and whose owner (`FUN_0058f0d0`) is none or not a player, gets the penalty (`0x535ac4..0x535add`); a killer of type 0 (another player, or the dying player's own unit) or a monster owned by a player skips it (`0x535acb`, `0x535adb`). d2d ran the experience block for every death, so a player or a pet that killed a player took experience that game.exe leaves, and the corpse was told a share (`exp_lost`) that game.exe never tells.

`World::death_penalty` now decides that first, with game.exe's test (the killer's kind is a player, or `Fight::pet_owner` finds an owner), and runs the experience block only when it is not. The gold half and its own flag are unchanged.

Three commits on upstream main `acc0a953c` (branch `fid/pvp-death-exp-r5`), on top of the merged death-corpse oracle (`tools/emu/death_penalty.py`, `tests/game/test_death_penalty.cpp`): the oracle's killer kinds, then the claim (the rule and one pin per killer kind), then a docstring fix in the oracle.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00580ec0` `0x580f51` | a death calls `FUN_00535ab0(game, player, killer)` |
| `FUN_00535ab0` `0x535abf` | calls the gold half first, always |
| `0x535ac4..0x535ac6` | no killer unit: runs the experience call |
| `0x535ac8..0x535acb` | killer's type word 0: skips the experience call |
| `0x535acd..0x535adb` | otherwise the owner from `FUN_0058f0d0`: none runs the call; owner's type word 0 skips it |
| `FUN_0058f0d0` | for a unit of type 1 follows monster data `+0x14`, `+0x28` to a record; with `+0x28` set, looks up type `+0x2c`, id `+0x30` (`FUN_00552f60`); any other unit, or no record: none |

## Counted differential (V run)

The game side is game.exe's own `FUN_00535ab0` under the emulator; the killer is a null, a monster block, a player block, the same monster with `FUN_0058f0d0` returning a player block, or the dying unit itself. On the d2d side kind 3 puts the pet on the dying hero's own list (the test world has one hero), where the game side uses a separate owner block; the experience outcome is the same, since any player owner skips. 120,000 cases per seed (classes 0..6, difficulties, levels 1..99, experience from the level's start; seeds 1 and 7) for each killer kind, the same file for every kind.

| Killer kind | parent: rows differ | claim: rows differ |
|---|---|---|
| 0 none | 0 | 0 |
| 1 a monster without owner | 0 | 0 |
| 2 another player | 70,172 (seed 1) | 0 (seeds 1 and 7) |
| 3 a monster a player owns | 70,172 | 0 |
| 4 the dying player itself | 70,172 | 0 |

Kind 4 matches on all seven columns. For kinds 2 and 3 only the purse column is left out of the compare (`cut -d' ' -f1,3-7` on both files); the check is that on those kinds the purse difference equals the pile in every differing row (75,483 of 100,000 rows on seed 3, 0 unexplained, V run by the independent verifier). The reason: the oracle hooks `FUN_00535510`, which in game.exe takes the dropped gold off the purse, so the game side keeps the whole purse; the gold lost and the pile, which the same compare keeps, agree. In game.exe the corpse is told nothing in all 360,000 deaths of kinds 2 to 4; d2d told it a share in 62,315 per 120,000.

Mutants of the one decision (one text change each, test rebuilt, pins run, compare of seed 1): skip only for a player 70,172 differ (kind 3), only for a player-owned monster 70,172 (kinds 2 and 4), for any monster killer 70,172 (kinds 1, 2, 4), the dying player excluded as the gold flag does 70,172 (kind 4), no skip (the parent) 70,172 (kinds 2, 3, 4), owner test inverted 70,172 (kinds 1 and 3); each aborts the pins. The control passes. The mutants were rerun on the r4 bytes with the same counts; the claim and test hunks of the branch above are identical to r4 (`git range-diff`), the control and the claim-0 compare were rerun on these bytes.

## Limits

- A death by the dying player's own unit (kind 4) is covered by the oracle and follows game.exe's type test; d2d has no source of it (a hit by a player is credited to another player's id), so it is a limit of reachability, not of the rule.
- A hireling's own blow on a player is not a case: d2d credits a hireling's missile on a player to its owner (killer kind 0), so both sides skip; `Fight::pet_owner` does not list hirelings (V read by the verifier; no hireling melee on a player found).
- The party and hostile flags are not part of game.exe's test: it reads the killer's type and its owner's type only. A party member's kill takes the same path as any player's.
- `FUN_0058f0d0`, the owner lookup, is hooked in the oracle (it returns a player block for a pet); its chain (type `+0x2c`, id `+0x30` of the record at monster data `+0x28`) is V read in the disassembly by the independent verifier, but the real lookup is not run: the lookup and a pet's owner record are the game's, outside this change. A monster owned by a monster takes the penalty in game.exe (owner type 1); it is not a case of the oracle.
- The gold half is not changed; its own flag excludes the dying player, game.exe's gold test agrees on the compared columns.
- A death with a killer that is an object (a barrel, a soul) has a kind of 2 in d2d and takes the penalty in d2d; game.exe's test reads the killer unit's type word, which for an object is not 0, so the same by the disassembly, but it is not a case of the oracle (U).
- "Nothing else moved" with two players (scenario runner, world tier, V run, 2026-12-22): a player's Fire Bolt kill and a player's Spirit Wolf kill take the victim's experience in the base (7879 to 7876) and not with this change; a zombie kill takes it in both and the whole state hash stream is identical; before the death, and in every section but the player's own, base and fix are identical, twice each. Limits: the hostile relation is placed by the lab loader, not by the game's declare-in-town path; the player killer is a spell (a melee swing of a player on a player does not land in the headless runner); one host, Release. The loader additions are lab-only and not in this PR.
- Single player game record only, as the death-corpse oracle. The pins skip in upstream CI without the game data (`D2D_TEST_SKIPPED`).

## How to re-check

```sh
python3 tools/pr_guard.py upstream/main HEAD
cd build && ninja test_death_penalty && cd ../tools/emu && uv sync
set -o pipefail
uv run python death_penalty.py gen 120000 1 > cases.tsv
for k in 0 1 2 3 4; do
  uv run python death_penalty.py game cases.tsv $k > game_k$k.tsv
  ../../build/tests/test_death_penalty --death-penalty cases.tsv $k | grep -E '^c[0-9]+( -?[0-9]+){6}$' > d2d_k$k.tsv
done
diff game_k0.tsv d2d_k0.tsv; diff game_k1.tsv d2d_k1.tsv                       # no output
for k in 2 3; do diff <(cut -d' ' -f1,3-7 game_k$k.tsv) <(cut -d' ' -f1,3-7 d2d_k$k.tsv); done   # no output with the claim
diff game_k4.tsv d2d_k4.tsv                                                                      # no output, all columns
../../build/tests/test_death_penalty
```

## Checklist

- [x] `python3 tools/pr_guard.py` 0 / 0
- [x] `python3 tools/presubmit.py --quick --base upstream/main`: 1 FAIL, the baseline gcc `test_d2s.cpp:425` array-bounds error (same on main), 2 WARN (siblings: unit kinds, answered in this body; build skipped by --quick); `ctest -R test_death_penalty` passes. The full ninja run also failed `apps/d2d/ui.cpp.o` (not touched by this change; same gcc, not examined further)
- [x] each commit builds alone

---

Agent: Claude Code
