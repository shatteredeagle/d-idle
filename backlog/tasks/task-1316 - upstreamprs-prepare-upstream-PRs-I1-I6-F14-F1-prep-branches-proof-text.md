---
id: TASK-1316
title: 'upstreamprs: prepare upstream PRs I1-I6, F14, F1 (prep branches, proof, text)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T19:26:00Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User go 2026-11-29 to prepare (not open) the upstream PRs. Nothing posted to GitHub.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Coverage verdict per item in docs/upstream/prs/COVERAGE.md (upstream main, PRs, issues, differential)
- [ ] #2 prep/<id> branches on upstream main in the private fork, pushed to the private remote only
- [ ] #3 Before/after oracle counts or unit tests per PR, on upstream main + patch
- [ ] #4 PR text per item in docs/upstream/prs/<id>.md
- [ ] #5 MAINTAINER-INDEX status column updated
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
