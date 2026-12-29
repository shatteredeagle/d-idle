---
id: TASK-21100
title: 'gatefloors: opt-in treatment that lifts road and Forgotten Tower floors'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T17:00:00Z'
updated_date: '2026-12-08T17:00:00Z'
labels:
  - ops
  - chore
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 735000
card: "gatefloors"
no_milestone: "user go 2026-12-08: phase 2 of the progression-gate review"
branch: agent/gatefloors
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
live_check: "Paired Earned rows level.fresh-andariel-b-nofloor (seeds 2740-2745) and level.fresh-andariel-sorc-b-nofloor against their controls (knob route.roadFloorsOff 1): compare deaths and game minutes to the Andariel kill, writes after start 0 on all. The dark-launch row data/darklaunch/route.roadFloorsOff.json holds the enable criterion."
verified: offline
result: "merged, not verified live: dark: route.roadFloorsOff defaults 0 and no arm runs the treatment. Earlier result: Knob route.roadFloorsOff (default 0) drops the level and max life floor of every admission road row, kit kept; the Forgotten Tower floors need no code (route.towerMinLevel 1, towerMinLevelMerc 1, towerMinLife 0, towerMinLevelNoLife 1). Two treatment rows level.fresh-andariel-b-nofloor (seeds 2740-2745) and level.fresh-andariel-sorc-b-nofloor (2746-2751), registered in earned15.json. Default off proven by TestRoadFloorsOffTreatment over all shipped roads. Not run live."
evidence: "go test -p 1 ./internal/admit ./internal/env ./cmd/d2scenario ./tools/knobdump and -run RoadFloors|EarlyRoad ./internal/bot ok; d2scenario validate ok (new rows expect Earned)"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/admit/"
  - "internal/env/tuning_route.go"
  - "internal/bot/admission.go"
  - "internal/bot/earlyroute.go"
  - "internal/bot/earlyroute_test.go"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "data/seeds/heldout.d/earned15.json"
exclusive: []
contracts: []
board_note: "agent/gatefloors card merged to origin/main (e6e615187a, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Gates synthesis 2026-12-08 items 1 and 5, phase 2: trust the prior art (neither source has these floors) until a measured failure; ship as an opt-in treatment for control-vs-treatment earned runs. Defaults unchanged. Noted, not fixed: admission.json and act2plan.json give different Act 2 floors for the same question; act2plan min_max_life is read only by reachcheck and the sweep, not by the bot.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 knob route.roadFloorsOff default 0, zero-diff test over all shipped roads, two classes
- [x] #2 treatment rows with fresh registered seeds, expect_label Earned, validate ok
- [ ] #3 live control vs treatment runs (coordinator, not run here)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
