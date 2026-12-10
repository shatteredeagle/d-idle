---
id: TASK-2838
title: >-
  officialcert: certifying run of the two official Andariel rows from town
  (Paladin, Sorceress, n = 10)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T15:52:00Z'
updated_date: '2026-12-06T16:41:00Z'
labels:
  - bot
  - d2d-measure
dependencies: []
priority: medium
ordinal: 2454000
card: "officialcert"
no_milestone: "follow-up of officialtown (TASK-2655)"
branch: agent/officialcert
lane: next
verified: live
controls: "none: a measurement, no A/B"
evidence: "docs/probes/official-cert-2026-12-06.md"
result: "OFFICIAL, runner-judged, from a clean Mac clone at origin/main 86d9f8d2f (engine d7e6d7769, no override): Paladin 9 of 10 GREEN (seeds 9810-9819, RED 9818), Sorceress 10 of 10 GREEN (9820-9829), writes after start 0, one attempt per seed; both meet 8 of 10. Verified live on the M4 Mac lab. Setup is setup-equipped (CHEATED/IMPOSSIBLE): kit-solid, not earned."
owns:
  - "data/seeds/heldout.d/officialcert.json"
  - "docs/probes/official-cert-2026-12-06.md"
  - "docs/probes/official-cert-2026-12-06/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: officialtown's runs were EXPLORATORY (no git in the Mac tree). Done when: 10 fresh registered seeds per class ran from a clean checkout at a main commit and the label is recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fresh seeds registered in data/seeds/heldout.d/officialcert.json before any run
- [x] #2 both classes run n = 10 from a clean checkout on main, label OFFICIAL, results recorded in docs/probes/official-cert-2026-12-06.md
<!-- AC:END -->
