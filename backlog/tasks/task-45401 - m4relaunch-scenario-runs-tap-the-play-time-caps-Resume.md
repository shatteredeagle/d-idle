---
id: TASK-45401
title: 'm4relaunch: scenario runs tap the play-time cap''s Resume'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T22:55:00Z'
updated_date: '2026-12-15T20:46:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 25638000
card: "m4relaunch"
no_milestone: "tooling fix for the M4 earned runs"
result: "offline-verified: go test ./cmd/d2scenario ok 2026-12-20 (TestRunResumeTapsOnTheVirtualCadence); tapper harness only, record docs/probes/m4-act2-arming-fix.md."
branch: agent/m4relaunch
lane: next
verified: offline
evidence: "go test -p 1 -count=1 ./cmd/d2scenario ok; docs/probes/m4-act2-arming-fix.md"
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
  - "cmd/d2scenario/run.go"
  - "docs/probes/m4-act2-arming-fix.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Earned runs park at the 60 min play-time cap (lockstep clock, no player); the runner stands in for the player like macsoak SOAK_TAP_S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 scenario tapper POSTs /api/playcap/resume every D2SCEN_PLAYCAP_RESUME_S virtual seconds (default 600)
- [x] #2 unit test fails without the tap
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./cmd/d2scenario ok 2026-12-20 (TestRunResumeTapsOnTheVirtualCadence); tapper harness only, record docs/probes/m4-act2-arming-fix.md.
