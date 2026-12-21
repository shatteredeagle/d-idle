---
id: TASK-2348
title: 'onedial: one risk dial in place of survival dial, stance and retreat'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies:
  - TASK-2347
priority: medium
ordinal: 744348
card: "onedial"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: later
lane_note: "bclean-todo1 2026-12-20: kept To Do, lane next -> later. Owner-decided follow-up of ADR 0034 (no live questions, 2026-12-05), still unbuilt on main (V: files named in owns absent or unchanged); the owner's order of work (docs/decisions.md Current truth, 2026-12-14) puts the away digest and return-screen work after earned Act 1 and Act 2. ADR 0034 decided one risk dial."
verified: U
owns:
  - "internal/survival/params.json"
  - "internal/survival/params.go"
  - "internal/decide/policy_chores.json"
  - "internal/survival/onedial_test.go"
  - "docs/policy-sheet.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Three controls set the hero's boldness today: the survival dial, the sheet row stance and the sheet row retreat, 27 combinations (review section 4.1). Proposal pending the owner's decision. Done when: one dial with three positions drives all three, and a direction test on the held-out seeds passes per vetted plan.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One dial (cautious, balanced, bold) sets the survival step-down, the stance knobs and the drink and retreat lines from one table; per-class values in data, an unknown class is an error
- [ ] #2 Direction test per plan on the same seeds: deaths do not rise toward cautious, progress does not rise toward cautious
- [ ] #3 Stored stance and retreat choices map to the nearest dial position with one log line
<!-- AC:END -->
