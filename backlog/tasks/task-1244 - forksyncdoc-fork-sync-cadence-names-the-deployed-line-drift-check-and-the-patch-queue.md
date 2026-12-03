---
id: TASK-1244
title: >-
  forksyncdoc: fork-sync-cadence names the deployed-line drift check and the
  patch queue
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T15:47:00Z'
updated_date: '2026-11-29T15:59:00Z'
labels:
  - docs
  - chore
milestone: m-8
dependencies: []
priority: medium
ordinal: 587000
card: "forksyncdoc"
lane: next
owns:
  - "docs/process/fork-sync-cadence.md"
exclusive: []
contracts: []
result: "docs/process/fork-sync-cadence.md: rule 2 now says the drift check watches the deployed line named in the ops repo and writes a one-line fork-sync.json (40 commits or 7 days); the banner points to the patch-queue round script and runbook in the ops repo. Docs only, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the drift check only watched didle/rebase-* and missed the deployed integration line (194 behind); the ops repo now has a deployed-line check and a patch-queue rebase script (branch agent/forksync there). Done when: the public cadence doc says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork-sync-cadence.md rule 2 says the drift check watches the deployed line (ops tools/fork/current-line) and writes fork-sync.json
- [x] #2 status banner points to the ops runbook and tools/fork/rebase.sh
<!-- AC:END -->
