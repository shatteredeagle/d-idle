---
id: TASK-58600
title: "apiadd2: additive native-client API batch two (vault/quests/alerts topics, log cursor, engine block, choice words, API docs)"
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T13:00:00Z'
updated_date: '2026-12-15T20:57:00Z'
labels:
  - bot
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 52907000
card: "apiadd2"
no_milestone: "follows apiadd (TASK-55901)"
branch: agent/w-apiadd2
lane: next
verified: offline
evidence: "go test -p 1 -count=1 ./internal/watch ok"
result: "offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.2 shape goldens, SSE topics, log cursor); additive API, ADR 0031 (synthetic proof replaces a user look)."
owns:
  - "internal/watch"
  - "internal/charsel"
  - "docs/watch.md"
  - "docs/watch-api.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Batch two of docs/research/flutter-client-api-gaps-2026-12-10.md: cards A2, A6, A7, A8, A10, A11 and the open parts of A3 and A5.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SSE topics vault, quests and alerts are emitted
- [x] #2 item-choice words in /api/quests words, cross-checked with the page JS under node
- [x] #3 log cursor, engine block, shape goldens, docs/watch-api.md with code-walk tests
- [x] #4 old JSON unchanged (goldens only gained fields), hash-neutral
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.2 shape goldens, SSE topics, log cursor); additive API, ADR 0031 (synthetic proof replaces a user look).
