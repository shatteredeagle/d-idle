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
result: "tools/prequeue.sh built: affected packages plus reverse dependencies, sentinels chosen by path (scenario/tiers rows, knobs, wiring, the preflight list) under the merge gate CI env (inline GATE_CI_SNIP, test compares it with the ops gate-ci-env.sh), tool tests with a PREQUEUE_TOKEN process-leak guard and a static sidecar refusal, --prove via a throwaway base worktree (no stash), per-step times, parallel when Go is remote, nice 19, --local/--host/--cloud (cloud opt-in). Files outside the original owns: tools/preflight-local.sh (new PREFLIGHT_SKIP env) and tools/ci/tests/preflight_local_test.sh (untouched, still green). Verified by tools/prequeue_test.sh (15 checks, offline) and real runs on throwaway branches on the gate host: low-level Go package 316 s (147 packages), tiers.json note 40 s clean, tiers.json row deleted fails in 14 s on TestTiersCoverEveryScenario, failing test fails. Not verified on a real worker branch yet (live box left open). proof: see evidence"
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
- [x] #1 tools/prequeue.sh runs affected-package plus reverse-dependency tests through the CI-equivalent env
- [x] #2 sentinel tests run when scenario, knob or wiring files change
- [x] #3 changed tool tests run with a process-count guard
- [x] #4 owns, cardstate, leakcheck, hygiene as preflight-local
- [x] #5 --prove shows new tests fail on base and pass on branch without git stash
- [x] #6 per-step timing, parallel independent steps, nice 19, optional --cloud
- [x] #7 AGENTS.md one line added; test and doc present
- [ ] #8 Live check: run tools/prequeue.sh on a branch that touches a tiers.json row and one that changes a Go package; both finish in minutes (live check)
<!-- AC:END -->
