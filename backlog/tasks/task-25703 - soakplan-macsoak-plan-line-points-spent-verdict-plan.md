---
id: TASK-25703
title: 'soakplan: macsoak plan line, points-spent verdict, --plan'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T23:10:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - ops
  - feature
milestone: m-23
dependencies: []
priority: medium
ordinal: 25602000
card: "soakplan"
branch: agent/soakplan
lane: next
verified: U
result: "plan line, verdict 7-points-spent and --plan added; V tools/macdeploy_test.sh (verdict fixtures). U: the API paths (watch port GET, answer port POST, Origin header, Bearer) are not run live, no soak started."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/macsoak.sh"
  - "tools/macdeploy_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Each sample has a plan line (name, source, unspent stat/skill); no token logged
- [x] #2 verdict 7-points-spent: FAIL on source none after 10 min or over 5 points banked over 1 h, UNKNOWN without data
- [x] #3 --plan ID chooses the plan after start and prints it in the header
- [x] #4 dry-run test covers PASS, banked FAIL, none FAIL, missing UNKNOWN
<!-- AC:END -->
