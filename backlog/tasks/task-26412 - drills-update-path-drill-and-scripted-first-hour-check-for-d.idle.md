---
id: TASK-26412
title: 'drills: update-path drill and scripted first-hour check for d.idle'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:15:00Z'
labels:
  - ops
  - drill
  - lane-ops
dependencies: []
priority: medium
ordinal: 26101000
card: "drills"
no_milestone: "weekly review 2026-12-09 action A-5"
branch: agent/drills
lane: next
verified: offline
result: "offline-verified: tools/updatedrill_test.sh and tools/firsthourcheck_test.sh pass (2026-12-20); the real 0.1.5 to 0.1.6 update ran later on a real client, GATE G5 MET (docs/probes/update-drill-real-2026-12-11-macos.md)."
controls: 'free: offline shell tooling, no game, no measured run'
evidence: "tools/updatedrill_test.sh ok, tools/firsthourcheck_test.sh ok; docs/probes/update-drill-real-2026-12-11-macos.md"
owns:
  - "tools/updatedrill.sh"
  - "tools/updatedrill_test.sh"
  - "tools/firsthourcheck.sh"
  - "tools/firsthourcheck_test.sh"
  - "docs/bundle-drills.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: weekly review 2026-12-09 action A-5, the update path and the first hour had no scripted check. Done when: both scripts and self-tests exist, Mac and Windows steps are written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/updatedrill.sh installs the previous bundle in a temp HOME, runs the new update path, asserts data and active-char survive; self-test passes
- [x] #2 tools/firsthourcheck.sh judges a fresh bundle's first hour (starts, dashboard, levels or parks, no crash); self-test passes
- [x] #3 docs/bundle-drills.md gives the Mac and Windows steps
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/updatedrill_test.sh and tools/firsthourcheck_test.sh pass (2026-12-20); the real 0.1.5 to 0.1.6 update ran later on a real client, GATE G5 MET (docs/probes/update-drill-real-2026-12-11-macos.md).
