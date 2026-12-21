---
id: TASK-75304
title: 'slband-ratchet: plan attack equals a profile band for every class and table'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69176000
card: "slband-ratchet"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: metric of the card read on the next arm group"
owns:
  - "internal/combat/bandratchet_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 10; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Plan and profile disagree: Barbarian 6 points in Double Swing at clvl 11 never cast before clvl 18 (BARB 3), Necromancer `summoner` has Corpse Explosion in the plan but one Teeth band in the profile (NEC a, planner shadow `agree=false`), Druid Firestorm vs Molten Boulder (DRU 8). The Sorceress `novaband_test.go` already ratchets one pair. One test iterating all `build-*.json` `main_attack` against profile bands for the five classes (synthesis card 10).

Metric: the test fails on today's `summoner`, Barbarian and Druid pairs (list them in the test as known gaps with the card that closes each) and passes after barbband, necroband and drustartband-hero.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes for two builds
- [ ] #2 Live check (lane-lab): metric of the card read on the next arm group
<!-- AC:END -->
