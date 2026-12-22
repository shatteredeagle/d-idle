---
id: TASK-75077
title: >-
  softleave2: the mana-burn chicken and the failFight skip are covered by the
  softcore leave rule
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
updated_date: '2026-12-18T19:15:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69025000
card: "softleave2"
branch: agent/softleave2
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): mana-burn chicken goes through softNoLeave; TestManaChickenSoftNoLeave and TestFailFightSkipsUnderTheLeaveLine (Sorceress and Paladin) are the proof. The softcore tome path it shares with softleave 75065 ran live (254 \"town portal failed, softcore keeps the game\" lines in earned arms); the mana-burn trigger itself has no log marker (U). Original result: Merged, not verified live. hard.go mana-burn chicken goes through softNoLeave (softcore with a tome opens the portal, a backed-off portal fights on, hardcore and softcore without a tome leave as before); TestFailFightSkipsUnderTheLeaveLine (failFight does not sweep when Safety answers Chicken, TownPortal or CrowdAbandon) and TestManaChickenSoftNoLeave, both Sorceress and Paladin. The two old harness tests in hard_test.go now set SetHardcore(true), since they assert the hardcore leave. Owns widened to hard_test.go and softleave_test.go on the coordinator's word (2026-12-18)."
evidence: "go vet ./internal/combat ./internal/bot; go test -count=1 -p 1 ./internal/combat ok; go test -count=1 -p 1 ./internal/bot ./internal/combat on the worker host at nice 19; tools/preflight-local.sh.; cleanup 2026-12-20: internal/combat and internal/bot tests on origin/main; softleave log lines in night-2026-12-18-L; merge 0023b468ca (agent/softleave2)"
owns:
  - "internal/combat/hard.go"
  - "internal/bot/failfight_test.go"
  - "internal/bot/fakes_test.go"
  - "internal/combat/hard_test.go"
  - "internal/combat/softleave_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of softleave (TASK-75065; owner decision: a softcore hero never leaves the game while a tome with a usable scroll is in the pack). Gaps lane-bot named: (1) hard.go:130 mana-burn chicken calls Act(Chicken) directly and bypasses softNoLeave: route it through Fighter.Safety's softNoLeave wrapper; hardcore unchanged. (2) no bot-level test that failFight does not sweep when Fighter.Safety answers Chicken/TownPortal/CrowdAbandon: add it (suggested: fakeFighter.safety Chicken + 5 hostiles, expect 0 clear calls) in failfight_test.go/fakes_test.go. Two builds, softcore and hardcore. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 mana-burn chicken respects the softcore rule, failFight skip test, two builds
<!-- AC:END -->
