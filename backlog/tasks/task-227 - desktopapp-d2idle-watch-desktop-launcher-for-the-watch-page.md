---
id: TASK-227
title: 'desktopapp: d2idle-watch desktop launcher for the watch page'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-09T18:28:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
  - lane-ship
milestone: m-19
dependencies: []
priority: medium
ordinal: 175000
card: "desktopapp"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "apps/desktop"
  - "docs/desktop-app.md"
  - ".github/workflows/desktop-app.yml"
exclusive: []
contracts: []
result: "Launcher built (Go, stdlib, Linux+Windows cross-compile ok), unit tests and Xvfb smoke with a fake browser pass on the worker host. NOT verified live: real Chromium/Edge app window, login with persisted cookie, Windows run (no Chromium on the worker host); checklist in docs/desktop-app.md. CI workflow written, never run. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Real Chromium or Edge app-mode window verified (needs a machine with one). Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. obsolete: superseded by the stand-alone app (ADR 0032) and the native UI (ADR 0038)."
verified: U
evidence: "obsolete: superseded by the stand-alone app (ADR 0032, cmd/didleapp, docs/adr/0032-standalone-app.md) and the native UI (ADR 0038); the Chromium app-mode launcher box is moot"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User request 2026-11-09. Done when the launcher builds for Linux and Windows and the doc explains the same-origin rule.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design and stack decision written in docs/desktop-app.md
- [x] #2 Address config, URL normalisation, probe and shell logic unit-tested
- [x] #3 Smoke run under Xvfb with a fake browser passes
- [ ] #4 Real Chromium or Edge app-mode window verified (needs a machine with one)
- [x] #5 CI workflow written, not run
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
