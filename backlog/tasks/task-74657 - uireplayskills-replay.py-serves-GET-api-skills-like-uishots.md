---
id: TASK-74657
title: 'uireplayskills: replay.py serves GET /api/skills like uishots'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T18:34:00Z'
updated_date: '2026-12-16T20:14:00Z'
labels:
  - watch
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74656
priority: low
ordinal: 68888000
card: "uireplayskills"
branch: agent/uireplayskills
lane: next
verified: "offline"
result: "replay.py serves GET /api/skills (3 trees, class by --class like the viewer); not verified live (offline replay server) | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): the flutter tests/goldens named in evidence are the acceptance; no wire or bot change"
evidence: "python3 -I ui/tools/test_replay.py (16 tests OK); python3 -I ui/tools/wirecheck.py green; data dumped from the Go fixture (uishots serve -class sorceress|paladin) | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "ui/tools/replay.py"
  - "ui/tools/test_replay.py"
  - "docs/ui-test-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: twin of uireplaychar. Depends on uishotsskills (api lane): add dependencies when it is on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 replay.py serves GET /api/skills from the same data as card uishotsskills; test in ui/tools/test_replay.py; howto lists the route; wirecheck green
<!-- AC:END -->
