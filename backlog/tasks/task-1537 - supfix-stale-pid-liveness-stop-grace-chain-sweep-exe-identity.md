---
id: TASK-1537
title: 'supfix: stale-pid liveness, stop grace chain, sweep exe identity'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:29:00Z'
updated_date: '2026-12-03T06:40:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 709000
card: "supfix"
no_milestone: "follow-up of the standalone security review"
branch: agent/supfix
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "F4 lock-based liveness, F6 grace chain 50<100<110 s with group kill and an honest stopped, F7 exe-inside-bundle sweep identity; offline tests only, not verified live (no Windows, no real game). [bclean-verify2 2026-12-20] Verified live: stop grace chain and clean stop ran on real bundles: Windows smoke 0.1.6 (G4 MET, clean stop re-judged PASS after the late-exit probe) and the 8 h Linux soak 0.1.6 (stop exit 0, 'didle: stopped')."
evidence: "docs/probes/windows-smoke-0.1.6-2026-12-10.md, docs/probes/linux-soak-0.1.6-2026-12-09.md"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Findings F4, F6, F7 of docs/reviews/standalone-security-review-2026-12-03.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A stale state.json with a reused pid does not block start (lock decides)
- [x] #2 Stop grace chain 50 < 100 < 110 s, group kill, stopped only when all gone
- [x] #3 Orphan sweep requires the exe inside the bundle
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
