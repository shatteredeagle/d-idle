---
id: TASK-1329
title: 'guardallow: allow generated docs/INDEX.md past the 256 KB game-code guard'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T23:55:00Z'
updated_date: '2026-11-30T00:16:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 625000
card: "guardallow"
branch: agent/guardallow
lane: next
ship: on
evidence: tools/ci/gamecode_test.sh and merge gate hygiene step pass
wireframe: n/a
result: "docs/INDEX.md added to tools/ci/gamecode_allow.txt (261,945 bytes, limit 262,144; only generated file near the limit; docs/BACKLOG.md already listed; dropmodel-normal.json 254,771 is hand data, not exempted). gamecode_test.sh and gamecode_guard.sh ok. Not verified live (CI-only)."
owns:
  - "tools/ci/"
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
- [x] #1 docs/INDEX.md in gamecode_allow.txt with reason
- [x] #2 gamecode_test.sh and guard pass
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
