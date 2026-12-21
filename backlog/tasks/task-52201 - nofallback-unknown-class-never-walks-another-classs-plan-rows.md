---
id: TASK-52201
title: 'nofallback: unknown class never walks another class''s plan rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T02:34:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 50303000
card: "nofallback"
branch: agent/w-nofallback
lane: next
verified: offline
evidence: "go test -p 1 -count=1 -run 'StepsForUnknown' ./internal/bot ok"
result: "offline-verified: go test ./internal/bot ok 2026-12-20 (TestStepsForUnknownClassNoFallback, red on old code); no live behaviour for the two shipped classes."
owns:
  - "internal/bot/plan.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_test.go"
  - "docs/research/class-fallback-audit-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stepsFor returns no rows for an unknown class
- [x] #2 audit doc lists the fallbacks
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/bot ok 2026-12-20 (TestStepsForUnknownClassNoFallback, red on old code); no live behaviour for the two shipped classes.
