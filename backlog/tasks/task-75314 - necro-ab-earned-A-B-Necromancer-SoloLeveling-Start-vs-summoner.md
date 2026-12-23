---
id: TASK-75314
title: 'necro-ab: earned A/B Necromancer SoloLeveling Start vs summoner'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:12:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75217
priority: medium
size: L
ordinal: 69186000
card: "necro-ab"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/necroab
lane: next
verified: U
result: "offline part done, merged, not verified live: slnecroab.json (level.necroab-summoner, level.necroab-slstart, seeds 7900-7911 = 10 + 2 spares, same in both arms, registered in data/seeds/heldout.d/slnecroab.json), row-shape test, tiers.json rows, setup golden. Live arm waits for TASK-75217 (necroband): not on origin/main when checked 2026-12-22. No default or gates.json change."
evidence: "go run ./cmd/d2scenario validate (425 scenarios ok); setup-golden -write; go test -p 1 ./internal/scenario ok; data/seeds/check.py ok"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: 8 or more seeds per arm, earned label."
controls: "1 claim: on earned runs the SoloLeveling Start table kills Andariel more often than the summoner default | 2 measured event: boss_killed per run, deaths per run, clvl at first Andariel attempt | 3 hero: fresh Necromancer per run, arm A vs arm B, earned | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 8 or more per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: CHEATED arena history (summoner 7 of 7, SL Start 0 of 8) is direction only; the decision to change the default is the owner's after the reading"
owns:
  - "tools/provingground/scenarios/slnecroab.json"
  - "docs/probes/necro-ab-2026-12-21.md"
  - "data/seeds/heldout.d/slnecroab.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "internal/scenario/slnecroab_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 20; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: Owner decision D3: the default stays the summoner table until this earned A/B reads. Today's only comparison is CHEATED arena: summoner 7 of 7, Maxroll caster table 0 of 6, SoloLeveling Start (Teeth then Bone Spear) 0 of 8 at clvl 18, and that arm ran our combat code (NEC 1; direction only).

Metric: Andariel kill rate, deaths per run, clvl at first attempt; 8 or more seeds per arm, `writes after start: 0`, same pin.

Owner decision D3: docs/decisions.md line of 2026-12-21 (owner popup, card sldec).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Owner decision D3: default stays the summoner table until this earned A/B reads. Files: the scenario file and the probe doc only. Depends on TASK-75309 (earned Necromancer rows) and TASK-75217 (necroband, so the summoner bands are fixed first); the lab lead runs it, not a worker.

Done when: the smoke line is printed and the probe doc holds the table; or the doc says the runs could not start and why.

Rescope 2026-12-22: owns gains data/seeds/heldout.d/slnecroab.json (the seeds the criteria register had no owned file); dependency TASK-75309 dropped: the two Necromancer rows it wanted already exist in tools/provingground/scenarios/levelfresh.json (V): `level.fresh-andariel-necro-b` (build sololeveling_necromancer_start, Earned, seeds 2860-2865) and `level.fresh-andariel-necro-c` (necromancer_summoner_normal30, Earned, seeds 2866-2871). They have 6 seeds per arm, not the 8 plus 2 spares this card needs, so AC 1 registers its own seed set in `slnecroab.json` rows (same build keys and knobs as those two rows) rather than waiting for 75309. TASK-75217 stays: summoner bands first (Worker notes). Sources: levelfresh.json, task-75309.

<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with `tools/provingground/scenarios/slnecroab.json` present: arm A `necromancer_summoner_normal30` (shipped default), arm B `sololeveling_necromancer_start`, same pin and seeds, 8 or more seeds per arm registered before any run.
- [ ] #2 `docs/probes/necro-ab-2026-12-21.md` records per arm: Andariel kill rate, deaths per run, clvl at first attempt, `writes after start: 0`, run label Earned for every counted run; a run with a write or a dirty tree is listed as Unverified and not counted.
- [ ] #3 Live check (lane-lab): 8 or more seeds per arm, earned label.
<!-- AC:END -->
