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
result: "OPEN 2026-12-25 (offline re-read on origin/main of the 2026-12-24 AD arms, pin f72e6fe6d2): 9 of 15 boxes ticked (#5, #6, #7, #8, #9, #10, #11, #13, #15); open #1 stalldump (no goroutine dumps, stalldump2 not in the pin), #2 and #4 (log lines live, no before-group so gate deltas U), #3 (read, gate FAILED: refused 8.5 to 18.5 per vh against under 2), #12 (follows #1 to #4), #14 (weekly tick, row 7 met by merge, 2026-12-28 due)"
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

## Retired by owner 2026-12-28 (card ownerdec1228; dropped from this review's open items)
- r1119-R13: Acts 3 to 5 as scenarios; reason: under the freeze (docs/decisions.md, freeze list); superseded by the freeze.
- r1128-07-step4: reason: replaced by the readyarb replay.
- r1220-X3: lightning doubling probe; reason: moot unless lightning is kept (fire is the Sorceress reference, 2026-12-24).
- rother-bf-N5: antidote waiver under 150 gold; reason: minor.
- rother-pr18-Q37: head-box load during earned runs; reason: unverified.
- r1121-sme-03: Andariel 2-antidote line; reason: antidotes are delivered another way (task-1909).
- r1220-H5: lever-count hold; reason: knob count 561 is below 575; knobbudget stays information-only.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 R3 4.1 #1 stall chain: crowdtrip merged; stalldump (goroutine dumps read, top frames on the card); stallroot (rig test, fix the loop the dump names); stallinv merged (MISSING 2026-12-25: merged V: crowdtrip 75242, stallinv 75245, stallroot 75279, stallroot2 75338, stallroot3 75349, stalldumpclose 75244 (Merge agent/stalldumpclose in pin f72e6fe6d2 V), stalldump2 (Merge agent/stalldump2 c3cb3c94f9, NOT in pin f72e6fe6d2, merged after it V). Read of the 2026-12-24 arms (V zstd -dc bot.log.zst | grep -c mode-no-exit): 0 on SXA6113 SXA6114 SXA6116 SXB6114 SXB6116, 2 lines on SXB6113 (A6 read above says 1 hit); SXB6113/pprof holds only cpu-stall-181549.pprof and cpu-t60-135936.pprof, no stall-goroutine or stall-status dumps, so card 75244 AC1 (two dumps 30 s apart, status, counters) is still unmet and 'zero mode-no-exit over 1216 s' is not shown (arm rc 3, no 1216 s window read). Cheapest close: the next lab arm group on a tip containing stalldump2 (c3cb3c94f9 or later), read mode-no-exit per arm; if one episode occurs, read its goroutine dumps for AC1; if none over a 1216 s window, the zero-stall half is closed by the arm log line count with arm id and pin; owner lane-lab, card 75244 AC1)
- [ ] #2 R3 4.1 #2 leavefall (TASK-75265) merged and read live (MISSING 2026-12-25: merged V, card Verify. Read: arms SXA6113 SXA6114 SXA6116 (Fire Ball) and SXB6113 SXB6114 SXB6116 (Nova) of ~/.cache/andyrecert/night-2026-12-24-AD, pin f72e6fe6d2 (contains leavefallog, obsdps, manatriplog; V git merge-base), Earned, writes after start 0: 'leave-fall' lines present (V zstd -dc | grep -c): SXA6113 21, SXA6114 23, SXB6113 77. So the log line exists live, but the R3 6.3 gate (verdicts repeated 3 times with no action down at least 80 percent, life lost per kill within median plus 20 percent) cannot be evaluated: no before-group on the same row with the line (U), and the A6 read counts every fall as crowd-abandon to none with hasPortal true, canRetreat false (no action; read by lane-lab, S). Cheapest close: lane-lab computes the repeat-verdict count (one script over the 'leave-fall' lines, no new run) on these six arms and the old-pin group of 2026-12-22 (no line there: a baseline from the safety verdict lines is needed, U), then either ticks against the gate or files a fix card for the no-action crowd-abandon case; owner lane-lab, cards 75265 AC3 / 75461 AC2)
- [ ] #3 R3 4.1 #3 threatobs (TASK-75267) merged and read live (MISSING 2026-12-25: merged V, card Verify. 'combat obs dps' now fires live (V zstd -dc | grep -c: SXA6113 7329, SXA6114 8613, SXB6113 10398 lines on arms SXA6113 SXA6114 SXA6116 (Fire Ball) and SXB6113 SXB6114 SXB6116 (Nova) of ~/.cache/andyrecert/night-2026-12-24-AD, pin f72e6fe6d2 (contains leavefallog, obsdps, manatriplog; V git merge-base), Earned, writes after start 0). Gate R3 6.3 (portal casts refused per vh under 2) is read and FAILED on all six arms per the A6 read (12.2, 16.8, 11.7 Fire Ball; 18.5, 13.6, 8.5 Nova; S, from ~/.cache/tick/fabletrack-read.py). Also the first lines show observed 0, known false at life 100, so the observed bound may not be reaching the guard (U, read the guard path on a refused line). Not ticked: the box says read against its gate and the gate fails. Cheapest close: a hero-lane card that explains why refusals stay above 2 per vh with the obs line present (offline: replay one refused line's observed/static values), then one lightning group re-read; owner lane-hero via coordinator card, cards 75267 AC3 / 75460 AC2)
- [ ] #4 R3 4.1 #4 manatripgate (TASK-75268) merged and read live (MISSING 2026-12-25: merged V, card still Proposed (coordinator fixes status). 'mana trip' lines are live on arms SXA6113 SXA6114 SXA6116 (Fire Ball) and SXB6113 SXB6114 SXB6116 (Nova) of ~/.cache/andyrecert/night-2026-12-24-AD, pin f72e6fe6d2 (contains leavefallog, obsdps, manatriplog; V git merge-base), Earned, writes after start 0: SXA6113 610, SXA6114 554, SXB6113 1450 (V zstd -dc | grep -c; A6 read: 781, 870, 1412 on the others). The gate (scroll trips returning less than a scroll costs under 25 percent; scrolls bought per vh down 25 percent; no 'previous group' with the line to compare, U) is not evaluable and rowmetrics does not compute it. Cheapest close: lane-lab hand or script read of the 'mana trip' lines on these six arms (zero mana, clvl>=3, gold>500, tome checks) plus a scrolls-per-vh baseline from the old-pin group of 2026-12-22; owner lane-lab, cards 75268 AC3 / 75462 AC2)
- [x] #5 R3 4.1 #5 linesgold (TASK-75269) merged (offline golden of every drink consumer) (75269 merged 2026-12-21, golden testdata/drinksource.golden.txt, mutation check in its evidence)
- [x] #6 R3 4.1 #6 causefields-hero (75266) and causefields-bot (75246) merged: emitter and cause on every potion, safety, trip and town-entry line (75266 and 75246 merged; both merged-not-live, the box asks only for merged)
- [x] #7 R3 4.1 #7 panel2 (75247) merged and used for the reads (merged V (Merge agent/panel2, extended by 75372 and 75390); used by the lane-lab group read of 2026-12-22 (cited in the 75265, 75267, 75268 results: raw panel and counters). Card 75247 AC3 (numbers match the hand read on one real arm) is still open on that card, not on this box)
- [x] #8 R3 4.1 #8 lever freeze in force (card lanedec-freeze 75254) and census P1 (75270) and P2 (75271) merged; P3 duplicates started after linesgold (75254 Done; docs/decisions.md line of 2026-12-20 filed in eb9a42c7a7 V; P1 and P2 merged (census1/census2 and bot/docs parts); P3 merged: census3h 75352 and census3b 75353 (Merge agent/census3h, census3b V; their AC4 commands-only pair live checks are open on those cards))
- [x] #9 R3 4.1 #9 shadowout merged (done) and its CPU-frame proof read (shadowout 75248 merged V (Merge agent/shadowout); lane-lab CPU read 2026-12-22 in its result: shadow frames 0.07 to 0.21 percent of samples before, 0 percent after (K3009 K3010 K3011 at cfb6f20197), gain below 0.3 percent; the commands-only pair identical part of its AC2 is not shown (pair.sh floor fails), tracked on that card)
- [x] #10 R3 4.1 #10 cfg3way (75249), cfg3waychk (75250) and detpair (75251) merged (75249, 75250, 75251 merged; note 75250 check.sh wiring was left as a patch for the coordinator)
- [x] #11 R3 5.1 #16 ctlsite (75252) merged (core lane card, last) (merged V (Merge agent/ctlsite dade6e2f37); site() 2555 to ~430 ns/op by bench; CPU profile share (AC2 under 2 percent) not measured, tracked on card 75252)
- [ ] #12 R3 6.3 gates for the four behaviour cards fixed before the arms run and each card read against its gate (MISSING 2026-12-25: gates fixed in R3-final.md 6.3 V. Reads now exist on a tip with all three log cards (arms SXA6113 SXA6114 SXA6116 (Fire Ball) and SXB6113 SXB6114 SXB6116 (Nova) of ~/.cache/andyrecert/night-2026-12-24-AD, pin f72e6fe6d2 (contains leavefallog, obsdps, manatriplog; V git merge-base), Earned, writes after start 0): threatobs read and failed (refused per vh 8.5 to 18.5 against under 2); leavefall and manatripgate lines fire but have no before-group so their deltas are U; stallroot zero-stall not shown (see #1). So no card is read to a pass yet. Closes when #1 to #4 each carry a gate verdict (pass, or fail with a fix card filed); owner lane-lab)
- [x] #13 R3 7 Sorceress experiment closed (done 2026-12-21: unclear by the fixed rule) and A6 reference-build decision asked of the owner after the J arms read (closed unclear 2026-12-21, decisions.md V. A6 asked and answered 2026-12-22 (decisions.md V): no reference build yet, run both arms again after the supply fixes (Fire Ball level.fresh-andariel-sorc-b against Nova level.fresh-andariel-sorc-b-recert) and decide on the numbers. MISSING 2026-12-23: Sorceress 6112 is now an earned GREEN on the SL build (one sample, per the coordinator handoff ~/.cache/tick/coordinator-handoff.md and andyrecert-SXQD6112 logs, U for the label); repeats 6113 to 6116 running. Still needed: both arms run and read, then the coordinator records the A6 decision in decisions.md or a lanedec card)
- [ ] #14 R3 4.2 every POSTPONED item has its trigger checked at each weekly hygiene tick and a card is filed the day a trigger fires (list in IMPLEMENTATION.md) (MISSING 2026-12-25: IMPLEMENTATION.md does not exist and is not needed (V). List: docs/probes/postponed-triggers-2026-12-22.md, re-checked in docs/probes/postponed-triggers-2026-12-25.md (card trigrecheck 75780, merged V): row 7 (per-class tunable sheet) is MET BY MERGE (P3 cards in Verify), card tunesheet not filed yet; rows 1 and 4 unmeasured (no Paladin control arm, no counting script); crowdTripBreakMin removal decision due at the 2026-12-28 tick (card crowdtripdec). Recurring by nature: stays open until the 2026-12-28 and 2027-01-04 ticks are logged or a card owns the weekly duty; cheapest close: file the row-7 tunesheet card or a coordinator decision that 'done' means Done, and a one-line tick log per week)
- [x] #15 A4 handicap profiles asked of the owner (recommendation: decide later) and answered (asked and answered 2026-12-22: owner 'decide later', review 2027-01-22; docs/decisions.md line of 2026-12-22 (d) V)
<!-- AC:END -->
