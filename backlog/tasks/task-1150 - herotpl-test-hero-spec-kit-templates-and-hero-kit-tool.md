---
id: TASK-1150
title: 'herotpl: test hero spec, kit templates and hero-kit tool'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-28T16:25:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 544000
card: "herotpl"
lane: next
owns:
  - "docs/process/test-heroes.md"
  - "data/heroes/"
  - "tools/hero-kit/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Owner request 2026-11-28: reproducible test heroes. Done when the spec, templates, tool and checks exist and pass offline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/process/test-heroes.md: when, provenance classes (played-clone, lab-played, created), template, build, verify, naming, registration, evidence lines, lifecycle, budget, review checklist
- [ ] #2 data/heroes K1, K2 templates (K3 blocked stub) with build spec and gear snapshot fields; validate passes
- [ ] #3 tools/hero-kit validate/plan/build/evidence-check with unit tests
- [ ] #4 ops new.sh --seed-save/--seed-state with validity refusal and tests
- [ ] #5 check.sh hygiene runs the evidence check: a created hero cannot claim behaviour evidence
- [ ] #6 live: build K1 rebuild with --apply on the worker host (not done here)
<!-- AC:END -->
