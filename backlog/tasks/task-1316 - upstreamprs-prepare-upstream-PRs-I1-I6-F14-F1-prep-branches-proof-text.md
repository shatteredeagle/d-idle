---
id: TASK-1316
title: 'upstreamprs: prepare upstream PRs I1-I6, F14, F1 (prep branches, proof, text)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T19:26:00Z'
updated_date: '2026-11-29T21:13:00Z'
labels:
  - d2d
  - upstream-pr
milestone: m-8
dependencies: []
priority: medium
ordinal: 594000
card: "upstreamprs"
branch: agent/upstreamprs
lane: next
owns:
  - "docs/upstream/"
exclusive:
  - "fork-branch:prep/*"
contracts: []
result: "Step 0: none of I1..I6, F14, F1 is covered upstream (code read, gh search, differential); I6 dropped (before-count 0 on 170,000, AutoMagic data makes its filters no-ops). prep/I1..I5 (one stack, oracle first), prep/F14, prep/F1 on upstream main 3fb9ed7c0, pushed to the private remote only. Emulator differential on the worker host: 171,297 / 333,600 equal on upstream main + oracle, 333,600 / 333,600 at prep/I5; F14 test fails on main, passes with it; F1 test_lockstep passes; pr_guard 0 FAIL each; 18 item unit tests pass. Texts in docs/upstream/prs/. Not verified live; nothing posted."
evidence: "docs/upstream/prs/COVERAGE.md count table (compare.py over 203 cells)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User go 2026-11-29 to prepare (not open) the upstream PRs. Nothing posted to GitHub.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Coverage verdict per item in docs/upstream/prs/COVERAGE.md (upstream main, PRs, issues, differential)
- [x] #2 prep/<id> branches on upstream main in the private fork, pushed to the private remote only
- [x] #3 Before/after oracle counts or unit tests per PR, on upstream main + patch
- [x] #4 PR text per item in docs/upstream/prs/<id>.md
- [x] #5 MAINTAINER-INDEX status column updated
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
