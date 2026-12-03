---
id: TASK-1473
title: 'upd6-dashboard: Adapter implementing watch.Updater for the portable updater, DIDLE_BUNDLE_DIR wiring in d2bot, banner copy'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:50:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 688000
card: "upd6-dashboard"
no_milestone: "slice 6 of the standalone self-update design"
branch: agent/upd6dashboard
lane: next
result: "internal/didleupdate/adapter.go (Adapter: Check, user-clicked Download, Stage, READY on restart, Apply only confirms, Cancel, copy), adapter_env.go (FromEnv from DIDLE_BUNDLE_DIR, DIDLE_DATA, DIDLE_UPDATE, didle.json, state.json floor) and cmd/d2bot/update.go portable branch; container path unchanged. Offline tests with a fake Fetcher (race clean). NOT verified live: dashboard look, real feed."
owns:
  - "internal/didleupdate/adapter*.go"
  - "cmd/d2bot/update.go"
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
- [x] #1 Adapter (watch.Updater) over the didleupdate Client, Stage and READY state; DIDLE_BUNDLE_DIR wiring in d2bot; banner copy; tests with a fake Fetcher
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
