---
id: TASK-52601
title: 'prnext: Meshif boat landing at Lut Gholein index 5 (PR candidate)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T02:47:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 50303000
card: "prnext"
branch: agent/prnext
lane: next
verified: offline
evidence: "docs/probes/meshif-pr-verification-2026-12-10.md; docs/upstream/pack-inventory-2026-12-17.md"
result: "closed: independent verification PASS WITH CHANGES (docs/probes/meshif-pr-verification-2026-12-10.md), changes applied in TASK-53102, and the PR was merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md)."
owns:
  - "docs/research/pn-meshif-boat-landing-2026-12-10.md"
  - "docs/upstream/drafts/meshif-boat-landing.md"
  - "docs/research/data/pn-act-hop-expect.txt"
  - "tools/emu/pn_spawns.py"
  - "tools/emu/pn_meshif.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Meshif's boat lands the hero at the wrong spawn index. Done when: trace, draft and fork branch exist; independent verifier pending.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trace and draft written, d2d fix on private fork branch pushed
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: independent verification PASS WITH CHANGES (docs/probes/meshif-pr-verification-2026-12-10.md), changes applied in TASK-53102, and the PR was merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md).
