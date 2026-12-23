---
id: TASK-75551
title: 'gsmode: the runner writes the leveler.gearScore int (0/1/2) into the run record'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T13:39:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69303000
card: "gsmode"
no_milestone: "tooling follow-up of gswire/gsarmlog, needed by gsarm"
branch: agent/gsmode
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "not started: card only"
owns:
  - "cmd/d2scenario/run.go"
  - "internal/scenario/runlabel.go"
  - "internal/scenario/runlabel_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: gswire made leveler.gearScore a three-state knob (0 default equip, 1 SoloLeveling-weights score, 2 derived score), and gsarmlog added the run record field gear_score. cmd/d2scenario/run.go (RunBasis construction near line 1518) still sets only the bool GearScore: scenario.KnobOn(knobs, scenario.KnobGearScore, false), while internal/scenario/runlabel.go:39-42 defines GearScoreMode int (json:"-") and GearScoreValue() falls back to 1 when only the bool is set. So a run with leveler.gearScore=2 would record gear_score 1. Done when: run.go sets GearScoreMode from the knob value (0/1/2), the run record gear_score equals the effective knob for all three values, and a test in internal/scenario covers 0, 1 and 2 (red on current code for 2). Coordinator named predict.go:42; that file/line does not hold the field on main origin (checked 2026-12-23), the field is in runlabel.go:42 (U if another site also needs it).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 test: gear_score int equals the knob for 0, 1 and 2 (red for 2 on current code)
- [ ] #2 effcfg and run record agree for a gearScore=2 row
<!-- AC:END -->
