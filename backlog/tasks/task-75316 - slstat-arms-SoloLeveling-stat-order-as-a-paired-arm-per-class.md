---
id: TASK-75316
title: 'slstat-arms: SoloLeveling stat order as a paired arm per class'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-21T18:12:00Z'
updated_date: '2026-12-23T01:08:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: low
ordinal: 69188000
size: M
card: "slstat-arms"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slstat
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: U
result: "offline part done: slstat.json (Paladin and Sorceress, control on our default table vs the SoloLeveling start table, seeds 7800-7811 and 7820-7831 in heldout.d/slstat.json), row-shape test, tiers rows, setup golden; merged, not verified live (no scenario run). Amazon, Assassin, Barbarian and Druid arms later (control rows not on main). U: the one switch is trigger.build, which carries the table skill order as well as its stat order."
partial: true
partial_reason: 'Paladin and Sorceress arms only; Amazon, Assassin, Barbarian, Druid arms and all live runs later'
evidence: "go run ./cmd/d2scenario validate, setup-golden -write, smoke (static 427, blocked 0); go test -p 1 ./internal/scenario; python3 -I data/seeds/check.py"
live_check: "lane-lab: paired arm per class."
controls: "1 claim: SoloLeveling stat order changes life at clvl 12, 17 and 18 and deaths against our default stats, per class | 2 measured event: life at clvl 12, 17, 18 from the journal, deaths per run | 3 hero: fresh hero per class, earned | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: the audits say arm first, do not change the table; any default change is a later card"
owns:
  - "tools/provingground/scenarios/slstat.json"
  - "data/seeds/heldout.d/slstat.json"
  - "internal/scenario/slstat_test.go"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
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

Rescope 2026-12-22: owns gains data/seeds/heldout.d/slstat.json (the seeds the criteria register had no owned file); dependency TASK-75309 dropped. AC 1 and 2 are a new scenario file and need no earned class row (V: acceptance text above names only `slstat.json` and the tables under internal/plandata/). The Amazon and Assassin SoloLeveling-start rows now exist as `level.fresh-andariel-amazon-b` and `level.fresh-andariel-assassin-b` (card TASK-75399, branch agent/amazonassassin, tip 51b1fb3084, tools/provingground/scenarios/amazonassassin.json, seeds 6210-6239); the Druid and Barbarian rows come from the rescoped TASK-75309. Needed for the LIVE box only: TASK-75399 merged for Amazon and Assassin, TASK-75309 for Druid and Barbarian; the control arm (our default table) is this card's own row per class. Pair seeds must be registered here, not borrowed from those rows. Sources: task-75399, task-75309 (this commit).

<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with `tools/provingground/scenarios/slstat.json` present: per class (Druid, Barbarian, Assassin, Amazon) one control row (our default table) and one row on `sololeveling_<class>_start` stats, nothing else differing.
- [x] #2 No table is edited: `git diff --stat` lists only slstat.json, its seeds file, row test, tiers rows and the setup golden (Paladin and Sorceress only; the other classes are live arms later).
- [ ] #3 Live check (lane-lab): paired arm per class.
<!-- AC:END -->
