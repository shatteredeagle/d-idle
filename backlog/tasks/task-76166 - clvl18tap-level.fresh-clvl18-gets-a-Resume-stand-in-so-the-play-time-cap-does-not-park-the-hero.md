---
id: TASK-76166
title: 'clvl18tap: level.fresh-clvl18 gets a Resume stand-in so the play-time cap does not park the hero'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T20:25:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: high
ordinal: 69519000
card: "clvl18tap"
serves: "evidence"
no_milestone: "scenario row fix for earned-run evidence"
branch: agent/clvl18tap
lane: next
verify: live
verified: offline
result: level.fresh-clvl18 now has driver board-taps (tap_quest radament, an Act 2 quest, so only the Resume tap fires) and virtual_min 3000; merged, not verified live (a lab re-run must show no play-time cap line)
live_check: "lane-lab re-run of level.fresh-clvl18 Sorceress and Paladin: no 'play-time cap reached' line in the bot log, clvl keeps rising past 5"
started: 2026-12-29
owns:
  - "tools/provingground/scenarios/levelfresh.json"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/scenario; go vet ./cmd/d2scenario; tools/preflight-local.sh: clean (setup golden unchanged)"
updated_date: '2026-12-29 20:40'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Cause (V): the 30 min play-time cap parked both E1 clvl18 heroes at minute 31 because the row has no stand-in player (cmd/d2bot/playcapwire.go skips the cap only with D2BOT_RUN; cmd/d2scenario/run.go taps Resume only for board-taps rows). Fix: give the row board-taps like act2. Done when a lab re-run does not park.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 level.fresh-clvl18 carries driver board-taps with a tap_quest the hero never reaches by clvl 18, so only the Resume tap fires
- [x] #2 budget.virtual_min raised to 3000; notes say why
- [x] #3 Scenario check and any goldens are green; preflight clean
- [ ] #4 Live check: lane-lab re-run of level.fresh-clvl18 Sorceress and Paladin: no 'play-time cap reached' line in the bot log, clvl keeps rising past 5 (live check)
<!-- AC:END -->
