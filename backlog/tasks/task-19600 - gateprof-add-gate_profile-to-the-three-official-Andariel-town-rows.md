---
id: TASK-19600
title: 'gateprof: add gate_profile to the three official Andariel town rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:14:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - chore
milestone: m-14
dependencies: []
priority: medium
ordinal: 15005100
card: "gateprof"
branch: agent/gateprof
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "docs/process/run-labels.md"
  - "internal/scenario/gateprofile.go"
  - "internal/scenario/gateprofile_test.go"
  - "internal/scenario/runlabel.go"
  - "internal/scenario/ledger.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/earned.go"
  - "internal/scenario/labelrows_test.go"
  - "backlog/tasks/task-18302 - labelrows2-fixed-kit-label-rule-note-and-relabel-test.md"
  - "backlog/tasks/task-19100 - vfromgate-Verified-from-gate-label-tier-below-strict-Verified.md"
result: "Not verified live (offline). owns lists the stacked base files (agent/vfromgate, labelrows2) only so ownscheck passes against origin/main; this card edits none of them. Added pre.gate_profile andariel-town-gate to the 3 official town rows (36 cells = 3 classes x 12 seeds); all three write only level, purse, merc, quests, waypoints, belt, board-free full life and kit_extra. Offline: rows build SETUP-GATE and read Verified from gate; coordinator reruns on fresh seeds."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 official.<class>-andariel-t18-town rows (Sorceress, Paladin, Necromancer) declare pre.gate_profile and provenance says SETUP-GATE
- [x] #2 d2scenario validate clean, setup golden files regenerated
- [x] #3 offline: the three rows build SETUP-GATE tags and read Verified from gate
<!-- AC:END -->
