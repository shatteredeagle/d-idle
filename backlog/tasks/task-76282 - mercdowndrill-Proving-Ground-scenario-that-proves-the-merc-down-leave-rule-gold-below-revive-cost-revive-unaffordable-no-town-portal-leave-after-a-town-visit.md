---
id: TASK-76282
title: 'mercdowndrill: Proving Ground scenario that proves the merc-down leave rule (gold below revive cost: ''revive unaffordable'', no town-portal leave after a town visit)'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-01T16:59:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: high
ordinal: 69560000
card: "mercdowndrill"
serves: "evidence"
no_milestone: "lab tooling, short proof before G1 attempt 4"
branch: agent/mercdowndrill
lane: next
verified: U
result: "merged, not verified live: scenario merc.down-unaffordable-stays plus pre.merc_dead (debug merc kill after the hire); validate and setup-golden clean, not run live"
evidence: "go run ./cmd/d2scenario validate (ok); go test -p 1 ./internal/scenario/ (ok, TestMercDeadFollowsTheHeal); setup-golden -write"
partial: true
partial_reason: "scenario card filed by the lab lane; a worker writes it, boxes stay open until it runs green on main"
owns:
  - "tools/provingground/scenarios/mercdowndrill.json"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/setup_test.go"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
  - "backlog/tasks/task-76280*"
exclusive: []
contracts: []
updated_date: '2027-01-01 18:10'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
mercbroke (#4797) has only offline proofs. No scenario covers merc-down leave with unaffordable revive (act2merc and merc.json do not). Owner standing rule 2027-01-01: a short proof per fix before any long arm.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scenario: hero with a dead merc, gold below the revive cost, a crowd in the field; PASS when bot.log has 'merc: down in a crowd, not leaving: revive unaffordable' and no 'leaving action=town-portal' right after a town visit
- [ ] #2 Runs under 15 virtual minutes through tools/provingground/run.sh
<!-- AC:END -->
