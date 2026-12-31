---
id: TASK-1045
title: 'act2handin: the Act 2 task nodes follow the hand-in quest bits'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-27T13:22:00Z'
updated_date: '2026-11-27T13:49:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 507000
card: "act2handin"
lane: parked
evidence: "merge e1bf805a5e on origin/main changed files under the card owns (git diff --name-only e1bf805a5e^1 e1bf805a5e); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/task/act2.go"
  - "internal/task/act2handin.go"
  - "internal/task/act2handin_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Live: a drill hands in kill, Tyrael, Jerhyn, Meshif and ends with bit 0x0001); closed by board-drift-1229d after a git check of the merge. Earlier result: The Duriel and Act 2 hand-in nodes now read the Seven Tombs quest bits from the questspec rows: Tyrael is done on his bits, Jerhyn runs after Tyrael and before Meshif, Meshif waits for the Jerhyn bit; without a raw word the old stage checks apply; unit tests on two builds, not verified live. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live a drill hands in kill, Tyrael, Jerhyn, Meshif and ends with bit 0x0001. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "drill on the lab hands in kill, Tyrael, Jerhyn, Meshif in order and ends with quest bit 0x0001; success = row GREEN with the three hand-in log lines; Act 2 earned evidence stays frozen behind a green Paladin Act 1"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): frozen scope (cheated Act 2 drill, freeze 2026-12-14): no longer progress evidence; reopen when the freeze lifts, else keep as a regression test"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tyrael's node is done on his bits, not on the stage
- [x] #2 Jerhyn's node runs after Tyrael and before Meshif, whatever the Act 2 word says
- [x] #3 Must-fail tests replay 0x0004, 0x0024, +0x2000, +0x0010, 0x0001 on two builds
- [ ] #4 Live: a drill hands in kill, Tyrael, Jerhyn, Meshif and ends with bit 0x0001
<!-- AC:END -->
