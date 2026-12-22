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
branch: agent/fabletrack2
lane: now
partial: true
partial_reason: "tracker card, stays open until every item of the review is implemented"
result: "OPEN 2026-12-22 (re-audit on origin/main acbdbb7324): 4 of 15 boxes ticked (#5, #6, #10, #15); #1-#4 and #7 merged but not verified live, #8 freeze decisions.md line and P3 not started, #9 CPU read missing, #11 ctlsite not merged, #12 waits on live reads, #13 A6 both arms run, decision pending, #14 weekly tick recurring"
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
- [ ] #1 R3 4.1 #1 stall chain: crowdtrip merged; stalldump (goroutine dumps read, top frames on the card); stallroot (rig test, fix the loop the dump names); stallinv merged (MISSING 2026-12-22: merged V (git log origin/main --grep 'Merge agent/<b>'): crowdtrip 75242, stallinv 75245, stallroot 75279, stallroot2 75338, stallroot3 75349. stalldump 75244 NOT done (V card): status Proposed, criterion 1 unmet (second dump missed, d2dtrace counters unread; sidecar v2b not yet proven by an episode), criterion 2 ticked (top frames on the card). All fixes merged, not verified live; the live read 'zero mode-no-exit over 1216 s' on a tip with stallroot3 is not done)
- [ ] #2 R3 4.1 #2 leavefall (TASK-75265) merged and read live (MISSING 2026-12-22: merged V (Merge agent/leavefall), card Verify, not verified live; live read of the B gate (6.3) belongs to the next lightning group read)
- [ ] #3 R3 4.1 #3 threatobs (TASK-75267) merged and read live (MISSING 2026-12-22: merged V (Merge agent/threatobs), not verified live; live read of 'portal casts refused per vh under 2' pending, rowmetrics --panel prints the flag)
- [ ] #4 R3 4.1 #4 manatripgate (TASK-75268) merged and read live (MISSING 2026-12-22: merged V (Merge agent/manatripgate), card still Proposed (coordinator fixes status), not verified live; live read of the mana-trip gate pending, rowmetrics does not compute it)
- [x] #5 R3 4.1 #5 linesgold (TASK-75269) merged (offline golden of every drink consumer) (75269 merged 2026-12-21, golden testdata/drinksource.golden.txt, mutation check in its evidence)
- [x] #6 R3 4.1 #6 causefields-hero (75266) and causefields-bot (75246) merged: emitter and cause on every potion, safety, trip and town-entry line (75266 and 75246 merged; both merged-not-live, the box asks only for merged)
- [ ] #7 R3 4.1 #7 panel2 (75247) merged and used for the reads (MISSING 2026-12-22: merged V (Merge agent/panel2; extended by 75372 and 75390); card AC3 (live: lane-lab reads one real arm with the command, numbers match the hand read) unticked, and no gate reading cites the panel yet (U: none found); first use is the next gate read)
- [ ] #8 R3 4.1 #8 lever freeze in force (card lanedec-freeze 75254) and census P1 (75270) and P2 (75271) merged; P3 duplicates started after linesgold (MISSING 2026-12-22: P1 and P2 merged V (census1/census2 and the bot/docs parts); freeze text docs/research/lever-freeze-2026-12-20.md exists V, owner decided 2026-12-20 per card result, but card 75254 is Proposed, its AC2 (docs/decisions.md line, coordinator only) is open and docs/decisions.md has no lever-freeze line (V grep); P3 cards filed (75352 census3h, 75353 census3b) but both 'not started: card only', so P3 is not started)
- [ ] #9 R3 4.1 #9 shadowout merged (done) and its CPU-frame proof read (MISSING 2026-12-22: shadowout 75248 merged V (Merge agent/shadowout), its AC2 'CPU profile shows the shadow frames gone' unticked and the result says CPU gain not measured; a lab profile read is needed, no card carries it)
- [x] #10 R3 4.1 #10 cfg3way (75249), cfg3waychk (75250) and detpair (75251) merged (75249, 75250, 75251 merged; note 75250 check.sh wiring was left as a patch for the coordinator)
- [ ] #11 R3 5.1 #16 ctlsite (75252) merged (core lane card, last) (MISSING 2026-12-22: not merged. V: no 'Merge agent/ctlsite' on origin/main, card status Proposed, result 'planned, not done', both boxes open; offline core-lane work (internal/d2dctl/journal.go) with no branch yet)
- [ ] #12 R3 6.3 gates for the four behaviour cards fixed before the arms run and each card read against its gate (MISSING 2026-12-22: the gates are fixed in R3-final.md 6.3 (before the arms), but no behaviour card has been read against its gate yet; waits on the live reads of #1 to #4)
- [ ] #13 R3 7 Sorceress experiment closed (done 2026-12-21: unclear by the fixed rule) and A6 reference-build decision asked of the owner after the J arms read (Sorceress experiment closed unclear 2026-12-21, docs/decisions.md line of that date V. A6 asked and answered 2026-12-22 (decisions.md V): no reference build yet, run both arms again after the supply fixes (Fire Ball level.fresh-andariel-sorc-b against Nova level.fresh-andariel-sorc-b-recert) and decide on the numbers. MISSING: both arms run and read, decision pending; then the coordinator records the A6 decision in decisions.md or a lanedec card)
- [ ] #14 R3 4.2 every POSTPONED item has its trigger checked at each weekly hygiene tick and a card is filed the day a trigger fires (list in IMPLEMENTATION.md) (MISSING 2026-12-22: IMPLEMENTATION.md does not exist (V); the list and first check are docs/probes/postponed-triggers-2026-12-22.md (card trigcheck 75360, Proposed): 9 rows, none fired, rows 1,3,4 unmeasurable (no data, no counting script). Recurring duty: next ticks 2026-12-28 and 2027-01-04 (the crowdTripBreakMin removal card is due then); stays open until the coordinator tick logs it each week or a card owns it)
- [x] #15 A4 handicap profiles asked of the owner (recommendation: decide later) and answered (asked and answered 2026-12-22: owner 'decide later', review 2027-01-22; docs/decisions.md line of 2026-12-22 (d) V)
<!-- AC:END -->
