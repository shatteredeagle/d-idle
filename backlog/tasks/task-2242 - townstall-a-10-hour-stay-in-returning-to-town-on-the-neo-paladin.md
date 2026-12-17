---
id: TASK-2242
title: 'townstall: a 10 hour stay in Returning to town on the Neo Paladin run'
status: To Do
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
lane: next
verified: U
owns:
  - "docs/probes/townstall-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: d2why -detect phase_time on the Neo run log: 36240 s in one resupplying stay with the activity Returning to town (U: an overnight stall or a sleeping laptop). Done when: the log around the stay is read, the cause named (sleep, a stuck action or a lost state line), and a watchdog or a log line is proposed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause named with evidence
- [ ] #2 Fix or log-line card proposed
<!-- AC:END -->
