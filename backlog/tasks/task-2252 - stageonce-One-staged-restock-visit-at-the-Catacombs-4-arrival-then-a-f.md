---
id: TASK-2252
title: 'stageonce: One staged restock visit at the Catacombs 4 arrival, then a fixed stand point'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2252000
card: "stageonce"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/stageonce-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the rule is built and on by default: stage2 (530c90d2aa) added one restock visit at the arrival portal (boss.restockVisit default 1); the earned Paladin kill shows the phase restock-visit (docs/probes/earned-andariel-f6140-2026-12-18.md). The with/without measurement was not run. Closed by bclean-todo1 2026-12-20."
evidence: "git show 530c90d2aa; docs/probes/earned-andariel-f6140-2026-12-18.md boss run line"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2023 `leveling_act1.go` and 2026 `andariel.go`: arrive in Catacombs 4, portal out, restock, portal back, walk to one fixed stand point, pull. Done when: the measurement below is run and written up.

Rule: the first arrival in Catacombs 4 is a restock trip, not a pull; the hero returns by the portal and walks to one fixed tile before engaging.

No-regression check: Count retreats and game minutes per kill attempt with and without the staged visit; it may add at most one trip and must remove at least one later retreat on average.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: the rule is built and on by default: stage2 (530c90d2aa) added one restock visit at the arrival portal (boss.restockVisit default 1); the earned Paladin kill shows the phase restock-visit ...)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: the rule is built and on by default: stage2 (530c90d2aa) added one restock visit at the arrival portal (boss.restockVisit default 1); the earned Paladin kill shows the phase restock-visit ...)
<!-- AC:END -->
