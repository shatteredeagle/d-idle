---
id: TASK-75151
title: >-
  laneworker: supervise.sh worker opens a card's worker as a tab in the lane
  space and settles it when done
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T19:07:00Z'
updated_date: '2026-12-20T06:30:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 69075000
card: "laneworker"
branch: agent/laneworker
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verified: U
result: "(APP = the app binary, a host value) worker and worker-done implemented and tested offline with a stub app (boxes 1 to 3); NOT verified live (box 4 open). Live check for the coordinator: (1) $APP do space.new '{\"name\":\"lane-zz\",\"folder\":\"$HOME/code/d2lod-wt/coordinator\",\"focus\":false}' on a throwaway space, mkdir a worktree dir ~/code/d2lod-wt/zzcard; (2) LANESUP_APP_BIN=$APP tools/lanes/supervise.sh worker --dry-run zz zzcard, then without --dry-run: $APP ls shows tab zzcard in lane-zz and the owner sees it nested under the lane row; (3) worker-done zz zzcard: ls shows settled true, tab still present and its terminal running; (4) close the throwaway space with space.close."
partial: true
partial_reason: "filed by the board batch; the work happens on its own branch"
evidence: "bash tools/lanes/supervise_test.sh (stub app) ok; bash -n clean; cleanup 2026-12-20: kept Verify, offline stub-app test only; the live check needs the app and a lane session, nothing in the night logs covers it."
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
live_check: "Lane-lab check from the result text: start a worker through the app with space.new and settle it with worker-done; needs the app binary on the lab Mac or the dev box (box 4 open)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: workers briefed per card are invisible in the app today; the sidebar can only show them if they are tabs of the lane space. Done when a worker for one card shows as a tab with its state and folds away when finished. Depends on lanetag (same file, one branch at a time). The sidebar row drawing is a separate repo and not in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 supervise.sh worker <lane> <card> opens a tab named <card> in the lane's space with the card's worktree as folder (app tab.new), refuses past 3 open workers per lane, and has --dry-run
- [x] #2 supervise.sh worker-done <lane> <card> settles the tab (app tab.settle); the tab keeps running
- [x] #3 supervise_test.sh covers open, cap, done and dry-run with a stub app binary
- [ ] #4 one live check with a throwaway session on a hidden test space shows the tab nested under the lane row and settled afterwards; result says verified live or not
<!-- AC:END -->
