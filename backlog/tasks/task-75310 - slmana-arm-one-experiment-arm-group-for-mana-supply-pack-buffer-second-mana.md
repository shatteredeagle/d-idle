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
size: M
ordinal: 69182000
card: "slmana-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: arm group after the J arms read; shipped default unchanged; deaths per arm."
controls: "1 claim: a bundle (mana buffer 6 + mana_heavy) changes deaths per game against the withdrawn pack-buffer arm (8 of 24); no attribution to one part | 2 measured event: deaths per arm FIRST, then mana potions at each Andariel attempt and out-of-mana back-offs per game hour | 3 hero: fresh hero per class (Sorceress Arm N, Necromancer, Druid, Amazon, Assassin), earned, no setup writes after start | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm; baseline 8 of 24 comes from the withdrawn arm on 24 pooled seeds | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: deaths per arm against that baseline; no default flip without a reading on the new panel (lever freeze R3 5.5)"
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

Worker notes: New file `tools/provingground/scenarios/slmanabuf.json` (model on `levelfresh.json`; `matrix.classes`, `seeds`, `pre` as there). If a data row in `internal/d2/classtraits.json` is needed, file a bot card; this card owns the scenario only. Freeze rule 5: one bundle arm, the result is 'bundle, not attributed' by design. Dependencies are the J arms (TASK-75264, 75274, 75275); run only after they read.

Done when: the smoke line above is printed and the file is committed; the lab runs the arm group (live box).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with the new file `tools/provingground/scenarios/slmanabuf.json` present (control row plus ONE treatment row: mana buffer 6 via `mpMin`/`mpMax` plus `mana_heavy` for Sorceress Arm N, Necromancer, Druid, Amazon, Assassin).
- [ ] #2 The treatment row changes only those two settings (diff against the control row shows nothing else) and the shipped default files (`internal/d2/classtraits.json`, plandata) are untouched.
- [ ] #3 Live check (lane-lab): arm group after the J arms read; shipped default unchanged; deaths per arm.
<!-- AC:END -->
