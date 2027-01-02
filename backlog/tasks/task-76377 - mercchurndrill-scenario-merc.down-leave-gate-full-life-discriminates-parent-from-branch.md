---
id: TASK-76377
title: 'mercchurndrill: retire scenario merc.down-leave-gate-full-life (cannot discriminate); proof is the unit test plus att5'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T22:18:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69567000
card: "mercchurndrill"
serves: "evidence"
no_milestone: "scenario fix"
branch: agent/mercchurn-drill
lane: next
owns:
  - "tools/provingground/scenarios/mercchurn.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/mercchurn.md"
exclusive: []
contracts: []
verified: offline
result: "Scenario merc.down-leave-gate-full-life RETIRED (file, tiers row, golden rows removed; docs/mercchurn.md updated). The lab ran both legs three times and both were GREEN: a clvl 18 hero at full life kills the Blood Moor crowd before the old leave rule is evaluated (no 'merc: down in a crowd' line in either leg), so it cannot go RED. Proof for mercchurn is the unit test TestDeadMercNoPortalAtFullLife (fails on the old code: answered TownPortal; passes now; Barbarian crowd 4 and crowd 8) plus att5 as live corroboration (merc-down leaves per game minute in the arm logs, baseline att4 0.022 per game minute). Not verified live."
evidence: "lab legs NEW GREEN and PRE GREEN (coordinator message 2027-01-03); go test ./internal/scenario ./cmd/d2scenario; docs/mercchurn.md section Scenario decisions"
updated_date: '2027-01-01 23:38'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario has the valid drill setup and a non-vacuous positive assertion; golden and tiers regenerated; go test ./internal/scenario ./cmd/d2scenario pass
<!-- AC:END -->
