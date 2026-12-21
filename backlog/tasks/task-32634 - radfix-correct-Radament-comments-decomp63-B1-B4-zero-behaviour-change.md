---
id: TASK-32634
title: 'radfix: correct Radament comments (decomp63 B1-B4), zero behaviour change'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T17:34:00Z'
updated_date: '2026-12-15T20:44:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 31291000
card: "radfix"
no_milestone: "follow-up of decomp63"
branch: agent/radfix
lane: next
verified: offline
evidence: "merge commit 15334a0; go test ./internal/boss ok"
owns:
  - "internal/boss/act2.go"
  - "internal/quest/act2.go"
  - "internal/quest/state.go"
exclusive: []
contracts: []
result: "offline-verified: comments only, no behaviour change (effcfg hash equal before and after); the measured-change candidates B1 and B3 in the result are not part of this card."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 comments only; effcfg --app --check stays bfaf8094fdc6
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: comments only, no behaviour change (effcfg hash equal before and after); the measured-change candidates B1 and B3 in the result are not part of this card.
