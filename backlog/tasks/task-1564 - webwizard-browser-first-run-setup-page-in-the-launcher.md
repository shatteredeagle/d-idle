---
id: TASK-1564
title: 'webwizard: browser first-run setup page in the launcher'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T12:20:00Z'
updated_date: '2026-12-03T13:07:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 716000
card: "webwizard"
no_milestone: "follows ux review I9"
branch: agent/webwizard
lane: next
owns:
  - "cmd/didlebundle/webwizard.go"
  - "cmd/didlebundle/webwizard.html"
  - "cmd/didlebundle/webwizard_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/wizard_test.go"
  - "docs/webwizard.md"
  - "cmd/didlebundle/patchdl_test.go"
  - "cmd/didlebundle/access_test.go"
result: "First run opens a loopback setup page served by the launcher (game folder, name, class cards); --terminal keeps the console questions; same didle.json; access no longer asked. Verified offline (go test, headless-chrome layout shots); not run on a real machine or with a live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 First run opens a loopback setup page (folder, name, class); terminal wizard stays as --terminal
- [x] #2 Page and terminal write the same didle.json; access defaults to loopback silently
- [x] #3 Offline tests and a headless-chrome shot pass
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
