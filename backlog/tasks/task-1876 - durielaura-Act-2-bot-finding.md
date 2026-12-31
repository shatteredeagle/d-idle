---
id: TASK-1876
title: 'durielaura: Duriel ColdAura step-away uses a life percent and radius 7, the aura is on from the first think'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 739000
card: "durielaura"
no_milestone: "from the Act 2 fidelity bot findings"
lane: later
live_check: "Act 2 earned run reaching the Duriel fight; success: the step-away fires at reach 7 (ColdAuraReach) with no life-percent read, and the D6 differential confirms the constant (then drop the U tag)"
verified: offline
result: "merged, not verified live: held: Duriel step-away fix is offline-tested only, behaviour change held, reach value still U until a differential. Earlier result: Duriel step-away no longer reads life percent (ColdAuraReach, reach const durielAuraReach=7, still U until the D6 differential). Offline unit test only; nothing verified live. Behaviour change: HELD, not queued. Cleanup 2026-12-20: stays Verify, lane later (Act 2, constant still U until the D6 differential)."
evidence: "merged to main, merge commit 2197e8f6b (board-close sweep 2026-12-17: status from the card and git, no new run)"
owns:
  - "internal/boss/act2.go"
  - "internal/boss/duriel_aura_test.go"
branch: agent/land019-p10
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/boss/act2.go:112-117 (ColdAura) steps away below a life percent while within 7 subtiles. In game.exe Holy Freeze starts at the first think (FUN_005f67b0) and slows velocity, attack rate and cast rate at any life, with a reach from aurarangecalc, not 7. The comment already says U for the radius. Needs the emulator step for D6 (act2-monster-fidelity-d section 9 rank 4) before changing the number; the card can first make the rule independent of life percent. Source: act2-monster-fidelity-d-bosses B2. Order: after durielhp (same file). Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The step-away rule no longer depends on a life threshold; the reach is a data field with the value from the D6 differential (U until run, tagged in the code comment)
- [x] #2 Unit test with Duriel at full life inside and outside the reach, for the Sorceress and one melee build
- [x] #3 The card result says what is verified live and what is not
<!-- AC:END -->
