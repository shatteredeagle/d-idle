---
id: TASK-74356
title: 'tidy019: loot.rulesEngineLate defaults to 1 (tidy stage on)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T01:01:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 68732000
card: "tidy019"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p8
lane: later
verified: U
evidence: "merged via queue #3169 (commit 13526c7, 2026-12-13); not verified live"
live_check: "earned run with loot.rulesEngineLate 1 (the default): success = tidy chore stash and drop decisions come from the rules engine (log stage tidy) with no regression in kept items; sell stage 2 stays dark"
owns:
  - "data/darklaunch/loot.rulesEngineLate.json"
  - "internal/env/tuning_loot.go"
  - "internal/loot/rulesengine_test.go"
exclusive: []
contracts: []
result: "Owner go 2026-12-12: loot.rulesEngineLate defaults to 1, so the tidy chore's stash and drop decisions come from the rules engine (Starter preset); sell (value 2) stays dark and the dark-launch row stays open. internal/loot TestEngineDefaultStageIsGround now wants stage tidy and fails on the old default (ground). Commit 38efda6e2 claims a 264,600-decision replay with 0 mismatches (not re-run here). Package tests green locally at nice 19; offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
