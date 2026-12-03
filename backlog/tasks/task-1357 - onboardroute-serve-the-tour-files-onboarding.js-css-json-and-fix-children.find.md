---
id: TASK-1357
title: >-
  onboardroute: serve the tour files (onboarding.js|css|json) and fix
  children.find
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:34:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - watch
  - bug
dependencies: []
priority: medium
ordinal: 642000
card: "onboardroute"
no_milestone: "follow-up of TASK-48"
branch: agent/onboardroute
lane: next
owns:
  - "internal/watch/http_view.go"
  - "internal/watch/web/onboarding.js"
  - "internal/watch/onboardingtour_test.go"
exclusive: []
contracts: []
result: "The watch server now serves /watch/onboarding.js, .css and .json (they were 404, so the tour never loaded on the real server; found in a headless-Chrome look) and the focus call uses Array.from(row.children).find (a real HTMLCollection has no find). Test TestOnboardingTourAssetsServed; node tests green. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /watch/onboarding.js, .css and .json answer 200 (test)
- [x] #2 onboarding.js uses Array.from(row.children).find, not a collection .find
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
