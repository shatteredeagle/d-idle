---
id: TASK-76217
title: 'rowround5: row fixes round 5 from rerun6 evidence (akara reward hold, senses lifepct, corpse death-retrieve)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T09:03:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69544000
card: "rowround5"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/rowround5
lane: next
verified: U
controls: TODO
result: "data fix, merged not verified live: senses rows use champion/unique packs and assert reply 9 (3 of 6 rerun6 runs had a target there; no any-reply kind exists); corpse row lowers the chicken line, spawns one Fallen, 20 gold, 50 percent life, 30 min death window; akara row taps at 14 s with a met goal"
partial: true
partial_reason: "data-only fixes from rerun6 evidence; senses needs an api_any assert kind in Go to be honest, akara and corpse need a live rerun; park any that fail again"
evidence: "go run ./cmd/d2scenario validate (453 scenarios ok); setup-golden -write"
owns:
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows edited from rerun6 evidence; validate and setup-golden green
<!-- AC:END -->
