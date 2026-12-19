---
id: TASK-75129
title: 'fkdevctlopt: a CMake option that leaves the control channel out'
status: Proposed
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
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/dx-fkdevctlopt.md"
exclusive:
  - "fork-branch:dx-devctl-option"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 12, NOW, 3 h. FORK WORK (see fkline): record only in this repo. Offering it upstream is decision D3 and needs the owner's go; this card does not. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 one option, default ON in the fork, written the way the maintainer's other options are; with it OFF the app builds, --devctl answers with a clear not-built error and exit code, --headless without the channel is supported or refused with a message (say which and why); both configurations build in the fork's CI; no verb changes
- [ ] #2 the commit contains nothing of d.idle so it can be offered as it stands (decision D3); the record says so and names the files touched
- [ ] #3 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
