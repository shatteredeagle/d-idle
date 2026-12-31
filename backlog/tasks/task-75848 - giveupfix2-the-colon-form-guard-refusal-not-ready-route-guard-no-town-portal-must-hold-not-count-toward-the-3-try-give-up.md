---
id: TASK-75848
title: >-
  giveupfix2: the colon-form guard refusal 'not ready: route guard (no town
  portal)' must hold, not count toward the 3-try give-up
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T22:08:00Z'
updated_date: '2026-12-25T23:05:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75749
priority: high
ordinal: 69385000
card: "giveupfix2"
no_milestone: "follow-up of giveupfix 75749"
branch: agent/giveupfix2
lane: next
verified: U
owns:
  - "internal/task/guardhold_test.go"
  - "internal/task/executor.go"
  - "internal/task/executor_test.go"
  - "internal/task/gate.go"
  - "internal/task/gate_test.go"
  - "internal/bot/boardrefusal.go"
  - "internal/bot/boardrefusal_test.go"
result: "merged, not verified live. Layer: task.Executor.handleFault. guardFault's kit-only Resource fault (code needs_potions, chores Insert, no Hold) was counted as a fail once the chores trip could not fix it (no portal with full potions: StepChores Need is potion-only, so it was skipped or errored) and escaped; now a coded Resource fault with Insert is a hold. gateRefusalCode also covers the colon form. Card 75749 needs an Earned arm."
evidence: "go test ./internal/task -run 'TestKitOnlyGuard|TestGateRefusalDanger' (fails on old code with the exact log text); go test -p 1 ./internal/task ./internal/bot"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25 (logreadA 0aeb9b3c93): Earned arm night-2026-12-24-AF SXBT6715 (pin 2483a2dbbf contains cff4b937fc) still logs 43 'gave up after 3 tries' parks, e.g. 21:06 'quest.sisters_to_slaughter/to-catacombs: not ready: route guard (no town portal)'. giveupfix (75749) matched only 'not ready (' and ', not a death)' in gateRefusalCode (internal/task/executor.go:733). V in code: this text is built by task.guardFault (gate.go:440, 'not ready: ' + name + ' (' + why + ')'); its kit-only branch returns a KindResource fault with a chores Insert and no Hold (gate.go:453), so when the chores trip cannot buy a portal the executor counts fails and the board counts StepFailed (questboard.go:1038 needs Code empty and boardTransient). Fix at the right layer; test on the exact log text and the paren form. Card 75749 stays in Verify until an Earned arm shows zero such parks. If a knob default changes it is a CFG card and goes alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A rig test feeds BOTH exact texts through the executor and the board report: the paren form and the log text 'quest.sisters_to_slaughter/to-catacombs: not ready: route guard (no town portal)'; neither adds a strike or a board failure, both read as a hold; a real too-weak abort and a death still strike; two builds
- [x] #2 Result names which layer carried the fault (guardFault Resource fault with chores insert and no Hold, gateRefusalCode, or board transientRefusal) and what was verified live
<!-- AC:END -->
