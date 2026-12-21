---
id: TASK-58100
title: 'councilfix: apply the reviewer changes to the Council rounds PR candidate'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T09:00:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - docs
  - readonly
  - lane-lab
dependencies: []
priority: medium
ordinal: 58100000
card: "councilfix"
no_milestone: "upstream PR candidate, reviewer changes"
branch: agent/councilfix
result: "closed: re-verification PASS (text only) docs/probes/council-rounds-reverification-2026-12-11.md; PR merged upstream (#1051, docs/upstream/pack-inventory-2026-12-17.md)."
lane: next
verified: offline
evidence: "docs/probes/council-rounds-reverification-2026-12-11.md; docs/upstream/pack-inventory-2026-12-17.md"
owns:
  - "docs/upstream/drafts/council-rounds.md"
  - "docs/research/prnext3-council-rounds-2026-12-11.md"
  - "tools/emu/cf_council.py"
  - "tools/emu/cf_run.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Apply the councilverify changes C1-C5 to the Council rounds upstream PR candidate (fork branch didle/council-rounds-pr2, private remote only). Done when the draft is updated and merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 C1 landed flails close the flail round; noland rows added; d2d test fails on the old code
- [x] #2 C2-C5 text and dead fields fixed
- [x] #3 d2d test re-run with D2_REQUIRE_DATA=1: 0 mismatches
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: re-verification PASS (text only) docs/probes/council-rounds-reverification-2026-12-11.md; PR merged upstream (#1051, docs/upstream/pack-inventory-2026-12-17.md).
