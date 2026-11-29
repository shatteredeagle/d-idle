---
id: TASK-1173
title: 'mgmtproof: synthetic proof of ui.managementFast on a sandbox clone'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:17:00Z'
updated_date: '2026-11-29T00:31:00Z'
labels:
  - watch
  - probe
milestone: m-9
dependencies: []
priority: medium
ordinal: 552000
card: "mgmtproof"
lane: next
owns:
  - "docs/probes/managementfast-synthetic-2026-11-28.md"
exclusive: []
ship: on
evidence: "log line player take done (how=verb) and answer how:fast on the sandbox clone"
result: "Synthetic run on pal19: equip, unequip, drop, recall PASS; stash/take/gold fall back to the queue; identify, Vault recall button, scenarios not run. Verdict: not enough to graduate the knob. Verified live on the clone (docs/probes/managementfast-synthetic-2026-11-28.md)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user policy 2026-11-28, synthetic proof replaces a human click. Done when: the probe doc has the table and verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scripted viewer API run on the sandbox clone recorded
- [x] #2 Real dashboard buttons clicked headless, screenshots kept
- [x] #3 Verdict on graduating the knob written
<!-- AC:END -->
