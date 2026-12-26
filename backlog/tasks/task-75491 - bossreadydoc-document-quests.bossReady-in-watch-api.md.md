---
id: TASK-75491
title: 'bossreadydoc: document quests[].bossReady in watch-api.md'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T02:39:00Z'
labels:
  - docs
  - chore
  - lane-api
dependencies: []
priority: medium
ordinal: 69270000
card: "bossreadydoc"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/bossreadydoc
lane: next
verify: live
verified: offline
result: docs/watch-api.md section on quests[].bossReady, docs only; not verified live
live_check: "none needed (docs only)"
started: 2026-12-22
owns:
  - "docs/watch-api.md"
exclusive: []
contracts: []
evidence: "read bossready.go, desk.go, plandata/boss_levels.go; tools/preflight-local.sh; merge 70419f1cc4 of agent/bossreadydoc on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open; verified offline 2026-12-25 (verifysprint): docs/watch-api.md bossReady section present (line 141); merge 70419f1cc4"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/watch-api.md has a bossReady section that matches internal/questboard/bossready.go and desk.go
- [x] #2 Live check: none needed (docs only) (live check)
<!-- AC:END -->
