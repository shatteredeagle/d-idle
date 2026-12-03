---
id: TASK-1324
title: 'modapiissue: draft upstream issue proposing a modding API for d2d'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T22:17:00Z'
updated_date: '2026-11-30T00:22:00Z'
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
result: "Draft docs/upstream/drafts/issue-modding-api.md (options A-F, recommended devctl-based versioned protocol with caps, staged 0-4) and MAINTAINER-INDEX row M1; docs only, not verified live (no game needed), nothing posted. Checks: gamecode_guard, leakcheck -mode fail 0 hits, backlog and contracts check, tools/ci/check.sh."
owns:
  - "docs/upstream/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Consumer: upstreamindex (TASK-1243, MAINTAINER-INDEX), the user's go to post.

The maintainer is to be offered a modding API / framework proposal built from what the d.idle fork had to add. Done when the draft and the index row are on main; nothing is posted without the user's go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Draft docs/upstream/drafts/issue-modding-api.md: summary, current state of upstream (tagged), fork evidence, options A-F with pros and cons, recommended staged shape, open questions, non-goals, testing, offer wording
- [x] #2 Row M1 in docs/upstream/MAINTAINER-INDEX.md (issue, draft, not posted)
- [x] #3 Leakcheck and gamecode guard clean; nothing posted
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
