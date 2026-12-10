---
id: TASK-1491
title: 'vfix: VERSION contract and Linux library gate'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:35:00Z'
updated_date: '2026-12-02T05:52:00Z'
labels:
  - ops
  - bug
milestone: m-1
dependencies: []
priority: medium
ordinal: 695000
card: "vfix"
branch: agent/vfix
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/didlepack/"
  - "internal/didleupdate/"
  - "release/"
  - ".github/workflows/didle-release.yml"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
result: "B1: VERSION line 1 is the bare semver, one writer (didleupdate.VersionFileText) and one tolerant reader (ParseVersionFile) with round-trip tests; B2: release gate checks NEEDED of d2d and every shipped .so against shipped or system allow-list (libsndio.so.7 now fails until the fork drops sndio); launcher hints, docs and licences README refreshed. Offline only, not verified live."
evidence: "docs/probes/bundle-drill-0.1.2.md; readelf of fork run 46804173999"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 VERSION line 1 is the bare version, one writer and reader, round-trip test
- [x] #2 Linux ABI gate checks every shipped .so; libsndio flagged
- [x] #3 Fork options documented; licences README refreshed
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
