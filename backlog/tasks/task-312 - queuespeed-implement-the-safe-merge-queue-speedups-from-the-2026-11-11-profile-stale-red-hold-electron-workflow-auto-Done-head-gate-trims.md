---
id: TASK-312
title: >-
  queuespeed: implement the safe merge-queue speedups from the 2026-11-11
  profile (stale red hold, electron workflow, auto-Done head, gate trims)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-11T17:14:00Z'
updated_date: '2026-11-27T02:03:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 215000
card: "queuespeed"
branch: agent/board-1220n
owns:
  - "docs/process/queuespeed.md"
exclusive: []
contracts: []
result: "Steps 1 to 3 deployed; the median-gap goal (under 90 s) NOT met (docs-only merges 2026-12-20 ran about 3 min apart, hygiene preflight about 157 s). Step 4 (read timings, decide gate trims) moves to the lane-ops profile card queuespeed2. Owner 2026-12-20."
lane: "later"
live_check: "read result.timings of the last 24 h of queue items (tools/ops.sh run mergeq.sh list), decide trims a, b, e, record in docs/research/merge-queue-profile-2026-11-11.md"
lane_note: "needs-triage: ops-repo card (tools/mergeq.py): was MERGE_TIMINGS=1 collected for a day and were gate trims a, b, e decided? The profile doc (docs/research/merge-queue-profile-2026-11-11.md) says the phase split is unmeasured; the queue log is outside this repo and I could not read it"
partial: true
partial_reason: "closed or moved by the coordinator on the owner answers of 2026-12-20 (Verify walk-through); the unticked live boxes were not run"
evidence: "owner answer in chat 2026-12-20 (Verify walk-through)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer of docs/research/merge-queue-profile-2026-11-11.md. Done when the ordered plan steps 1 to 4 are in and the median gap between queued items is under 90 s.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Stale red hold cleared and red_hold made self-healing (ops repo, tools/mergeq.py)
- [x] #2 Only the ci workflow of main holds the queue; desktop-electron reported, not blocking
- [x] #3 Auto-Done follow-up push counted as an in-flight head or folded into the next merge
- [ ] #4 Measure with MERGE_TIMINGS=1 for a day, then decide gate trims (a, b, e)
<!-- AC:END -->
