---
id: TASK-75749
title: 'giveupfix: gate refusals and a parked run must not count toward the 3-try give-up'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-24T18:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69365000
card: "giveupfix"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/lanecards1224
lane: next
verify: live
verified: U
owns:
  - "internal/task/executor.go"
  - "internal/task/executor_test.go"
  - "internal/bot/journal.go"
  - "internal/bot/journal_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24. Evidence (U until V is confirmed): Druid R1 6727 bot.log 07:27 'not ready: early road (0 healing potions < 2 for the act2_sewers road); needs 120 more gold' and 'route guard (no town portal)'; 07:30:07 '3 failed attempts in 1h30m, parked'; the run showed 'closed' 3 s later. Code path: stepexec.go:441 maps questspec.Refused to task.KindDanger; executor.go:669 strikes any KindDanger without Hold ('too weak for ...'), strike() parks at Policy.MaxDeaths (executor.go:264-270); journal.go:164 reports 'closed' when a run leaves the list. Other callers of strike (V, internal/task/executor.go): line 619 (death or left the game, MaxDeaths), line 625 strikeChicken (chicken exit, MaxChickens), line 669 (KindDanger fault, no Hold: 'too weak'); gate.go:402 already returns a Hold for the early road, kind.go:78 documents Hold as no strike. Confirm V first from the lane-lab arm dirs for 6726/6727 (ask lane-lab). Two builds in the test (Druid and one other). If a knob default changes it is a CFG card and goes alone (report tip and config hash first). If a path outside owns is needed STOP and report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A refusal ('not ready', gate, too_weak by gate) does not add a strike toward MaxDeaths; a real death or too-weak abort still does; tested for the Druid and one other build
- [ ] #2 A run that is parked is not logged as closed by the journal while its quest is still on the list; test for two builds
- [ ] #3 The card result says what is verified live and what is not
<!-- AC:END -->
