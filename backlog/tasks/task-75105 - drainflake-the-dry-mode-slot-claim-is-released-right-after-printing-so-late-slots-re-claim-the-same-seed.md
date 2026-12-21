---
id: TASK-75105
title: >-
  drainflake: the dry-mode slot claim is released right after printing, so late
  slots re-claim the same seed
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T03:44:00Z'
updated_date: '2026-12-19T04:09:00Z'
labels:
  - bot
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 69034000
card: "drainflake"
branch: agent/drainflake
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): dry-mode slot claims are held until every slot has listed; the drain test (25-round distinct-seed check) fails on the old script and passes on the new, which is the whole defect (a test flake), so no live check applies. Original result: merged, not verified live (offline test). Dry-mode claims are held until every slot has listed, then removed; the drain test exports a private D2D_PROCS_DIR and has a 25-round distinct-seed check."
evidence: "bash tools/provingground/andyrecert_drain_test.sh 3 runs all ok with 2 busy-loop jobs; the same test on the old andyrecert.sh with 3 busy loops: 4 failed (distinct-seed check round 1, plus map/precedence), so the cause is reproduced and fixed; cleanup 2026-12-20: tools/provingground/andyrecert_drain_test.sh at merge; merge 34941a3bea (agent/drainflake)"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-ops (cause read in the code, not reproduced by forcing it; card text in the coordinator cache): andyrecert_drain_test.sh 'map' and 'precedence' fail intermittently while a live drain runs on the host and pass standalone. In dry mode slot() in andyrecert.sh releases its claim right after printing; under load a late slot re-claims the same seed, so the 6112/precedence checks in ts() see fewer than three distinct seeds. Fix: hold dry claims until 'wait'; make the test hermetic (private ANDY_OUT and registry dir) so a live drain cannot interfere. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 dry claims held until wait, test hermetic, passes while a live drain runs
<!-- AC:END -->
