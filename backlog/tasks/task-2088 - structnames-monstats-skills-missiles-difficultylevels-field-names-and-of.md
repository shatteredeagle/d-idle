---
id: TASK-2088
title: >-
  structnames: MonStats, Skills, Missiles, DifficultyLevels field names and
  offsets from D2MOO
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-17T16:17:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 2088000
no_milestone: "research side card"
card: "structnames"
owns:
  - "docs/research/data/d2moo-struct-names.md"
exclusive: []
contracts: []
result: "Table of D2MOO field names and offsets for MonStats, Skills, Missiles, DifficultyLevels written; offsets UNVERIFIED for 1.14d, cross-checked against Redivivus (no offset disagrees) and two d2-recon rows via engine-knowledge quotes (no d2-recon clone locally). Not verified live. Cleanup 2026-12-20: closed as a finished docs deliverable (no behaviour to run live); offsets and deviation claims remain tagged UNVERIFIED inside the doc."
evidence: "docs/research/data/d2moo-struct-names.md; script comparing D2MOO and Redivivus offsets run in session"
branch: agent/structnames
verified: offline
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: table, offsets checked against two d2-recon rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 MonStats, Skills, Missiles, DifficultyLevels field names and offsets from D2MOO
- [x] #2 table, offsets checked against two d2-recon rows
<!-- AC:END -->
