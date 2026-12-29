---
id: TASK-609
title: 'survrecover: route recovery and return decisions through the zone model'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-17T10:32:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 308000
card: "survrecover"
evidence: "merge c4ab423fc3 on origin/main changed files under the card owns (git diff --name-only c4ab423fc3^1 c4ab423fc3); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "holdout and 8-seed Paladin A/B rerun, Sorceress screen, doc with recommendation"
owns:
  - "internal/bot/zonemodel.go"
  - "internal/bot/zonerecover_test.go"
  - "internal/bot/broke.go"
  - "docs/probes/survival-ab-recovery-2026-11-17.md"
  - "internal/bot/goal.go"
  - "internal/bot/loop.go"
  - "internal/bot/observe.go"
  - "internal/bot/zoneshadow.go"
exclusive: []
contracts: []
lane: "parked"
result: "merged, not verified live: open box needs a live or lab run (holdout and 8-seed Paladin A/B rerun, Sorceress screen, doc with recommendation); closed by board-drift-1229d after a git check of the merge. Earlier result: Merged (agent/survrecover): zone-model recovery decisions and tests (zonerecover_test.go). Remaining (live): AC 3 holdout and 8-seed Paladin A/B rerun, Sorceress screen and recommendation doc. closecards3: status set to Done, merged on main; only the live or lab boxes above remain open (listed in Remaining). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: holdout and 8-seed Paladin A/B rerun, Sorceress screen, doc with recommendation. Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Zone-model recovery decisions and tests are merged; the holdout and 8-seed Paladin A/B rerun is parked."
lane_note: "survival zone model (bot.zoneModel 0, A/B on CHEATED setups, relative only) is parked while the SL-aligned wave 1 runs earned arms; unfreeze: the SL-aligned arm is measured worse on deaths or the owner asks for the zone-model holdout"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M. Holdout seed 149 chickens came from the recovery state, which never reaches Plan.Pick. Done when the A/B record exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 recovery farm area and trip return portal ask the zone model after a cost event (knob 0 identical)
- [x] #2 tests on two classes, seed-149 sequence, no flapping
- [ ] #3 holdout and 8-seed Paladin A/B rerun, Sorceress screen, doc with recommendation
<!-- AC:END -->
