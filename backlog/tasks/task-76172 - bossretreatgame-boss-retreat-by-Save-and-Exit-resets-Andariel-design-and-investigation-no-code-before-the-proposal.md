---
id: TASK-76172
title: 'bossretreatgame: boss retreat by Save and Exit resets Andariel: design and investigation, no code before the proposal'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T02:16:00Z'
labels:
  - bot
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69523000
card: "bossretreatgame"
serves: "bot-pilot"
no_milestone: "design/investigation from earned E2 evidence"
branch: agent/bosscards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a until a fix exists: a proposal card, the fix gets its own card and earned run"
started: 2026-12-29
owns:
  - "internal/bot/bossretreat_proposal.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 (run 3600, pin 5abf9befd2) reached Andariel at 45 percent, escaped by portal, then did a chicken Save and Exit; the new game reset Andariel to 100 percent and area_banned blocked going back (log lines 46331, 46392 in ~/.cache/e2-out/arena.andariel.sorceress.from-earned-save-3600). G1 129469 killed her by town-portal escape and re-entry in the SAME game so her damage carried over. DESIGN plus INVESTIGATION only; no code until a one-page proposal is accepted: which code path chickens (file and function), the in-game cost of portal-and-return versus leaving the game, how it fits the death-is-inevitable principle (docs/decisions.md Current truth), and a d2-sme opinion (read-only, lists files read) on whether portal-back is the right play for a Sorceress at 45 percent boss life. Coordinator decides after the proposal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Proposal (one page) names the chicken code path with file and function, the portal-vs-leave cost, the fit with death-is-inevitable, and quotes d2-sme with the files it read
- [ ] #2 Coordinator accepted or rejected the proposal in a message
- [ ] #3 Live check: n/a until a fix exists: a proposal card, the fix gets its own card and earned run (live check)
<!-- AC:END -->
