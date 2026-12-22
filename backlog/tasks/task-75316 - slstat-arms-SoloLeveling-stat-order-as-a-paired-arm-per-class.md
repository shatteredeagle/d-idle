---
id: TASK-75316
title: 'slstat-arms: SoloLeveling stat order as a paired arm per class'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:12:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75309
priority: low
size: M
ordinal: 69188000
card: "slstat-arms"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221i
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm per class."
controls: "1 claim: SoloLeveling stat order changes life at clvl 12, 17 and 18 and deaths against our default stats, per class | 2 measured event: life at clvl 12, 17, 18 from the journal, deaths per run | 3 hero: fresh hero per class, earned | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: the audits say arm first, do not change the table; any default change is a later card"
owns:
  - "tools/provingground/scenarios/slstat.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 22; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Druid: SoloLeveling no energy, ours +45 vitality (DRU 1); Barbarian: Strength to 61 by clvl 17 vs Vitality first (BARB 9); Assassin and Amazon: Str/Dex or vitality stop (ASS 8, AMA 5). All numbers are CHEATED or computed; the audits say arm first, do not change the table. The tables are already in the repo (`sololeveling_<class>_start`).

Metric: life at clvl 12, 17, 18 and deaths, same seeds, SoloLeveling stats vs our default.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: New scenario file only; tables already exist (`internal/plandata/build-sololeveling_<class>_start.json`). Depends on the earned class rows of TASK-75309.

Done when: the smoke line is printed and the file committed; the paired arms are the live box.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with `tools/provingground/scenarios/slstat.json` present: per class (Druid, Barbarian, Assassin, Amazon) one control row (our default table) and one row on `sololeveling_<class>_start` stats, nothing else differing.
- [ ] #2 No table is edited: `git diff --stat` of the branch lists only `slstat.json`.
- [ ] #3 Live check (lane-lab): paired arm per class.
<!-- AC:END -->
