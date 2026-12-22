---
id: TASK-75338
title: 'stallroot2: a hero in town stalls 3475 s on ''no town portal'' refusals after stallroot: find the cause, smallest fix'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T22:47:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75279
priority: high
size: S
ordinal: 69205000
card: "stallroot2"
no_milestone: "Fable review R3 card 3 follow-up (second stall root); coordinator 2026-12-21 23:00"
branch: agent/board-1221k
lane: next
ship: on
evidence: go test -count=1 -p 1 -short ./internal/bot ./internal/env ./internal/task on the worker host; TestBrokeHeroIsNotOfferedAreasBehindTheClosedRoad fails without the fix (picks Black Marsh, walk refused) and passes with it
verify: live
verified: offline
result: "merged, not verified live. Root cause (SXL3009): the picker excluded only the early road's own areas (10, 5), so a hero with no scroll and gold under resource.kitTPGold was offered Pit 2 / Black Marsh / Catacombs whose walk crosses the Underground Passage; routeAllowed refused every walk, stallroot's 10 min skip moved to the next such target and the idle break lifted bans again. Fix: routeguard.go beyondClosedRoad excludes plan areas whose Mover route crosses a closed road area while the hero cannot pay the scroll (outcome.go cannotPayPortal, shared with brokeRefusalEarn); the poverty farm then falls to a field it may walk. Rig test TestBrokeHeroIsNotOfferedAreasBehindTheClosedRoad, Sorceress and Paladin. Not goal.go. No knob."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab: arms on the next pin show zero 'campaign stalled' exits with route guard no town portal; refusals per game hour for that guard down"
owns:
  - "internal/bot/outcome.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/fieldpause.go"
  - "internal/bot/earlyroute.go"
  - "internal/bot/stall.go"
  - "internal/bot/observe.go"
  - "internal/bot/stallroot2_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Evidence (lane-lab, arm SXL3009, pin 39d3cf01f3 which contains stallroot): ended at age 3073 by campaign-stall exit, VOID, clvl 20, 15 deaths: invariant mode-no-exit state=in_town step='area not allowed now: Underground Passage Level 1 (10): route guard (no town portal for the underground_passage road)' for=3475s, then 'campaign stalled, exiting for a restart'. stallroot (brokeRefusalEarn) only covered a broke hero. Dumps: ~/.cache/andyrecert/night-2026-12-18-L/SXL3009/pprof/stall-goroutine1-173825.txt, stall-goroutine2-173830.txt, stall-status-173825.txt (gold 56, stashGold 0, tp 0, hastp false, area 35, step Walking to Catacombs Level 1 in the 'before' status) and the bot log level.fresh-andariel-sorc-b-3009/out/*.bot.log.zst, *.jnl.zst. Questions: why does the guard stay true for 3475 s, why does neither the buy path nor the stall exit break it earlier, does the campaign step choose a road it cannot take instead of buying the portal or skipping. Fix the smallest cause; no new knob; Sorceress plus one other build.
Worker notes: The fix is on main (internal/bot/routeguard.go, outcome.go `cannotPayPortal`); only the live check is left. No code to write: the card was left Proposed with `partial: true`; the coordinator can close the offline half and keep the live box.

Done when: the lab reads zero 'campaign stalled' exits with route guard no town portal on the next pin.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 -short ./internal/bot -run TestBrokeHeroIsNotOfferedAreasBehindTheClosedRoad` passes on main (V 2026-12-21, ran in this worktree: ok): a hero with no town portal scroll and gold under `resource.kitTPGold` is not offered areas whose walk crosses the closed early road, Sorceress and Paladin (internal/bot/routeguard.go:419 `beyondClosedRoad`).
- [ ] #2 Live check: lane-lab: arms on the next pin show zero 'campaign stalled' exits with route guard no town portal; refusals per game hour for that guard down (live check)
<!-- AC:END -->
