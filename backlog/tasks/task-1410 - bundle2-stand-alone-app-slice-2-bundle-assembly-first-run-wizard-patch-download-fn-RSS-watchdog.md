---
id: TASK-1410
title: >-
  bundle2: stand-alone app slice 2, bundle assembly, first-run wizard, patch
  download fn, RSS watchdog
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T22:21:00Z'
updated_date: '2026-11-30T23:43:00Z'
labels:
  - container
  - feature
dependencies: []
priority: high
ordinal: 659000
card: "bundle2"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/bundle2b
lane: next
ship: on
evidence: fake-input, fake-fs, fake-http and fake-clock tests; nothing runs by default
owns:
  - "cmd/didlepack/"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/wizard_test.go"
  - "cmd/didlebundle/classes.json"
  - "cmd/didlebundle/patchdl.go"
  - "cmd/didlebundle/patchdl_test.go"
  - "cmd/didlebundle/watchdog.go"
  - "cmd/didlebundle/watchdog_test.go"
  - "cmd/didlebundle/execpid.go"
  - "cmd/didlebundle/supervise.go"
  - "cmd/didlebundle/main.go"
  - "docs/standalone-bundle2.md"
  - "docs/d2d-deviations.md"
exclusive: []
contracts: []
result: "New cmd/didlepack (portable folder + deterministic tarball + SOURCE.txt from fake inputs) and in cmd/didlebundle the first-run wizard (detection, folder or zip, remembered), the opt-in patch download function (hash checked, fake HTTP server only, reachable only through --offer-patch and a typed word, vendor address unset), the d2d RSS watchdog in the supervisor (fake clock), d2d/lib on LD_LIBRARY_PATH; doc docs/standalone-bundle2.md. Unit tests pass with -race; NOT verified live: no game, d2d, real download or clean machine."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

Slice 2 of the stand-alone app, offline parts (research doc standalone-app-2026-11-30, D1 to D10). Done when the packer, wizard, patch download function and RSS watchdog are tested offline and documented with the slice 3 drill needs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didlepack assembles the portable folder and a deterministic tarball from fake inputs
- [x] #2 First-run wizard: install detection, folder or zip, one-sentence verdicts, remembered choice
- [x] #3 Opt-in patch download function with hash check, tested against a fake HTTP server, not run by default
- [x] #4 RSS watchdog for d2d in the supervisor, fake clock test
- [x] #5 docs/standalone-bundle2.md with V/U tags and the slice 3 drill needs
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
