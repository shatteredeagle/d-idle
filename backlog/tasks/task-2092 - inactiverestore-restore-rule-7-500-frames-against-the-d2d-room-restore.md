---
id: TASK-2092
title: 'inactiverestore: restore rule (7,500 frames) against the d2d room restore'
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
ordinal: 2092000
no_milestone: "research side card"
card: "inactiverestore"
owns:
  - "docs/research/priorart/room-restore-reference.md"
exclusive: []
contracts: []
branch: agent/inactiverestore
verified: offline
result: "Deviation yes (source read): game.exe restores stored life only under 7,500 frames and sets max life after; d2d keeps level monster lists whole with no frame test. Not run, not verified live. Cleanup 2026-12-20: closed as a finished docs deliverable (no behaviour to run live); offsets and deviation claims remain tagged UNVERIFIED inside the doc."
evidence: "docs/research/priorart/room-restore-reference.md; d2-recon lifecycle.md H2, D2MOO SUnitInactive.cpp, d2d fight/tick.cpp Fight::enter"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: deviation yes or no with test input.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 restore rule (7,500 frames) against the d2d room restore
- [x] #2 deviation yes or no with test input
<!-- AC:END -->
