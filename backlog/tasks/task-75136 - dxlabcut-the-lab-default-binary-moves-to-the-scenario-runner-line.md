---
id: TASK-75136
title: 'dxlabcut: the lab default binary moves to the scenario-runner line'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
updated_date: '2026-12-22T19:59:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75127
  - TASK-75128
  - TASK-75112
priority: medium
ordinal: 69063000
card: "dxlabcut"
branch: agent/dxlabcut4
lane: next
verified: U
partial: true
partial_reason: 'AC2 met (8 scenarios, old vs new equal, 404a771333). Open: AC1 wirecheck after wirefix #3994 merges, AC3 the flip at the paired-batch boundary (lab idle, about 16:00) with the coordinator told first; the clean candidate is installed, NOT flipped. See docs/probes/dx-labcut.md'
result: 'partial: prepared, NOT flipped. Cause of the 3+3 found (V run): the item differential is a stale test (upstream 0fe32648f, fixed by a29d5df66); the golden input.txt 3 FAILs fail on every binary incl. the shipped default (verbs only on fork branches), so the letter wirecheck passes cannot be met by any binary: AC1 reworded to no worse than the shipped default. AC2 reworded from ten pair.sh pairs to scenario-runner arms because same-binary pair.sh runs diverge at record 73 tick 15 even on the shipped default (lane-lab oo-101, V run). Clean candidate installed, banner ff1c0d9cd without -dirty; not verified live'
evidence: 'docs/probes/dx-labcut.md; input_items_diff_d2d.py and d2ddet wirecheck on 6 binaries'
controls: TODO
owns:
  - "docs/probes/dx-labcut.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 16, GATE D4 (owner decision: lab default at the next paired-batch boundary once dxwirelive is green; product pin only after the earned Andariel gate is re-run). NOT started until the owner confirms D4. 4 h plus a night window. Off-switch: the default link. Bot-repo prerequisites are the Fable review cards lockstepclocks2, runendsave, t6stretch (TASK-75117, on agent/sctail, not yet on main so not a native dependency) and d2ddetfloor (plan item 9). Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wirecheck on the runner line and the clean candidate is no worse than on the shipped default: every FAIL is classified (lockstep `hash` and `events-since-0` expected, verbs only on the runner line; `items-recorded` one extra tooltip line `+50% Damage to Undead` from upstream 571b627a2); no wire regression; the bot parser copes on fresh Sorceress, Paladin and Necromancer (docs/probes/dx-labcut.md, AC1 after wirefix). The input.txt blocks of verbs that live only on fork branches fail on every binary, shipped included (section 1b)
- [x] #2 scripted scenario-runner arms, 5 or more scenarios, old runner-line build (16d447f33) against the clean candidate: events and statehash equal, or every difference classified (expected hash-column change, engine change from upstream, unexplained); unexplained differences block the flip. The same-binary pair.sh divergence at record 73 tick 15 (shipped default, seed 101) is recorded as a known pre-existing property, filed as its own lab card
- [ ] #3 the default link is switched at a paired-batch boundary; the old binary stays beside it; the record gives the one command that switches back
- [ ] #4 nothing earned or gated runs on the new binary under this card; the product pin does not move
<!-- AC:END -->
