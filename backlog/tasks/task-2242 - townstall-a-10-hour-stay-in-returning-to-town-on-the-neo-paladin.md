---
id: TASK-2242
title: 'townstall: a 10 hour stay in Returning to town on the Neo Paladin run'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 802242
card: "townstall"
no_milestone: "from the trace detector findings (docs/probes/trace-detectors-2026-12-05.md); the coordinator picks the milestone"
branch: agent/townstall
verified: offline
owns:
  - "docs/probes/townstall-2026-12-05.md"
exclusive: []
contracts: []
result: "Done (offline, log read): cause named in docs/probes/townstall-2026-12-05.md (V): no stall, the owner stopped the bot and the old detector kept the stay open across 10 hours with no process; fixed in internal/tracedetect (TestStayEndsWithTheProcess, fixture neo-stop.txt). A town stall watchdog also exists (bot.townStallMin, commit 20119014c5). Closed by bclean-todo1 2026-12-20."
evidence: "docs/probes/townstall-2026-12-05.md; go test -p 1 ./internal/tracedetect (per the doc); commit 20119014c5"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: d2why -detect phase_time on the Neo run log: 36240 s in one resupplying stay with the activity Returning to town (U: an overnight stall or a sleeping laptop). Done when: the log around the stay is read, the cause named (sleep, a stuck action or a lost state line), and a watchdog or a log line is proposed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause named with evidence
- [x] #2 Fix or log-line card proposed
<!-- AC:END -->
