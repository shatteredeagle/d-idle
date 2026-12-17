---
id: TASK-74824
title: 'goldenstrict: ui job runs the Linux goldens with GOLDEN_STRICT=1 (owner-applied workflow edit, goldens-linux box 3)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:16:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68954000
card: "goldenstrict"
no_milestone: "owner-applied protected workflow edit"
branch: agent/goldenstrict
lane: next
verified: U
result: "ci.yml ui job: GOLDEN_STRICT=1 replaces UI_GATES_NO_GOLDEN; edit applied by the owner (protected workflow); ui-gates.sh --check-workflow ok; not verified on GitHub until the first ui run on main"
evidence: "tools/ci/ui-gates.sh --check-workflow: ok; tools/preflight-local.sh"
owns:
  - ".github/workflows/ci.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: card goldens-linux box 3; the owner applied the protected workflow edit 2026-12-17. Done when: merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui job in ci.yml sets GOLDEN_STRICT=1 and no longer skips goldens
<!-- AC:END -->
