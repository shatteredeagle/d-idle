---
id: TASK-76042
title: 'onboardgolden: shape golden for GET /api/onboarding and docs/watch-api.md route entry'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:24:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: low
ordinal: 69464000
branch: agent/onboardgolden
result: 'merged, not verified live: app-onboarding.shape golden + TestContractShapeOnboarding + docs/watch-api.md Onboarding entry'
evidence: 'go test -p 1 ./internal/watch; go vet ./internal/watch'
card: "onboardgolden"
serves: "player:native clients can read the onboarding checklist"
no_milestone: "coordinator request 2026-12-27"
lane: next
verified: U
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/onboarding_contract_test.go"
  - "docs/watch-api.md"
exclusive: []
contracts: []
updated_date: '2026-12-29 14:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator relay 2026-12-27: /api/onboarding has no shape golden. Additive docs and golden only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/watch-api.md has the /api/onboarding route entry with the reply shape (OnboardingView); a shape golden covers it
<!-- AC:END -->
