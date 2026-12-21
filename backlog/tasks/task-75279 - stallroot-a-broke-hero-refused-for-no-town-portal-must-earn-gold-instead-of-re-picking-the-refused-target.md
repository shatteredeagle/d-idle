---
id: TASK-75279
title: >-
  stallroot: a broke hero refused for no town portal must earn gold instead of
  re-picking the refused target
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T14:42:00Z'
updated_date: '2026-12-21T15:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69163000
card: "stallroot"
no_milestone: "Fable review R3 card 3 stallroot (tracker fabletrack TASK-75278)"
branch: agent/stallroot
lane: next
ship: on
evidence: "go test -p 1 ./internal/bot ./internal/env; rig test Sorceress+Paladin; live_check: no 'no town portal' refusal run longer than 60 virtual s without an action line"
verified: U
result: "merged, not verified live. A broke hero in town refused for 'no town portal' now sells what the looter would sell (any count, not bot.sellMinItems 4) on the first look, else the planner stays off the refused target 10 virtual min (outcome.go brokeRefusalEarn); rig test TestBrokeNoPortalRefusalEarns, Sorceress and Paladin, action line inside 60 virtual s. route.brokeWaiveMin alone does NOT end the loop: it needs N virtual min at one clvl (earlier than 30 only by lowering the knob), farms only the poverty bands, and RB6186 stalled with it on. No knob or default changed: freeze exemption not used. Metrics for the 14-day review (2027-01-04): campaign-stall exits per arm (3 of 3 stall exits and 4 of 9 finished fire arms ended broke) and 'no town portal' refusals per game hour."
live_check: "in the arms' bot logs, no run of 'no town portal' step refused lasts over 60 virtual s without a 'stallroot: broke and no town portal' line (sold, or off the refused target); campaign-stall exits from this loop = 0; count of 'no town portal' refusals per game hour down against SXA3009/SXG3011 (the same arms with and without the branch)"
owns:
  - "internal/bot/outcome.go"
  - "internal/bot/fieldpause.go"
  - "internal/bot/earlyroute.go"
  - "internal/bot/earlyroute_test.go"
  - "internal/bot/brokeroute_test.go"
  - "internal/bot/stallroot_test.go"
  - "internal/env/tuning_route.go"
  - "docs/knobs.md"
  - "data/darklaunch/route.brokeWaiveMin.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: lane-lab stalldump report 2026-12-21 (SXA3009, SXG3011, SXB3011): not a goroutine hang. Runner.waitIn (fieldpause.go:29) <- handleRefused (outcome.go:200) <- do (loop.go:502) <- travel (goal.go:1404). Hero in town, broke, refused 'route guard (no town portal for the underground_passage road)', re-picks Pit Level 2. route.brokeWaiveMin (dark, default 0, dropped from new arms by owner decision A3) is the existing waiver; this card decides the minimum fix. Done when the rig tests pass and the LIVE box is read by lane-lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rig test (Sorceress + Paladin): refusal 'no town portal' with gold below the scroll price ends with a logged gold-earning action (farm band allowed at this level, sell, or the broke waiver) inside 60 virtual seconds; the same refused target is not re-picked in a loop
- [x] #2 Metrics named: campaign-stall exits per arm and 'no town portal' refusals per game hour; freeze exemption line (3 of 3 stall exits, 4 of 9 finished fire arms ended broke), 14-day line if a default changes; goal.go untouched (patch in report if needed)
- [ ] #3 LIVE: lane-lab reads the arms: zero campaign-stall exits from this loop and refusals per game hour down (live_check line in the card)
<!-- AC:END -->
