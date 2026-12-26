---
id: TASK-75924
title: 'prequeue: tools/prequeue.sh, one command that reproduces what the queue and CI catch before a worker reports done'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T18:44:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69415000
card: "prequeue"
no_milestone: "ops tooling for the lab-speed push"
branch: agent/prequeue
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "run tools/prequeue.sh on a branch that touches a tiers.json row and one that changes a Go package; both finish in minutes"
started: 2026-12-26
owns:
  - "tools/prequeue.sh"
  - "tools/prequeue_test.sh"
  - "docs/prequeue.md"
  - "AGENTS.md"
  - "tools/preflight-sentinels.txt"
  - "tools/preflight-local.sh"
  - "tools/ci/tests/preflight_local_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/prequeue.sh runs affected-package plus reverse-dependency tests through the CI-equivalent env
- [ ] #2 sentinel tests run when scenario, knob or wiring files change
- [ ] #3 changed tool tests run with a process-count guard
- [ ] #4 owns, cardstate, leakcheck, hygiene as preflight-local
- [ ] #5 --prove shows new tests fail on base and pass on branch without git stash
- [ ] #6 per-step timing, parallel independent steps, nice 19, optional --cloud
- [ ] #7 AGENTS.md one line added; test and doc present
- [ ] #8 Live check: run tools/prequeue.sh on a branch that touches a tiers.json row and one that changes a Go package; both finish in minutes (live check)
<!-- AC:END -->
