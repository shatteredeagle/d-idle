---
id: TASK-75310
title: 'slmana-arm: one experiment arm group for mana supply (pack buffer, second mana'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75264
  - TASK-75274
  - TASK-75275
priority: medium
ordinal: 69182000
card: "slmana-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: arm group after the J arms read; shipped default unchanged; deaths per arm."
controls: TODO
owns:
  - "tools/provingground/scenarios/slmanabuf.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 16; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling carries 6 to 10 spare mana potions and 2 spare healing in the pack and a `hp,hp,mp,mp` belt from clvl 2 or 6 (SORC 1, PAL 4, DRU 4, NEC 4, AMA 2 and ASS 2 `mana_heavy`, BARB 5 `manaNeed 1`). Ours: caster rows have none; the pack buffer was built and WITHDRAWN (24 pooled seeds, deaths 8 to 15 of 24, `docs/research/architecture-review-2026-12-20/` R3 line 236). The trip rule is already aligned (TASK-75268), the Sorceress belt matches to clvl 30 (E10 correction 2). Owner decision D5: not a default; ONE treatment arm group after the J arms (manafull, navmerc, beltrepair) read; no pack-buffer or second-column code cards. This replaces SORC 1, DRU 4, NEC 4, PAL D1 as separate cards (synthesis conflict 3, 10).

Metric: deaths per arm FIRST (against the 8 of 24 of the withdrawn arm), then mana potions at each Andariel attempt and out-of-mana back-offs per game hour (R1: 107 to 185).

Owner decision D5: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Treatment: mana buffer 6 (`mpMin`/`mpMax`) plus `mana_heavy` for Sorceress Arm N, Necromancer, Druid, Amazon, Assassin in one group (freeze rule 5: one arm group, the result is 'bundle, not attributed' by design). If the arm needs a data row in `internal/d2/classtraits.json` or a build file (lane bot), the lab card files that bot card; this card owns the scenario only.

Done when: the change merged with its test, metric read on the next arm group; the card is filed only, work not started.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The change is made as described in the description (data row or code, no new knob) and its test passes
- [ ] #2 Live check (lane-lab): arm group after the J arms read; shipped default unchanged; deaths per arm.
<!-- AC:END -->
