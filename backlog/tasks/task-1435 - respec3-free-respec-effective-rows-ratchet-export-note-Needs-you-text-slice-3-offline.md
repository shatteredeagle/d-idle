---
id: TASK-1435
title: >-
  respec3: free respec effective rows, ratchet, export note, Needs-you text
  (slice 3, offline)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:28:00Z'
updated_date: '2026-12-01T04:40:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-22
dependencies: []
priority: medium
ordinal: 669000
card: "respec3"
branch: agent/respec3b
lane: next
ship: on
evidence: "go test -p 1 ./internal/leveler ./internal/plandata ./internal/buildfile: TestEffectiveRows*, TestRespecAskText, TestExportPlanRespecNote"
result: "Slice 3 offline: leveler.EffectiveRows plus a post-respec quest-point test, ratchet walk of the respec path, export note, RespecAskText (not wired), word 41 UNVERIFIED banner. Tests: go test -p 1 ./internal/leveler ./internal/plandata ./internal/buildfile ./internal/d2 ./internal/quest. Not verified live."
owns:
  - "internal/leveler/respec.go"
  - "internal/leveler/respec_view.go"
  - "internal/leveler/respec_view_test.go"
  - "internal/plandata/respec_test.go"
  - "internal/plandata/consistency_test.go"
  - "data/build-cap-ratchet.json"
  - "internal/buildfile/plans.go"
  - "internal/buildfile/plans_test.go"
  - "docs/quest.md"
  - "internal/quest/dialog.go"
  - "internal/d2/respectoken.go"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 EffectiveRows used by the Normal-30 quest-point test for the post-respec path
- [x] #2 Ratchet entries for the respec path walk
- [x] #3 Export note for a build with a respec step
- [x] #4 Word 41 conflict noted in code and docs/quest.md, conservative rule kept
- [x] #5 Needs-you text for the not-locked case as a pure function with a test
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
