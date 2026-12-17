---
id: TASK-1548
title: 'linsoak: Linux packaged-bundle 8 hour soak (didle 0.1.3)'
status: Done
verified: offline
assignee:
  - live-agent
created_date: '2026-12-03T05:20:00Z'
updated_date: '2026-12-03T13:59:00Z'
labels:
  - bot
  - drill
  - lane-lab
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
result: "VERIFIED LIVE: published didle-0.1.3 Linux bundle ran 8 h (hero level 1 to 10, no launcher/bot crash, 112 planned fresh-game d2d cycles, stop and restart at 4 h left no orphans). 0.1.3 has no --background/status/stop; token found in d2bot.log; kill -9 launcher leaves a playing orphan bot. Doc docs/probes/bundle-linux-soak-2026-12-03.md"
evidence: "docs/probes/bundle-linux-soak-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 8 h run of the published 0.1.3 Linux bundle sampled every 5 min
- [x] #2 stop/restart after 4 h, no orphans
- [x] #3 stale pid state.json case (security review F4) run
- [x] #4 docs/probes/bundle-linux-soak-2026-12-03.md written, drill folder cleaned
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
