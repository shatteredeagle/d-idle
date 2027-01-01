---
id: TASK-76317
title: 'gatecap: one whole-repo gate at a time host-wide, and heal the shared Go build cache'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T19:50:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69565000
card: "gatecap"
serves: "infra"
no_milestone: "load 130 on the worker host 2027-01-02, winopen failed wingate on a damaged go build cache"
branch: agent/gatecap
lane: next
ship: on
evidence: bash tools/gate-slot_test.sh (two concurrent callers serialize; load wait; retry once); git apply --check of the ops patch on a scratch copy; tools/preflight-local.sh
verified: U
result: "gate-slot.sh (flock, load<45 wait, retry-cache) + preflight wiring + ops patch (merge.sh, gate-ci-env.sh, gate_infra.py) + gate-load-cap.md + gocache-check.py; offline tests only, NOT verified live on the worker host"
owns:
  - "tools/gate-slot.sh"
  - "tools/gate-slot_test.sh"
  - "docs/process/gate-load-cap.md"
  - "docs/process/gate-load-cap-patches/*"
  - "tools/gocache-check.py"
  - "tools/preflight-local.sh"
exclusive: []
contracts: []
updated_date: '2027-01-01 20:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator ask 2027-01-02: load average 130 from about 21 concurrent go builds/tests, winopen #4812 failed wingate because the Go build cache returned missing files. Read-only facts so far: ops tools/merge.sh gate_labrun has no flock; gates run before the merge lock; preflight-local.sh also runs go vet/test per agent.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause written: which launches run go test ./... (or -p 4) concurrently per merge worker and per agent preflight-local (ops-repo merge.sh gate_labrun has no lock, verified by grep); one whole-repo gate at a time host-wide via a flock wrapper (tools/gate-slot.sh) that preflight-local.sh and the ops merge.sh proposal call, with a load-below-45 wait
- [x] #2 Go build cache damage (missing entries) on the worker host: detection command and heal procedure written (go clean -cache vs targeted), owner/coordinator-applied; a gate failure that matches the missing-file signature retries once after the heal
- [x] #3 Ops-repo edits (merge.sh, gate-ci-env.sh) listed as a patch for the owner, not applied; tools/preflight-local.sh clean
<!-- AC:END -->
