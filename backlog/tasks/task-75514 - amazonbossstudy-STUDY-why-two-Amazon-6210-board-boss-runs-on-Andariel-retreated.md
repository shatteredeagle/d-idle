---
id: TASK-75514
title: 'amazonbossstudy: STUDY, why two Amazon 6210 board boss runs on Andariel retreated'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T06:32:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 69283000
card: "amazonbossstudy"
no_milestone: "study first for lab card 75511 amazonboss (agent/labbugs2)"
branch: agent/amazonbossstudy
lane: next
verify: live
verified: offline
result: "doc only; not verified live. Cause: both Andariel board runs ended by the stage retreat (no-potion line 60 and 45) then the guard errTripDue under potionEmergencyPct 30 (OwnExit reads misfire/retreat); the leveler kill came from the tripreturn portal fallback after a refused walk; keep the VOID judge. Ranked fixes in the doc."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a: doc only; the fix card follows once the cause is V"
started: 2026-12-23
owns:
  - "docs/probes/amazonboss-cause-2026-12-23.md"
evidence: "docs/probes/amazonboss-cause-2026-12-23.md; zstdcat of the R and L bot logs, line numbers in the doc; tools/preflight-local.sh last line in the commit report; merge f7585355f6 of agent/amazonbossstudy on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): docs-only study; docs/probes/amazonboss-cause-2026-12-23.md present, merge f7585355f6"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23, second after sorcdoor1. Lab card TASK-75511 on agent/labbugs2. Logs: ~/.cache/andyrecert/night-2026-12-23-R/SXAM6210/level*/out/*bot.log.zst (stream with zstdcat | grep).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc names why both board runs ended class=behaviour cause=misfire detail=retreat (hero 17 vs mlvl 12, no merc, short on potions: which rule fired, file:line), V/U tagged with log line counts
- [x] #2 doc proposes the decision on the corpse-path kill (counts or not) with the judge file:line, and a ranked fix list; no code edited
- [x] #3 Live check: n/a: doc only; the fix card follows once the cause is V (live check)
<!-- AC:END -->
