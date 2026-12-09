---
id: TASK-25704
title: 'soaktoken: macsoak plan token from data/watch.token'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T00:24:00Z'
labels:
  - ops
  - bug
milestone: m-23
dependencies: []
priority: medium
ordinal: 25603000
card: "soaktoken"
branch: agent/soaktoken
lane: next
verified: U
owns:
  - "tools/macsoak.sh"
  - "tools/macdeploy_test.sh"
exclusive: []
contracts: []
result: "macsoak plan sampler reads data/watch.token when the link has no ?t=; dry-run harness test with fake API (not run on the live Linux soak)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 macsoak reads the token from data/watch.token when the link has no ?t=
- [x] #2 dry-run test: token file PASS, none UNKNOWN, token never in logs/stdout
<!-- AC:END -->
