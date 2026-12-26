---
id: TASK-75886
title: >-
  capenforce: per-arm cap env in the lab launcher and an enforced stop at the
  minute-600 read (stopread.sh)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T07:06:00Z'
updated_date: '2026-12-26T08:21:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69403000
card: "capenforce"
no_milestone: "lab cards of the first recipe night"
branch: agent/capenforce
verify: live
live_check: 'next recipe night: a non-sentinel arm is stopped at its vmin-600 read by stopread.sh enforce and a capped arm ends at ANDY_CAP_VMIN'
lane: next
verified: offline
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/stopread.sh"
  - "tools/provingground/stopread_test.sh"
exclusive: []
contracts: []
result: stopread.sh enforce stops a non-sentinel arm by its agentreap record at the minute-600 read (sentinel never, undecided never); ANDY_CAP_VMIN caps a run at a virtual minute in andyrecert.sh; fake-clock tests in stopread_test.sh pass; input keys checked against a stored SIGNALS.min600.json (results.json carries none of them). Not verified live; the recipe launcher (outside the repo) must export ANDY_CAP_VMIN and lane-lab must run stopread.sh enforce
evidence: "bash tools/provingground/stopread_test.sh: all ok; stopread.sh read on a copy of night-2026-12-24-AF SXNC26403 SIGNALS.min600.json -> READ1 game_min 600 continue"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner stop-and-cap decision 2026-12-25 stands but the tooling does not enforce it: RN1 (2026-12-26) ran every arm to the row budget (about 6000 vmin) with no cut at vmin 600 because stopread.sh is advisory (never kills, fields U) and the launcher has no per-arm cap env. Coordinator accepted both deviations for RN1 only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/andyrecert.sh honours a per-arm virtual-minute cap env (e.g. ANDY_CAP_VMIN, default today's row budget) and the recipe launcher passes the group's cap_virtual_min
- [x] #2 stopread.sh group/read STOPS (by exact pid of the arm it registered, never pkill) a non-sentinel arm at the minute-600 read when the read decides, with a fake-clock test in tools/provingground/stopread_test.sh; the results.json field names it reads are checked against a real results.json
- [ ] #3 live: on the next recipe night the launcher exports ANDY_CAP_VMIN per arm, stopread.sh enforce runs on the group at minute 600 and stops a non-sentinel arm (sentinel keeps running)
<!-- AC:END -->
