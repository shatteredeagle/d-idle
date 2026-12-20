---
id: TASK-1592
title: >-
  govtools: ownscheck dir owns, ci main concurrency, one card parser, closing
  fields
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T01:13:00Z'
updated_date: '2026-12-04T02:49:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 728000
card: "govtools"
no_milestone: "governance review follow-up, no initiative"
branch: agent/govtools
owns:
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
  - ".github/workflows/ci.yml"
  - "tools/backlog/check.py"
  - "tools/backlog/status.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/test_status_frontmatter.py"
  - "tools/backlog/test_new_task.py"
  - "backlog/config.yml"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
result: "python3 -I tools/ci/test_ownscheck.py and tools/backlog/test_*.py pass; check.py output unchanged on all cards; not verified live (tooling only) [bclean-verify2 2026-12-20] Closed offline: tooling checks run offline (ownscheck dir owns, one card parser, closing fields) and are exercised by every preflight since."
evidence: "python3 -I tools/ci/test_ownscheck.py; python3 -I tools/backlog/test_check.py"
verified: "offline"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ownscheck accepts dir owns, sibling tests, own new cards; ADR guard unchanged
- [x] #2 check.py uses status.frontmatter; closing fields checked
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
