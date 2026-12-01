---
id: TASK-1419
title: 'winport: Windows-ready launcher and packer (build tags, Job Object, zip, docs)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T23:47:00Z'
updated_date: '2026-12-01T00:19:00Z'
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
  - "cmd/didlebundle/*"
  - "cmd/didlepack/*"
  - "docs/standalone-windows.md"
exclusive: []
contracts: []
result: "Launcher and packer are Windows-ready on paper: build tags (Job Object, share-mode lock, CTRL_BREAK stop, icacls), .exe layout, PATH, didlepack --os windows and --zip; GOOS=windows vet+build and darwin vet pass; NOT run on Windows (docs/standalone-windows.md section 5 is the drill)."
evidence: "go test -race ./cmd/didlebundle ./cmd/didlepack; GOOS=windows go vet; TestJobObjectLayout, TestFindLayoutWindows, TestWriteZip"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Decision D2: Windows next. Offline only; no Windows runner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GOOS=windows go vet and go build of didlebundle and didlepack pass, darwin vet passes
- [x] #2 Platform differences behind build tags with Linux tests on fakes
- [x] #3 didlepack --zip writes a deterministic zip
- [x] #4 docs/standalone-windows.md: layout, unverified list, drill checklist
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
