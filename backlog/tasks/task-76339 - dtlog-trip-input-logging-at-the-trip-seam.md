---
id: TASK-76339
title: 'dtlog-trip: input logging at the trip seam'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:38:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies:
  - TASK-76335
priority: medium
ordinal: 69570000
card: "dtlog-trip"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtlogtrip
lane: now
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/resource/town.go"
  - "internal/town/trip.go"
  - "internal/resource/tripinput.go"
  - "internal/bot/tripinput.go"
  - "internal/bot/tripinput_test.go"
  - "internal/bot/lifelog.go"
  - "internal/bot/resource.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/runner.go"
  - "internal/bot/repairtrip.go"
exclusive: []
contracts: []
partial: true
partial_reason: "Known gap (2 of 6 lines in the lab Andariel row): goal.go:188 `town trip` reason='heal below the resume line' (life, resumeLine, emergency=false, inTown=true), inline in the hot file goal.go with no helper to hook; reason for the gap: goal.go has one integrator. One-line patch for the integrator: replace the Log.Info kv list with `r.e.Log.Info('town trip', r.tripHealKV(snap, l.trip.plan.Reason)...)` (helper added in tripinput.go, tested by TestTripHealKV). AC3 (commands-only dtpairrows pair on the logging build) is a lab run, not done here; the unit test proves only that the verdict is built before the log text"
result: "Logging only, merged-not-verified-live. The existing `town trip` line (goal.go choresStep, questboard.go quest guard) gains input=<json resource.TripRecord: the resource Input TownTripTrigger read, its verdict, the kit read with minimums, gold bases pack/policy/last-trip (stash counted = policy minus pack; no new StashGold reference, decision budget not raised), latch states> and tune=<hash>. Line count of touched sites 1 -> 1 (no new line type). Logged fields on that line 10 -> 12 attributes (the 10 trigger attributes + input + tune), 221 -> 602 bytes (Sorceress), 204 -> 568 (Barbarian). Trip inputs logged: 9 trigger scalars -> the full Input (about 35 non-zero-stripped fields) plus 4 verdict, 8 kit, 3 basis, 9 latch fields. Sites of the `town trip` line carrying input: 3 of 4 sites (goal.go:180, questboard.go:1612, repairtrip.go:236; goal.go:188 waits for the patch); `trip budget: trip done` unchanged; a trip whose verdict was not made in the same 5 s tick (quest guard path) logs basis and latches only. No knob, no behaviour change, config_hash untouched."
evidence: "go test -p 1 -count=1 -run TestTripInput ./internal/bot (round trip, replay of TownTripTrigger on the decoded input equals the logged verdict, stale guard, line bytes; Sorceress + Barbarian)"
updated_date: '2027-01-02 02:20'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4.0 P-replay (the logged verdict is the old implementation, so no old code is kept) and Phase 0 step 3. Replaces the lossy trip lines; needed by the supply-trip replay and by the trip-rule replay card. Prior cards, do not duplicate: TASK-75034 portalgate, TASK-75267 threatobs and the eight follow-on log-line cards listed under TASK-75278 fabletrack (each added one more line; this card completes the seam once). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Log record carries: one trip input record per change of the trip verdict: the resource input, the kit read, the gold basis and the latch states
- [x] #2 The change replaces an existing lossy line instead of adding a parallel one; line-count of the touched log sites before and after in the result
- [ ] #3 Proven neutral: commands-only pair identical on a pairable row (dtpairrows) with the logging build against the base build
- [x] #4 No new knob, no behaviour change; go vet and go test -p 1 of the touched packages
<!-- AC:END -->
