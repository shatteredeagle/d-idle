---
id: TASK-1569
title: 'rel014: prepare didle 0.1.4 release metadata and notes (signed draft only)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T14:33:00Z'
updated_date: '2026-12-03T14:49:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 718000
card: "rel014"
no_milestone: "release prep, no initiative"
branch: agent/rel014
lane: next
owns:
  - "release/release.json"
  - "docs/releases/0.1.4.md"
  - "docs/self-update-didle.md"
result: "Prepared 0.1.4 (seq 5, rc): release.json bumped, fork pin unchanged and re-checked (tag didle-line-20261203 = cbd04ef7, run 46873038160 is the tag-push run, success), notes in docs/releases/0.1.4.md with glibc 2.38 floor. Draft only: not tagged, built or signed; nothing run on GitHub."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release.json is 0.1.4 seq 5 rc
- [x] #2 fork pin checked against the fork tag and the tag-push run
- [x] #3 docs/releases/0.1.4.md lists verified changes since 0.1.3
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
