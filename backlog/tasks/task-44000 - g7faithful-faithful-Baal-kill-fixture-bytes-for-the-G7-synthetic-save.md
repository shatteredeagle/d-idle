---
id: TASK-44000
title: 'g7faithful: faithful Baal-kill fixture bytes for the G7 synthetic save'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 744000
card: "g7faithful"
branch: agent/g7faithful
lane: next
verified: offline
owns:
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "docs/probes/baal-unlock-faithful-2026-12-10.md"
evidence: "go test -p 1 -count=1 -run SyntheticBaal ./cmd/d2bot ok; docs/probes/baal-unlock-faithful-2026-12-10.md"
result: "offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20 (word 0x2001, progression 5 x (d+1)); still a synthetic save by owner decision, no real Baal kill."
controls: "no measurement: offline test fixture only; no game, no writes"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp76 found the G7 synthetic save only partially faithful. Done when the fixture matches the game bytes, a test pins them and a new probe records the honest verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fixture writes 0x2001 and the progression byte 5 x (d + 1) for Sorceress and Paladin
- [x] #2 A test fails when the fixture differs from the game values
- [x] #3 New probe with the GATE G7 line
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20 (word 0x2001, progression 5 x (d+1)); still a synthetic save by owner decision, no real Baal kill.
