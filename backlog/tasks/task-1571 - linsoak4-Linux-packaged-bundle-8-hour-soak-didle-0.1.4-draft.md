---
id: TASK-1571
title: 'linsoak4: Linux packaged-bundle 8 hour soak (didle 0.1.4 draft)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T15:05:00Z'
updated_date: '2026-12-03T23:17:00Z'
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
result: "VERIFIED LIVE: draft didle-0.1.4 Linux bundle ran 8 h with --background (hero clvl 1 to 10, no crash, token count 0, d2bot.log rotated at 10 MiB, stop+restart keeps hero, no orphans after stop). kill -9 of the launcher leaves d2dview+d2d (bots exit) until the next start sweeps them. Doc docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md"
evidence: "docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 8 h run of the draft 0.1.4 Linux bundle with --background, status --json every 10 min
- [x] #2 kill -9 at 2 h and stop/restart at 4 h checked for orphans and hero progress
- [x] #3 token count, log cap and RSS recorded; doc written, soak folder deleted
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
