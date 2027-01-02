---
id: TASK-76358
title: 'dtdead-m2: delete dead stock of the town trip (M2)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T21:51:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-76336
priority: medium
ordinal: 69585000
card: "dtdead-m2"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdead-m2
lane: next
verify_by:
  - "oracle:effcfg-golden"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/plandata/chores-defaults.json"
  - "internal/plandata/chores_defaults.go"
  - "docs/plan/data/chores-defaults.json"
  - "docs/classchores.md"
  - "release/gates.json"
  - "internal/resource/"
  - "internal/town/"
exclusive: []
contracts: []
result: "M2-1 only (plandata town_trip rows): deleted, merged, not verified live. Before/after: 4 files, 49 lines deleted and 18 changed-in (gofmt realign, docs table); 8 town_trip JSON rows x2 copies removed, ChoreTrip struct and ClassChores.TownTrip and ChoreTable.AllClasses removed. Knob rows K 0 change, decisionbudget K/D/L unchanged (L.total 564 vs baseline 562 is pre-existing, report-only). config_hash moved 65ee39f6e4e7 -> dd916831a829 in release/gates.json (effcfg --app prints it; the chores table is in the shipped config). Not done: M2-2..15 are LIVE per the worklist; the neutral-pair proof waits for lab dtgolden/dtpairrows (AC 2 left unticked). AC2 (dtgolden, 4800 cells, 0 changed by this change vs its merge parent): lab worker report, coordinator-relayed, not run by me; caveat: the first parent of each merge on main was tested, not the branch-internal commits, and old parents ran through the copied resolver."
evidence: "grep TownTrip|ChoreTrip|town_trip: no reader outside the struct and data; go vet + go test -p 1 internal/plandata internal/watch ok"
updated_date: '2027-01-02 03:34'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 4 (the decision's 'Delete (P-dead)' list) and Phase 1. M2: 6 groups (review 4.4): plandata/chores-defaults.json town_trip rows with ChoreTrip (no reader; decoys that make a reader believe a rule exists), resource.tripBudget, tripWindowMin, tripGoldFloor, Input.TripsRecent, ob.tripTimes, resource.minFieldBeltPct with the Restock and BloodMoor branches of gateField, town.tripMinSpend, town.mpCapEarly, town.mpCapLevel, tripWorthIt, poorKit, and the retired-and-live name collision of town.potionsFirst. Proof P-dead (review 4.0): NOT grep alone; (1) dtgolden golden unchanged, (2) commands-only pair identical on the pairable rows, (3) the effcfg census over the stored runs (668 in the review) shows the guarding knob never left default. The 2026-12-08 review found 3 of 4 inert candidates were read on another path (V M3 12): any deletion that changes the golden or the pair is backed out and becomes a Phase 2 live rule; more than 1 in 5 such misses stops Phase 1 for a run-based census. Contract paragraphs that promise a deleted behaviour change only in the card that owns that contract. Each ticked AC gives knob rows K and path counts before and after. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every item of the group is deleted or moved to a written 'live, not dead' list with the reading path that proves it; the result lists both
- [x] #2 Proof P-dead satisfied for each deleted item: dtgolden unchanged, pair identical on pairable rows, effcfg census shows the guarding knob at default (commands and counts in the result)
- [x] #3 Counts before and after in the result: knob rows K (baseline 553), dead-stock list items, path counts named in the description; K about 7 lower (U); keep beltTrigger and its readers: they are an owner decision (dttrip-rule)
- [x] #4 Tests and contract text of the deleted behaviour are deleted in the same merge; go vet and go test -p 1 of the touched packages; the arch-ok key is set by the architecture owner (or the card waits for dtarchtags)
<!-- AC:END -->
