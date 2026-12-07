---
id: TASK-8901
title: 'imbuechoice: design the player-chosen imbue and socket item UI'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 890100
card: "imbuechoice"
no_milestone: "design for the imbue and socket choice cards"
branch: agent/imbuechoice
lane: next
verified: U
owns:
  - "docs/design/imbue-socket-ui-2026-12-07.md"
evidence: "docs only; read against internal/town/imbue.go, internal/talk/verbs.go, internal/questboard, internal/watch/questsapi.go"
result: "design doc: awaiting_choice board state from the game's real reward state, candidate list and gear score hint, spend by verb, choose and choose/cancel routes with one-time guards, Live and Journey card with confirm, offline test plan, three cards (about 11 agent-hours). Docs only, nothing built or run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-07, the player always picks the imbue and socket item. Done when: the design doc lists state, API, UI, tests and the card split.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/design/imbue-socket-ui-2026-12-07.md covers state, API, UI, offline tests, sizing and card split
<!-- AC:END -->
