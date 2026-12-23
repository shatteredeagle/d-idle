---
id: TASK-75494
title: >-
  gsseeds: register the held-out seeds for the earned Barbarian and Druid
  Andariel rows
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T03:35:00Z'
updated_date: '2026-12-23T04:35:00Z'
labels:
  - bot
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69271000
card: "gsseeds"
branch: agent/gsseeds
lane: next
verified: U
result: 'merged, not verified live: registers seeds 6270-6273 (bar-b) and 6280-6283 (dru-b); register loads and scenario seed tests pass'
evidence: 'go test -p 1 ./internal/scenario -run Register or Seed: ok; tools/preflight-local.sh'
owns:
  - "data/seeds/heldout.d/gsseeds.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: an unregistered seed makes a run Unverified (docs/process/run-labels.md); the rows of card gsrows need their held-out seeds registered before any run. Done when: gsseeds.json registers both seed sets. Merge order: the registry check in internal/scenario looks seeds up from the rows in levelfresh.json, so this branch merges AFTER or alongside agent/gsrows (the file alone is harmless before it).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 data/seeds/heldout.d/gsseeds.json registers Barbarian seeds 6270-6273 (level.fresh-andariel-bar-b) and Druid seeds 6280-6283 (level.fresh-andariel-dru-b) with registered_before_any_run true
- [x] #2 Seed register loads and tools/preflight-local.sh is clean
<!-- AC:END -->
