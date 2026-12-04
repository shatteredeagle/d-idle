---
id: TASK-1602
title: >-
  readytown: dark-launch readiness test of town.plan, quests.stepExec,
  loot.vaultTabs, items.advisor
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T02:41:00Z'
updated_date: '2026-12-04T10:03:00Z'
labels:
  - docs
  - probe
dependencies: []
priority: medium
ordinal: 730000
card: "readytown"
no_milestone: "one-off readiness test report"
branch: agent/readytown
lane: next
verified: live
result: "Verified live on the lab (CHEATED scenario rows plus EARNED A/B, seeds 310-311, one seed per arm). town.plan: stage 2 scenario set not green, stages 3 and 4 clean in the earned A/B, stage 5 FAIL (hard potion-not-drunk). quests.stepExec: cain.scroll, cain.read, assemble green, duriel RED 0/4 and RED with the knob off too. loot.vaultTabs: go test green, ops vault check clean, three scenarios RED on count assertions of never-run rows. items.advisor: wiring exists on main, only the d2-sme review is open. No default or data changed. See the probe doc."
evidence: docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md
owns:
  - "docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Test and report only; no default or data changes. Result: see the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.plan stage 2 scenarios and A/B earned runs measured
- [x] #2 quests.stepExec four scenarios 2 of 3 plus earned Act 1 A/B
- [x] #3 loot.vaultTabs go test, tab scenarios, lab drop run
- [x] #4 items.advisor wiring checked, advice lines listed per class
- [x] #5 report doc with per-switch verdicts written
<!-- AC:END -->
