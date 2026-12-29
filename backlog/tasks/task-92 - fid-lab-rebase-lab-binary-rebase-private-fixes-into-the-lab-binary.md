---
id: TASK-92
title: 'fid-lab-rebase: lab binary rebase: private fixes into the lab binary'
status: Done
assignee:
  - live-agent
created_date: '2026-11-07T18:04:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - d2d
  - d2d-measure
  - d2d-data
  - d2d-time
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 90000
card: "fid-lab-rebase"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-lab-rebase.md"
exclusive: []
contracts: []
result: "obsolete: the lab binary is rebuilt at every fork rebase: docs/fork-rebase-2026-11-13.md (TASK-395) put the private fixes on current upstream and the owner's 2026-12-17 go covered the next rebase (docs/decisions.md); this card's separate rebase is moot. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/fork-rebase-2026-11-13.md; docs/decisions.md 2026-12-17 fork rebase line"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fidelity matrix rows: SK05 SK06 SK07 SK11 IT09 (all private-branch DEV rows). Method/kind: d2d-measure. Live game (host time): yes (a lab binary smoke run, host time about 1 h). Size: M. Fix: fork work, no bot change; commit and push to the private fork the same day. Dependencies: none. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: List every private-branch fix (R01 to R06, group stacking, batch 2) with its branch and commit on the...; Rebuilt lab binary: oracle spot checks of SK05 and SK06 show 0 differ against game.exe; Smoke: one probe scenario (TASK-55) runs against the rebased binary and the old one; delta listed (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 List every private-branch fix (R01 to R06, group stacking, batch 2) with its branch and commit on the private remote (obsolete: the lab binary is rebuilt at every fork rebase: docs/fork-rebase-2026-11-13.md (TASK-395) put the private fixes on current upstream and the owner's 2026-12-17 go covered the next rebase (docs/decisions.md); this card's separate ...)
- [x] #2 Rebuilt lab binary: oracle spot checks of SK05 and SK06 show 0 differ against game.exe (obsolete: the lab binary is rebuilt at every fork rebase: docs/fork-rebase-2026-11-13.md (TASK-395) put the private fixes on current upstream and the owner's 2026-12-17 go covered the next rebase (docs/decisions.md); this card's separate ...)
- [x] #3 Smoke: one probe scenario (TASK-55) runs against the rebased binary and the old one; delta listed (obsolete: the lab binary is rebuilt at every fork rebase: docs/fork-rebase-2026-11-13.md (TASK-395) put the private fixes on current upstream and the owner's 2026-12-17 go covered the next rebase (docs/decisions.md); this card's separate ...)
<!-- AC:END -->
