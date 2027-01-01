# Death corpse experience, step D2: the 75 percent step (game.exe FUN_0057f700 vs d2d)

> status: current (2026-12-31, card corpsed2, TASK-76238, agent d2-decomp on Sonnet). Offline: no game, no d2d slot, no Go, nothing posted, nothing pushed. Tags: **V run** (game.exe's real instructions under the emulator, compared byte for byte with an oracle), **V read** (disassembly or source read), **D** (data), **S** (an earlier proof, named), **I** inferred, **U** unverified. Oracle: `the oracle `tools/emu/cd2_corpse_step.py` (card corpsed2or, branch agent/corpsed2or)`.

**Verdict: finding, not a PR candidate yet. Value: trivial (fidelity only).** The game side is V run: above 1,048,576 told points game.exe's corpse experience is `(told / 100) x 75`, and d2d's `told x 75 / 100` differs in 70,606 of 120,000 cases (seed 1) and 70,344 (seed 7); at or below 1,048,576 it never differs (0 cases). The d2d side is V read only (replicated in the oracle, not run as d2d code), so the "before > 0, after 0" proof of the PR rule is incomplete.

## Q1..Q5

- **Q1. What does game.exe do at `0x57f80d..0x57f86e`?** V read: `FUN_00539210` (`0x539210`: `mov eax,[ecx+0x508]`) returns the told value stored on the player record by `FUN_005391e0` (`0x539203`: `mov [ecx+0x508],edx`; a negative value aborts at `0x5391e2`). `0x57f816 cmp ecx,0x100000`, `jle 0x57f85a` (signed). At or below: `ecx x 0x4b`, then a signed divide by 100 (`0x51eb851f` magic, `0x57f85a..0x57f86c`) = `told x 75 / 100` truncated toward zero. Above: `0x57f81e..0x57f829` computes `edx = told & ~0xf` and compares it with `0x640`; above 0x100000 this is always `>=` (signed), so `jge 0x57f844` is always taken and the 64-bit helper branch (`0x57f82b..0x57f842`, calls `0x684c60`, `0x684240`) is dead code for these inputs (I from the read). `0x57f844..0x57f858`: `(told / 100) x 0x4b`. The result goes to the corpse unit's stat 0xd (`0x57f87d..0x57f883`, `FUN_00627260`) after `FUN_005391e0` clears the record's value (`0x57f875`, edx 0).
- **Q2. Is the game rule what dc36 and the assessment said?** V run: yes. The slice `0x57f80d..0x57f888` ran for real: the told value goes in through the real store `FUN_005391e0`, then the real getter, compare, divide, multiply and the real stat setter run, and the corpse's stat 0xd is read back with the real getter `FUN_00625480`. Nothing in the arithmetic is hooked (120,000 cases on seed 1 and 120,000 on seed 7, with the edges 0, 1, 99, 100, 101, 1,048,570..1,048,719, 57,266,231 and 2,147,483,647). Examples (told: game / d2d): 1,048,576: 786,432 / 786,432; 1,048,577: 786,375 / 786,432; 1,048,599: 786,375 / 786,449; 1,048,600: 786,450 / 786,450; 57,266,231: 42,949,650 / 42,949,673; 2,147,483,647: 1,610,612,700 / 1,610,612,735.
- **Q3. What does d2d do?** V read: `Corpse corpse{ ..., actor->exp_lost * 75 / 100, fight.gfx() }` in `World::make_corpse` (`components/game/world/travel.cpp:438` on the fork checkout, `:475` on upstream main `c625b2b11`); `exp_lost` is `std::int64_t` (`world.hpp:313`), the corpse field `exp` is `std::int64_t`; no branch on the size; the pickup adds it back (`travel.cpp:472`, `stat += corpse.exp`). No overflow in d2d (int64).
- **Q4. For which inputs do they differ?** V run (game) plus V read (d2d, replicated as `d2d_rule` in the oracle): never at told <= 1,048,576 (0 cases); above it whenever `told mod 100` is not 0 or 1 (for those two `floor(0.75 r)` is 0 and both agree; 691 multiples of 100 in the seed 1 grid agree). d2d gives back MORE than game.exe, by 1 to 74 points. Seed 1: 72,070 told values above the threshold, 70,606 differ. Seed 7: 70,344 of 120,000 differ.
- **Q5. Which deaths reach told > 1,048,576?** D (experience table through game.exe's `FUN_00611800` under the emulator): told = pct x (high - low) / 100 of the level span (`FUN_005359f0`, dc36). 10 percent (Hell) first exceeds 1,048,576 at clvl 60; 5 percent (Nightmare) at clvl 68; Normal loses nothing. The level 99 span is 317,253,763 (about 31.7 million told in Hell). Same for the two classes checked (0 and 3). The bot's horizon is far below clvl 60 (I, not measured here).

## Deviations

| id | game.exe | d2d | tag | differential |
|---|---|---|---|---|
| D1 | corpse experience `(told / 100) x 75` when told > 0x100000 (`0x57f81c..0x57f858`) | `told x 75 / 100` always (`travel.cpp:438`, `:475` on main) | game V run (240,000 cases, two seeds), d2d V read | game side exists (`cd2_corpse_step.py game`). d2d side not built. To build: a test in the style of `test_death_penalty` that runs the real death path and prints `corpse.exp` per told value (levels 60..99 Hell and 68..99 Nightmare), then `diff game.tsv d2d.tsv` before and after the one-line change `exp_lost > 0x100000 ? exp_lost / 100 * 75 : exp_lost * 75 / 100` |

## Bot findings

- B1: none. `internal/bot/goldsweep.go:33` (`corpseWorth` = `d.CorpseValue + expectedPile(d)`) takes the corpse value from the recorded death; no `internal/` file models the 75 percent step (I, grep). Not changed.

## PR candidate

No PR candidate yet. Reasons: (1) the d2d side was replicated from source, not run as d2d code, and `test_death_penalty` stops at `exp_lost` and never builds the corpse, so "before > 0, after 0" with the existing harness is not shown; (2) value is trivial: at most 74 points on a pick-up of 786,432 or more (under 0.01 percent), Hell from clvl 60 and Nightmare from clvl 68 only; (3) one claim per PR: post alone. The oracle and numbers here are the game-side half; adding the d2d test (D1) would make it a candidate, with an independent Opus verifier.

## Drill recipe (lab binary, later; nothing here ran a game)

Verbs of `docs/forkdbg.md`, `docs/forkcheats.md`, lab binary `docs/d2d-fork.md`. Throwaway Hell character: declared setup writes `debug stat 12 60`, `debug stat 13 <start of level 60 + 10 percent share + 1>`, a purse; `debug die`; read `debug corpses` (corpse experience, verb `Corpses`, `internal/d2dctl/verbs.go`). Parent expectation: `told x 75 / 100` (told 1,048,577: 786,432); game.exe gives 786,375. A setup-written hero tests the mechanism only (provenance rule). The U to confirm live is the order inside one death (penalty, then corpse), not the arithmetic.

## Matrix cell updates (proposed text)

- **PR08** (death penalty): "UPDATE 2026-12-31 (corpsed2, death-corpse-d2-trace.md): the corpse step `FUN_0057f700` `0x57f81c..0x57f858` V run in game.exe (240,000 cases): `(told / 100) x 75` above 1,048,576, `told x 75 / 100` below; d2d (`travel.cpp:438`, V read) always the second form: 70,606 / 70,344 of 120,000 differ above the threshold, 0 below. Hell clvl 60+, Nightmare clvl 68+ (D). No d2d-side differential; trivial value."

## Dead ends and U kept

- The `0x57f82b..0x57f842` branch (64-bit helpers) is unreachable for told > 0x100000 (I from the read), not exercised. Whole-function `FUN_0057f700` was not run (it walks the corpse inventory); the arithmetic slice was run, which is what the claim needs. The order inside one death is U.

## Files read

`docs/research/dc36-lane-b.md`, `docs/research/pr-death-corpse-evidence-pack.md`, `docs/upstream/pack-inventory-2026-12-17.md`, `docs/upstream/corpseshrine-assessment-2026-12-23.md`, `tools/emu/dc36_death.py`, game.exe disassembly `0x57f700..0x57f890`, `0x5391e0`, `0x539210`, d2d `components/game/world/travel.cpp` and `world.hpp` (fork checkout and upstream main, read only), `internal/bot/goldsweep.go`.

## Commands (V run)

```sh
python3 the oracle `tools/emu/cd2_corpse_step.py` (card corpsed2or, branch agent/corpsed2or) gen 120000 SEED > c.tsv        # SEED 1, 7
python3 the oracle `tools/emu/cd2_corpse_step.py` (card corpsed2or, branch agent/corpsed2or) game c.tsv > g.tsv             # game.exe slice, 120,000 lines
python3 the oracle `tools/emu/cd2_corpse_step.py` (card corpsed2or, branch agent/corpsed2or) d2d c.tsv > d.tsv              # d2d rule replica
diff g.tsv d.tsv | grep -c '^<'                                     # 70606 (seed 1), 70344 (seed 7)
```
