---
id: TASK-44200
title: 'runegap: Mac run-E sampling gap since 17:11 (finding)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-10T22:40:00Z'
labels:
  - watch
  - research
milestone: m-5
dependencies: []
priority: high
ordinal: 44200000
card: "runegap"
branch: agent/runegap
lane: next
verified: U
owns:
  - "docs/probes/mac-run-e-gap-2026-12-10.md"
exclusive: []
contracts: []
result: "docs/probes/mac-run-e-gap-2026-12-10.md: macsoak.sh died 17:11:20 (unbound variable lastnote, set -u), no samples since, game side alive; run-E invalid from 17:11; read-only, nothing changed on the Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: run-E stopped writing samples after 17:11. Done when: the doc names the cause and gives a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc states whether the harness is alive and why samples stopped
- [x] #2 Doc explains the d2d relaunches and the verdict
<!-- AC:END -->
