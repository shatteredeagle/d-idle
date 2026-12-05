---
id: TASK-1805
title: 'vaultscfix: fix the vaulttabs.json scenario rows (counts, gem quality, missed.count) and run them green'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T14:36:00Z'
labels:
  - ops
  - probe
dependencies: []
priority: medium
ordinal: 757000
card: "vaultscfix"
no_milestone: "follows vaultstatus"
branch: agent/vaultscfix
lane: later
verified: U
controls: TODO
owns:
  - "tools/provingground/scenarios/vaulttabs.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: loot.vaultTabs graduation (docs/probes/vault-tabs-graduation-2026-12-05.md). Done when vault.tabs-place and loot.filter-reveal are GREEN with writes after start 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 counts follow what a field start really records; vault.tabs-place gem gcb has a quality; missed.count rule fixed; pending removed; scenarios green on a vault-verbs d2d, two classes
<!-- AC:END -->
