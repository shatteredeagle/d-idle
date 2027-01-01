---
id: TASK-2300
title: 'kolbotlane2: no-regression arena for the Kolbot idea rules'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T21:30:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 2300000
card: "kolbotlane2"
branch: agent/kolbotlane2
verified: U
result: "obsolete: the Kolbot idea rules shipped on (kolbotlane2 merge 5d0543fb84) and are inside pin 6c033f5d1, where the Paladin killed Andariel in EARNED runs 6140 and 6141 (docs/probes/earned-andariel-f6140-2026-12-18.md); a CHEATED no-regression arena would add only direction. The arena was never run (AC 2 not claimed). Closed by bclean-todo1 2026-12-20."
controls: TODO
partial: true
partial_reason: "arena not run: both Mac minis refused every start (busy); commands in docs/probes/kolbotlane2-2026-12.md"
owns:
  - "docs/probes/kolbotlane2-2026-12.md"
  - "data/seeds/heldout.d/kolbotlane2.json"
exclusive: []
contracts: []
evidence: "git merge-base --is-ancestor 5d0543fb84 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 seeds registered before any run
- [x] #2  Paladin and Sorceress clvl 18 gate cell, 8 seeds per arm, runner judged, writes after start 0 (obsolete: the Kolbot idea rules shipped on (kolbotlane2 merge 5d0543fb84) and are inside pin 6c033f5d1, where the Paladin killed Andariel in EARNED runs 6140 and 6141 (docs/probes/earned-andariel-f6140-2026-12-18.md); a CHEATED ...)
<!-- AC:END -->

remaining: Paladin and Sorceress clvl 18 gate cell, 8 seeds per arm, runner judged, writes after start 0. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 11 days (limit 3), not in the merge queue; set In Progress when work restarts.)
