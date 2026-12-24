---
id: TASK-75738
title: 'ticklogfix: the fight.tick retreat field stops reading as a retreat decision'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T13:47:00Z'
updated_date: '2026-12-24T15:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: low
ordinal: 69360000
card: "ticklogfix"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/ticklog
lane: next
verify: live
verified: U
result: "merged, not verified live: fight.tick omits the retreat key unless a retreat reason was recorded (castfirst.go, test TestFightTickRetreatKeyOnlyWhenDecided). The fight start line (internal/combat/nest.go:47, key noRetreat, matched only by grep -i) is outside owns and unchanged."
evidence: "the worker host: go test -short ./internal/combat ./internal/tracedetect ok; no reader of the key found in tracedetect, tools or scripts"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a fight.tick line no longer contains a bare retreat key unless a retreat was decided"
started: 2026-12-24
owns:
  - "internal/combat/castfirst.go"
  - "internal/combat/castfirst_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24 (retreat research item 6). Evidence: 'retreat:""' on every fight.tick and fight start line made a plain substring grep count about 20k retreats per arm (real decisions: Barb 24 in 50 runs). internal/combat/castfirst.go:280 logs fight.tick. Omit the field when empty or rename it. Check tracedetect and other readers (grep) so nothing depends on the key.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fight.tick and fight start lines no longer emit retreat:'' (rename or omit when empty); test
- [ ] #2 Live check: a fight.tick line no longer contains a bare retreat key unless a retreat was decided (live check)
<!-- AC:END -->
