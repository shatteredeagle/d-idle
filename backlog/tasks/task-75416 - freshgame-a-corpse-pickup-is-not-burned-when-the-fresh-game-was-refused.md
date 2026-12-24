---
id: TASK-75416
title: 'freshgame: a corpse pickup is not burned when the fresh game was refused'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T18:26:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: low
ordinal: 69236000
card: "freshgame"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/freshgame
lane: next
verify: live
verified: offline
result: "merged, not verified live: a refused fresh game keeps the corpse pickup pending with 0 tries and retries after the wait"
evidence: "go test -short -p 1 ./internal/bot ok; TestCorpseResetRetriesRefusedFreshGame; preflight-local clean; merge 14b2587429 of agent/freshgame on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned run: no 'fresh game ignored' followed by a pickup that gives up (not seen in the 2026-12-18 logs)"
owns:
  - "internal/bot/farmreset.go"
  - "internal/bot/corpsereset.go"
  - "internal/bot/freshgame_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
fbrecover review section 5, L1 (U, not seen in logs): farmreset.go:272-281 returns nil without a new game and corpsereset.go:94-98 then burns the pickup's tries. Offline fix with a fake clock; touches no hot file. Row R-low.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 when startFreshGameDiff returns nil because a game is in flight or ended under 5 s ago, resetForCorpse keeps the pickup pending without spending a try, and retries after the wait
- [x] #2 test with a fake clock for both branches (in flight, ended 3 s ago)
- [ ] #3 Live check: earned run: no 'fresh game ignored' followed by a pickup that gives up (not seen in the 2026-12-18 logs) (live check)
<!-- AC:END -->
