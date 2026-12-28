---
id: TASK-76124
title: 'armsdbfollow: armsdb spike follow-ups: coverage, still-gaining view, rebuild hook'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:38:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69503000
card: "armsdbfollow"
serves: "evidence"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: later
verified: U
owns:
  - "tools/provingground/armsdb.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-ups of the armsdb spike (docs/probes/armsdb-spike-2026-12-28.md on origin/main once merged; else tools/provingground/armsdb.py). Work: extend corpus coverage beyond the 5 spike experiments; add the 'still gaining at 1000' definition as a documented view after the owner or lab confirms the definition; rebuild hook when arms finish; record two known definition findings (necro doc median 1955 vs 2082.4, and the 'no bound attack skill' lower-bound count). Done proves: the db covers all current experiments and rebuilds itself when arms finish.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Corpus covers more than the 5 spike experiments
- [ ] #2 Still-gaining-at-1000 view documented after the definition is confirmed
- [ ] #3 Rebuild hook runs when arms finish
- [ ] #4 Known definition findings recorded in the doc
<!-- AC:END -->
