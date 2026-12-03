---
id: TASK-1548
title: 'linsoak: Linux packaged-bundle 8 hour soak (didle 0.1.3)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-03T05:20:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 711000
card: "linsoak"
no_milestone: "one-off drill of a published release"
branch: agent/linsoak
lane: next
verify: live
owns:
  - "docs/probes/"
exclusive:
  - "instance:none"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 8 h run of the published 0.1.3 Linux bundle sampled every 5 min
- [ ] #2 stop/restart after 4 h, no orphans
- [ ] #3 stale pid state.json case (security review F4) run
- [ ] #4 docs/probes/bundle-linux-soak-2026-12-03.md written, drill folder cleaned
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
