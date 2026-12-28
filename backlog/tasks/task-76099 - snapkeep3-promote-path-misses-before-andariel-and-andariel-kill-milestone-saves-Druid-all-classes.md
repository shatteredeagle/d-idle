---
id: TASK-76099
title: 'snapkeep3: promote path misses before-andariel and andariel-kill milestone saves (Druid, all classes)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T20:12:00Z'
labels:
  - ops
  - bug
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69489000
card: "snapkeep3"
serves: "evidence"
branch: agent/snapkeep3
lane: next
partial: true
partial_reason: "promote-cap ordering fixed with a drain-test case; the Druid clvl-18 town split and the missing andariel split are bot/scenario side and proposed as a card in docs/probes/snapkeep-promote-gap-2026-12-28.md; boxes stay unticked until that lands"
verified: U
result: "Promote cap of five cut before_andariel and andariel by name order (fixed, drain-test case added). Druid never reaches clvl 18 in town so before_andariel never fires, and the andariel split is rarely logged before the run ends (bot side, card proposed in the probe doc). Not verified live."
evidence: "bash tools/provingground/andyrecert_drain_test.sh: all ok, new case fails on the old script; bot logs of exp-g1-dru-2026-12-28 read only"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "docs/probes/snapkeep-promote-gap-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by snapkeep2 (docs/probes/snapkeep-corpus-2026-12-28.md, AC2 of TASK-75898 partly met). Read-only checks of 2026-12-28: Druid arms promoted den 10, cain 10, blood-raven 9, countess 3, smith 1, before-andariel 0. Amazon refusals are 'ledger line has run_label Unverified, not Earned' (VOID arms 129378/129380): not a bug. Code half owner: the lane that owns tools/provingground/andyrecert.sh by tools/lanes/lanes.tsv (python3 -I tools/lanes/check.py --lane-of says lab), so the coordinator briefs a worker; lane-lab files, runs and verifies but writes no code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Root cause found for why the Druid corpus has no before-andariel save although 8 Druid arms killed Andariel, and why no class has an andariel-kill save (read: which milestone snapshots the d2scenario run emits, andyrecert.sh keep_snaps lines 156-190, d2splits promote -ledger)
- [ ] #2 A fix or an explicit decision: milestone snapshot emitted and promoted for before-andariel and andariel-kill on a judged Earned run, with a drain-test case; the two refused Amazon promotes (129378, 129380: run_label Unverified from VOID arms) are correct refusals and need no fix
<!-- AC:END -->
