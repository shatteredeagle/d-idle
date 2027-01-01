---
id: TASK-76144
title: 'wiregoldens: shape goldens and docs entries for the /api routes the UI reads that have none'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T14:48:00Z'
labels:
  - watch
  - feature
  - lane-api
dependencies: []
priority: medium
ordinal: 69510000
card: "wiregoldens"
serves: "infra"
no_milestone: "coordinator ask 2026-12-29: fill golden gaps"
branch: agent/wiregoldens
lane: next
verify: live
verified: U
result: "merged, not verified live: 17 shape goldens (app-automation, -switch, playcap, -resume, plans, orders, thoughts, whyline, explain, return, skills, merc, -revive, unlocks-next, hello) + docs section; /api/away and /api/unlocks are not registered routes, so none"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "none: offline contract test, goldens green"
started: 2026-12-29
owns:
  - "internal/watch/testdata/contract"
  - "internal/watch/wiregoldens_contract_test.go"
  - "docs/watch-api.md"
evidence: "go vet + go test -p 1 ./internal/watch ok; GOOS=windows go vet ok; wirecheck.py 14 pinned 0 unpinned"
exclusive: []
contracts: []
updated_date: '2026-12-29 15:09'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Audit 2026-12-29: ~180 /api routes registered in internal/watch have no shape golden and ~48 are mentioned in no doc. Batch 1 covers what ui/lib reads. wirecheck.py says 0 unpinned only because it checks recorded fixtures. Later batches (vault, inventory, quests, support, update POSTs) are separate cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 shape goldens + docs entries for POST /api/automation/switch, GET /api/automation, /api/playcap, /api/playcap/resume (golden only)
- [x] #2 goldens + docs for the other UI-read routes without one: plans, orders, return, skills, merc (+revive), unlocks, unlocks/next, whyline, explain, thoughts, away, hello
- [ ] #3 Live check: none: offline contract test, goldens green (live check)
<!-- AC:END -->
