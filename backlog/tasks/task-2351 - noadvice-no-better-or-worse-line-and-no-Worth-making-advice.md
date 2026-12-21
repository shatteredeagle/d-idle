---
id: TASK-2351
title: 'noadvice: no better or worse line and no Worth making advice'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - watch
  - chore
  - lane-api
dependencies: []
priority: low
ordinal: 744351
card: "noadvice"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: later
lane_note: "bclean-todo1 2026-12-20: kept To Do, lane next -> later. Owner-decided follow-up of ADR 0034 (no live questions, 2026-12-05), still unbuilt on main (V: files named in owns absent or unchanged); the owner's order of work (docs/decisions.md Current truth, 2026-12-14) puts the away digest and return-screen work after earned Act 1 and Act 2. The 'Worth making' section is still built in internal/watch/advisorsection.go (V); ADR 0034 allows it only as an earned late unlock."
verified: U
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault-logic.js"
  - "internal/watch/advisorsection.go"
  - "internal/watch/gearjs_test.go"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Owner rule 2026-12-05: the game never tells a player that one item is better. The equip sheet prints a better or worse line per slot and the return screen has a Worth making section (review section 3.4). Whether both go is question 5. Proposal pending the owner's decision. Done when: per the owner's answer, the equip sheet shows worn and can-wear lines only, and the advisor section is removed or sits behind an earned unlock.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The equip sheet no longer prints the upgrade word; the scorer stays internal to the hero's own equip decisions
- [ ] #2 Worth making: removed, or shown only after its unlock, per the owner's answer
- [ ] #3 Page tests updated; a check that no page text is built from the gear score
<!-- AC:END -->
