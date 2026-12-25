---
id: TASK-75749
title: >-
  giveupfix: gate refusals and a parked run must not count toward the 3-try
  give-up
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T18:32:00Z'
updated_date: '2026-12-24T20:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 69365000
card: "giveupfix"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/giveupfix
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
result: "built and unit-tested, not verified live: danger faults that are gate refusals (not ready (..), skipped (route, not a death)) become holds in internal/task/executor.go (gateRefusalCode), no strike; a plain too-weak danger still parks; parked run stays parked in the journal until Stop. Tests for Druid and Paladin; no data or build-specific rows. Callers of strike(): only the KindDanger fault path (executor.go, the run-fault branch) changes, and only for a step Do error whose text is a gate refusal ('not ready (' or ', not a death)'), every task kind that returns such an error; the death/left-game strike and strikeChicken are untouched. No knob or config change: effcfg --app hash 3bfa54b6a527 before and after"
evidence: "go test -p 1 ./internal/task ./internal/bot -run Hold|Gate|Parked|Journal|RunChanges"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-24. Evidence (U until V is confirmed): Druid R1 6727 bot.log 07:27 'not ready: early road (0 healing potions < 2 for the act2_sewers road); needs 120 more gold' and 'route guard (no town portal)'; 07:30:07 '3 failed attempts in 1h30m, parked'; the run showed 'closed' 3 s later. Code path: stepexec.go:441 maps questspec.Refused to task.KindDanger; executor.go:669 strikes any KindDanger without Hold ('too weak for ...'), strike() parks at Policy.MaxDeaths (executor.go:264-270); journal.go:164 reports 'closed' when a run leaves the list. Other callers of strike (V, internal/task/executor.go): line 619 (death or left the game, MaxDeaths), line 625 strikeChicken (chicken exit, MaxChickens), line 669 (KindDanger fault, no Hold: 'too weak'); gate.go:402 already returns a Hold for the early road, kind.go:78 documents Hold as no strike. Confirm V first from the lane-lab arm dirs for 6726/6727 (ask lane-lab). Two builds in the test (Druid and one other). If a knob default changes it is a CFG card and goes alone (report tip and config hash first).  V (lane-lab arm dirs, read 2026-12-24; times local EST, not 07:27/07:30 as first written): Druid 6727 bot.log (night-2026-12-24-AC/SXD26727) line 174890 07:05:54 'task step quest.forgotten_tower/to-cellar outcome blocked kind danger err refused (too_weak): area not allowed now: Tower Cellar Level 1 (21): skipped (route, not a death)'; line 174937 'too weak for Go to the Tower Cellar; 3 failed attempts in 1h30m0s, parked'; line 174944 'parked ... gave up after 3 tries'; journal 'run ... running -> parked code gave_up' then, 2 s later, 'quests: action=cancel ... agent=go ... The Forgotten Tower stopped.' and 'run parked -> closed' (line ~175142). So the strike is a gate refusal ('skipped (route, not a death)') mapped to KindDanger, and the close is a cancel call by the bot after the park (V: the /cancel is the Proving Ground player simulation, cmd/d2scenario/tap.go:267 stopParked, 'the player taps Stop on a parked chunk' by design, lab lane; the bot does not cancel. internal/bot/boardrefusal.go already handles one refusal family, owner report 2026-12-09). The 'needs 120 more gold' lines (6726 line 172751, 6727 line 225448) are holds (no_ready_chunk), not strikes. Fix: refused/gate errors (questspec.Refused, 'skipped (route, not a death)') carry Hold or are skipped by strike, so the park never happens; the closed-after-park is the harness tap and needs no bot change, so box #2 is a test that a parked run stays parked in the journal until Stop and only then reads closed. If a path outside owns is needed STOP and report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A refusal ('not ready', gate, too_weak by gate) does not add a strike toward MaxDeaths; a real death or too-weak abort still does; tested for the Druid and one other build
- [x] #2 A run that is parked is not logged as closed by the journal while its quest is still on the list; test for two builds
- [x] #3 The card result says what is verified live and what is not
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

FAILING IN THE LOG, keep open: night-2026-12-24-AF SXBT6715 (pin 2483a2dbbf contains merge cff4b937fc, Earned) still logs 43 'gave up after 3 tries' parks, e.g. 21:06 'quest.sisters_to_slaughter/to-catacombs: not ready: route guard (no town portal)'. The fix matches 'not ready (' and ', not a death)' (internal/task/executor.go gateRefusalCode), but this refusal text is 'not ready: ' (colon), so it still strikes. Needs a fix card for the colon form, then a new arm.
