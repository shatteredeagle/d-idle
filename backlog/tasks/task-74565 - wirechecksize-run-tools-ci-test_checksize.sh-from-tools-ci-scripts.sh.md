---
id: TASK-74565
title: 'wirechecksize: run tools/ci/test_checksize.sh from tools/ci/scripts.sh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T18:59:00Z'
updated_date: '2026-12-15T22:42:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68833000
card: "wirechecksize"
no_milestone: "ops lane chore"
branch: agent/wirechecksize
lane: next
verified: offline
evidence: "tools/ci/scripts.sh prints ok: checksize; ci on main, GitHub run 50694881824 (2026-12-20, success: checks, test, test-windows, crossbuild, area-tests) ; earlier: tools/ci/scripts.sh prints ok: checksize; ci on main, GitHub run 50694881824 (2026-12-20, success: checks, test, test-windows, crossbuild, area-tests) ; earlier: merged via queue #3345 (commit c33713e, 2026-12-15); not verified live"
owns:
  - "tools/ci/scripts.sh"
  - "tools/ci/test_checksize.sh"
exclusive: []
contracts: []
result: "scripts.sh runs test_checksize.sh (prints ok: checksize); merged, not verified live (offline CI chore). | Cleanup 2026-12-20 (bclean-verify7): test_checksize.sh runs from tools/ci/scripts.sh on every CI run (green) | Cleanup 2026-12-20 (bclean-verify7): test_checksize.sh runs from tools/ci/scripts.sh on every CI run (green)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of TASK-74564 backlogsize. The test exists but is not run by CI. Done when scripts.sh calls it and it passes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/scripts.sh runs tools/ci/test_checksize.sh and the suite passes
<!-- AC:END -->
