---
id: TASK-1549
title: 'uxreview: UI/UX and first-experience review as a stranger meets it'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-03T05:23:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 711000
card: "uxreview"
no_milestone: "one-off review, feeds the user's decisions"
branch: agent/uxreview
lane: next
owns:
  - "docs/reviews/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Stranger's-eye review of install, wizard, dashboard, idle loop, vault, onboarding text and boss quest surfacing. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/reviews/ux-review-2026-12-03.md: ranked findings tagged CONFIRMED or OPINION with suggestions and effort
- [ ] #2 top 10 quick wins and open design decisions for the user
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
