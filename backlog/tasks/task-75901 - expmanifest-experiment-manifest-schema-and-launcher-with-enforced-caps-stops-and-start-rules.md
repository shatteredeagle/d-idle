---
id: TASK-75901
title: >-
  expmanifest: experiment manifest schema and launcher with enforced caps, stops
  and start rules
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T14:54:00Z'
updated_date: '2026-12-26T21:33:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69410000
card: "expmanifest"
no_milestone: "lab redesign stage 1"
branch: agent/expmanifest
lane: next
verified: U
owns:
  - "tools/provingground/exp/manifest.py"
  - "tools/provingground/exp/launch.sh"
  - "tools/provingground/exp/exp_test.py"
  - "tools/provingground/recipecheck.py"
exclusive: []
contracts: []
result: "offline, not verified live (no arm started): tools/provingground/exp/manifest.py (schema didle.manifest/1, validation that refuses anything the launcher cannot enforce, canonical sha256, plan) and launch.sh (dry run by default; --go draws pool seeds and writes MANIFEST.json, MANIFEST.sha256, ARM.txt, SENTINEL, seeds.json before arm 1, then starts arms through agentrun at nice 19 under the load gate and arm cap, exports ANDY_CAP_VMIN, runs stopread.sh enforce); exp_test.py with fake slots and fake load. recipecheck.py unchanged. Unverified live: a real night, hidden-instance switch (U: recorded in ARM.txt, no switch found), stopread enforce against real agent records."
evidence: "python3 -I tools/provingground/exp/exp_test.py (9 tests); recipecheck_test.py and seedpool_test.py still green"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row expmanifest, owner Q2 and Q3 yes: the lab lead may write manifests and lab-directory S1 rows (never bot code, runner code, goldens or rows on main) and brief its own tooling worker. Replaces the hand-edited recipe-launch shell.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a night starts from manifests (claim text, arm declaration, pin, seeds drawn from the pool, ANDY_CAP_VMIN, stopread enforce, sentinel) with no hand-edited shell; dry run tested with fake slots
- [x] #2 a manifest the launcher cannot enforce is refused; manifest hash recorded before the first arm
<!-- AC:END -->
