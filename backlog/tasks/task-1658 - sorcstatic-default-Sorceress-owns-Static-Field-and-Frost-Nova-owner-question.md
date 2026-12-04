---
id: TASK-1658
title: 'sorcstatic: default Sorceress owns Static Field and Frost Nova? (owner question)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T19:56:00Z'
labels:
  - bot
  - feature
milestone: m-6
dependencies: []
priority: low
ordinal: 743000
card: "sorcstatic"
branch: agent/skillcards
lane: waiting-owner
lane_note: "owner decision needed, recorded as a question in the card"
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "internal/plandata/build-sorceress_normal30_atk.json"
  - "docs/classes/sorceress.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER QUESTION, not decided here. Review section 7 point 2 and gap 3 in docs/research/skill-usage-review-2026-12-04.md. Today the Static opener, fallback and Frost Nova crowd cast are dead for the default Sorceress because the table buys neither skill. Depends on card slotwhen for the row form. Stat and skill plans are not changed by any other card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Owner decision recorded: one Static Field point after Andariel (reviewer recommendation) or stay two-button until a measured boss needs it
- [ ] #2 If yes: table row plus Duriel and Mephisto arena cells with and without combat.staticCasts, n >= 8 per cell (variable-control rules)
<!-- AC:END -->
