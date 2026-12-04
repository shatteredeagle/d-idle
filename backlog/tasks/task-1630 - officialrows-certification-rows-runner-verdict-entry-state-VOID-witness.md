---
id: TASK-1630
title: 'officialrows: certification rows, runner verdict, entry state, VOID, witness'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T18:14:00Z'
labels:
  - d2d
  - feature
dependencies: []
priority: medium
ordinal: 736000
card: "officialrows"
no_milestone: "follow-up of the testreview card"
branch: agent/officialrows
lane: next
verified: U
owns:
  - "cmd/d2scenario/official.go"
  - "cmd/d2scenario/official_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/stop.go"
  - "cmd/d2scenario/main.go"
  - "internal/scenario/official.go"
  - "internal/scenario/officialguard.go"
  - "internal/scenario/official_test.go"
  - "internal/scenario/bossquests.json"
  - "internal/scenario/result.go"
  - "internal/scenario/geartier.go"
  - "internal/scenario/herosave.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "data/gearTiers/paladin.json"
  - "data/gearTiers/sorceress.json"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "docs/official-rows.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 official.* rows refused outside the repo, from a dirty tree or off origin/main (override relabels EXPLORATORY)
- [ ] #2 budget.stop_on boss_killed ends the run and the runner writes GREEN, RED or VOID
- [ ] #3 target-reachable preflight and corpus recipe fields
- [ ] #4 entry state per gear tier, purse written down, level and merc refused
- [ ] #5 VOID against FAIL classification with tests
- [ ] #6 witness field and report-only witness command
<!-- AC:END -->
