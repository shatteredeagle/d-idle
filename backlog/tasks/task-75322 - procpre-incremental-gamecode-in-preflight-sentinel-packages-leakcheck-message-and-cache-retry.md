---
id: TASK-75322
title: >-
  procpre: incremental gamecode in preflight, sentinel packages, leakcheck
  message and cache retry
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:48:00Z'
updated_date: '2026-12-21T19:16:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69192000
card: "procpre"
no_milestone: "process review R1 items 4c, 9, 10"
branch: agent/procpre
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verified: U
owns:
  - "cmd/leakcheck/"
  - "tools/preflight-local.sh"
  - "tools/preflight-sentinels.txt"
  - "tools/ci/gamecode_guard.sh"
  - "tools/ci/gamecode_test.sh"
exclusive: []
contracts: []
result: "merged, not verified live: gamecode_guard incremental via GAMECODE_BASE (37 s to 0.1 s in preflight), sentinel packages through the worker host (about 70 s measured), leakcheck failure message plus safety proof test, one retry on a corrupt build cache. No new allow entries: Forgotten Tower is already a phrase entry and no other game noun was found in the week of reword commits."
evidence: "go test ./cmd/leakcheck; bash tools/ci/gamecode_test.sh (fails on the old guard, passes on the new); sentinel command run through the worker host, 13 packages ok"
live_check: "the next 5 queue adds after merge: preflight shows gamecode_guard incremental, and no sentinel test fails first at the merge gate"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R1 #4c, #9, #10. Safety: gamecode incremental is the worker's own accepted plan (main passed in full; guard changes force full). Sentinels only add a check. Leakcheck allow entries unchanged (docs/process/leakcheck-allow.txt is commons; Forgotten Tower is already a phrase entry); only messages and tests changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 preflight-local.sh scans gamecode incrementally (GAMECODE_BASE) and a seeded violation still fails (tools/ci/gamecode_test.sh)
- [x] #2 preflight-local.sh runs the sentinel packages (tools/preflight-sentinels.txt) on the worker host when the diff touches Go, data or knobs
- [x] #3 leakcheck names the token and the fix; the phrase-allow safety proof test passes; preflight retries once on a corrupt build cache
- [ ] #4 LIVE: the next 5 queue adds after merge show no preflight step over 60 s for gamecode and no sentinel failure first seen at the merge gate
<!-- AC:END -->
