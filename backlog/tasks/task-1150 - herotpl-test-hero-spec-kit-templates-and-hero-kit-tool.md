---
id: TASK-1150
title: 'herotpl: test hero spec, kit templates and hero-kit tool'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T16:25:00Z'
updated_date: '2026-11-28T16:45:00Z'
labels:
  - ops
  - feature
milestone: m-11
dependencies: []
priority: medium
ordinal: 544000
card: "herotpl"
result: "Spec docs/process/test-heroes.md (three provenance classes incl. lab-played, build spec, plausibility, evidence rules E1-E5, zero-write PG rows listed); templates data/heroes K1 ready, K2/K2L/K3 blocked; tools/hero-kit validate/plan/build/evidence-check/request with 26 unit tests; check.sh hygiene runs it; ops new.sh --seed-save/--seed-state (ops branch agent/herotpl). Not verified live: no hero built by the tool. Build-specific data lives in the templates and data/heroes/rules.json (class base stats), none in code."
lane: next
owns:
  - "docs/process/test-heroes.md"
  - "data/heroes/"
  - "tools/hero-kit/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
partial: true
partial_reason: "closed Done with acceptance box(es) #6 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner request 2026-11-28: reproducible test heroes. Done when the spec, templates, tool and checks exist and pass offline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/test-heroes.md: when, provenance classes (played-clone, lab-played, created), template, build, verify, naming, registration, evidence lines, lifecycle, budget, review checklist
- [x] #2 data/heroes K1, K2 templates (K3 blocked stub) with build spec and gear snapshot fields; validate passes
- [x] #3 tools/hero-kit validate/plan/build/evidence-check with unit tests
- [x] #4 ops new.sh --seed-save/--seed-state with validity refusal and tests
- [x] #5 check.sh hygiene runs the evidence check: a created hero cannot claim behaviour evidence
- [ ] #6 live: build K1 rebuild with --apply on the worker host (not done here)
<!-- AC:END -->
