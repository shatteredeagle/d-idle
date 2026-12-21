---
id: TASK-45200
title: 'saveedit: pre.save_edit, an offline save edit between the prep game and the bot game'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T18:00:00Z'
updated_date: '2026-12-10T18:00:00Z'
labels:
  - bot
  - drill
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 45200000
card: "saveedit"
branch: agent/saveedit
lane: next
verified: offline
controls: "free: offline test tooling, no game run"
result: "offline-verified: go test ./internal/scenario ./cmd/d2scenario ok 2026-12-20 (save-edit reads back raw offsets, Paladin and Sorceress, three difficulties)."
owns:
  - "internal/scenario/saveedit.go"
  - "internal/scenario/saveedit_test.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/earned.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/saveedit_test.go"
  - "docs/process/proving-ground.md"
exclusive: []
contracts: []
evidence: "go test -p 1 -count=1 ./internal/scenario ./cmd/d2scenario ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/research/baal-restart-drill-setup-2026-12-10.md Route A: no setup verb sets the header progression byte, so drill.act5.baal-restart cannot show the difficulty box. Done when: a pre.save_edit field edits the hero save offline (progression, active difficulty and act, quest words) with a ledger line per write, tagged CHEATED, with unit tests for two classes and three difficulties.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pre.save_edit schema, validation, setup tag and runner step with ledger lines
- [x] #2 unit tests for Paladin and Sorceress on Normal, Nightmare and Hell; docs section and the drill row snippet
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/scenario ./cmd/d2scenario ok 2026-12-20 (save-edit reads back raw offsets, Paladin and Sorceress, three difficulties).
