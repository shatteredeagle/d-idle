---
id: TASK-75309
title: 'slclassrecert-data: earned Andariel rows and seeds for Barbarian and Druid (rest done)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
  - parked
dependencies: []
priority: high
size: M
ordinal: 69181000
card: "slclassrecert-data"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1223b
lane: parked
verified: U
result: "superseded, nothing built here: rows by gsrows (TASK-75481) and seeds by gsseeds (TASK-75494), both merged; the live box moves to the earned runs of those rows"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one earned Barbarian and one earned Druid run starts, label Earned, `writes after start: 0`."
controls: "1 claim: each class row can run one earned Andariel attempt to boss_killed or a classified fail; nothing about balance | 2 measured event: boss_killed assert or the failure class in the runner; `writes after start: 0` from `d2cheat ledger --since-run` | 3 hero: fresh hero per run, class of the row, the row's shipped build table | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: registered before the first run in barbdruidrows.json (Barbarian and Druid, spares included) | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: registration is the control; no pass threshold, a row that cannot start becomes a card"
lane_note: "superseded 2026-12-23: the earned Barbarian and Druid Andariel rows are in levelfresh.json via gsrows (TASK-75481, merged) and their seeds via gsseeds (TASK-75494, merged); this card's separate barbdruidrows.json files were never made. Earned runs of those rows are lane-lab work under 75481."
owns:
  - "tools/provingground/scenarios/barbdruidrows.json"
  - "data/seeds/heldout.d/barbdruidrows.json"
  - "internal/scenario/barbdruidrows_test.go"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 2 (data half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Only Paladin and Sorceress have `-b-recert` rows (earned kills 6140, 6141, 6199). Assassin has no row (ASS 1), Barbarian is refused by the launcher (BARB 8), Druid has no row or seeds (DRU 3), Amazon no earned run, Necromancer rows `-b`/`-c` are registered but never run (NEC h, NEC 5). Without these no card of this batch is measurable (synthesis theme T10, conflict 9).

Metric: each row runs one seed to a `boss_killed` or a fail with `writes after start: 0`; 10 seeds plus spares registered before any run.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Data only: split the work: this card is the data and registration (a worker), the earned runs are the lab live box. Rows must not set any treatment knob (same setup as the -b controls). Depends on the three launcher/data cards (TASK-75293, TASK-75294, TASK-75295) which are Proposed: do not start before they merge.

Done when: the smoke line and the python test above pass; the live box (one seed per class row, label Earned, `writes after start: 0`) stays open.

Rescope 2026-12-22: the original job is mostly done, the rest is Barbarian and Druid only. V sources: Paladin and Sorceress `-b-recert` rows exist (levelfresh.json: `level.fresh-andariel-b-recert`, `level.fresh-andariel-sorc-b-recert`; Paladin earned kills 6140, 6141, 6199); Necromancer `level.fresh-andariel-necro-b` (sololeveling_necromancer_start, seeds 2860-2865) and `-necro-c` (summoner, 2866-2871) exist in levelfresh.json; Amazon and Assassin rows `level.fresh-andariel-amazon-b` and `level.fresh-andariel-assassin-b` with seeds 6210-6239 (data/seeds/heldout.d/amazonassassin.json) come from TASK-75399 (branch agent/amazonassassin, tip 51b1fb3084, queued, merging soon). LEFT: earned Andariel rows for Barbarian and Druid, which have none (grep of scenarios: only the older SETUP-EQUIPPED `barbarian_andariel` seeds 7200+ in data/seeds/heldout.d/barbarian.json, not earned; no Druid Andariel row). Follow the TASK-75399 pattern, a separate scenario file (avoids the levelfresh.json contention) cloned from `level.fresh-andariel-necro-b`: `level.fresh-andariel-barbarian-b` (trigger.build `sololeveling_barbarian_start`) and `level.fresh-andariel-druid-b` (`sololeveling_druid_start`), expect_label Earned, stop_on boss_killed, `quests.andarielGateLevel` 0 like the siblings, zero setup writes; seeds 6240-6269 (30, same 4+spares style as 75399, check against `python3 -I data/seeds/check.py`); tiers.json and golden setup-banked.tsv rows like 75399. Dependencies dropped: TASK-75293 (launcher key in tools/provingground/andyrecert.py: only needed to run these rows through andyrecert; rows run directly through d2scenario like the Amazon, Assassin and Necromancer ones), TASK-75294 (gate none: its AC 1 is ticked and these rows set andarielGateLevel 0), TASK-75295 (merged: its card result says "merged, not verified live"). Original per-class `-b-recert` clones for Amazon, Assassin, Druid, Necromancer are dropped: 75399 and the necro rows replace them; the 10 plus 2 andyrecert seeds only matter if the owner wants the andyrecert launcher path, then file a card after TASK-75293. Dependents: 75316, 75317, 75318, 75313, 75314 no longer wait for this card (75316's Druid and Barbarian live arms do).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario validate` passes and `go test -p 1 -run BarbDruid ./internal/scenario` passes with `tools/provingground/scenarios/barbdruidrows.json` holding `level.fresh-andariel-barbarian-b` and `level.fresh-andariel-druid-b` (Earned, no setup writes, stop_on boss_killed, builds `sololeveling_barbarian_start` and `sololeveling_druid_start`, same knobs as `level.fresh-andariel-necro-b`; two-class row-shape test; tiers.json and golden setup-banked.tsv rows as in TASK-75399).
- [ ] #2 `data/seeds/heldout.d/barbdruidrows.json` registers the seeds (6240-6269 or the next free range) with `registered_before_any_run: true`; `python3 -I data/seeds/check.py` passes.
- [ ] #3 Live check (lane-lab): one earned Barbarian and one earned Druid run starts and reaches a `boss_killed` or a classified fail, label Earned, `writes after start: 0`.
<!-- AC:END -->
