---
id: TASK-1419
title: 'winport: Windows-ready launcher and packer (build tags, Job Object, zip, docs)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T23:47:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: high
ordinal: 662000
card: "winport"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/winport
lane: next
owns:
  - "cmd/didlebundle"
  - "cmd/didlepack"
  - "docs/standalone-windows.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Decision D2: Windows next. Offline only; no Windows runner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GOOS=windows go vet and go build of didlebundle and didlepack pass, darwin vet passes
- [ ] #2 Platform differences behind build tags with Linux tests on fakes
- [ ] #3 didlepack --zip writes a deterministic zip
- [ ] #4 docs/standalone-windows.md: layout, unverified list, drill checklist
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
