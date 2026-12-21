---
id: TASK-75278
title: 'fabletrack: drive EVERY recommendation of the 2026-12-20 architecture review (R3) to done, tracked here'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T14:26:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69162000
card: "fabletrack"
no_milestone: "architecture review 2026-12-20 (owner order 2026-12-21: drive it until all of it is implemented)"
branch: agent/board-1221g
lane: now
partial: true
partial_reason: "tracker card, stays open until every item of the review is implemented"
result: "OPEN: tracker created 2026-12-21; see the boxes"
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner 2026-12-21: 'drive this until all of the suggestions are implemented; in the past we only half implemented a Fable review'. This card is the single checklist; each box is ticked only when the item is merged AND (for behaviour cards) read live against its gate. The coordinator keeps this card current at every tick: each box line is ticked in place and the result line carries the status table (card, branch, merged, live read). Done when: every box is ticked, or an item is DROPPED by the owner in writing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 R3 4.1 #1 stall chain: crowdtrip merged; stalldump (goroutine dumps read, top frames on the card); stallroot (rig test, fix the loop the dump names); stallinv merged
- [ ] #2 R3 4.1 #2 leavefall (TASK-75265) merged and read live
- [ ] #3 R3 4.1 #3 threatobs (TASK-75267) merged and read live
- [ ] #4 R3 4.1 #4 manatripgate (TASK-75268) merged and read live
- [ ] #5 R3 4.1 #5 linesgold (TASK-75269) merged (offline golden of every drink consumer)
- [ ] #6 R3 4.1 #6 causefields-hero (75266) and causefields-bot (75246) merged: emitter and cause on every potion, safety, trip and town-entry line
- [ ] #7 R3 4.1 #7 panel2 (75247) merged and used for the reads
- [ ] #8 R3 4.1 #8 lever freeze in force (card lanedec-freeze 75254) and census P1 (75270) and P2 (75271) merged; P3 duplicates started after linesgold
- [ ] #9 R3 4.1 #9 shadowout merged (done) and its CPU-frame proof read
- [ ] #10 R3 4.1 #10 cfg3way (75249), cfg3waychk (75250) and detpair (75251) merged
- [ ] #11 R3 5.1 #16 ctlsite (75252) merged (core lane card, last)
- [ ] #12 R3 6.3 gates for the four behaviour cards fixed before the arms run and each card read against its gate
- [ ] #13 R3 7 Sorceress experiment closed (done 2026-12-21: unclear by the fixed rule) and A6 reference-build decision asked of the owner after the J arms read
- [ ] #14 R3 4.2 every POSTPONED item has its trigger checked at each weekly hygiene tick and a card is filed the day a trigger fires (list in IMPLEMENTATION.md)
- [ ] #15 A4 handicap profiles asked of the owner (recommendation: decide later) and answered
<!-- AC:END -->
