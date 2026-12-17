---
id: TASK-245
title: 'firsthour: fresh Paladin 60 realtime minutes at 1x daily table'
status: Verify
assignee:
  - live-agent
created_date: '2026-11-10T16:55:00Z'
labels:
  - ops
  - drill
  - lane-ship
milestone: m-4
dependencies: []
priority: high
ordinal: 183000
card: "firsthour"
owns:
  - "docs/first-hour.md"
  - "cmd/d2firsthour/"
  - "tools/firsthour.sh"
  - "docs/probes/firsthour.md"
exclusive: []
contracts: []
result: "tooling built and fixture-tested (cmd/d2firsthour, tools/firsthour.sh); NOT run live, no daily rows yet; AC1 stays open Remaining (live): AC 1 daily table. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: daily table logged fresh Paladin, 60 realtime minutes at 1x clvl, kills, gold, chickens, zone entries."
lane: next
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the headline metric (user-approved 2026-11-10) that makes sessions comparable. Done when: the table has three consecutive daily rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 daily table logged: fresh Paladin, 60 realtime minutes at 1x: clvl, kills, gold, chickens, zone entries
<!-- AC:END -->
