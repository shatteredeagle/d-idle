---
id: TASK-75176
title: >-
  srclaims: rewrite the ScenarioRunner text to the smallest honest claim (the PR
  body) and list the hash gaps
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T16:28:00Z'
updated_date: '2026-12-20T17:20:00Z'
labels:
  - docs
  - chore
  - lane-decomp
milestone: m-14
dependencies: []
priority: medium
ordinal: 69094000
card: "srclaims"
branch: agent/srclaims
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): draft text only (nothing posted); leakcheck and preflight clean at merge. Original result: docs only, not verified live: draft rewritten as PR-body material to the Fable smallest honest claim; hash gaps listed; nothing posted"
owns:
  - "docs/upstream/scenariorunner-issue-draft.md"
evidence: "docs/upstream/scenariorunner-issue-draft.md; go run ./cmd/leakcheck -mode fail; tools/preflight-local.sh; cleanup 2026-12-20: docs/upstream/scenariorunner-issue-draft.md present on origin/main (checked 2026-12-20); merge 2f4011416c (agent/srclaims)"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review docs/probes/sr-fable-review-2026-12-20.md (F1-F5). Owner 2026-12-20: no issue, PR later. Rewrite the draft as PR-body material limited to: his test_world_determinism, five processes, main d4533c915, 1000 ticks, three level arrivals, four rounds, equal per-tick hash streams, other seed differs (cite sr-p1a); one sentence that a fork run with a wider hash agreed for two Act 1 scenarios of 3300 ticks on two days. Drop 'no wall-clock read' and 'same in the headless app'; give the not-covered hash list (gaps, not on purpose); note merged PRs 1142/1143 say 'state hashes of the whole game' (do not edit them; owner decides). Nothing is posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Draft rewritten to the review's smallest honest claim, every line tagged with its record
- [x] #2 The hash not-covered list is in the doc, marked as gaps
<!-- AC:END -->
