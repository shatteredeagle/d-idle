---
id: TASK-76354
title: 'dtmove-chores: split out choresDue'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T21:47:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69581000
card: "dtmove-chores"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtmove-chores
lane: next
verify_by:
  - "unit-only"
  - "oracle:d2ddet-pair"
verified: U
owns:
  - "internal/bot/goal.go"
  - "internal/bot/choresdue.go"
  - "internal/bot/goal_drink_sites_test.go"
result: "pure move: choresDue and tripState (173 lines with doc comments) from goal.go into internal/bot/choresdue.go, bodies byte-identical (every removed line present in the new file), goal_drink_sites_test.go reads the new file (+5). goal.go 173 lines shorter; knobs 0, paths 0; decisionbudget K 551 D 2231 L 562 unchanged. New file for dtarchtags: internal/bot/choresdue.go. Lab (relayed by the coordinator, not run by me): commands-only neutral pair 0cca8f8137 vs d34aeb6d0b IDENTICAL on all 7 lines (44173 / 10324), trip witness holds: exactly 1 'town trip' line on every barbdual run, both sides. Merged, not verified live; the dtgolden cell check is still pending and the commands-only pair and dtgolden are lab's (AC2 open). Lab worker report, coordinator-relayed, not run by me: dt-golden parents proof (4800 cells / 192 tables): the dtmove-chores tip 0cca8f8137 has 0 diff. CAVEAT: the first parent of the merge was tested, not the branch-internal commits, and the old parents ran through the copied resolver (internal/decide/thresholds exists only since dtgolden). Origin: the move was delivered by the hero lane as a byte-identical patch (sha256 21ae7a948dedcfaeb10884b109f8f5ec10a85d7524fcb4cfe5b60ad7e60a5e17) and applied by lane-bot (agent/dtmove-chores 0cca8f8137, merged #4867); I re-checked on main that choresdue.go holds choresDue and tripState and goal.go no longer does. Lab neutral pair, coordinator-relayed, not run by me: 0cca8f8137 vs d34aeb6d0b, commands-only, IDENTICAL on all 7 lines (barbdual 44173 commands same-new, same-base, cross x2; det 10324) and the trip witness: exactly 1 'town trip' line on every barbdual run, both sides. AC2 ticked on that evidence plus the golden 0 diff above."
partial: true
partial_reason: "AC2 ticked on lab evidence (coordinator-relayed): pair IDENTICAL 7/7, golden 0 diff; partial only for the stated caveat: the first parent of the merge was tested, not the branch-internal commits, and the old parent ran through the copied resolver"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.4 and 8 question 3 (owner: one lane per decision). The lane split of 2026-12-20 cuts every decision in two: survival is split between internal/combat (hero) and the guard filters plus boss life lines (bot); the supply trip between resource/town (hero) and choresDue in goal.go (bot); the merc between internal/merc and combat/mercfield.go (hero) and cmd/d2bot/mercwire.go (bot). Claimed by the lane lead of the SOURCE lane, handed over by dtarchtags. Cards in flight in those files (the att4 follow-ups) pass through the architecture owner once. Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 File move only: choresDue and tripState out of goal.go (the one-integrator-a-day file) into internal/bot/choresdue.go (pure move); the function bodies are byte-identical apart from the receiver or package qualifier
- [x] #2 Proven neutral: go vet and go test -p 1 of the touched packages unchanged, commands-only pair identical on a pairable row, golden (dtgolden) unchanged
- [x] #3 New file paths listed in the result so dtarchtags adds them to tools/lanes/lanes.tsv with the hero lane tag (this card does not edit lanes.tsv)
<!-- AC:END -->
