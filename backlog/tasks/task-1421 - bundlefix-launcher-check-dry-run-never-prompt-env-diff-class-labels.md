---
id: TASK-1421
title: 'bundlefix: launcher check/dry-run never prompt, env diff, class labels'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T00:00:00Z'
updated_date: '2026-12-01T00:19:00Z'
labels:
  - container
  - bug
dependencies: []
priority: medium
ordinal: 662000
card: "bundlefix"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/bundlefix
lane: next
result: "cmd/didlebundle: --check and --dry-run never prompt (missing game folder or hero name is one stderr sentence each, exit 64); --dry-run prints only the variables the launcher adds or changes (tokens masked, inherited ones never); wizard class list shows each name with its d2d class index, accepts names or list numbers, echoes the pick with the index. Fakes and a fake terminal only, NOT verified live."
owns:
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/settings.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/wizard_test.go"
  - "cmd/didlebundle/bundlefix_test.go"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 --check and --dry-run never prompt
- [x] #2 --dry-run prints only variables the launcher adds or changes
- [x] #3 wizard shows names and d2d class index, labelled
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
