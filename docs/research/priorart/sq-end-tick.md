# Andariel spray: why SQ ends one frame after SC (19 against 18)

> status: result, 2026-12-05, card `seqend` (TASK-2095). Docs only, no game, no Go change. Tags: **V** read in the d2-recon spec (where it carries a [C] run record) and recomputed here; **I** my inference; **U** not checked. d2-recon text is CC BY 4.0; only formulas and addresses are paraphrased.

## Verdict

**Explained, not refuted.** A sequence mode (SQ, mode 14) and a plain animation mode (SC) use two different end tests in game.exe, and the sequence test is one step later. For the same row or frame count N the sequence mode ends one frame after the plain mode. Andariel's spray is a sequence of 18 MonSeq rows: game.exe SQ lasts 19 frames, d2d plays it as SC (mode 7) for `rows x 40` ms = 18 frames. The one frame is the end predicate, not a row count off by one and not a rate. It is a real, small game.exe fact (under 1 percent of her damage, as the dynamic probe said), and d2d can match it with one rule.

## The two predicates (V, d2-recon `docs/specs/anim/timing.md` F1, F2, G2, G3, [C] over 48,118 logged end tests and 1,453 logged sequence advances; function `UNIT_AnimAtEnd` 0x006217C0)

- Plain mode (SC and every other non-sequence mode of an every-frame monster): at start position `+0x44` is 0 and the length `+0x48` is `frames << 8`. Each frame the position grows by the rate `+0x4C` (256 at 100 percent). The mode is at its end when `+0x48 <= +0x44 + (i16)+0x4C`: the test looks one step ahead.
- Sequence mode (14): `UNIT_SeqInit` (0x00621260) sets length `+0x48 = rows << 8` and the step `+0x3C = 0x100`. Each advance subtracts the step from `+0x48`. The mode is at its end when `+0x48 < 1`: no look ahead.
- The row count is not off by one: `MONSEQ_Load` (0x00659C60) adds 1 per row starting from 0, so frames and length equal the row count, and the 301 logged monster starts show `+0x34 = +0x48 = rows << 8` (timing.md G1, G2). This refutes the "length is rows + 1" reading of the first note in `engine-knowledge-2026-12-05.md` section e.

## The count (V, recomputed here for 18 rows, rate 256)

Advances done before the end test fires:

| rows N | SC (look ahead) | SQ (`< 1`) |
|---:|---:|---:|
| 9 | 8 | 9 |
| 12 | 11 | 12 |
| 18 | 17 | 18 |
| 19 | 18 | 19 |

SQ is always one more than SC for the same N. d2d's SC for 18 frames shows as 18 frames in the lockstep measurement (290 of 290), so the same measurement of a true 18-row SQ shows 19 (215 of 226 on game.exe). The other windows are 18 (8 of 226) and 20 (3 of 226): the usual reasons for a spray that does not run its course (a hit that restarts the mode, a rate change) are not checked here (U). The formula predicts 19 exactly for the common case (I, matches the logged 215 of 226).

## What d2d should change (for the owner of the fork, not done here)

The head files `mode_until = now + rows x 40` for the spray (`ai.cpp` about 1801 to 1806) after `set_mode` (`ai.cpp` about 346). For a skill whose MonStats `Sk<k>mode` is SQ the duration is `rows + 1` frames, not `rows`. Open question (U): `set_mode` also divides by the animation rate (`length x 100 / (100 + anim_rate_pct)`). The sequence step `+0x3C` is set to a fixed `0x100` in G2 and the spec has no record of a rate call changing it for a monster sequence, so a slowed or hasted Andariel may need the sequence length to ignore the rate. Check that with the rate oracle before shipping.

The same machinery serves Duriel (charge, jab, smite), Fangskin, Beetleburst, Fire Eye, Radament and Coldworm; their sequence skills all end one frame later than the d2d SC model.

## Recipe, not run

The frame oracle needs the private fork's `mode_rates.py`, and the fork checkout is not on this box. N4 of `fidelity-open-items-2026-12-05.md` (`fids_modes_gen.py`, `mode_rates.py compare`) compares rates, not the end tick, and is expected clean. The check that decides the rule is the one in the act 2 bosses part D4 row: a game.exe side that sets SQ on a unit and counts the advances until `UNIT_AnimAtEnd` returns true for 9, 12, 18 and 19 rows (expect 9, 12, 18, 19, one more than an SC of the same length), then the d2d `set_mode` for the same cases.
