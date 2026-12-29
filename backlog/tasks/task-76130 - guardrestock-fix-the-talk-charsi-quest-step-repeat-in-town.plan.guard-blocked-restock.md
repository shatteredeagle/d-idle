---
id: TASK-76130
title: 'guardrestock: fix the talk-charsi quest-step repeat in town.plan.guard-blocked-restock'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T05:02:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69507000
card: "guardrestock"
serves: "bot-pilot"
no_milestone: "owner decisions 2026-12-28"
branch: agent/guardrestock
lane: next
verify: live
verified: U
evidence: "go test -count=1 -p 1 ./internal/task ./internal/bot ok; GOOS=windows go vet ./internal/task ok"
result: "Cause (S, from the logs of 2026-12-03 and 2026-12-05, not re-run live): the line is the Optional Charsi greeting (quest.tools_of_the_trade/talk-charsi; 2 lines = task step log plus board log, one event) that ran clean and left Need true; the executor skipped it by design but worded the skip as the failure line the scenario forbids. Fix in internal/task/executor.go: the optional skip now reads optional step ran clean, nothing changed, skipped. Scenario unchanged. Offline test TestOptionalCleanRunSkipLineIsNotAFailure (Sorceress and Paladin worlds; a required step keeps the failure wording). The scenario needs a game: not verified live. U: why the Charsi talk does not start the quest in the fork for this setup hero."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "town.plan.guard-blocked-restock green in the Proving Ground"
started: 2026-12-29
owns:
  - "internal/task/executor.go"
  - "internal/task/executor_optional_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-29 14:29'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An optional step that ran clean and changed nothing is skipped with a line that is not 'ran but is still needed'
- [x] #2 Offline regression test for the optional skip, Paladin and Sorceress worlds
- [ ] #3 Live check: town.plan.guard-blocked-restock green in the Proving Ground (live check)
<!-- AC:END -->
