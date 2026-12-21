---
id: TASK-55901
title: "apiadd: additive native-client API (contract, SSE topics, tipView, quest words)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T05:19:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 52906000
card: "apiadd"
no_milestone: "follows apigaps (TASK-55700)"
branch: agent/w-apiadd
lane: next
verified: offline
evidence: "go test -p 1 -count=1 ./internal/watch ok"
result: "offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.1 shape goldens, SSE topics, tipView, quest words); additive API, ADR 0031 (synthetic proof replaces a user look)."
owns:
  - "internal/watch"
  - "docs/watch.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 contract in /api/config
- [x] #2 topics on change events
- [x] #3 tipView and quest words, old JSON unchanged
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.1 shape goldens, SSE topics, tipView, quest words); additive API, ADR 0031 (synthetic proof replaces a user look).
