---
id: TASK-75317
title: 'slmerc-arm: Act 1 merc with and without the free Rogue (no default change)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-21T18:13:00Z'
updated_date: '2026-12-23T00:22:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies: []
priority: low
ordinal: 69189000
size: S
card: "slmerc-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/slmerc
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: U
result: "offline done, merged not verified live: 4 rows (Paladin and Sorceress, control and merc.enabled 0 arm), 12 seeds per class registered, smoke and validate green; the paired live arm is not run"
evidence: "go run ./cmd/d2scenario validate and smoke (static 425, prep 4, ledger 4, blocked 0); go test -p 1 ./internal/scenario TestSlmercRows"
partial: true
partial_reason: 'offline part done; live paired arm (lane-lab) not run'
live_check: "lane-lab: one paired arm."
controls: "1 claim: without the free Rogue the hero ends clvl 15 with different gold, revive spend and Andariel kills | 2 measured event: gold at clvl 15, revive spend, Andariel kills from the journal | 3 hero: fresh Paladin and Sorceress (the earned rows), earned | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: direction only, no default change from this card; the paired reading goes into the probe doc"
owns:
  - "tools/provingground/scenarios/slmerc.json"
  - "data/seeds/heldout.d/slmerc.json"
  - "internal/scenario/slmerc_test.go"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 23; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling hires nothing before Act 2 (S, no Act 1 hire code found); ours claims the free Rogue (owner decision 2026-12-14 stands, SORC 7). One paired arm, no default change; the earned Paladin kills ran with the shipped merc policy.

Metric: gold at clvl 15, revive spend, Andariel kills, same seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: New scenario file only. Depends on TASK-75309 for the class rows.

Done when: the smoke line is printed and the file committed; the paired arm is the live box.

Rescope 2026-12-22: owns gains data/seeds/heldout.d/slmerc.json (the seeds the criteria register had no owned file); dependency TASK-75309 dropped; nothing in this card needs a new class row. Its own controls line names "fresh Paladin and Sorceress (the earned rows)", and both exist: `level.fresh-andariel-b-recert` (Paladin, seeds 6100-6109) and `level.fresh-andariel-sorc-b-recert` in tools/provingground/scenarios/levelfresh.json (V: grep of the row ids on main; Paladin earned kills 6140, 6141, 6199 per TASK-75309's text). Fully startable now. Sources: levelfresh.json, task-75309.

<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with `tools/provingground/scenarios/slmerc.json` present: control (free Rogue claimed, the shipped policy, owner decision 2026-12-14) and one arm with no Act 1 hire, nothing else differing. Built as the knob merc.enabled 0 (the only existing way to stop the claim; also stops revive, U caveat in the row notes), per class (Paladin 7600-7611, Sorceress 7620-7631).
- [x] #2 No default changes: no knob default or release/gates.json touched; the diff holds the scenario file, its seeds, its row-shape test, tiers.json rows and the setup golden (generated).
- [ ] #3 Live check (lane-lab): one paired arm.
<!-- AC:END -->
