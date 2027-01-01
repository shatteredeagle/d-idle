---
id: TASK-76264
title: 'riskmapapply2: apply bossaura, ammomulti, opanim, hirelist2, critd1 trace text plus the hire-list and shrine text'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T01:35:00Z'
labels:
  - docs
  - chore
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69554000
card: "riskmapapply2"
serves: "infra"
no_milestone: "docs follow-up of the decomp traces"
branch: agent/riskmapapply2
lane: next
verify: live
verified: U
result: "docs only, nothing verified live. Files: docs/research/d2d-fidelity-riskmap.md, docs/decomp-queue.md (rows 25, 26, 27 + new hire-list note), docs/research/decomp-row27-trace.md, docs/upstream/pack-inventory-2026-12-17.md, docs/research/shrine-trace.md, docs/upstream/next-pack-pick-2026-12-23.md. Map: bossaura->riskmap umoddeath/:282; opanim->queue row 25; ammomulti->queue row 26; critd1->queue row 27 + row27 trace D1; hirelist2->pack-inventory row 4 + queue note; shrined4->shrine-trace D4 + next-pack-pick rank 4. Not applied: ammomulti Amazon matrix rows (sorc-skill-matrix has no Amazon rows), findings-2 Amazon/Strafe lines (traces propose no text; d2d Strafe status contradicts findings-2 line 98, left for review), bossaura/opanim/ammomulti/critd1 fidelity-matrix rows (none proposed), hirelist2 findings-2 line 209 (none proposed)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: docs only"
started: 2026-12-31
owns:
  - "docs/research/d2d-fidelity-riskmap.md"
  - "docs/decomp-queue.md"
  - "docs/research/decomp-row27-trace.md"
  - "docs/upstream/pack-inventory-2026-12-17.md"
  - "docs/research/shrine-trace.md"
  - "docs/upstream/next-pack-pick-2026-12-23.md"
  - "docs/research/fidelity-matrix.md"
  - "docs/sme/d2decomped-findings-2.md"
  - "backlog/tasks/task-76263*"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each trace's own proposed text is applied with a source-trace and V/S/U tag
- [x] #2 Traces with no proposed text or a missing target are listed in the result
- [x] #3 preflight-local and prequeue clean
- [x] #4 Live check: none: docs only (live check)
<!-- AC:END -->
