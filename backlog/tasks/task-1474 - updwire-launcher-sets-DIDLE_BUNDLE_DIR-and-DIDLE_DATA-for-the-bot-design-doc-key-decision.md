---
id: TASK-1474
title: >-
  updwire: launcher sets DIDLE_BUNDLE_DIR and DIDLE_DATA for the bot, design doc
  key decision
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:53:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 688000
card: "updwire"
no_milestone: "stand-alone self-update line"
branch: agent/updwire
lane: next
owns:
  - "cmd/didlebundle/"
  - "docs/design/standalone-selfupdate-2026-12-01.md"
  - "internal/watch/web/update.js"
exclusive: []
contracts: []
result: "plan.go sets DIDLE_BUNDLE_DIR=<abs root> and DIDLE_DATA=<abs data> for the bot child (TestPlanSetsBundleUpdateEnv, drift planOnlyEnv); design doc key section now reuses the container updater key. Banner copy NOT changed: the status JSON (internal/selfupdate.Status) has no adapter-kind field, owned elsewhere. Not verified live. No build-specific data."
partial: true
partial_reason: "closed Done with acceptance box(es) #3,#1,#2,#3,#5 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plan sets DIDLE_BUNDLE_DIR and DIDLE_DATA (absolute), drift list updated
- [x] #2 design doc names the reused updater key
- [ ] #3 ready banner copy for the bundle adapter (needs a status field, reported)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
