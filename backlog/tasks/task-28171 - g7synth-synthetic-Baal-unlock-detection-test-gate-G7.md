---
id: TASK-28171
title: 'g7synth: synthetic Baal-unlock detection test (gate G7)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:15:00Z'
updated_date: '2026-12-15T20:42:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 27911000
card: "g7synth"
no_milestone: "owner-decided gate evidence 2026-12-10"
branch: agent/g7synth
lane: next
verified: offline
evidence: "go test -p 1 -count=1 -run SyntheticBaal ./cmd/d2bot ok; docs/probes/baal-unlock-synthetic-2026-12-10.md"
owns:
  - "cmd/d2bot/automation_baal_synth_test.go"
  - "docs/probes/baal-unlock-synthetic-2026-12-10.md"
exclusive: []
contracts: []
result: "offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20; synthetic save, mechanics only, gate G7 MET (synthetic) by owner decision 2026-12-10."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Synthetic save test passes
- [x] #2 Probe doc with G7 line
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20; synthetic save, mechanics only, gate G7 MET (synthetic) by owner decision 2026-12-10.
