---
id: TASK-69104
title: 'nightproof: prove the detached night --go paths'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T00:01:00Z'
labels:
  - ops
  - probe
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 68702000
card: "nightproof"
branch: agent/nightproof
lane: next
verified: offline
result: "Stub-proved on the dev box (not live): detach, registry, stop by name, 08:30 rule, status OK; defect fixed: a second drain --go was not refused (test added). docs/probes/night-detach-proof-2026-12-11.md Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
controls: TODO
evidence: "merge commit 57525b252e. Closed 2026-12-20 (backlog cleanup verify6): tooling or shell change proven by its own offline test; no game involved"
owns:
  - "tools/night.sh"
  - "tools/night_test.sh"
  - "docs/probes/night-detach-proof-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: tonight's soak/drain --go paths of tools/night.sh must be proven before the 00:00 tick. Done when: the proof doc exists and the double-drain defect is fixed with a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 soak/drain --go proven with stubs
- [x] #2 double drain --go refused
<!-- AC:END -->
