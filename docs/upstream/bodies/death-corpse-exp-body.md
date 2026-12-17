## What changes

When a death's experience share reaches the level's start, game.exe (`FUN_005359f0`, `0x535a63..0x535a6f`) sets the experience to `start + 1` and tells the corpse `experience - start`: one more than the points that went. `World::death_penalty` told it `experience - (start + 1)`. It now tells what game.exe does.

Two commits on upstream main `d4533c915` (branch `fid/death-corpse-exp-r3`): the oracle (`tools/emu/death_penalty.py`, `tests/game/test_death_penalty.cpp`; the whole penalty, not only this value), then the claim (one line in `World::death_penalty` and two pins: just inside the penalty and its edge). The gold half, the stash, the pile and the goldlost stat were compared as well and already equal.

## Evidence from game.exe 1.14d

| Address | What it shows |
|---|---|
| `FUN_00580ec0` `0x580f51` | a death calls `FUN_00535ab0(game, player, killer)` |
| `FUN_005359f0` `0x535a3b..0x535a95` | loss = `DifficultyLevels +4 x (high - low) / 100`; if `experience - loss` is not above `low`: told `experience - low`, experience := `low + 1`; else told `loss` |
| `FUN_005357d0` | gold: `min(clvl, 20)` percent of purse + stash, floor `clvl x 500` in single player (`game +0x6a == 3`), the rest falls as one pile (`FUN_00535510`), stat 175 |

The game side is game.exe's own `FUN_00535ab0` under the emulator, 120,000 random cases per seed (classes 0..6, difficulties, levels 1..99, experience from the level's start up to the next level's, purse and stash around the toll and the floor; the killer is a monster with no owner). On current main, seeds 1 and 7: parent 31,792 and 31,750 rows differ, claim 0.

## Claims

| Commit | Claim or change | Evidence |
|---|---|---|
| first commit | the oracle and `test_death_penalty --death-penalty CASES` | seed 1: 31,792 of 120,000 differ, seed 7: 31,750, all in the experience told to the corpse |
| second commit | the corpse is told `experience - start` when the share reaches the level's start | 0 of 120,000 on both seeds |

## How to re-check

```sh
set -o pipefail
cd tools/emu
uv run python death_penalty.py gen 120000 1 > cases.tsv
uv run python death_penalty.py game cases.tsv > game.tsv
../../build/tests/test_death_penalty --death-penalty cases.tsv | grep -E '^c[0-9]+( -?[0-9]+){6}$' > d2d.tsv
diff game.tsv d2d.tsv      # no output with the claim
cd ../..
python3 tools/pr_guard.py
```

## Limits

- The effect is at most one point of the experience told to the corpse, and only when a Nightmare or Hell death happens within 5 or 10 percent of a level's span after its start; the grid over-samples that band. d2d's own return of it (`told x 75 / 100`) moves by at most one point. Against game.exe's own return above 1,048,576 points one told point can move the return by 75: that is the next limit's deviation, not this change's.
- `FUN_0057f700` (`0x57f81c..0x57f86c`) takes `(told / 100) x 75` above 1,048,576 points where d2d takes `told x 75 / 100`; read, not run (clvl 60 and up), not in this change; its own PR once it has a differential.
- A death by a player or a player's pet: game.exe takes no experience on it (`FUN_00535ab0` skips `FUN_005359f0`, `0x535ac4..0x535adb`), d2d does (`World::death_penalty` runs the experience block before its `by_player` check). Not in this change and not covered by the cases (the generator uses a monster with no owner, and draws experience from the level's span, never below its start); a separate claim.
- Game types other than single player (the stash overflow) are not modelled by d2d and not touched.
- "Nothing else moved" was checked with the scenario runner (world tier, per-section state hashes after every checkpoint): in the file where a Nightmare death falls inside the penalty band only the section that holds the experience lost and the corpse record differs (3 against 4); the file where the clamp does not bind and the Normal file are identical to the base; 21 same-binary run pairs are byte-identical. It does not cover: the Nightmare and Hell deaths other than that file, the death by a player or a player's pet, the session tier of the runner (it refuses a hero difficulty), other hosts and builds.
- The new pins skip in upstream CI without the game data (the test returns `D2D_TEST_SKIPPED`).

## Checklist

- [x] `python3 tools/pr_guard.py` 0 / 0; `python3 tools/presubmit.py --quick` has one FAIL, the gcc array-bounds error in `tests/test_d2s.cpp` (not touched by this branch; the same FAIL on current main); the whole ctest fails the same 20 tests as on main, `test_death_penalty` passes
- [x] each commit builds alone (both built on the worker host)

---

Agent: Claude Code
