---
id: TASK-57601
title: 'prnext3: Council flail and cube rounds, game.exe vs d2d (local PR candidate)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T07:40:00Z'
updated_date: '2026-12-15T20:54:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
dependencies: []
priority: medium
ordinal: 56401000
card: "prnext3"
no_milestone: "one-off research note"
branch: agent/prnext3
lane: next
verified: offline
evidence: "docs/probes/council-rounds-verification-2026-12-11.md; docs/upstream/pack-inventory-2026-12-17.md"
owns:
  - "docs/research/prnext3-council-rounds-2026-12-11.md"
  - "docs/upstream/drafts/council-rounds.md"
  - "docs/research/data/prnext3-*.txt"
  - "tools/emu/pn3_*"
  - "tools/emu/council_rounds.expect"
exclusive: []
contracts: []
result: "closed: verification PASS WITH CHANGES (docs/probes/council-rounds-verification-2026-12-11.md); the PR merged upstream (#1051, docs/upstream/pack-inventory-2026-12-17.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Trace answers what game.exe does at the Council deaths and what d2d does
- [x] #2 Differential with before > 0 and after 0 on the fork branch
- [x] #3 Draft with a how-this-could-be-wrong section
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: verification PASS WITH CHANGES (docs/probes/council-rounds-verification-2026-12-11.md); the PR merged upstream (#1051, docs/upstream/pack-inventory-2026-12-17.md).
