---
id: TASK-75522
title: >-
  runsuffix: andyrecert.sh must never overwrite a non-empty ROW-SEED output dir
  (keep RED runs; rename or suffix on rerun)
status: Done
assignee:
  - live-agent
created_date: '2026-12-23T07:40:00Z'
updated_date: '2026-12-23T12:02:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69286000
card: "runsuffix"
no_milestone: "lab tooling bug: a rerun of seed 6211 overwrote the earlier RED run's raw files"
branch: agent/runsuffix2
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (lab lane files bug cards only)"
result: "merged, not verified live: a run into a non-empty ROW-SEED dir moves the old dir to ROW-SEED-rN, never overwrites; first run unchanged"
evidence: "python3 -I tools/provingground/andyrecert_test.py (red before the fix, ok after); bash -n andyrecert.sh"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_test.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on 2026-12-23 a rerun of act2b Paladin seed 6211 started into the output dir of the earlier RED run (the lab launcher reused it, andyrecert.sh wrote into the same $ANDY_OUT/ROW-SEED), so the RED run's bot log and results were overwritten and are gone. Done when: tools/provingground/andyrecert.sh refuses to start into an existing non-empty $ANDY_OUT/ROW-SEED dir, or moves the old one aside (suffix with a run counter) and never overwrites; every RED run's dir is kept; a test in tools/provingground/andyrecert_test.py covers both the refusal/rename and the first-run case. Lab side already patched by hand: the local launcher now skips a non-empty SX<id><seed> dir (outside the repo, not a fix for the script).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 test: starting into a non-empty output dir is refused or renamed, the old dir stays intact
- [x] #2 a first run into an absent dir still works (golden unchanged)
<!-- AC:END -->
