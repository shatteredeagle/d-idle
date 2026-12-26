---
id: TASK-75860
title: 'weaponstatefix: TestWeaponStateOf skips without game tables (main red)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T01:54:00Z'
updated_date: '2026-12-26T01:54:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: medium
ordinal: 69397000
card: "weaponstatefix"
no_milestone: "main red 8d42b6b46, coordinator ask 2026-12-25"
branch: agent/mainred
lane: next
fixes: main-red
verified: U
result: "merged, main red fixed: TestWeaponStateOf skips without game tables (geartest.Need); not a behaviour change"
evidence: "CI-equivalent go test ./internal/combat ok"
owns:
  - "internal/combat/weaponstate_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
tslogweapon (#4343) test panicked 'gear: tables not extracted' in CI. Done when the CI-equivalent run passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWeaponStateOf skips when the game tables are absent (geartest.Need), CI-equivalent run of ./internal/combat is green
- [x] #2 go vet ./internal/combat
<!-- AC:END -->
