---
id: TASK-1479
title: 'rc1prep: licence files for the first release candidate bundle'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T18:01:00Z'
updated_date: '2026-12-01T18:21:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 690000
card: "rc1prep"
no_milestone: "stand-alone self-update line"
branch: agent/rc1prep
lane: next
owns:
  - "release/licenses/"
  - "docs/standalone-licences.md"
  - "docs/process/leakcheck-allow.txt"
exclusive: []
contracts: []
result: "release/licenses: 10 verbatim licence files from local sources plus README.txt; U items listed (OpenAL text stock LGPL-2.0, Windows libz, Linux static FFmpeg/StormLib, Sentry/Crashpad, MSVC runtime). release.json valid (go test ./internal/didleupdate). Not verified live, workflow not run."
evidence: "go test -p 1 ./internal/didleupdate ./release/... ok"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/licenses holds one verbatim licence file per shipped library
- [x] #2 U libraries are marked in release/licenses/README.txt and docs/standalone-licences.md
- [x] #3 release.json (0.1.0, seq 1, rc) passes the didleupdate tests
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
