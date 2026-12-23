---
id: TASK-75534
title: 'gscombine: one gearscore entry point combining skill, rate, mana and defence weights, calling MarginProvider, with fillStats setting ManaAfterKill'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T11:01:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69292000
card: "gscombine"
no_milestone: "hero gap 1 of the gswire study"
branch: agent/gscombine
lane: next
verify: live
verified: U
result: "merged, not verified live; agreement 83.0% (420 of 506 decisive pairs) over the 9 sololeveling_* sor/pal builds with test data, defence path on the test margin model (derive_defense.go): hammerdin 82.1, smiter 86.0, paladin_start 86.0, blizzballer 83.9, blova 83.9, sor_cold 83.9, sor_leveling 83.9, meteorb 83.9, sor_start 73.2. Other classes not derivable offline (no test skill data). Bot half left: fillStats must set it.ManaAfterKill = g(gearscore.StatManaAfterKill) (138, U not read from the table here), plus the margin provider, models and plans in leveler gearwire."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "n/a offline: the derived score of the fixed corpus pairs agrees with the weights score at least as before"
started: 2026-12-23
owns:
  - "internal/gearscore/combine.go"
  - "internal/gearscore/combine_test.go"
  - "internal/gearscore/derive_mana.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/gswire-study-2026-12-23.md (agent/gswire 6eaf228868, V file:line in the doc). Coordinator order 2026-12-23: the bot lead cuts the card, the coordinator briefs the worker; gswire (TASK-75533) implementation waits for gscombine and amazonrebuybot on main. Owner decision 2026-12-23: derived gear scores must MATCH SoloLeveling first, diverge only where earned runs show ours does better. Gaps: nothing calls MarginProvider, no combined entry point, ManaAfterKill never set by fillStats.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 an exported entry point (name your own, e.g. Derived.Score) combines the SkillModel, RateModel and ManaModel weights and the defence terms and calls MarginProvider for the margin term; no import of internal/power or internal/bot; error on an unknown class or table (AGENTS.md); two-class tests with fakes
- [ ] #2 (hero half done: const gearscore.StatManaAfterKill=138; fillStats is in internal/leveler, bot lane, not edited) fillStats sets Item.ManaAfterKill from the item stat (verify the stat id against the itemstatcost table, V) so derive_mana.go:161 reads it; the agreement report on internal/gearscore/testdata/corpus.json still passes
- [ ] #3 Live check: n/a offline: the derived score of the fixed corpus pairs agrees with the weights score at least as before (live check)
<!-- AC:END -->
