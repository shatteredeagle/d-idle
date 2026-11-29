---
id: TASK-1324
title: 'modapiissue: draft upstream issue proposing a modding API for d2d'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T22:17:00Z'
labels:
  - docs
  - research
milestone: m-8
dependencies: []
priority: medium
ordinal: 622000
card: "modapiissue"
branch: agent/modapiissue
lane: next
ship: on
evidence: "docs-only: no runtime effect; the draft file exists and leakcheck is clean"
owns:
  - "docs/upstream/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer: upstreamindex (TASK-1243, MAINTAINER-INDEX), the user's go to post.

The maintainer is to be offered a modding API / framework proposal built from what the d.idle fork had to add. Done when the draft and the index row are on main; nothing is posted without the user's go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Draft docs/upstream/drafts/issue-modding-api.md: summary, current state of upstream (tagged), fork evidence, options A-F with pros and cons, recommended staged shape, open questions, non-goals, testing, offer wording
- [ ] #2 Row M1 in docs/upstream/MAINTAINER-INDEX.md (issue, draft, not posted)
- [ ] #3 Leakcheck and gamecode guard clean; nothing posted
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
