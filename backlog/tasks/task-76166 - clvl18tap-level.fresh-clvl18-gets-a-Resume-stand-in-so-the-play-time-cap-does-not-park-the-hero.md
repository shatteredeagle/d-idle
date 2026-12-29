---
id: TASK-76166
title: >-
  clvl18tap: level.fresh-clvl18 gets a Resume stand-in so the play-time cap does
  not park the hero
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T20:25:00Z'
updated_date: '2026-12-29T23:25:00Z'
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
result: "level.fresh-clvl18 now has driver board-taps (tap_quest radament, Resume tap only) and virtual_min 3000. Verified live (Unverified label, scored-equip rule, writes after start 0): lane-lab re-run pin be71daf310, Paladin 129481 GREEN clvl 18 at 1101 vmin, Sorceress 129480 GREEN clvl 18 at 1572 vmin, 0 play-time cap lines in both bot logs."
live_check: "lane-lab re-run of level.fresh-clvl18 Sorceress and Paladin: no 'play-time cap reached' line in the bot log, clvl keeps rising past 5"
started: 2026-12-29
owns:
  - "tools/provingground/scenarios/levelfresh.json"
exclusive: []
contracts: []
evidence: "go test -p 1 ./internal/scenario; go vet ./cmd/d2scenario; tools/preflight-local.sh: clean (setup golden unchanged); lab re-run ~/.cache/andyrecert/exp-c18-rerun-2026-12-29 runs level.fresh-clvl18-129480 and -129481"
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
- [x] #4 Live check: lane-lab re-run of level.fresh-clvl18 Sorceress and Paladin: no 'play-time cap reached' line in the bot log, clvl keeps rising past 5 (live check)
<!-- AC:END -->
