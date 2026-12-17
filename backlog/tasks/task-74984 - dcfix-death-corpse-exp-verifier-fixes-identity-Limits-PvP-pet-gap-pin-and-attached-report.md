---
id: TASK-74984
title: >-
  dcfix: death-corpse-exp verifier fixes (identity, Limits, PvP/pet gap, pin)
  and attached report
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T20:55:00Z'
updated_date: '2026-12-17T22:00:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68983000
card: "dcfix"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/dcfix
lane: now
verified: U
result: "V run in the emulator, no live game; fork plus docs. fid/death-corpse-exp-r3 (tip 18b52e092, private remote): two commits as the owner noreply identity, bodies ending Agent: Claude Code, rename folded in, one new pin that catches the verifier's mutant; r2 untouched; trees differ by the pin only (r2 58e038a96, r3 1276d4be5). Rerun: seeds 1 and 7 claim 0 of 120,000, pins ok, mutant > low + 1 aborts the pins, pr_guard 0/0, presubmit --quick 1 FAIL = gcc test_d2s same as main, ctest target passes. Verifier report attached; pack section 10 with findings, PvP/pet gap as its own candidate, determinism lab card draft; body updated. PROOF stays incomplete (determinism hashes not run)."
evidence: "death_penalty.py gen/game seeds 1 and 7 + test_death_penalty --death-penalty; mutant rebuild; pr_guard.py; presubmit.py --quick; ctest -R test_death_penalty; git rev-parse of the two trees; git log --format identity check; all on the worker host through agentrun at nice 19"
owns:
  - "docs/research/pr-death-corpse-evidence-pack.md"
  - "docs/research/pr-death-corpse-verifier-r2.md"
  - "docs/upstream/bodies/death-corpse-exp-body.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode; Opus verifier on fid/death-corpse-exp-r2 (11d2bdc82) says GO WITH FIXES. Done when: docs updated; fork branch r3 re-authored on the private remote; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verifier report (GO WITH FIXES) attached verbatim; pack lists each finding with its fix and status; claim posted alone (no bundle with the 75-percent step)
- [x] #2 PR body draft current with Limits (generator domain, PvP and pet deaths gap, hashes, ctest); new fork branch re-authored with the same tree
<!-- AC:END -->
