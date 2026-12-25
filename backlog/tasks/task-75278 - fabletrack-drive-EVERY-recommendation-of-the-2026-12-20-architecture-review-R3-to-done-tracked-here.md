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
branch: agent/fabletrack3
lane: now
partial: true
partial_reason: "tracker card, stays open until every item of the review is implemented"
result: "OPEN 2026-12-23 (re-audit on origin/main 5573aafd5f): 8 of 15 boxes ticked (#5, #6, #7, #8, #9, #10, #11, #15); #1 stalldump 75244 unmet plus no live zero-stall read; #2-#4 and #12 need one lightning group read on a tip with the log cards (obsdps, leavefallog, manatriplog now merged), the 2026-12-22 read was on the old pin with no log lines; #13 Sorceress 6112 earned GREEN, both A6 arms still to read, decision pending; #14 weekly tick recurring (trigcheck merged)"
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

## A6 group read 2026-12-24 (lane-lab; nothing here claims a gate passed)
Tip f72e6fe6d2 (obsdps, leavefallog, manatriplog), BASE night-2026-12-24-AD, Earned, writes after start 0 on all six runs, seeds 6113/6114/6116. Fire Ball = level.fresh-andariel-sorc-b, Nova = level.fresh-andariel-sorc-b-recert. Columns: status, vmin | Andariel board runs, kill, deaths, deaths per run, end clvl | door clvl/gold/potions/tp.
- Fire Ball 6113: RED (potion-not-drunk x1 at clvl 11), 2132 | 30, kill, 28, 0.93, 21 | 17/30/5/4
- Fire Ball 6114: GREEN, 2919 | 52, kill, 39, 0.75, 20 | 16/2638/3/6
- Fire Ball 6116: RED cap, 4000 | 49, no kill, 36, 0.73, 21 | 16/435/0/5
- Nova 6113: RED cap, 4000 | 3, no kill, 72, 24.0, 20 | 18/276/2/7
- Nova 6114: RED cap, 4000 | 39, no kill, 71, 1.82, 18 | 14/38/4/6
- Nova 6116: RED cap, 4000 | 11, no kill, 29, 2.64, 20 | 18/73/3/2
Result: Fire Ball 2 of 3 kills, Nova 0 of 3 (small n; U for any rate). OWNER DECISION 2026-12-24: Fire Ball is the Sorceress reference (#13).
Findings (counts V from the bot logs; no gate claims):
- #2 leavefall: the line fires (Fire Ball 21, 23, 31; Nova 77, 34, 39); on every arm 100% are crowd-abandon to none with hasPortal true, canRetreat false (portal available, no action). Life lost per kill U. No before-arm: delta gate U.
- #3 threatobs: "combat obs dps" fires. "portal cast refused" per virtual hour: Fire Ball 12.2, 16.8, 11.7; Nova 18.5, 13.6, 8.5. The R3-final.md 6.3 gate (under 2 per vh; number U, read from line 374) is failed on all six arms. Deaths in a portal cast U.
- #4 manatripgate: "mana trip" lines Fire Ball 610, 554, 781; Nova 1450, 870, 1412; potions bought via trips per vh Fire Ball 16.8, 12.6, 13.3; Nova 26.1, 16.8, 22.0. No baseline (U): the 25 percent drop cell cannot be evaluated.
- #1 stall chain: mode-no-exit 1 hit in six arms (Nova 6113); the sidecar caught one trigger (13:14:46), the Runner moved, no hang caught; zero-stall over a 1216 s window not shown (U).
Paths: ~/.cache/andyrecert/night-2026-12-24-AD/ (SXA6113 SXA6114 SXA6116 SXB6113 SXB6114 SXB6116); extractor ~/.cache/tick/fabletrack-read.py.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 R3 4.1 #1 stall chain: crowdtrip merged; stalldump (goroutine dumps read, top frames on the card); stallroot (rig test, fix the loop the dump names); stallinv merged (MISSING 2026-12-23: merged V (git log origin/main, 'Merge agent/<b>'): crowdtrip 75242, stallinv 75245, stallroot 75279, stallroot2 75338, stallroot3 75349, stalldumpclose 75244 branch (merge V). Card 75244 still Proposed: criterion 1 unmet (dumps 5 s apart not 30, status files truncated, no sidecar before/after counter pair), criterion 2 ticked (top frames on the card; acting goroutine is the Runner in the handleRefused/starveArea route-guard refusal loop, which stallroot3 targets). Still needed: a live arm on a tip with stallroot3 reading zero mode-no-exit over 1216 s; owner lane-lab (next arm group), card 75244 for the dump criterion)
- [ ] #2 R3 4.1 #2 leavefall (TASK-75265) merged and read live (MISSING 2026-12-23: merged V (Merge agent/leavefall), card Verify. lane-lab group read 2026-12-22 (old pin acbdbb7324, seeds 6113 6114 6116) found no leave-fall evidence: no log line existed. The log line now exists on main (leavefallog merged V, noteLeaveFall called at internal/combat/fighter.go:394). Still needed: lane-lab reads the B gate (R3 6.3) on one lightning group on a tip that has leavefallog, 'leave-fall: rung' lines and no repeated verdict; owner lane-lab, card 75265 AC3 / 75461 AC2)
- [ ] #3 R3 4.1 #3 threatobs (TASK-75267) merged and read live (MISSING 2026-12-23: merged V (Merge agent/threatobs), card Verify. Group read 2026-12-22 (old pin) saw 'portal cast refused' 138/172/59 per arm, no ObsDps counter. The 'obs dps' line is now on main (obsdps merged V, internal/combat/obslog.go; note card 75460 still says 'not started: card only', stale, the coordinator fixes it). Still needed: lane-lab group read on a tip with obsdps, refused per vh under 2 (rowmetrics --panel prints the flag) and one 'obs dps:' line per boss fight; owner lane-lab, cards 75267 AC3 / 75460 AC2)
- [ ] #4 R3 4.1 #4 manatripgate (TASK-75268) merged and read live (MISSING 2026-12-23: merged V (Merge agent/manatripgate), card still Proposed (coordinator fixes status). Group read 2026-12-22 (old pin) saw 0 mana-trip lines. 'mana trip: planner fires / bought N' log now on main (manatriplog merged V). Still needed: lane-lab group read on a tip with manatriplog, trips fire only at zero mana, clvl>=3, gold>500, tome; rowmetrics does not compute this gate (read by hand from the log lines); owner lane-lab, cards 75268 AC3 / 75462 AC2)
- [x] #5 R3 4.1 #5 linesgold (TASK-75269) merged (offline golden of every drink consumer) (75269 merged 2026-12-21, golden testdata/drinksource.golden.txt, mutation check in its evidence)
- [x] #6 R3 4.1 #6 causefields-hero (75266) and causefields-bot (75246) merged: emitter and cause on every potion, safety, trip and town-entry line (75266 and 75246 merged; both merged-not-live, the box asks only for merged)
- [x] #7 R3 4.1 #7 panel2 (75247) merged and used for the reads (merged V (Merge agent/panel2, extended by 75372 and 75390); used by the lane-lab group read of 2026-12-22 (cited in the 75265, 75267, 75268 results: raw panel and counters). Card 75247 AC3 (numbers match the hand read on one real arm) is still open on that card, not on this box)
- [x] #8 R3 4.1 #8 lever freeze in force (card lanedec-freeze 75254) and census P1 (75270) and P2 (75271) merged; P3 duplicates started after linesgold (75254 Done; docs/decisions.md line of 2026-12-20 filed in eb9a42c7a7 V; P1 and P2 merged (census1/census2 and bot/docs parts); P3 merged: census3h 75352 and census3b 75353 (Merge agent/census3h, census3b V; their AC4 commands-only pair live checks are open on those cards))
- [x] #9 R3 4.1 #9 shadowout merged (done) and its CPU-frame proof read (shadowout 75248 merged V (Merge agent/shadowout); lane-lab CPU read 2026-12-22 in its result: shadow frames 0.07 to 0.21 percent of samples before, 0 percent after (K3009 K3010 K3011 at cfb6f20197), gain below 0.3 percent; the commands-only pair identical part of its AC2 is not shown (pair.sh floor fails), tracked on that card)
- [x] #10 R3 4.1 #10 cfg3way (75249), cfg3waychk (75250) and detpair (75251) merged (75249, 75250, 75251 merged; note 75250 check.sh wiring was left as a patch for the coordinator)
- [x] #11 R3 5.1 #16 ctlsite (75252) merged (core lane card, last) (merged V (Merge agent/ctlsite dade6e2f37); site() 2555 to ~430 ns/op by bench; CPU profile share (AC2 under 2 percent) not measured, tracked on card 75252)
- [ ] #12 R3 6.3 gates for the four behaviour cards fixed before the arms run and each card read against its gate (MISSING 2026-12-23: gates fixed in R3-final.md 6.3 V; the first group read (2026-12-22, old pin, three lightning arms) found no live evidence for leavefall, manatripgate or a clean threatobs bound, so no card is read against its gate yet. Needs the same live reads as #2 to #4 on a tip with the three log cards; owner lane-lab)
- [x] #13 R3 7 Sorceress experiment closed (done 2026-12-21: unclear by the fixed rule) and A6 reference-build decision asked of the owner after the J arms read (closed unclear 2026-12-21, decisions.md V. A6 asked and answered 2026-12-22 (decisions.md V): no reference build yet, run both arms again after the supply fixes (Fire Ball level.fresh-andariel-sorc-b against Nova level.fresh-andariel-sorc-b-recert) and decide on the numbers. MISSING 2026-12-23: Sorceress 6112 is now an earned GREEN on the SL build (one sample, per the coordinator handoff ~/.cache/tick/coordinator-handoff.md and andyrecert-SXQD6112 logs, U for the label); repeats 6113 to 6116 running. Still needed: both arms run and read, then the coordinator records the A6 decision in decisions.md or a lanedec card)
- [ ] #14 R3 4.2 every POSTPONED item has its trigger checked at each weekly hygiene tick and a card is filed the day a trigger fires (list in IMPLEMENTATION.md) (MISSING 2026-12-23: IMPLEMENTATION.md does not exist (V); the list and first check are docs/probes/postponed-triggers-2026-12-22.md (card trigcheck 75360, Proposed, merged V: Merge agent/trigcheck): 9 rows, none fired, rows 1,3,4 unmeasurable (no data, no counting script). Recurring duty: next ticks 2026-12-28 and 2027-01-04 (the crowdTripBreakMin removal card is due then); stays open until the coordinator tick logs it each week or a card owns it)
- [x] #15 A4 handicap profiles asked of the owner (recommendation: decide later) and answered (asked and answered 2026-12-22: owner 'decide later', review 2027-01-22; docs/decisions.md line of 2026-12-22 (d) V)
<!-- AC:END -->
