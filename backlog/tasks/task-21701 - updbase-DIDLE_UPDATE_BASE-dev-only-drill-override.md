---
id: TASK-21701
title: 'updbase: DIDLE_UPDATE_BASE dev-only drill override'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T18:29:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 18207000
card: "updbase"
no_milestone: "update path 2026-12-08 design, user decisions"
branch: agent/updcards
lane: next
verified: U
result: "DIDLE_UPDATE_BASE (with DIDLE_DEV=1) points the release list and assets at a test base; https or loopback http, allow-list shrinks to that host, bad value is an error. Adds no trust: tests refuse unsigned, tampered and wrong-key manifests from the override (linux and windows asset sets). Offline tests only; NOT run against a real drill release."
owns:
  - "internal/didleupdate/base_override.go"
  - "internal/didleupdate/base_override_test.go"
  - "internal/didleupdate/adapter_env.go"
  - "docs/standalone-update.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 DIDLE_UPDATE_BASE moves the list and asset base only with DIDLE_DEV=1; adds no trust (unsigned, wrong-key, tampered manifests refused in tests, linux and windows)
- [x] #2 documented dev-only, off by default
<!-- AC:END -->
