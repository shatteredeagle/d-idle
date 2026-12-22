---
id: TASK-18101
title: 'modevars: mode overlay file, loader and validation'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T12:58:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 15004100
card: "modevars"
no_milestone: "follows hcmodevars design note"
branch: agent/modevars
lane: next
verified: U
result: "Offline only, not verified live: overlay package, data/modevars/hardcore.json (S, UNVERIFIED rows), BuildTuningWith, tests on sorceress and barbarian. Not wired into cmd/d2bot (card modeflag)."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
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
