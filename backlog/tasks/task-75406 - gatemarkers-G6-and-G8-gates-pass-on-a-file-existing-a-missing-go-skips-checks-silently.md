---
id: TASK-75406
title: >-
  gatemarkers: G6 and G8 gates pass on a file existing; a missing go skips
  checks silently
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T18:22:00Z'
updated_date: '2026-12-22T23:17:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: medium
ordinal: 69232000
card: "gatemarkers"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/gatemarkers
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (next lab arm group or worker card) shows the line in its log"
verify: live
verified: offline
result: "didle-gate-check.sh: a null-marker gate is PARTIAL unless its row says mode exists-ok; check.sh prints a SKIPPED line per go-only check (areas, windows) and a count in the summary. Not verified live (live box open)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "worker host: run tools/didle-gate-check.sh and see G6 and G8 as PARTIAL until a ship-lane card sets their markers (release/gates.json is not in this card)"
owns:
  - "tools/didle-gate-check.sh"
  - "tools/ci/check.sh"
  - "tools/ci/check_nogo_test.sh"
  - "tools/didle-gate-check_test.sh"
exclusive: []
contracts: []
evidence: bash tools/didle-gate-check_test.sh; bash tools/ci/check_nogo_test.sh
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Project review 2026-12-18 Q3-5 (V by reading): gates G6 and G8 have marker null and an existing file counts as MET; check.sh lines 86 and 165 skip silently. Fable gap table row PR-low. Setting the markers in release/gates.json is a separate ship-lane card (it moves a gate file: CFG).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 didle-gate-check.sh reports PARTIAL, not MET, for a gate whose marker is null unless the gate row says mode exists-ok
- [x] #2 check.sh prints one visible SKIPPED line (and counts it in the summary) when go is not on PATH, instead of skipping the areas test and Windows check silently
- [x] #3 tests for both with a fake gates.json and a PATH without go
- [ ] #4 Live check: worker host: run tools/didle-gate-check.sh and see G6 and G8 as PARTIAL until a ship-lane card sets their markers (release/gates.json is not in this card) (live check)
<!-- AC:END -->
