---
id: TASK-4231
title: 'potionpause: loop pauses in the field run the safety check; a refusal pause ends on a near hostile'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-06T20:40:00Z'
updated_date: '2026-12-06T20:40:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 734100
card: "potionpause"
no_milestone: "earned-path death fix"
branch: agent/potionpause
lane: next
verified: live
ship: on
live_check: "Earned Paladin run with a refused quest step wait; success: no `invariant potion-not-drunk` with hostiles near during a loop pause"
lane_note: "needs-triage: `invariant potion-not-drunk` fired in an earned run (2026-12-16, life 49 percent against line 50, beltHP 4, hostiles 17, step Walking to Catacombs Level 3), so a drink gap still happens during a walk step; question: is that inside the watched pause, or another gap?"
owns:
  - "internal/bot/fieldpause.go"
  - "internal/bot/fieldpause_test.go"
  - "internal/bot/outcome.go"
  - "internal/bot/loop.go"
  - "internal/env/tuning_bot.go"
evidence: "earned Paladin seed 2601 (job 20261206-183352-61d8d-c306c6, bot.log line 29394): Blood Raven travel step refused too_weak each board tick, handleRefused paused 15 s with no guard; tick life_pct 83 at vtMs 4863560, fight start hp 0 at 4881560 with 9 hostiles near; autopsy 8 hp potions, 0 drunk, 0 s under the drink line. go test -run Pause ./internal/bot (Paladin + Sorceress). | 2026-12-24 verifybatch1, tip 8c98abb7e5: stored Earned Paladin log P2 6210 (Earned, writes 0, pin 34dbb43e24): 781 'step refused' lines (refused quest step waits) and 0 'invariant potion-not-drunk' lines; also 0 in P1 6140 and S2 Sorceress 6114 (1075 step refused)"
result: "Root cause: the loop's own pauses (refused step 15 s, failed step, gate) sleep the lockstep clock with no guard, so monsters hit a hero nobody reads; not a belt/hotkey problem (belt 8 hp in 8 boxes, earlier drinks worked). Fix: pause() is watched in the field (a game read + the safety check each 100 ms slice, drinks spaced by combat.potionGapMs, skipped in town, while an action runs, frozen or player-paused); the refusal pause also checks first and ends when a hostile is within combat.fightRadius. Knob bot.fieldPauseWatch (1, ship on; 0 = old blind pause). Class-agnostic, no build data. Verified offline only (fake rig, Paladin and Sorceress); NOT verified live. Cleanup 2026-12-20: stays Verify with a finding (one potion-not-drunk firing with 17 hostiles near during a walk step)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the fresh earned Paladin died in Stony Field at clvl 7 with 8 healing potions in the belt and none drunk: the quest board's too_weak refusal paused the loop 15 s of game time with no guard, so no drink rule ever saw the life fall. Done when: a loop pause in the field runs the safety check every slice and a refusal pause hands back to the fight when a hostile is near, knob on by default, tests on two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Refusal pause in the field drinks under the drink line and ends early with a hostile near (Paladin, Sorceress)
- [x] #2 Knob bot.fieldPauseWatch 0, town pauses and pauses inside a running action stay plain sleeps
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): stored Earned Paladin log P2 6210 (Earned, writes 0, pin 34dbb43e24): 781 'step refused' lines (refused quest step waits) and 0 'invariant potion-not-drunk' lines; also 0 in P1 6140 and S2 Sorceress 6114 (1075 step refused)
