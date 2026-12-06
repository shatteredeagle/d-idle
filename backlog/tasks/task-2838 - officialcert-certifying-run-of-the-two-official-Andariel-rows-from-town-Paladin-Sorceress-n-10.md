---
id: TASK-2838
title: 'officialcert: certifying run of the two official Andariel rows from town (Paladin, Sorceress, n = 10)'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-06T15:52:00Z'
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
verified: U
controls: "none: a measurement, no A/B"
evidence: "docs/probes/official-cert-2026-12-06.md"
result: "Seeds 9810-9819 (Paladin) and 9820-9829 (Sorceress) registered before any run. Certifying run in progress; not yet verified live."
owns:
  - "data/seeds/heldout.d/officialcert.json"
  - "docs/probes/official-cert-2026-12-06.md"
  - "docs/probes/official-cert-2026-12-06/"
exclusive: []
contracts: []
updated_date: '2026-12-06 16:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: officialtown's runs were EXPLORATORY (no git in the Mac tree). Done when: 10 fresh registered seeds per class ran from a clean checkout at a main commit and the label is recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fresh seeds registered in data/seeds/heldout.d/officialcert.json before any run
<!-- AC:END -->
