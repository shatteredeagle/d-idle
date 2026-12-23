---
id: TASK-75533
title: >-
  gswire: leveler adapter for the derived gear-score interfaces and a
  leveler.gearScore=2 derived path (default unchanged)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T10:53:00Z'
updated_date: '2026-12-23T13:51:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69292000
card: "gswire"
no_milestone: "wiring of gsderiveskill/gsderiverate/gsmana/gsmargin (hero scorers on main) for gsarm 75505"
branch: agent/gswire
lane: next
verify: live
verified: U
result: "step two merged, not verified live: internal/leveler/gearwire.go (levelerModels = SkillModel+RateModel+ManaModel from power skill data, charstats and manadata.json; per-slot gearscore.Derived; margin provider injected, nil in rescoreGear so defensive terms stay SoloLeveling until a reference pack is chosen), leveler.gearScore Max 2 (0 off, 1 weights, 2 derived, one log line per scored item with weights and derived), ManaAfterKill filled from stat 138 (V against itemstatcost on the worker host). Default 0/1 byte-identical; config_hash 91c76e41246d before and after. AC3 live check open."
evidence: "go test on the worker host -run TestLevelerModels|TestGearScore|TestGearStatIDs|TestGearAdapter ./internal/leveler pass; go run ./cmd/effcfg --app hash 91c76e41246d unchanged"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a gsarm earned arm with leveler.gearScore=2 logs derived gear decisions next to the weights score"
started: 2026-12-23
owns:
  - "docs/probes/gswire-study-2026-12-23.md"
  - "internal/leveler/gearwire.go"
  - "internal/leveler/gearwire_test.go"
  - "internal/leveler/gearscore.go"
  - "internal/leveler/gearscore_adapter_test.go"
  - "internal/env/tuning_leveler.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-23. The study doc is step one; the code owns (internal/leveler/gearwire.go, tests, internal/env/tuning_leveler.go, release/gates.json) are added to the card in step two when the study says what is possible. Owner decision 2026-12-23: derived scores must MATCH SoloLeveling first (about 90% agreement on the fixed corpus), diverge only where earned runs show ours does better.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 STUDY FIRST (doc docs/probes/gswire-study-2026-12-23.md): per interface (gearscore.SkillModel, RateModel, ManaModel, MarginProvider; internal/gearscore/derive_skills.go, derive_rates.go, derive_mana.go, margin.go) the real data source that exists today (file:line) versus what is missing (U), and what the leveler.gearScore=2 comparison arm of lab card gsarm 75505 needs
- [x] #2 implementation after the study and after the amazonrebuybot merge: an adapter in internal/leveler implementing the four interfaces (real power model from internal/leveler/gearmargin.go), a new value leveler.gearScore=2 (derived path), default 0/1 unchanged so nothing changes until chosen; report the config_hash effect (a changed knob max is CFG-likely: alone); tests on two classes
- [ ] #3 Live check: a gsarm earned arm with leveler.gearScore=2 logs derived gear decisions next to the weights score (live check)
<!-- AC:END -->
