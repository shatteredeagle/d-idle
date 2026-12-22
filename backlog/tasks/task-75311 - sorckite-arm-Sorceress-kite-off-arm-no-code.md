---
id: TASK-75311
title: 'sorckite-arm: Sorceress kite-off arm (no code)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-21T18:11:00Z'
labels:
  - ops
  - probe
  - lane-lab
dependencies:
  - TASK-75310
priority: low
size: S
ordinal: 69183000
card: "sorckite-arm"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: waiting-owner
verified: U
result: "not started: card only; owner decision 2026-12-21: both arms first (Arm D vs Arm N, paired seeds, group Q, pin 1b56ac3dd7), reference build decided on the numbers"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: one arm, kite off vs control."
lane_note: "OWNER DECIDED 2026-12-21: run both arms first (Arm D Fire Ball level.fresh-andariel-sorc-b vs Arm N Nova level.fresh-andariel-sorc-b-recert, paired seeds, group Q, pin 1b56ac3dd7), then decide the reference build on the numbers; this arm waits for that reading. Earlier question was: Which Sorceress reference build is the target, Arm D (Fire Ball, shipped) or Arm N (Nova, SoloLeveling)? The owner's A6 question (decision 2026-12-21 sxdec) was deferred until the J arms read; this arm only means something against the chosen reference."
controls: "1 claim: kite off changes casts per fight, deaths per hour and minutes to clvl 16 on the chosen Sorceress reference build | 2 measured event: casts per fight, deaths per hour, game minutes to clvl 16 | 3 hero: fresh Sorceress, the build the owner picks (Arm D or Arm N) | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: 10 per arm plus 2 spares registered in data/seeds/heldout.d before the first run, the same seeds in every arm | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: direction only, no default change from this card; the paired reading goes into the probe doc"
owns:
  - "tools/provingground/scenarios/slsorckite.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 17; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Sorceress and Druid do not kite; ours kites (SORC 6, DRU 3; Amazon is the reverse, AMA 4). The Static opener and kite arms spend mana the Sorceress is short of (SORC 3 note, B13). The scenario row makes `combat.kiteEnabled` 0 for one arm; no code. A later Static-opener change (hero, `staticboss.json`) is a follow-up card after this reads; not filed now.

Metric: casts per fight, deaths per hour, game minutes to clvl 16, same pin and seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Waiting on the A6 reference-build decision (synthesis section 3, deferred list); do not start before the owner answers.

Worker notes: New scenario file only, no code. Blocked on the owner question in `lane_note`.

Done when: the smoke line is printed and the file committed; the arm run is the live box.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./cmd/d2scenario smoke` ends with `smoke: static N scenarios, prep 4, ledger 4, blocked 0` with the new `tools/provingground/scenarios/slsorckite.json` present: control row and one treatment row that sets `combat.kiteEnabled` 0 (knob exists, internal/env/tuning_combat.go:207), nothing else differs.
- [ ] #2 The card stays blocked (lane waiting-owner) until the owner answers the A6 reference-build question; the worker does not start before that is recorded on this card's `result:`.
- [ ] #3 Live check (lane-lab): one arm, kite off vs control.
<!-- AC:END -->
