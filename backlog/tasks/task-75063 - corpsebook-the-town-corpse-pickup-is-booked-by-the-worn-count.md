---
id: TASK-75063
title: 'corpsebook: the town corpse pickup is booked by the worn count'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T15:00:00Z'
updated_date: '2026-12-18T16:18:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: high
ordinal: 69014000
card: "corpsebook"
branch: agent/corpsebook
lane: now
verified: live
owns:
  - "internal/bot/corpsereset.go"
  - "internal/bot/corpsereset_test.go"
  - "cmd/d2bot/corpsewire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/corpsewire_test.go"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): town corpse pickup booked by the worn count: \"corpse: recovered in town\" 2571 lines in 74 earned arm logs, \"not found in town, giving up\" only 3 (GR1, GR2, RK6176C), and 0 \"chores poverty rebuild after failed retrieval\"; the review before the fix had 0 of 192 recovered. Original result: merged, not verified live. Build-specific: none (worn counts only; tests run Paladin and Sorceress). The settle wait now runs on the env clock through the package var corpseClock in cmd/d2bot/corpsewire.go; d2dbackend.go sets it (one line, corpseClock = be.Clock, before the deps literal; owns widened by the coordinator 12-18; that line has no test of its own). Earned-run check: grep 'corpse: recovered in town' in the bot log after a death with a failed field retrieval, no 'not found in town, giving up', the death-log record has retrieved true, and no 'chores poverty rebuild after failed retrieval' after the pickup."
evidence: "go vet + go test -p 1 ./internal/bot ./cmd/d2bot green; TestCorpseResetAfterFailedTriesAndTakenInTown (late gear, 2 classes), TestTakeCorpseSettleStepsTheEnvClock, TestCorpseRetrievedDropsThePovertyTripAndMarksTheRecord; cleanup 2026-12-20: grep in the arm bot logs of night-2026-12-18-L (writes after start 0); merge 7417360273 (agent/corpsebook)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D, branch agent/fbrecover). Finding 1 (V, GK 6150-6152): the fresh-game town pickup returned the worn set in 192 of 192 resets, but all were logged 'not found in town, giving up' (corpsereset.go:131 needs found; the settle wait in cmd/d2bot/corpsewire.go:29-62 runs on the wall clock while lockstep stands still). So the '19 worked, 58 failed' figure is a decision split, not an outcome. Acceptance: (1) a pickup whose gear arrives one step after the click logs 'corpse: recovered in town', clears the pending state without counting a try and runs afterTownPickup; test for Sorceress and Paladin; (2) the settle wait uses the env clock, test with a stepping fake that the body is seen gone inside one call; (3) the death record of that death reads retrieved; (4) the trip queued for a failed retrieval is dropped when the pickup worked. Result says merged, not verified live, and names the log line for the lab check.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pickup booked by worn count, env-clock settle, two-class test, death record retrieved
<!-- AC:END -->
