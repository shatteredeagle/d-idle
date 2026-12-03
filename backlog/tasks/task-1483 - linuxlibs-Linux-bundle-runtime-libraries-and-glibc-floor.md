---
id: TASK-1483
title: 'linuxlibs: Linux bundle runtime libraries and glibc floor'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T02:27:00Z'
updated_date: '2026-12-02T03:16:00Z'
labels:
  - d2d
  - bug
dependencies: []
priority: medium
ordinal: 692000
card: "linuxlibs"
no_milestone: "release hotfix"
branch: agent/linuxlibs
lane: next
result: "Launcher libcheck.go (debug/elf, nothing run) names missing system libs and a too-old glibc; release workflow gates the Linux ABI (glibc 2.41, GLIBCXX 3.4.33, NEEDED allow-list) and fails on the v0.1.0 contents as it should; fork must build on Debian 13 and link StormLib statically (not done, fork untouched). Not verified live; workflow step bash-tested on the draft contents only."
evidence: "readelf/objdump of the v0.1.0 linux tarball; go test -p 1 ./cmd/didlebundle"
owns:
  - "cmd/didlebundle/"
  - "release/"
  - ".github/workflows/didle-release.yml"
  - "docs/self-update-didle.md"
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
- [x] #1 Launcher names missing system libraries and too-old glibc (libcheck.go, tests)
- [x] #2 Release workflow gates the Linux ABI against release/fork-pins.json
- [x] #3 Fork changes (Debian 13 build, static StormLib) described in docs/self-update-didle.md
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
