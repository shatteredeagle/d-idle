# Shrine row roll D4 trace (shrined4, TASK-76243)

> status: current (2026-12-31, card shrined4, Sonnet). Docs only: no game, no emulator run, no Go or tool code, nothing pushed or posted. This session re-read the earlier proof and the upstream pack docs; it ran nothing new. Tags: V read, V run, D, S, I, U as in AGENTS.md.

Claim (one only): does `rules::roll_shrine` in d2d pick the same Shrines.txt row, and leave the same seed, as game.exe `FUN_0054f9d0` for every (Parm0, level id, seed)?

## Verdict: clean (no deviation, no PR candidate)

The comparison was already run, so this card adds no new evidence. Card decomp38 ran game.exe's own code under the emulator against a d2d build of the real `roll_shrine`: 2 x 100,000 cases, 0 differ in row and seed-after (S, V run there; `docs/research/dc38-lane-d.md` section 2, oracle `tools/emu/dc38_shrine.py`). The inventory and pick docs (`docs/upstream/pack-inventory-2026-12-17.md` rows 27, 34, 156; `docs/upstream/next-pack-pick-2026-12-23.md` rank 4) call D4 "oracle only, no deviation shown" and list "run the oracle against `roll_shrine`" as open. That step was done on 2026-11-17 in dc38. Those docs missed it, so rank 4 should be dropped from the pick list.

## Q and answers

| Q | Answer | Tag |
|---|---|---|
| Q1 | Where the roll is | `FUN_0054f9d0`: Parm0 is objects row `+0x178`, level id from `FUN_0061a1b0(room)`. Parm0 0: up to 8 tries of `1 + rand(rowcount - 1)` (`0x54fa64..0x54fae2`), stop when level id >= LevelMin (`+0xb4`). Parm0 1 gives class 2, Parm0 2 gives class 3, else one draw `% 10 == 0` gives class 1 else class 4 (`0x54fa01..0x54fa58`); then `FUN_0054f770` takes the same 8-try loop over that class's row list. Afterwards 5 becomes 3, 4 becomes 2, 0x10 becomes 0x12 (`0x54fae4..0x54fb06`). Lists built by `FUN_00546c60`. | V read (dc38 section 2) |
| Q2 | Does d2d differ | No. Seeds 1 and 7, 100,000 cases each over Parm0 0/1/2/3 and level ids 0..136; rows 1..22 all occur; 0 of 100,000 and 0 of 100,000 differ, seed-after included | V run (dc38, game.exe real code vs d2d build) |
| Q3 | 8-try re-roll, last roll stands though too low | Same on both sides; covered by the grid, since low level ids with high-LevelMin rows are in it | V run (dc38) + S (shrine-trace Q2) |
| Q4 | d2d side location | `components/rules/world/shrines.cpp`, re-roll comment near line 24 (per the inventory). No d2d checkout exists on this box, so I did NOT re-read the source and cannot give a fresh file:line | S (inventory row 27); U for current upstream main |

## Deviations

D4 (shrine-trace numbering): none found. Differential exists and ran (dc38). Not re-run here.
Residual U: upstream main may have changed `roll_shrine` since 2026-11-17. The inventory (2026-12-17) did not report a change. Dead end this session: no d2d source on the box to confirm.

## Bot findings

None new for this claim. The bot does not roll shrines (shrine-trace B1..B6 stand).

## PR candidate

No PR candidate: before-fix mismatches are 0, so nothing to fix. The contract needs before > 0.

## Drill recipe (to close the U above, later)

1. In the fork checkout, rebase `fid/shrine-roll-oracle-r1` on current upstream main and rebuild `test_shrine_roll`.
2. Run `dc38_shrine.py gen 100000 <seed>`, `game` and `test_shrine_roll --shrine-roll`, diff. Expect 0. Needs the emulator image (`docs/emu-image.md`).

## Matrix updates (proposed text)

- shrine-trace.md section 6 D4: "closed, 0 of 200,000 differ (dc38, V run); this trace confirms no later change was reported."
- next-pack-pick-2026-12-23.md rank 4: "done in dc38, clean; drop."

## Files read

docs/research/shrine-trace.md, docs/research/dc38-lane-d.md, docs/upstream/pack-inventory-2026-12-17.md, docs/upstream/next-pack-pick-2026-12-23.md, docs/decomp-queue.md, tools/emu/dc38_shrine.py (head only).
