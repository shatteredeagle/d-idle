---
id: TASK-75197
title: 'archetypesrc: one archetype source and a typed error (Class.Caster() on an unknown class must error, not read melee)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69111000
card: "archetypesrc"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/d2 ./internal/bot -run Archetype
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/d2/classtraits.go"
  - "internal/bot/admission.go"
  - "internal/bot/earlyroute.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-data-nav-2026-12-20.md section 5 card 2 (G2). Build flexibility rule in AGENTS.md: never fall back silently for an unknown class. Class.Caster() ignores the TraitsOf error and returns false; admission.go and earlyroute.go each pick an archetype. One source (classtraits), a typed error naming the class, a test that act2plan.json archetype equals classtraits caster for all 7 classes. The three files are not hot files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: unknown class returns an error naming it from the archetype lookup; no silent melee
- [ ] #2 Test: act2plan.json archetype equals the classtraits caster flag for all 7 classes
- [ ] #3 Two-build test: Paladin (melee) and Sorceress (caster) admission View built from the single source
<!-- AC:END -->
