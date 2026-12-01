---
id: TASK-1445
title: 'winfix2: Windows hero reload, patch accepted, long path, console close'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-01T07:03:00Z'
updated_date: '2026-12-01T07:41:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 675000
card: "winfix2"
no_milestone: "follow-up of the windrill2 drill"
branch: agent/winfix2
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/d2bot/"
  - "internal/d2denv/"
  - "docs/standalone-windows.md"
  - "docs/standalone-quickstart.md"
result: "Windows launcher fixes after drill 2. (1) HasSave also looks in the engine save folder (Documents\\My Games\\d2d\\save via SHGetKnownFolderPath, USERPROFILE and OneDrive fallbacks; macOS Preferences); --class never creates a hero over a save; fork request: honour XDG_CONFIG_HOME on Windows. (2) a data/patch installer with the pinned SHA-256 makes a wrong_version folder launchable; the wizard accepts the folder after the download. (3) didle refuses a bundle path where a bin/ or d2d/ file passes 255 characters; d2bot exits 6 when d2d dies at startup and the supervisor gives up after 3 (unit tests only). (4) on Windows a SIGTERM (console close, logoff, shutdown) skips the walk home and saves at once. Verified on a real Windows 11 PC (hero reload to class -1, patch download and accept, 259 refused and 220 accepted, WM_CLOSE saved the hero in 0.2 s); not verified: mouse click on X, a real d2d crash loop. Tests: go test -p 1 ./cmd/didlebundle ./cmd/d2bot ./internal/d2denv, GOOS=windows go vet."
evidence: "docs/standalone-windows.md section 8; drill on the real Windows PC 2026-12-01 02:07 to 02:20 EST"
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
- [x] #1 Hero saved in the engine save folder is found: no new hero over it (tests with a fake folder)
- [x] #2 Verified patch installer makes a wrong_version folder launchable without --ignore-version
- [x] #3 didle refuses a too long bundle path on Windows; d2bot stops restarting a d2d that dies at startup
- [x] #4 Console close skips the walk home and saves at once on Windows
- [x] #5 Live check on a real Windows PC (hero reload, patch, long path, close)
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
