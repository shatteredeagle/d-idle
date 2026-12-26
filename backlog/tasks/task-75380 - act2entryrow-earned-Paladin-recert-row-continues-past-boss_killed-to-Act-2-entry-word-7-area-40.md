---
id: TASK-75380
title: 'act2entryrow: earned Paladin recert row continues past boss_killed to Act 2 entry (word 7, area 40)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T15:05:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69228000
card: "act2entryrow"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/act2entryrow
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: U
result: "merged offline, not verified live: new row level.fresh-andariel-b-recert-act2 (seeds 6168, 6169) taps act1_done after the kill, stops kill + 600 s, asserts quest word 7 set 0x2001, Entered Lut Gholein, no death, no_writes; the old row is untouched. Dry-run and setup golden green."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Paladin run shows the Act 2 entry assert GREEN with writes after start: 0"
controls: TODO
evidence: "go run ./cmd/d2scenario run -dry-run -id level.fresh-andariel-b-recert-act2 (2 runs, seeds 6168 6169); go test -p 1 ./internal/scenario ./cmd/d2scenario; setup-golden -write adds one row with the same hash as the old row; merge 3b8dcd90da of agent/act2entryrow on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no earned row records Act 2 entry (rows stop at boss_killed + 90 s), so epic box 3 of TASK-936 cannot tick (docs/probes/act1-plan-2026-12-22.md; data/questboard/act1-earned.json needed_assert, card TASK-75376). Done when: the row asserts it and an earned run proves it. Coordinator briefs the worker; the scenario row is lab/commons: set the real owns path (python3 -I tools/lanes/check.py --lane-of <path>) before work starts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the earned Paladin row (level.fresh-andariel-b-recert) (new row level.fresh-andariel-b-recert-act2, old row unchanged) keeps running after boss_killed and asserts quest word 7 and area 40 (Act 2 entry), zero writes after start
- [ ] #2 Live check: an earned Paladin run shows the Act 2 entry assert GREEN with writes after start: 0 (live check)
<!-- AC:END -->
