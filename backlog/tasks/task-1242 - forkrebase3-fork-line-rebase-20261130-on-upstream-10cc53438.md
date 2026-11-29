---
id: TASK-1242
title: 'forkrebase3: fork line rebase-20261130 on upstream 10cc53438'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-11-29T14:51:00Z'
labels:
  - d2d
  - chore
dependencies: []
priority: medium
ordinal: 587000
card: "forkrebase3"
lane: next
ship: on
evidence: oracle 224 cells, fork unit and verb tests, ctest vs pure upstream, bot real-d2d suite on the linux-build binary (docs/probes/fork-rebase-20261130.md)
owns:
  - "docs/probes/fork-rebase-20261130.md"
exclusive:
  - "fork-branch:didle/rebase-20261130"
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Rebase the private d2d fork onto upstream main 10cc53438 (194 behind), carry our patches, resolve the item-generator overlap, rerun every equality proof and build the linux-container binary for the coordinator's sandbox rollout. Done when the doc records the pushed commits, the binary and the per-suite counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 didle/rebase-20261130 merged from upstream main and pushed to the private remote
- [ ] #2 item creation flags use upstream's record_flags int; forced rows a separate parameter (decision documented)
- [ ] #3 224-cell oracle equality rerun, counts recorded
- [ ] #4 fork unit tests and verb tests rerun; upstream ctest compared with pure upstream main
- [ ] #5 bot real-d2d suite passes in a headless slot
- [ ] #6 linux-build binary under a new name with provenance
<!-- AC:END -->
