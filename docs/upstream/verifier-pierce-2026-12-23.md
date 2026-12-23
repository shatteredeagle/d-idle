# Verifier report: fid/pierce-miss-r1 (pierce pack P11, TASK-75558)

> status: current (agent verifypp, Opus, 2026-12-23). Independent adversarial pass required by docs/contracts/upstream-pr.md ("Independent adversarial verification"). Docs only; no game, no build. Attach verbatim to docs/research/pr-pierce-evidence-pack.md.

## Verdict: NO-GO. The claim is refuted.

Claim under test (pack, "Claim"): when a Pierce row's ToHit roll fails, game.exe does not end the missile, d2d does; fix `a95f4eceb` makes `skill_missile_hits` return `collide_kill && !missed`.

Finding: game.exe ENDS a missile whose ToHit roll failed, charge or no charge. The pack's "dead" field does not observe the missile's end. The 61.7k parent mismatches are a harness artefact; the fix moves d2d away from game.exe.

## Evidence (all V unless tagged)

1. **0x620bb0 is not the missile's death; it is a unit-room getter.** V read (capstone over the emulator's game.exe): it reads the unit type, for types 2/4/5 returns `[[unit+0x2c]]`, else `FUN_00648a80([unit+0x2c])`. It has 774 call sites in game.exe. `tools/emu/pp_arrow.py` hooks it as "the death 0x620bb0" and counts `dead` from it. In FUN_005adf10 it is only the first call of the 0x5ae1a5 block (room, position, then FUN_0064eba0), which runs after a CollideKill hit with no charge left.
2. **The missile's end is the return value 2, handled by the caller.** V read: srvdo function 1 (table 0x73c768, entry 0x73c76c = 0x5b0bc0) is `jmp 0x5ae1f0`. FUN_005ae1f0 walks the path and, on a unit (0x5ae3cd), returns FUN_005adf10(unit, 0) unchanged. At range end it calls FUN_005adf10(0, 1) and also returns 2. With no contact it returns 1. The srvdo dispatcher at 0x5adc97 calls the row's do function and, on `eax == 2` (0x5adca9), calls FUN_00555600(game, missile). That function asserts the unit type is below 6, then switches on it to the per-type cleanups: the unit removal.
3. **FUN_005adf10 returns 2 on a ToHit miss.** V read: 0x5ae074 `jne 0x5ae0e6` (hit), otherwise FUN_005adb00, event 0x5c0c30, the optional AlwaysExplode hit function, then `mov eax, 2` at 0x5ae0c7. This happens before the CollideKill and charge tests at 0x5ae193 / 0x5ae19f. The only other return values: 2 after the 0x5ae1a5 block (end), 1 at 0x5ae1de (filter rejects, or a hit with a charge left, or no CollideKill: fly on).
4. **V run, the pack's own harness with only the return value added** (scratch copy of pp_arrow.py, `ret=` printed, same hooks, emulator game.exe):

| case | contact | hit | dead (pack) | left | return |
|---|---|---|---|---|---|
| arrow, 0 charges | miss | 0 | 0 | 0 | **2** |
| arrow, 2 charges, owner pierce 100 | miss | 0 | 0 | 1 | **2** |
| arrow, 2 charges | hit, hit, hit | 1,1,1 | 0,0,1 | 1,0,0 | 1, 1, 2 |
| arrow, 0 charges | hit | 1 | 1 | 0 | 2 |
| javelin, 2 charges | miss | 0 | 0 | 1 | **2** |

   A miss returns the same code as a CollideKill end (2). A pierce pass-through returns 1. `contact()` in pp_arrow.py throws away the return of `e.call(0x5adf10, ...)`, so the harness could not see this.

## What the parent really does wrong (candidate, not proved)

- Parent d2d on a miss with a charge left and pierce armed: `--missile.pierce; return false`, so the arrow flies on. game.exe: the charge is spent (0x5ae029, before the roll), then return 2, so it is removed. **Deviation candidate D-miss: a missile whose ToHit roll fails ends, whatever its charges or CollideKill.** The pack's differential never reports it, because both sides print `dead=0` there.
- Parent on a miss with no charge and CollideKill: ends. game.exe: ends. They agree, and the fix breaks this case.
- The charge spent on a miss (`left`) and the last-unit rule (FUN_0064a400 before the roll) agree in the pack's runs. Those fields do not depend on the misidentified hook, so pack item 1 (last-unit rule already upstream, c335bb4fb) stands.

## Recorded attempts

| attempt | result |
|---|---|
| A1 wrong oracle: is the "death" hook the death? | **refuted the claim**: 0x620bb0 is a room getter (774 callers); the end is return 2 -> FUN_00555600 (V read + V run) |
| A2 test cheat: does the d2d test force outcomes? | not a cheat. The ToHit outcome comes from d2d and is fed to game.exe (L5, disclosed); fine for this claim |
| A3 wrong game.exe branch: is 0x5ae0c7 reached on a miss? | yes, it is reached (V run). It returns 2, and 2 means end, not fly on |
| A4 harness artefact: return value checked? | no: `contact()` drops it. This is the defect |
| A5 row layout (+0x186..+0x18c, flags at +4) | consistent: the hit / no-charge path reaches the CollideKill block and the masks are read from 0x6ce268.. (1, 2, 4) |

## Contract gates (docs/contracts/upstream-pr.md)

- Differential proof: **fails**. The game side compares a field that does not measure the claim. Before/after counts do not stand.
- Chain with no U link: **fails**. Link 0x5ae193..0x5ae1d2 "the missile's end (0x620bb0 and after)" is wrong. The end is in the caller (0x5adca9 -> 0x555600), which the chain leaves out.
- One claim: yes. No test cheats: yes. pr_guard: reported 0/0 (not re-run here). Verifier: this report, NO-GO.

## Recommended actions

1. Do not post fid/pierce-miss-r1. Mark the pack `PROOF: refuted` and keep the branch on the private remote for history only.
2. Fix the harness: record FUN_005adf10's return value (end = 2) or run the srvdo dispatcher with FUN_00555600 hooked as the end. Drop 0x620bb0 as "death" in pp_arrow.py and its fork copy `tools/emu/pierce_miss.py`. Card to the owner of `tools/emu/` (lab or ops).
3. New candidate D-miss (opposite direction): on a ToHit miss, `skill_missile_hits` returns true before the pierce branch. Re-run 100k x 2 with the fixed harness. Expect the parent to differ on every miss-with-charge contact and the fix to give 0. Re-check L1 to L4 on that rule. The same shape probably exists in `plain_missile_hits` and `player_missile_hits` (U).
4. Other harnesses already treat 0x620bb0 as "the unit's room" (`tools/emu/hit_rule.py`, `d74_orb.py`, `dc39_reach.py`; grep run). Only pp_arrow.py names it a death, so no other pack is suspect on this ground.

## What the live drill r5pierce (TASK-75584) must now prove

- In game.exe (real play, zero writes after start), an arrow that misses a Block 0 monster disappears at that monster. It does not hit a second monster behind it in line, and this holds with Pierce charges (item or skill pierce) as well as without.
- The positive control: with Pierce, an arrow that hits passes through and can hit the next monster.
- On the d2d lab binary: parent behaviour (a miss with a charge flies on) against the D-miss fix (a miss always ends).
- Change the drill's expectation line: the draft in the pack predicts the opposite ("on the tip and in the real game it continues").

## Files read

AGENTS.md; lanes/decomp/CLAUDE.md; docs/contracts/upstream-pr.md; docs/agents/rules-short.md; backlog card TASK-75558; docs/research/pr-pierce-evidence-pack.md; tools/emu/pp_arrow.py, pp_run.sh, pp_rows.py, run-py.sh; fork diff 4c5eb09ce..a95f4eceb (components/game/fight.hpp, components/game/fight/missiles.cpp) and parent missiles.cpp lines 1560-1632; emulator emu.py `call`; game.exe disassembly (capstone, read only): FUN_005adf10, FUN_005ae1f0, srvdo table 0x73c768, dispatcher 0x5adbe0..0x5adcbd, FUN_00620bb0, FUN_00555600 head; call-site scans for 0x5adf10, 0x620bb0, 0x555600, 0x5ae1f0.

Commands (worker-host emulator, scratch only, nothing kept in the repo): capstone disassembly of the ranges above; the pack's pp_arrow.py copy printing the return of `e.call(0x5adf10, ...)` over a 5-case hand-written trace.
