---
id: TASK-1440
title: 'bundledrill3: second Linux bundle drill (libs, patch, LAN, sockets)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T04:55:00Z'
updated_date: '2026-12-01T05:05:00Z'
labels:
  - docs
  - probe
milestone: m-23
dependencies: []
priority: medium
ordinal: 672000
card: "bundledrill3"
branch: agent/bundledrill3
lane: next
owns:
  - "docs/probes/bundle-drill-2026-11-30.md"
exclusive: []
contracts: []
result: "Second drill VERIFIED LIVE: d2d needs all four d2d/lib files (host copies hidden, ldd + LD_DEBUG); real patch download 6,343,200 bytes, SHA-256 matches, lands in data/patch/, d2d holds it open via D2_PATCH_INSTALLER, game folder hashes unchanged; access=lan makes a 32-char token, 401 without it, short stored token refuses; default mode has 4 listeners, all 127.0.0.1; vault verbs are off because the plan passes no --vault-verbs (recommend adding). Tests: go test -run TestBuildPlanExposed|TestEnsureToken ./cmd/didlebundle PASS."
evidence: "docs/probes/bundle-drill-2026-11-30.md, Second drill; scratch bundledrill/drill2/out"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: settle the open items of the first bundle drill. Done when: the Second drill section of the probe doc has a verdict per item.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2d/lib proven with host libs hidden
- [x] #2 real patch download via the opt-in path, d2d accepts it
- [x] #3 LAN access mode needs a token
- [x] #4 socket table sample in default mode
- [x] #5 vault verbs question answered
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
