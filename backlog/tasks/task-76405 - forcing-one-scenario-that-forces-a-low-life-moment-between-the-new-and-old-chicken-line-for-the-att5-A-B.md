---
id: TASK-76405
title: 'forcing: one scenario that forces a low-life moment between the new and old chicken line, for the att5 A/B'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T03:46:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: high
ordinal: 69607000
card: "forcing"
serves: "infra"
no_milestone: "review follow-up epic-decisiontree (att5 forcing scenario)"
branch: agent/forcing
lane: next
epic: epic-decisiontree
verified: U
partial: true
partial_reason: 'the BASE (RED) and NEW (GREEN) live runs belong to the lab lane; the row was validated offline only'
result: 'scenario forcing.lowlife.chickenband (field start, 18 percent life, scroll and potions, two Fallen) forces the chicken band 10 to 25; NOT run live. The boss-finish half is not forcible: stagedfix is already in 3d07c92752 and no op sets boss life.'
evidence: 'go run ./cmd/d2scenario validate; setup-golden -write'
owns:
  - "tools/provingground/scenarios/forcing.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/golden/setup-played.tsv"
exclusive: []
contracts: []
updated_date: '2027-01-02 05:19'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Forcing scenario for the chicken-line band; boss-finish half not forcible (see result).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 forcing.lowlife.chickenband validates and its setup goldens are written
- [ ] #2 lab lane runs it on BASE 3d07c92752 (RED) and NEW 48280c8af3 (GREEN)
<!-- AC:END -->
