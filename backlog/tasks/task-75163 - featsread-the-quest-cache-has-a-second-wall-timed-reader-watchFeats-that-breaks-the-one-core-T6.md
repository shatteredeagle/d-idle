---
id: TASK-75163
title: 'featsread: the quest cache has a second, wall-timed reader (watchFeats) that breaks the one-core T6'
status: Done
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
verified: offline
owns:
  - "cmd/d2bot/automation.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/automation_test.go"
exclusive: []
contracts: []
result: "merged (21ec69ea33): watchFeats reads on the stepping goroutine under lockstep (Clock.Watch, 30 s virtual). Box 3 met with guardreg also on main: the pinned runs of stretch 3 (TASK-75169) and stretch 5 (TASK-75177) are identical to the plain run through all four game boundaries. Closed by backlog cleanup 2026-12-20. Headless d2d, not the live game."
evidence: "merge 21ec69ea33; docs/probes/sr-p5-t6-stretch3.md and sr-p5-t6-stretch5.md (pinned runs identical with the plain run through all game boundaries; featsread named among the six fixes in stretch 5)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
t6stretch2 section 3: one-core run E diverges at record 96495 (game 2 tick 1826): A issues dump quests, E skips it because the cache was still fresh; cause U, candidate watchFeats. Overlaps guardreg (TASK-75157: guard goroutine registration) and drvspike (off-loop goroutines).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 find the second reader of the quest cache (journal chain: raise the chain depth for the dump quests site or add the goroutine's first frame; rerun AUTOLOOT=on PIN_RUN=B PIN_CPU=3 ./pair.sh x d2bot 23 60000 40m 2 twice)
- [x] #2 watchFeats (d2dbackend.go:339, a 30 s wall ticker) takes its reading on the stepping goroutine under lockstep, or is skipped in a deterministic run (flag), keeping the 200 ms quest cache on the virtual clock
- [x] #3 a pinned run is identical to the plain run through the last checkpoint of the first 5 games' worth of records
<!-- AC:END -->
