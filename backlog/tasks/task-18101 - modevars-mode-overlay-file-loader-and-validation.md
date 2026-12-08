---
id: TASK-18101
title: 'modevars: mode overlay file, loader and validation'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-08T12:58:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 15004100
card: "modevars"
no_milestone: "follows hcmodevars design note"
branch: agent/modevars
lane: next
verified: U
result: "Offline only, not verified live: overlay package, data/modevars/hardcore.json (S, UNVERIFIED rows), BuildTuningWith, tests on sorceress and barbarian. Not wired into cmd/d2bot (card modeflag)."
owns:
  - "internal/modevars/"
  - "data/modevars/"
  - "docs/modevars.md"
  - "internal/bot/config.go"
  - "internal/bot/mode.go"
  - "internal/bot/mode_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0035 item 3, design note section 7 card modevars. Done when: hardcore.json loads, unknown key or class is an error.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 internal/modevars loads and validates data/modevars/hardcore.json against the knob registry and class table
- [x] #2 overlay applies between profile and overrides; tests on two classes
- [x] #3 seeded values cite their design-note source, tagged UNVERIFIED
<!-- AC:END -->
