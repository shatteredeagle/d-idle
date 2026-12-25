---
id: TASK-1415
title: 'patchwire: opt-in 1.14d patch download wired to the pinned vendor source and to d2d'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-30T23:10:00Z'
labels:
  - container
  - feature
  - lane-ship
dependencies: []
priority: medium
ordinal: 660000
card: "patchwire"
no_milestone: "stand-alone app initiative, same as bundle2"
branch: agent/patchwire-card
lane: next
result: "DefaultPatchSource pinned from internal/launch; DownloadPatch wraps launch.Fetch; launcher sets D2_PATCH_INSTALLER; fake-server tests only; NOT verified live (no real download, d2d env inheritance unproven) Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: live check real download and d2d reading the installer (not done)."
evidence: "TestDownloadPatch*, TestPlanHandsPatchToD2d in cmd/didlebundle | 2026-12-24 verifybatch1, tip 8c98abb7e5: not run: needs a real 1.14d installer download through the launcher patch option on a lab host; stays Verify"
live_check: "live run of the launcher with the patch option on, on a lab host: success = real 1.14d installer downloaded (hash ok) and d2d reads it through D2_PATCH_INSTALLER (row in docs/live-checks.md)"
owns:
  - "cmd/didlebundle/patchwire.go"
  - "cmd/didlebundle/patchwire_test.go"
  - "cmd/didlebundle/patchdl.go"
  - "cmd/didlebundle/patchdl_test.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/main.go"
  - "docs/standalone-bundle2.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 DefaultPatchSource from the internal/launch pin; DownloadPatch reuses launch.Fetch; hash mandatory
- [x] #2 launcher passes the downloaded installer to d2d (D2_PATCH_INSTALLER)
- [x] #3 fake-server tests: success, mismatch, size, resume, foreign redirect
- [ ] #4 live check: real download and d2d reading the installer (not done)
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

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): not run: needs a real 1.14d installer download through the launcher patch option on a lab host; stays Verify
