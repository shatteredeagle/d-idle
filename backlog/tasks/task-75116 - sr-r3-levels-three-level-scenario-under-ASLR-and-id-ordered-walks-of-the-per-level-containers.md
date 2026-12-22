---
id: TASK-75116
title: >-
  sr-r3-levels: three-level scenario under ASLR and id-ordered walks of the
  per-level containers
status: To Do
assignee:
  - live-agent
created_date: '2026-12-19T16:35:00Z'
updated_date: '2026-12-19T16:41:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69045000
card: "srr3levels"
branch: agent/srr3levels
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/sr-r3-levels.md"
exclusive: []
contracts: []
partial: true
partial_reason: "AC 2 not done on purpose: no hash split and no pointer-order dependence found, so per the brief the loops stay as they are; the order mutation D2D_SR_REHASH exists on the fork branch"
result: "No split: r3a (five outdoor levels with live rooms at once) one hash over 20 runs (ASLR on/off, idle, pinned, heap perturb, --twice) and over 18 forced-walk-order runs (D2D_SR_REHASH mutation, r3a and r3b); relevel lay digest equal too. Code read shows no pointer-order dependence, so the six loops were NOT switched (AC 2 open by the brief). Fork sr-r3-levels b7887427d (tool-side only). Headless scenario-run on the worker host; not verified in the live game."
evidence: "docs/probes/sr-r3-levels.md: r3-run.sh variants, H-line sha256 2467aaf4 (r3a) and 632a03d4 (r3b), lay digests 0a899ace / 3c9f9e1f; git ls-remote of the fork private remote printed b7887427d for sr-r3-levels"
remaining: "AC 2 pointer-keyed loops in level-id order: not done on purpose (no hash split found); reopen only if a split shows up. (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fable review F3: plan risk R3 untested; no proof run had more than two levels. Fork work; this repo owns only the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a scenario with three outdoor levels holding live rooms at once: 20 runs, one hash
- [ ] #2 the pointer-keyed loops (gamedata.cpp:871, :886, objgroups.cpp:1432, world/objects.cpp:797) iterate in level-id order, with a mutation or order test named
- [x] #3 fork commit pushed to the fork's private remote the same day, cited by sha
<!-- AC:END -->
