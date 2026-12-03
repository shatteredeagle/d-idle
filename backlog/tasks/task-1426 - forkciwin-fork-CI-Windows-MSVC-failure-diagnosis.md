---
id: TASK-1426
title: 'forkciwin: fork CI Windows MSVC failure diagnosis'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T01:13:00Z'
updated_date: '2026-12-01T01:25:00Z'
labels:
  - docs
  - research
milestone: m-8
dependencies: []
priority: medium
ordinal: 665000
card: "forkciwin"
branch: agent/forkciwin
lane: next
ship: on
evidence: docs-only; the doc exists and cites run 46539314970
owns:
  - "docs/research/fork-ci-windows-diagnosis-2026-11-30.md"
exclusive: []
contracts: []
result: "Both Windows jobs fail only on tests/test_save_file.cpp (POSIX getpid/setenv/unsetenv, fork-only file); patch in the doc; not verified live, CI logs read only."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Read-only diagnosis of fork CI run 46539314970.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Diagnosis doc with first error, classification and patch diff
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
