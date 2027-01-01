---
id: TASK-75133
title: 'fkjournal: the combat journal sits on upstream''s event sites'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-19T18:10:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
priority: medium
ordinal: 69060000
card: "fkjournal"
branch: agent/fkjournal
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verified: U
controls: TODO
owns:
  - "docs/probes/dx-fkjournal.md"
exclusive:
  - "fork-branch:dx-journal"
contracts: []
partial: true
partial_reason: "AC2: golden reads not green at the parent either (17 blocks), four event kinds not exercised"
result: "partial: fork tip eaf4dd564 pushed (branch dx-journal); 8 hooks at the event sites; combat_reads_d2d and runner tests pass; events equal to the parent on 5 scenarios; AC2 open: golden reads still 17 blocks differ as at the parent, miss/block/refuse/missile_hit not exercised by the 5 scenarios; not verified live"
evidence: "docs/probes/dx-fkjournal.md; git ls-remote of the private remote; ctest -R combat_reads_d2d etc; scenario-run --events cmp x5"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 20, 8 h, after fkline. FORK WORK (see fkline). Sonnet; Opus singly after two failed attempts at the strike.cpp placement. Off-switch: --read-combat absent. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 journal notes are taken where main raises its attack and kill events (one hook per event kind, listed), not at the fork's old call sites; ring and verbs in fork-only files
- [ ] #2 debug combatlog, minions and skillstate replies pass the golden reads file; the fork's journal tests pass; five same-seed scripted runs give equal events output
- [x] #3 the record lists which of cast, hit, miss, block, refuse, hurt upstream's Event variant already has (input for the upstream offer)
- [x] #4 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
