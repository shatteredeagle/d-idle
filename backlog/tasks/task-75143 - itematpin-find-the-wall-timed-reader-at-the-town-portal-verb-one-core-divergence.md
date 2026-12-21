---
id: TASK-75143
title: 'itematpin: find the wall-timed reader at the town-portal verb (one-core divergence)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:13:00Z'
labels:
  - bot
  - bug
  - lane-core
milestone: m-14
dependencies:
  - TASK-75111
priority: medium
ordinal: 69070000
card: "itematpin"
branch: agent/journalfix
lane: next
verified: offline
owns:
  - "internal/d2dctl/journal.go"
  - "cmd/d2bot/d2dwire.go"
exclusive: []
contracts: []
result: "Journal caller chain merged (0031d458d6); cause named by reading and confirmed by drvspike (TASK-75154): the guard registration goroutine (loop.go go r.guard) raced the acting goroutine. Fixed by guardreg (TASK-75157); the pinned runs of stretch 3 (TASK-75169) and stretch 5 (TASK-75177) agree with the plain run through all game boundaries. Closed by backlog cleanup 2026-12-20. Headless d2d, not the live game."
evidence: "0031d458d6 (journal caller chain); docs/probes/drvspike.md (record 169580 is the guard registration race); docs/probes/sr-p5-t6-stretch3.md (one-core D vs F identical, the end included)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From sr-p5-t6-stretch section 4 (V, reproduced twice): pinned to one core, the run skips the full snapshot read that the plain run does after 'key i' and 'step 18' and goes straight to 'debug itemat 127' from main.d2dPortal.func1 (cmd/d2bot/d2dwire.go:271); reader goroutine off the stepping goroutine or a cache is the candidate (U). The two same-core runs st2-C and st2-D diverge at record 79250, cause U. journal.go is also owned by journalloud (TASK-75111) and statemask (TASK-75110): sequence them. Lab note: the run is headless d2d on the worker host. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the journal site records the caller chain, not only the top frame
- [x] #2 rerun AUTOLOOT=on PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2 and name the goroutine that issues the state read in the plain run at record 169580 (game 2, tick 13785, after key i and step 18)
- [x] #3 the pinned and the plain run agree through that record
<!-- AC:END -->
