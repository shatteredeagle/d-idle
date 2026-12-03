---
id: TASK-1242
title: 'forkrebase3: fork line rebase-20261130 on upstream 10cc53438'
status: Done
assignee:
  - pro-runner
created_date: '2026-11-29T14:51:00Z'
updated_date: '2026-11-29T16:20:00Z'
labels:
  - d2d
  - chore
milestone: m-8
dependencies: []
priority: medium
ordinal: 587000
card: "forkrebase3"
lane: next
ship: on
result: "Private fork line didle/rebase-20261130 (d7e6d7769, pushed): upstream main 10cc53438 merged into the integration line, 5 conflicts resolved; creation flags now upstream's record_flags int plus bit 0x10, forced rows a separate ForcedAffixes parameter; the fork's Town -> ClientSession string slip fixed. Oracle 398587/398595 (only the known elixir lines), 25 unit tests and 16 verb tests pass, ctest: no new failure vs pure upstream beyond known fork ones (coop_d2d is a fork deviation); input_cast_tp_diff 2 diffs from upstream behaviour (tome charges, Inferno hold). Bot real-d2d suite PASS on the linux-build binary d2d.rebase-20261130-d7e6d776-linuxbuild (sha256 6a0e3d85). Not verified live; nothing rolled out. docs/probes/fork-rebase-20261130.md"
evidence: oracle 224 cells, fork unit and verb tests, ctest vs pure upstream, bot real-d2d suite on the linux-build binary (docs/probes/fork-rebase-20261130.md)
owns:
  - "docs/probes/fork-rebase-20261130.md"
exclusive:
  - "fork-branch:didle/rebase-20261130"
  - "d2d-lab-binary"
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Rebase the private d2d fork onto upstream main 10cc53438 (194 behind), carry our patches, resolve the item-generator overlap, rerun every equality proof and build the linux-container binary for the coordinator's sandbox rollout. Done when the doc records the pushed commits, the binary and the per-suite counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle/rebase-20261130 merged from upstream main and pushed to the private remote
- [x] #2 item creation flags use upstream's record_flags int; forced rows a separate parameter (decision documented)
- [x] #3 224-cell oracle equality rerun, counts recorded
- [x] #4 fork unit tests and verb tests rerun; upstream ctest compared with pure upstream main
- [x] #5 bot real-d2d suite passes in a headless slot
- [x] #6 linux-build binary under a new name with provenance
<!-- AC:END -->
