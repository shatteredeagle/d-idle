---
id: TASK-52900
title: 'meshverify: independent verification of the Meshif boat landing PR candidate'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-11T02:50:00Z'
updated_date: '2026-12-15T20:50:00Z'
labels:
  - docs
  - readonly
  - lane-lab
dependencies: []
priority: medium
ordinal: 52900000
card: "meshverify"
no_milestone: "verification of an upstream PR candidate"
branch: agent/meshverify
result: "closed: verdict PASS WITH CHANGES recorded; the PR merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md)."
lane: next
verified: offline
evidence: "docs/probes/meshif-pr-verification-2026-12-10.md; docs/upstream/pack-inventory-2026-12-17.md"
owns:
  - "docs/probes/meshif-pr-verification-2026-12-10.md"
  - "tools/emu/mv_actarm.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus verifier for prnext (task-52500): PASS / PASS WITH CHANGES / FAIL. Done when the verification doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 act-change arm FUN_0053acc0 run in the emulator
- [x] #2 every oracle stub checked against the real path
- [x] #3 before/after differential re-run on fresh builds, plus 8 more seeds
- [x] #4 diff scope, wording, identity and other act hops checked; verdict with evidence lines
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). closed: verdict PASS WITH CHANGES recorded; the PR merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md).
