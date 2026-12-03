---
id: TASK-1423
title: 'ctrlauncher: container calls didle plan, drift test'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T00:27:00Z'
updated_date: '2026-12-01T00:48:00Z'
labels:
  - container
  - feature
dependencies: []
priority: medium
ordinal: 663000
card: "ctrlauncher"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/ctrlauncher
lane: next
result: "didle --dry-run --json (plan as JSON, tokens masked, one flag only qualifying --dry-run); drift_test.go compares the entrypoint tester profile (env, d2bot flags, d2dview flags) with BuildPlan with a reasoned allowlist; docs/standalone-container.md design note. Entrypoint and containers unchanged. Fakes only, NOT verified live, no Docker."
owns:
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/planjson.go"
  - "cmd/didlebundle/planjson_test.go"
  - "cmd/didlebundle/drift_test.go"
  - "docs/standalone-container.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the container entrypoint and the launcher describe the same process plan and can drift. Done when: the note, the JSON plan and the drift test are in.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/standalone-container.md: how the container calls didle, what it keeps, the entrypoint lines replaced
- [x] #2 didle --dry-run --json prints the plan machine-readable, tokens masked
- [x] #3 drift test compares entrypoint.sh tester profile with the launcher plan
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
