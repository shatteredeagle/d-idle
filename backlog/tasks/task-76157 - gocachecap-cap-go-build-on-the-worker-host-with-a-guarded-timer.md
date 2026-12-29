---
id: TASK-76157
title: 'gocachecap: cap ~/.cache/go-build on the worker host with a guarded timer'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-29T17:52:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69515000
card: "gocachecap"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/gocachecap
lane: next
verify: live
verified: offline
result: script, offline test (below/above/gate/go-running/dry-run) and install doc merged; not installed, not verified live
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "on the worker host: unit installed, a dry run logs size and gate state, a real run above threshold clears the cache"
started: 2026-12-29
owns:
  - "tools/ci/gocache_cap.sh"
  - "tools/ci/gocache_cap_test.sh"
  - "docs/process/gocache-cap.md"
exclusive: []
contracts: []
evidence: "bash tools/ci/gocache_cap_test.sh: ok"
updated_date: '2026-12-29 18:03'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
the worker host's ~/.cache/go-build regrew 0 to 20G in about 2 h of gate builds after the 10:28 clean and has hit 50G+; free disk 78G and falling, lab arms pause starts at 52G. Safe fix: user timer runs the script; if the dir exceeds the threshold and no gate/go build is running, run go clean -cache, log it. Never find from /; never touch d2-pg-nightly or andyrecert dirs; the script only du's/cleans the go cache dir.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 script tools/ci/gocache_cap.sh: dry-run flag, threshold env (default 30G), skips when a merge gate or go build is running, logs one line per run
- [x] #2 shell test gocache_cap_test.sh covers below, above, gate-running, dry-run
- [x] #3 docs/process/gocache-cap.md has the systemd user service + timer text and the install/rollback commands for the owner
- [ ] #4 Live check: on the worker host: unit installed, a dry run logs size and gate state, a real run above threshold clears the cache (live check)
<!-- AC:END -->
