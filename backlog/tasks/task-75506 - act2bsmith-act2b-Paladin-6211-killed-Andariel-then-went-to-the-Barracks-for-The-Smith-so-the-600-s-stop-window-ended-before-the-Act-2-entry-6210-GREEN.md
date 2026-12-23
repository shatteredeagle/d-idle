---
id: TASK-75506
title: 'act2bsmith: act2b Paladin 6211 killed Andariel then went to the Barracks for The Smith, so the 600 s stop window ended before the Act 2 entry (6210 GREEN)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-23T05:59:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69282000
card: "act2bsmith"
no_milestone: "found by an earned lab run of the act2b row"
branch: agent/board-1223b
lane: next
verified: live
result: "verified live by lane-lab: act2b Paladin 6211 GREEN at 198.5 vmin and 6210 GREEN at 315.8 vmin (Earned, writes after start 0) on main 34dbb43e24; row window widened 600 -> 1500 s (agent/act2bwindow3) and validation cap raised 600 -> 1800 s (stopgracecap, TASK-75509)"
evidence: "lane-lab earned runs act2b seeds 6211 (GREEN 198.5 vmin) and 6210 (GREEN 315.8 vmin), label Earned, writes after start 0, main 34dbb43e24"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: row level.fresh-andariel-b-recert-act2b went RED on seed 6211 although Andariel was killed. Pin 5a29198915, engine e882f88b, writes after start 0, 214.6 vmin, run stopped on 'boss_killed + 600 s'. Asserts failed: quest_bits record 7 wanted set 0x0001, got 0x0000; no log line 'milestone ... name=act2 ... word=0x2001'; no 'Entered Lut Gholein'. Seed 6210 (pin 1c2f70fda2) was GREEN at 186 vmin. Evidence in the bot log of 6211 (~/.cache/andyrecert/night-2026-12-23-R/SXAB6211/level*/out/*bot.log.zst): Andariel boss run killed at 23:24:06, the quest board auto-finished sisters_to_the_slaughter/andariel, then the next steps were 'Go to the Barracks' and 'Kill The Smith' (Act 1 Tools of the Trade) and the hero was still fighting for the Smith (life 95/246, deaths 1) at the last minute line 23:24:40; the 600 s window then closed with no Act 2 entry. In 6210 the Smith was done earlier (20:07) before Andariel, so the Act 2 trip fell inside the window. Hypothesis (U): when the Smith is still open at the Andariel kill, the quest order spends the window on Act 1 leftovers. Done when: either the row's stop window is long enough for Act 1 leftovers plus the Act 2 trip (data fix, the owns) or the quest order takes Act 2 first (bot fix, then re-own to the bot file named by the worker), and seeds 6210 and 6211 are both GREEN on the act2b row. Open question for the owning lane: which of the two is intended (docs/contracts).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decision recorded: widen the row window or change the quest order
- [x] #2 act2b seeds 6210 and 6211 both GREEN with writes after start 0
<!-- AC:END -->

## Proposed window (lab numbers, virtual time from the bot journal vtMs; not a decision)
- 6211 (RED): Andariel run closed at vt 12289.7 s; The Smith (tools_of_the_trade/malus) ran 12344.1 to 12876.9 s, so it closed 587 s after the kill; the 600 s window ended 13 s later, before the Act 2 trip.
- 6210 (GREEN): Andariel closed at 10630.1 s; the Smith ran 226 s (gave_up) and closed 237.7 s after the kill; 'Entered Lut Gholein' / milestone act2 at 182.9 vmin = 10974 s, 344 s after the kill, so the trip itself took about 107 s after the Smith closed.
- The Smith took 226 s in 6210 and 532 s in 6211. Estimated need for 6211 = 587 s + about 107 s trip = about 700 s after the kill. 2x that = 1400 s; proposed row window: boss_killed + 1500 s (was 600 s). The tail is the Smith (one sample each, U beyond two seeds).
