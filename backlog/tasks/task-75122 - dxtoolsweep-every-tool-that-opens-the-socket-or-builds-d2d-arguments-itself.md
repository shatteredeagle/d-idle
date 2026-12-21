---
id: TASK-75122
title: 'dxtoolsweep: every tool that opens the socket or builds d2d arguments itself'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:08:00Z'
updated_date: '2026-12-19T19:20:00Z'
labels:
  - ops
  - research
  - lane-ops
milestone: m-8
dependencies: []
priority: medium
ordinal: 69049000
card: "dxtoolsweep"
branch: agent/dxtoolsweep
lane: next
verified: offline
owns:
  - "docs/probes/dx-toolsweep.md"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): grep sweep doc on main; nothing to run. Original result: Sweep recorded in docs/probes/dx-toolsweep.md: 4 own-socket Go files, 7 Python/shell client implementations with 3 reply-end rules, 20 Go tools on the typed client, 14 flag-writing scripts, D7 evidence (time-scale used only by the entrypoint case arm), patch sketches for one argument builder and one Python client. Docs only, not verified live."
evidence: "grep sweep of cmd, tools, deploy at origin/main 2026-12-19; tools/preflight-local.sh; cleanup 2026-12-20: docs/probes/dx-toolsweep.md present on origin/main (checked 2026-12-20); merge 019348ffbc (agent/dxtoolsweep)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 4, NOW, 3 h. Haiku for the list, Sonnet to write the record. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a table of every file under tools/, deploy/ and cmd/ (outside internal/d2dctl) that connects to the control socket with its own code or passes d2d flags as literals: path, lane, verbs or flags used, last commit date, in use or dead (how decided)
- [x] #2 proposed follow-ups as patches in the report: one argument builder, one Python client module
- [x] #3 no file other than the record is changed
<!-- AC:END -->
