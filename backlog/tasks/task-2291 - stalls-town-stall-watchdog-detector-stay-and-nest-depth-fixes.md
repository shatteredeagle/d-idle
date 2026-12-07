---
id: TASK-2291
title: 'stalls: town stall watchdog, detector stay and nest depth fixes'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T21:02:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - bot
  - bug
milestone: m-21
dependencies: []
priority: high
ordinal: 2271000
card: "stalls"
branch: agent/stalls
lane: next
verified: offline
result: "The Neo 10 hour stay was no stall (the owner stopped the bot at 23:25, the next process started 09:29; the detector ran the stay across the gap): detector fixed, Neo resupplying 44314 s -> 616 s. Town stall watchdog bot.townStallMin 10 ships ON (fake clock, Paladin and Sorceress; not live). Nested and pinned: the logs predate nestfight (12-04 vs 12-05 14:21); detector now allows depth 2 by design (Paladin crowd rows 35 -> 0). Packfull: trigger exists, proposal in docs/probes/packfull-2026-12-05.md. Pack-full trip is now need-driven (town.makeRoomMin 5, sellable item in the pack, 80 percent stays the fallback; two classes, fail-first). Arena no-regression seeds registered, NOT run (hosts busy)."
owns:
  - "internal/bot/townstall.go"
  - "internal/bot/townstall_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/loop.go"
  - "internal/bot/goal.go"
  - "internal/bot/leftbehind_test.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_bot.go"
  - "internal/tracedetect"
  - "docs/knobs.md"
  - "docs/probes/townstall-2026-12-05.md"
  - "docs/probes/packfull-2026-12-05.md"
  - "docs/probes/stalls-2026-12-05.md"
  - "data/seeds/heldout.d/stalls.json"
exclusive: []
contracts: []
knob:
  - "bot.townStallMin"
evidence: "merged to origin/main in 3fa3f6e5b (agent/stalls); internal/bot/townstall_test.go; docs/probes/packfull-2026-12-05.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Town stall watchdog (bot.townStallMin) with cause line, replan and forget rungs; fake-clock test for Paladin and Sorceress
- [x] #2 d2why -detect phase_time ends a stay at process end and nesting up to the guard depth is no finding
- [x] #3 Neo 10 hour stay cause named with log evidence
<!-- AC:END -->
