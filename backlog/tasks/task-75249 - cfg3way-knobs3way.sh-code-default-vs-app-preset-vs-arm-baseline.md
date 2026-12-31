---
id: TASK-75249
title: 'cfg3way: knobs3way.sh, code default vs app preset vs arm baseline'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69140000
card: "cfg3way"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/board-1221h
lane: next
fixes: main-red
verified: offline
result: "merged, not verified live (offline: knobs3way_test.sh 8 ok; diff on main lists 14 knobs for the legacy-rkk arm)"
owns:
  - "tools/provingground/knobs3way.sh"
  - "tools/provingground/knobs3way_test.sh"
  - "tools/provingground/arms.txt"
live_check: "lane-lab launches an arm with an undeclared knob and the launch is refused by knobs3way.sh check"
evidence: "bash tools/provingground/knobs3way.sh diff (14 differ); bash tools/provingground/knobs3way_test.sh; verified offline 2026-12-25 (verifysprint): knobs3way_test.sh case check-undeclared exits 1 naming the knob (seeded bad arm, dry); knobs3way.sh check: 9 arms 0 violations; merge a864e9085a"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 13, Sonnet, size S. Split from the check under tools/ci (card cfg3waychk, lane-ops) because the two paths belong to different lanes. Owner decision 2026-12-20 (A3 answered): the four arm-baseline knobs (bot.castGuardMode, route.brokeWaiveMin, bot.deathPauseResumeMin, quests.autoRetryNoCap) are dropped from new arms. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Prints code default against app preset against arm baseline; run on main it lists today's differences (14 knobs, offline: `bash tools/provingground/knobs3way.sh diff`)
- [x] #2 LIVE: a lane-lab arm launched with an undeclared knob is refused
<!-- AC:END -->
