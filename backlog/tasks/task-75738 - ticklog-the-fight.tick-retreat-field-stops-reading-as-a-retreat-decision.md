---
id: TASK-75738
title: 'ticklogfix: the fight.tick retreat field stops reading as a retreat decision'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T13:47:00Z'
updated_date: '2026-12-25T21:30:00Z'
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
verified: live
result: "verified in a stored Earned arm (owner decision 2026-12-25, mechanism assert): fight.tick no longer carries a bare retreat key on a pin containing the fix: 9286 'combat fight.tick' lines in SXN26709 (night-2026-12-24-AF, Necromancer, pin cae250f5c8, ledger run_label Earned, writes_after_start 0), 0 contain a retreat key (no retreat decided on a tick); contrast arm SXAM6214 (night-2026-12-23-V, pin 51a3cd5d3e, before the fix): 8675 of 8676 fight.tick lines carry retreat:\"\". Earlier result: merged, not verified live: fight.tick omits the retreat key unless a retreat reason was recorded (castfirst.go, test TestFightTickRetreatKeyOnlyWhenDecided). The fight start line (internal/combat/nest.go:47, key noRetreat, matched only by grep -i) is outside owns and unchanged."
evidence: "stored log read 2026-12-25: grep 'combat fight.tick' | grep -c '\"retreat\"' = 0 of 9286 (SXN26709, pin cae250f5c8); = 8675 of 8676 on pre-fix SXAM6214; git merge-base --is-ancestor 0dd51dd5f7 cae250f5c8 yes, ... 51a3cd5d3e no"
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
- [x] #2 Live check: a fight.tick line no longer contains a bare retreat key unless a retreat was decided (live check)
<!-- AC:END -->
