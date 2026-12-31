---
id: TASK-17800
title: 'uicheckwait: page checks wait for viewer readiness and a settled page'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T01:10:00Z'
updated_date: '2026-12-08T01:10:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 736000
card: "uicheckwait"
no_milestone: "follows policycheck #2436"
branch: agent/uicheckwait
lane: later
lane_note: "page checks are an api-lane tool; the headless pagechecks need playwright (present on the dev box)"
live_check: "Run tools/uishots/pagechecks.sh three times under load and once with UISHOTS_DELAY=8 (a delayed viewer); success: all runs finish with no readiness or settle failure (only the known fightcheck rows may fail until TASK-17300 is fixed). One full normal run on 2026-12-20 completed without a readiness failure."
verified: live
owns:
  - "tools/uishots/pagechecks.sh"
  - "tools/uishots/uiwait.py"
  - "tools/uishots/fightcheck.py"
  - "tools/uishots/hallcheck.py"
  - "tools/uishots/hdrcheck.py"
  - "tools/uishots/livecheck.py"
  - "tools/uishots/plancheck.py"
  - "tools/uishots/policycheck.py"
  - "tools/uishots/retcheck.py"
  - "tools/uishots/setupcheck.py"
  - "tools/uishots/treecheck.py"
  - "tools/uishots/vaultcheck.py"
  - "backlog/tasks/task-17800 - uicheckwait-page-checks-wait-for-viewer-readiness-and-a-settled-page.md"
evidence: "grep uiwait in tools/uishots/*check.py (10 files); pagechecks.sh read; load runs not made here | 2026-12-24 verifybatch1, tip 8c98abb7e5: bash tools/uishots/pagechecks.sh x3 on the worker host under load: rc 0, 172 ok, 0 FAIL each (the first run 7m42s); plus UISHOTS_DELAY=8 bash tools/uishots/pagechecks.sh: rc 0, 172 ok, no readiness or settle failure; the fightcheck rows now pass after the regex fix (TASK-17300)"
result: "Offline-proven part: tools/uishots/uiwait.py defines wait_ready (60 s), a goto that retries a refused connection and settle (500 ms quiet, 5 s cap); all ten *check.py import it (grep); pagechecks.sh polls /watch/policy and /api/hero for 60 s instead of a fixed wait. Still needs: three runs of tools/uishots/pagechecks.sh under load plus one run with UISHOTS_DELAY=8 on the worker host (AC2)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: under load the checks failed with connection refused and on text the page's own wording pass had not rewritten yet. Done when: three loaded runs pass and a delayed viewer is waited for.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 readiness wait in the wrapper and the checks, settle before assertions
- [x] #2 three full runs under load and one delayed-viewer run pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): bash tools/uishots/pagechecks.sh x3 on the worker host under load: rc 0, 172 ok, 0 FAIL each (the first run 7m42s); plus UISHOTS_DELAY=8 bash tools/uishots/pagechecks.sh: rc 0, 172 ok, no readiness or settle failure; the fightcheck rows now pass after the regex fix (TASK-17300)
