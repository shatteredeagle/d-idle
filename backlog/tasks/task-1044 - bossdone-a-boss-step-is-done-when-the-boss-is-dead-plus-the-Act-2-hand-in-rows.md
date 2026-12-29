---
id: TASK-1044
title: >-
  bossdone: a boss step is done when the boss is dead, plus the Act 2 hand-in
  rows
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-27T13:07:00Z'
updated_date: '2026-11-27T13:34:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 506000
card: "bossdone"
lane: parked
evidence: "merge a3b66f2e01 on origin/main changed files under the card owns (git diff --name-only a3b66f2e01^1 a3b66f2e01); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/bot/stepexec.go"
  - "internal/bot/task.go"
  - "internal/bot/bossdone_test.go"
  - "data/questspec/act2.json"
  - "data/questspec/caps/"
  - "docs/design/stepexec-p9.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Live: drill.act2.duriel.stepexec passes the kill step and the hand-in on the lab); closed by board-drift-1229d after a git check of the merge. Earlier result: A boss kill step now reads its postcondition from game state (seen kill, dead unit, or the quest word bit in the data row), so a boss the general fight killed counts as done; Act 2 hand-in rows for Tyrael, Jerhyn and Meshif are data, bits from the d2d port; unit tests on two classes, not verified live. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live drill.act2.duriel.stepexec passes the kill step and the hand-in on the lab. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
live_check: "drill.act2.duriel.stepexec on the lab: success = row ends with record 14 = 0x0001 (kill step and hand-in rows for Tyrael, Jerhyn, Meshif done); a GREEN 3/3 Paladin exists in docs/probes/act2-integration-2026-12-13.md but whether the row asserts the 0x0001 end state is not confirmed here (act2-duriel-2026-12-13.md rep1 ends 0x292c)"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): frozen scope (cheated Act 2 drill, freeze 2026-12-14): no longer progress evidence; reopen when the freeze lifts, else keep as a regression test"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Lab drill act2drill5 (docs/probes/act2-stepexec-drill-2026-11-27.md): Duriel killed by the general fight, then the boss step stalls on boss not found. Done when the kill step counts a dead boss and the hand-in rows exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A boss kill step reads its postcondition from game state (seen kill, dead unit, or the quest word bit from data), so a boss killed earlier counts as done instead of boss not found
- [x] #2 Act 2 hand-in rows after Duriel (Tyrael, Jerhyn, Meshif) are data rows of the existing talk kind, the last post is the record 14 completion
- [x] #3 Must-fail tests: boss already dead is done, boss alive is fought, two builds
- [ ] #4 Live: drill.act2.duriel.stepexec passes the kill step and the hand-in on the lab
<!-- AC:END -->
