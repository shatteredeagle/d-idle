---
id: TASK-1571
title: 'linsoak4: Linux packaged-bundle 8 hour soak (didle 0.1.4 draft)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T15:05:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 719000
card: "linsoak4"
no_milestone: "one-off drill of a draft release"
branch: agent/linsoak4
lane: next
owns:
  - "docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md"
exclusive:
  - "instance:none"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 8 h run of the draft 0.1.4 Linux bundle with --background, status --json every 10 min
- [ ] #2 kill -9 at 2 h and stop/restart at 4 h checked for orphans and hero progress
- [ ] #3 token count, log cap and RSS recorded; doc written, soak folder deleted
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
