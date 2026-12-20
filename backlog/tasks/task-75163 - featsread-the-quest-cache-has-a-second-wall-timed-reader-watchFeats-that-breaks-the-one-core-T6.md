---
id: TASK-75163
title: 'featsread: the quest cache has a second, wall-timed reader (watchFeats) that breaks the one-core T6'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T21:57:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69085000
card: "featsread"
branch: agent/featsread
lane: next
verified: U
owns:
  - "cmd/d2bot/automation.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/automation_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "box 3 not met: the fixed bot still diverges in 2 of 2 clean pairs at a guard-watch fire (f3) or the known boundary poll (f2); the guard card owns the rest"
result: "watchFeats now reads on the stepping goroutine under lockstep (Clock.Watch, 30 s of virtual time, registered synchronously), wall ticker unchanged on a wall clock; tests with a fake watcher. NOT verified as the cause of the one-core divergence: the unfixed bot (f0 pair, B pinned, chain depth 14) diverged at a skipped dump quests whose chain is the GUARD (guardOnce>tripDueNow>holdForReward>questRewardPending), no watchFeats frame; the fixed bot shows a guard-watch fire missing in B (f3, record 371915). Box 3 open: not identical to the plain run in 2 of 3 pairs. Headless d2d only, no game window."
evidence: "go test -p 1 -run WatchFeats ./cmd/d2bot; pairs f0 (unfixed), f1 (void: port 8480 clash), f2 and f3 (fixed), pair.sh as in sr-p5-t6-stretch2, PAR=1 AUTOLOOT=on PIN_RUN=B PIN_CPU=3 D2DCTL_JOURNAL_CHAIN=1, run dir det-st2 on the worker host"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
t6stretch2 section 3: one-core run E diverges at record 96495 (game 2 tick 1826): A issues dump quests, E skips it because the cache was still fresh; cause U, candidate watchFeats. Overlaps guardreg (TASK-75157: guard goroutine registration) and drvspike (off-loop goroutines).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 find the second reader of the quest cache (journal chain: raise the chain depth for the dump quests site or add the goroutine's first frame; rerun AUTOLOOT=on PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2 twice)
- [x] #2 watchFeats (d2dbackend.go:339, a 30 s wall ticker) takes its reading on the stepping goroutine under lockstep, or is skipped in a deterministic run (flag), keeping the 200 ms quest cache on the virtual clock
- [ ] #3 a pinned run is identical to the plain run through the last checkpoint of the first 5 games' worth of records
<!-- AC:END -->
