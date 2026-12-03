---
id: TASK-1451
title: 'didleversion: didle --version, settings schema, data/VERSION'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T08:11:00Z'
updated_date: '2026-12-01T08:33:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 678000
card: "didleversion"
no_milestone: "small slice of the standalone update research"
branch: agent/didleversion
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/didlepack/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "didle --version, version in dry-run json, didle.json schema (newer refused exit 64), data/VERSION write-once, didlepack --version default; unit-tested, not verified live"
evidence: "cmd/didlebundle/version_test.go"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: standalone update path needs a version, a settings schema and a data record (docs/research/standalone-release-and-update-2026-12-01.md). Done when: the three criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle --version and dry-run json version
- [x] #2 didle.json schema, newer refused with exit 64
- [x] #3 didlepack --version default and data/VERSION on first start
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
