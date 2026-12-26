---
id: TASK-75411
title: 'codegraphdoc: codegraph verdict doc from the measurement worker reports'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T18:23:00Z'
updated_date: '2026-12-22T19:18:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69232000
card: "codegraphdoc"
no_milestone: "coordinator ready list 2026-12-22"
branch: agent/codegraphdoc
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
verified: offline
result: "verdict doc written: tally of pilot and deploy measurements, coordinator summary checked (71 s init not matched: 42.6 to 47 s measured; no repo record of use on elapsed-clock, sltables, doorbench), decision card text proposed (keep as optional helper); offline, not verified live"
live_check: "owner reads the verdict and says keep or drop the helper"
owns:
  - "docs/process/codegraph-verdict-2026-12-22.md"
exclusive: []
contracts: []
evidence: docs/process/codegraph-verdict-2026-12-22.md from docs/research/codegraph-pilot-2026-12-21.md, codegraph-deploy-2026-12-21.md, docs/agents/codegraph.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/codegraph-verdict-2026-12-22.md tallies the codegraph measurement (useful, not useful, init cost) with V/S/U tags and proposes a decision card (keep as optional helper)
- [ ] #2 Live check: owner reads the verdict and says keep or drop the helper (live check)
<!-- AC:END -->
