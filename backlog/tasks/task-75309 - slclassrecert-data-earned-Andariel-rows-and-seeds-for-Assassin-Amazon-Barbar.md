---
id: TASK-75309
title: 'slclassrecert-data: earned Andariel rows and seeds for Assassin, Amazon, Barbar'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75294
  - TASK-75295
  - TASK-75293
priority: high
size: M
ordinal: 69181000
card: "slclassrecert-data"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one seed per class row, label Earned, `writes after start: 0`."
controls: "1 claim: each class row can run one earned Andariel attempt to boss_killed or a classified fail; nothing about balance | 2 measured event: boss_killed assert or the failure class in the runner; `writes after start: 0` from `d2cheat ledger --since-run` | 3 hero: fresh hero per run, class of the row, the row's shipped build table | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per class plus 2 spares registered before the first run (andyrecert.json), one seed per row for this card | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: registration is the control; no pass threshold, a row that cannot start becomes a card"
owns:
  - "tools/provingground/scenarios/levelfresh.json"
  - "data/seeds/heldout.d/andyrecert.json"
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
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` after `tools/provingground/scenarios/levelfresh.json` gains `level.fresh-andariel-<class>-b-recert` rows cloned from the Paladin and Sorceress rows (`level.fresh-andariel-b-recert`, `level.fresh-andariel-sorc-b-recert`) for Assassin, Amazon, Druid, Necromancer (Barbarian after the launcher card TASK-75293 accepts it).
- [ ] #2 `data/seeds/heldout.d/andyrecert.json` registers 10 seeds plus 2 spares per new row with `registered_before_any_run: true` (same shape as the `andyrecert_g1` entry), and `python3 -I tools/provingground/andyrecert_test.py` still passes.
- [ ] #3 Live check (lane-lab): one seed per class row, label Earned, `writes after start: 0`.
<!-- AC:END -->
