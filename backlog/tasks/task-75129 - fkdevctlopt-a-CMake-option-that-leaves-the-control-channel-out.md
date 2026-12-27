---
id: TASK-75129
title: 'fkdevctlopt: a CMake option that leaves the control channel out'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
priority: medium
ordinal: 69056000
card: "fkdevctlopt"
branch: agent/fkdevctlopt
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
controls: TODO
owns:
  - "docs/probes/dx-fkdevctlopt.md"
exclusive:
  - "fork-branch:dx-devctl-option"
contracts: []
partial: true
partial_reason: "no CI in the fork to build both configurations; built by hand, test set not re-run"
result: "D2D_DEVCTL option (default ON) built OFF and ON on the fork line, OFF on upstream main too; --devctl not built exits 2, --headless needs --scenario. Not run in a CI (none known) and the test set not re-run: not verified live. Not offered upstream (D3)."
evidence: "docs/probes/dx-fkdevctlopt.md; fork dx-devctl-option 4eb82d5d5, dx-devctl-option-up 284941031 (private remote ls-remote)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 12, NOW, 3 h. FORK WORK (see fkline): record only in this repo. Offering it upstream is decision D3 and needs the owner's go; this card does not. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 one option, default ON in the fork, written the way the maintainer's other options are; with it OFF the app builds, --devctl answers with a clear not-built error and exit code, --headless without the channel is supported or refused with a message (say which and why); both configurations build in the fork's CI; no verb changes
- [x] #2 the commit contains nothing of d.idle so it can be offered as it stands (decision D3); the record says so and names the files touched
- [x] #3 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
