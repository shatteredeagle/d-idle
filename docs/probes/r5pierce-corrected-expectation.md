# r5pierce: corrected expectation (replaces the card text of TASK-75584)

> status: current (2026-12-23). The original r5pierce expectation ("a missed arrow keeps flying in game.exe") is refuted by the verifier report docs/upstream/verifier-pierce-2026-12-23.md. Tags: V = verified (read or run in the emulator on the worker host, per that report), U = unverified in real play. Not run live.

## Corrected expectation

- In game.exe, a missile whose to-hit roll fails ends at the monster it missed. It does not reach a second monster behind it, with Pierce charges (item or skill pierce) and without. V read + V run (emulator): FUN_005adf10 returns 2 on a miss, the caller then ends the missile; U in real play, which is what the drill checks.
- Positive control: with Pierce, an arrow that HITS passes through (return 1 while a charge is left) and can hit the next monster. V run (emulator), U in real play.

## What the drill compares

Per shot, with the missile list sampled each tick (reads only, writes after start 0, hidden instance):

| outcome | expected in game.exe |
|---|---|
| miss, no Pierce | missile gone at the first monster |
| miss, with Pierce charge | missile gone at the first monster, charge spent |
| hit, with Pierce | missile continues, can hit the second monster |

Any miss followed by a hit on the second monster refutes this expectation. Setup, instance and rules stay as in TASK-75584; only its Expected line changes. The d2d side differs from game.exe on a miss with a charge left (the parent lets the arrow fly on); that is candidate D-miss and is not proved until the fixed harness (card pierceharness) shows it.
