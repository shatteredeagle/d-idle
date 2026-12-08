---
id: TASK-16501
title: 'planfacts: plan facts in the catalogue, /api/plans and the Setup fixtures'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-08T05:07:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 15001000
card: "planfacts"
no_milestone: "build pages redesign line card 1 (docs/research/ui-build-pages-review-2026-12-07.md)"
branch: agent/planfacts
lane: next
verified: U
owns:
  - "internal/plandata/catalog.go"
  - "internal/plandata/catalog_test.go"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/planfacts.go"
  - "internal/plandata/planfacts_test.go"
  - "internal/watch/setupapi.go"
  - "internal/watch/setupapi_test.go"
  - "internal/watch/heroplan.go"
  - "internal/watch/testdata/policysheet/*"
  - "tools/uishots/fixtures_setup.go"
  - "tools/uishots/fixtures_setup_test.go"
  - "tools/uishots/serve.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Every plan has a facts set with You will see lines at level 12, 18 and 30 derived from its plan table, no raw ids
- [ ] #2 /api/plans lists vetted plans first with default on the first, community orders apart; /api/hero plan carries facts
- [ ] #3 The fixture viewer serves /api/plans and the game check for Sorceress and Paladin
<!-- AC:END -->
