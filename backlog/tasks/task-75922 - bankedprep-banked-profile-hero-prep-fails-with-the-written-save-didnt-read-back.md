---
id: TASK-75922
title: >-
  bankedprep: banked-profile hero prep fails with 'the written save didn't read
  back'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T18:42:00Z'
updated_date: '2026-12-26T19:52:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "bankedprep"
no_milestone: "lab live tests 2026-12-26"
branch: agent/bankedprep
lane: next
verified: U
owns:
  - "cmd/d2scenario/"
  - "tools/provingground/"
  - "internal/scenario/setup.go"
  - "internal/scenario/scenario_test.go"
exclusive: []
contracts: []
result: "Root cause: HeroName gave 16 characters for a 5-digit seed on a long id (d2s names hold 15; d2d cuts at 15 and refuses its own save). Fixed to cap at 15; effcfg repo root falls back to the working directory for an outside scenario dir. Verified offline by source reading and unit tests, not live."
evidence: "go test ./internal/scenario ./cmd/d2scenario; d2d src components/game/character/character_store.hpp save(), d2s_write.hpp memcpy min(size,15)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Two live runs of a throwaway banked Paladin row from a scenario dir outside the repo were VOID at prep save: the written save didn't read back. Done when the cause is known and fixed or documented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause found with evidence
- [x] #2 Fix or documented layout with a test
<!-- AC:END -->
