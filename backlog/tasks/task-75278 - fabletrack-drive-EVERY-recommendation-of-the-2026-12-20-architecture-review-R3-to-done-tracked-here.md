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
branch: agent/fabletrack-1222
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
- [ ] #1 R3 4.1 #1 stall chain: crowdtrip merged; stalldump (goroutine dumps read, top frames on the card); stallroot (rig test, fix the loop the dump names); stallinv merged (MISSING 2026-12-22: crowdtrip 75242, stallinv 75245, stallroot 75279 (+ stallroot2 75338) merged; stalldump 75244 still Proposed and its criterion 1 not fully met (second dump missed; top frames ARE on the card); live read of 'zero mode-no-exit over 1216 s' not done and 3 route-guard stalls were seen after age 2400, so stallroot3 (agent/stallroot3, in flight) carries the loop)
- [ ] #2 R3 4.1 #2 leavefall (TASK-75265) merged and read live (MISSING: 75265 merged, not verified live; live read of the B gate (6.3) belongs to the next lightning group read)
- [ ] #3 R3 4.1 #3 threatobs (TASK-75267) merged and read live (MISSING: 75267 merged, not verified live; live read of 'portal casts refused per vh under 2' pending)
- [ ] #4 R3 4.1 #4 manatripgate (TASK-75268) merged and read live (MISSING: 75268 merged (card still Proposed, status to fix by the coordinator), not verified live; live read of the mana-trip gate pending)
- [x] #5 R3 4.1 #5 linesgold (TASK-75269) merged (offline golden of every drink consumer) (75269 merged 2026-12-21, golden testdata/drinksource.golden.txt, mutation check in its evidence)
- [x] #6 R3 4.1 #6 causefields-hero (75266) and causefields-bot (75246) merged: emitter and cause on every potion, safety, trip and town-entry line (75266 and 75246 merged; both merged-not-live, the box asks only for merged)
- [ ] #7 R3 4.1 #7 panel2 (75247) merged and used for the reads (75247 merged (rowmetrics.py --panel); MISSING: nothing shows the panel was used for a gate reading yet, first use is the next gate read)
- [ ] #8 R3 4.1 #8 lever freeze in force (card lanedec-freeze 75254) and census P1 (75270) and P2 (75271) merged; P3 duplicates started after linesgold (MISSING: P1 and P2 merged (75270, 75271, bot 75280, 75281), freeze text docs/research/lever-freeze-2026-12-20.md exists but card 75254 still Proposed; P3 duplicates has no card yet although linesgold merged (needs a card, hero then bot))
- [ ] #9 R3 4.1 #9 shadowout merged (done) and its CPU-frame proof read (MISSING: shadowout 75248 merged; its result says CPU profile gain not measured; the CPU-frame read is a live check, no card carries it)
- [x] #10 R3 4.1 #10 cfg3way (75249), cfg3waychk (75250) and detpair (75251) merged (75249, 75250, 75251 merged; note 75250 check.sh wiring was left as a patch for the coordinator)
- [ ] #11 R3 5.1 #16 ctlsite (75252) merged (core lane card, last) (MISSING: 75252 ctlsite is 'planned, not done'; core lane card, no branch yet)
- [ ] #12 R3 6.3 gates for the four behaviour cards fixed before the arms run and each card read against its gate (MISSING: the gates are fixed in R3-final.md 6.3 (before the arms), but no behaviour card has been read against its gate yet; waits on the live reads of #1 to #4)
- [ ] #13 R3 7 Sorceress experiment closed (done 2026-12-21: unclear by the fixed rule) and A6 reference-build decision asked of the owner after the J arms read (Sorceress experiment closed unclear 2026-12-21. A6 asked of the owner and answered 2026-12-22: run both arms first (group Q finished, reads in ~/.cache/tick/sx-after-floor-*.txt); MISSING: the A6 decision itself is owed after the lab data and must be recorded by the coordinator in a lanedec card or decisions.md)
- [ ] #14 R3 4.2 every POSTPONED item has its trigger checked at each weekly hygiene tick and a card is filed the day a trigger fires (list in IMPLEMENTATION.md) (MISSING: IMPLEMENTATION.md does not exist in the repo; the postponed list is docs/research/architecture-review-2026-12-20/R3-final.md section 4.2; no record of a weekly trigger check found; the coordinator weekly tick (Wed) must log it, or a card must own it)
- [ ] #15 A4 handicap profiles asked of the owner (recommendation: decide later) and answered (MISSING: no answer found in docs/decisions.md or any lanedec card (A1 and A2 are decided in 75259); R3 recommends decide later)
<!-- AC:END -->
