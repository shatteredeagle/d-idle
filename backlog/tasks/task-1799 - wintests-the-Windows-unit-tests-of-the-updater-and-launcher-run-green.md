---
id: TASK-1799
title: 'wintests: the Windows unit tests of the updater and launcher run green'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-05T14:00:00Z'
labels:
  - bot
  - bug
  - lane-ship
dependencies: []
priority: medium
ordinal: 756000
card: "wintests"
no_milestone: "follows wincheck finding 3"
branch: agent/wintests
lane: next
verify: live
verified: live
controls: "claim: the unit tests of internal/didleupdate and cmd/didlebundle are green on Windows, so a new Windows break shows; event: go test run as .exe; hero: none; gear: free: none; seeds: free: no game outcome measured; code: test binaries cross-built from this branch; clock: free: wall time only; judge: go test exit code; can fail: yes, 66 failed before; decision rule: tests that need Unix shell scripts, ps output or the source checkout skip by name and say why"
evidence: "didleupdate.test.exe and didlebundle.test.exe run on the Windows PC with TEMP in a private folder, see result"
result: "Run as .exe on the Windows PC: internal/didleupdate 72 pass, 0 fail, 3 skip; cmd/didlebundle 183 pass, 0 fail, 29 skip (was 14 and 52 failures). Causes fixed in tests only: Windows has no mode bits and no running-exe rename for a plain fixture file, paths built with slashes, repo-relative files (now skip when absent), sockets paths over 96 characters in a deep temp folder. Unix-only tests skip by name (ps parsers) and the shell-script update fixtures (about 20 tests, tar.gz plus sh launchers) still skip on Windows: the native two-launcher test e2e_windows_test.go covers the update chain there. One real Windows bug fixed in production code: state.json open and rename hit sharing violations between the heartbeat and status or the tray, which showed a false crashed: state.json is unreadable; both now retry. FindLayout skips the execute-bit check on a Windows host. CI: a test-windows job (windows-latest, go test of the two packages) in ci.yml, YAML checked, not dispatched. Verified live: the Windows run above."
owns:
  - "cmd/didlebundle/portable_test.go"
  - "cmd/didlebundle/state_sharing_test.go"
  - "cmd/didlebundle/state.go"
  - "cmd/didlebundle/layout.go"
  - "cmd/didlebundle/access_test.go"
  - "cmd/didlebundle/autostart_launchagent_test.go"
  - "cmd/didlebundle/bundle_test.go"
  - "cmd/didlebundle/drift_test.go"
  - "cmd/didlebundle/orphans_ps_test.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/didlebundle/run_test.go"
  - "cmd/didlebundle/status_test.go"
  - "cmd/didlebundle/wizard_test.go"
  - "internal/didleupdate/swap_test.go"
  - "internal/didleupdate/extract_test.go"
  - "internal/didleupdate/manifest_test.go"
  - ".github/workflows/ci.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: wincheck finding 3: 66 of the shipped unit tests failed on Windows from Unix fixtures and hid real Windows regressions. Done when: the two packages are green on Windows and a windows-latest CI job runs them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go test of internal/didleupdate and cmd/didlebundle passes as a Windows .exe (Unix-only tests skip by name)
- [x] #2 a true Windows bug found by the tests is fixed (state.json sharing violation)
- [x] #3 ci.yml runs the two packages on windows-latest
<!-- AC:END -->
