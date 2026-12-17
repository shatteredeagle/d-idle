---
id: TASK-74993
title: 'srgate: scenario-runner gate for monster-block r4 and death-corpse r3'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T22:06:00Z'
updated_date: '2026-12-17T22:38:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68985000
card: "srgate"
no_milestone: "owner order 2026-12-17"
branch: agent/sr-gate
lane: now
epic: epic-scenariorunner
verified: U
result: "GO for both claims on the world-tier scenario runner (melee, Normal for monster block; Nightmare band for death corpse): every same-binary pair identical; controls identical; first change is an affected-row monster (r4) or only pl.own, experience lost 3 against 4 (r3). Missile path, Nightmare/Hell block, other NoShldBlock rows not covered. Verified by runs of three built binaries (base and two arms), no live game."
evidence: "docs/probes/sr-gate-monster-block-death-corpse.md section 4 (digests) and 8 (commands); fork branches gate-base c53141a5e, gate-mb-r4 536a941bc, gate-dc-r3 178f4efed on the private remote"
controls: "n/a: a gate record, no gameplay change"
owns:
  - "docs/probes/sr-gate-monster-block-death-corpse.md"
exclusive:
  - "fork-branch:scenario-runner"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replaces the parked live-bot detmb gate.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hash gate verdicts per claim with commands and digests
<!-- AC:END -->
