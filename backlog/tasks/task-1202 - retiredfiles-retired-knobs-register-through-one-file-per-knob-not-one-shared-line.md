---
id: TASK-1202
title: >-
  retiredfiles: retired knobs register through one file per knob, not one shared
  line
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T04:51:00Z'
updated_date: '2026-11-29T05:44:00Z'
labels:
  - bot
  - chore
milestone: m-9
dependencies: []
priority: medium
ordinal: 568000
card: "retiredfiles"
lane: next
ship: on
evidence: five failed graduation merges on 2026-11-28 all conflicted on the RetiredKnobs line; go test ./internal/env passes with the new per-knob files
owns:
  - "internal/env/"
  - "docs/process/dark-launch.md"
  - "tools/darklaunch/"
exclusive: []
contracts: []
result: "Per-knob retired_*.go files register through env.retire; historical line kept; resource.skillCapPerLevel (retired in ledger, unregistered) now registered. Offline tests only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/env/retire.go and per-knob retired_*.go files, historical set unchanged (test)
- [x] #2 ledger retired/default-on rows must be registered (test); doc updated
<!-- AC:END -->
