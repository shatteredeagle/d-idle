---
id: TASK-2353
title: >-
  questionsui: UI side of dropping player questions (noadvice, returndecisions,
  sheettrim)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T23:22:00Z'
updated_date: '2026-12-06T00:10:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 2301000
card: "questionsui"
no_milestone: "follows questionsreview owner decisions"
branch: agent/questionsui
lane: next
verified: U
owns:
  - "internal/watch"
  - "data/unlocks/ladder.json"
  - "cmd/d2bot/funwire_test.go"
  - "docs/design/questions-ui-wave1-2026-12-05.md"
result: "see docs/design/questions-ui-wave1-2026-12-05.md; verified offline (go test internal/watch, goldens, screenshots), not live"
evidence: "go test -short ./internal/watch ok; goldens returnscreen and policysheet updated; screenshots at 390 and 1200 wide"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Equip sheet better/worse line removed
- [x] #2 Worth making is a late unlock (worthmaking, level 30)
- [x] #3 Return screen lists what the hero decided with reasons
- [x] #4 Policy sheet capped to six rows and one dial
<!-- AC:END -->
