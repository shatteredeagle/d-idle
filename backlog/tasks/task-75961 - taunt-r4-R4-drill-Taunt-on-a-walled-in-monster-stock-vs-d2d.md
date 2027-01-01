---
id: TASK-75961
title: 'taunt-r4: R4 drill, Taunt on a walled-in monster, stock vs d2d'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T14:09:00Z'
labels:
  - d2d
  - drill
  - lane-lab
  - fidelity
milestone: m-25
dependencies: []
priority: medium
ordinal: 69436000
card: "taunt-r4"
branch: agent/taunt-r4
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "stock and d2d state lists at 0, 2, 10, 60 s in the run log"
started: 2026-12-27
controls: "character: throwaway Barbarian, Taunt at level 1 and 10 (CHEATED setup, mechanics only); monster: one stationary or walled-in hostile; caster: standing still; clock: game seconds 0, 2, 10, 60 after the cast; writes after start: 0 (setup before the cast only); other variables: free, no other curse or aura on the monster"
owns:
  - "tools/emu/taunt_r4.py"
  - "tools/emu/taunt_r4.sh"
exclusive:
  - "d2d-lab-binary"
  - "d2d-control-socket"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the narrowed claim of the timedstate D4 (Taunt) pack stands without this drill (docs/research/pr-timedstate-d4-evidence-pack.md section 7, R4), but the full wording "nothing else in game.exe ends a state that has no end" (gate-2 link C5, limit L7) is closed only by a live read. docs/research/timedstate-d4-c5-trace.md (branch agent/timedc5) argues no remover can name state 27 for a hostile alive monster (V read, I for the closure; residual U1 AI function and indirect calls, U2 record +0x48, U3 register-state setters) and found one conditional end path: the Cleansing stat-110 rescale (FUN_005cec90) would give an end-0 curse node an end in the past on a unit that is a Cleansing aura target (a merc, pet or converted monster, never a hostile one; I, not run). Consumer: the evidence pack, section 7. Lane note: the lab lane has no workers; the coordinator briefs a worker per card. Hidden instance only, worker-host load below 33, no setup write after the cast. Size: about 1 worker session (one script, one stock run, one d2d run).

Steps (stock game.exe, then the d2d lab binary):
1. Setup before the cast (SETUP writes, declared in the run record): throwaway Barbarian with Taunt (skill 137, States.txt state 27, stat 25) at level 1, and a second pass at level 10; one hostile monster placed so it cannot reach the caster (walled in, or stationary); caster stands still.
2. Cast Taunt on the monster. Read its state list (state 27; or stat 25 on the merged stat list, docs/d2-1.14d-memory.md) at 0, 2, 10 and 60 s of game time after the cast; record frame and state per read.
3. Same on the d2d lab binary: `debug cast 137 unit <id>`, then `debug states` at the same times (docs/forkdbg.md, docs/forkcheats.md); both the unfixed lab build and the branch fid/timedstate-d4-r1 if both are available (commit pushed to the private remote, named in the result).
4. Control, only if cheap: Taunt on a merc or pet (a unit friendly to the caster), same four reads. The trace expects FUN_005cec90 to free an end-0 node on such a unit once a Cleansing aura applies (U); without a paladin aura this control only shows whether Taunt lands on a friendly unit at all, so mark it "control, not the claim".

Outcome table (what each reading does to the claim "a state put with length 0 has no end", gate-2 link C5):
| stock reading | d2d reading | meaning |
| state 27 present at 60 s | gone by 2 s (unfixed d2d) | C5 closed for a hostile alive monster; the d2d deviation is real and the fix on fid/timedstate-d4-r1 stands |
| state 27 present at 60 s | present at 60 s (fixed branch) | C5 closed, no deviation left on the fixed branch; record the match |
| state 27 gone before 60 s | any | C5 refuted: name the remover (time, event: think, target loss, aura) and send it back; the wording "has no end" is re-scoped or dropped, the 25-frame drop may still be right |
| state present at 60 s | differs from stock in either direction | the deviation the PR fixes (d2d ends it, stock keeps it) or a new one (d2d keeps it, stock ends it; then the PR direction is wrong for that case) |
| control: friendly unit loses the state, hostile keeps it | n/a | agrees with the Cleansing trace (I to read-confirmed only if the aura case is also run); the claim is scoped to hostile monsters |
| control: friendly unit keeps it | n/a | no conclusion about FUN_005cec90 (no Cleansing aura in the run) |
Done when: both runs are in the log with the four reads each and the outcome row is named in the result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Scenario built as tools/emu/taunt_r4.py plus tools/emu/taunt_r4.sh (lab owns tools/emu/): throwaway Barbarian, Taunt level 1 and 10, one walled-in or stationary hostile monster, state-list reads at 0, 2, 10, 60 s of game time; optional control on a merc or pet
- [ ] #2 Stock game.exe run on the worker host through tools/agentrun.sh at load below 33, hidden instance only; the four reads per level are in the log
- [ ] #3 d2d lab binary run with `debug cast 137 unit <id>` and `debug states` at the same times; fork commit (pushed to the private remote) named in the result
- [ ] #4 The outcome row of the table in the description is named in the result (C5 closed / refuted / deviation direction), with writes after start: 0
- [ ] #5 Result handed to docs/research/pr-timedstate-d4-evidence-pack.md (section 7, R4 and gate-2 link C5) as the drill line
- [ ] #6 Live check: stock and d2d state lists at 0, 2, 10, 60 s in the run log (live check)
<!-- AC:END -->
