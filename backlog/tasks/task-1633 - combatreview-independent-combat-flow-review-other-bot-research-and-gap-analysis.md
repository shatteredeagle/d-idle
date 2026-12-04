---
id: TASK-1633
title: >-
  combatreview: independent combat flow review, other-bot research and gap
  analysis
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:23:00Z'
updated_date: '2026-12-04T19:20:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 737000
card: "combatreview"
no_milestone: "owner-requested independent review, no initiative"
branch: agent/combatreview
lane: next
evidence: docs/research/combat-flow-review-2026-12-04.md
verified: offline
result: "Review written (docs only, nothing run live). Engagement discipline confirmed from lab and soak logs: 25-42% of Paladin fights end in a 4 s walk-yield round with hostiles left, 100 fights cancelled by a level-up re-plan, melee clicks a blocked kill-first target for 45 s, chicken chosen before a healing potion. No build-specific code; proposed fixes are profile and knob data."
controls: "n/a: reading and log counts only, no measured run; direction evidence, not a certified rate (doc section 9)"
owns:
  - "docs/research/combat-flow-review-2026-12-04.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner asked 2026-12-04 for an independent review of combat FLOW (not skill usage). Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Our combat flow documented from code (file:function), data vs literal marked
- [x] #2 Other-bot research with URLs and V/S tags
- [x] #3 Engagement discipline section with log evidence, yield-point table and ranked fixes
- [x] #4 Ranked gap analysis, testability, top-10 plan with drafted cards, 3 owner decisions
<!-- AC:END -->
