---
id: TASK-1423
title: 'ctrlauncher: container calls didle plan, drift test'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T00:27:00Z'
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
owns:
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/planjson.go"
  - "cmd/didlebundle/planjson_test.go"
  - "cmd/didlebundle/drift_test.go"
  - "docs/standalone-container.md"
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
- [ ] #1 docs/standalone-container.md: how the container calls didle, what it keeps, the entrypoint lines replaced
- [ ] #2 didle --dry-run --json prints the plan machine-readable, tokens masked
- [ ] #3 drift test compares entrypoint.sh tester profile with the launcher plan
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
