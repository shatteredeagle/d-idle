---
id: TASK-1436
title: 'winwatchdog: Windows RSS sampler for the d2d watchdog'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T03:53:00Z'
updated_date: '2026-12-01T04:18:00Z'
labels:
  - bot
  - feature
milestone: m-1
dependencies: []
priority: medium
ordinal: 669000
card: "winwatchdog"
branch: agent/winwatchdog
lane: next
owns:
  - "cmd/didlebundle/**"
  - "docs/standalone-windows.md"
exclusive: []
result: "Windows sampler (Toolhelp32 snapshot + K32GetProcessMemoryInfo) in sampler_windows.go; shared SnapshotSampler + Watch policy (3 strikes, 3 GiB). Tests: go test -p 1 ./cmd/didlebundle (fake snapshot); GOOS=windows go build ./cmd/didlebundle ./cmd/didlepack and go vet. Not verified on Windows."
evidence: "cmd/didlebundle/snapshot_test.go TestSnapshotSamplerPolicy"
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the RSS watchdog only sampled /proc, so Windows had no d2d memory ceiling. Done when: a Windows sampler feeds the shared policy.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Windows sampler (Toolhelp32 + GetProcessMemoryInfo) behind build tags; policy stays shared
- [x] #2 Fake-sampler test on Linux; GOOS=windows build and vet pass
- [x] #3 Known-gaps line in docs/standalone-windows.md updated (UNVERIFIED on Windows)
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
