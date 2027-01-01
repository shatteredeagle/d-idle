---
id: TASK-72
title: 'fid-probe-readers: probe reader gaps: d2s third reference, merc fields, affix values'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T18:03:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - bot
  - probe
  - d2d-data
  - d2d-items
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 70000
card: "fid-probe-readers"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-probe-readers.md"
exclusive: []
contracts: []
result: "obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue. No work was done. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/adr/0023-fidelity-by-rule-differentials.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fidelity matrix rows: ST07 IT04 ME06. Method/kind: probe. Live game (host time): no (offline, then covered by the TASK-55 live run). Size: M. Fix: bot change (tooling in internal/fidprobe). Dependencies: TASK-55. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Third reference: saves.Decode of the .d2s fills the Sheet; scenario 1 replay shows file == game.exe == d2d...; Merc fields (class, level, life, resists, skills) readable on both sides; scenario 6 replay lists no...; Item affix values (IT04) read on both sides for scenario 10 fixture; UNREADABLE share below 5 % (probe... (and 1 more criteria below)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Third reference: saves.Decode of the .d2s fills the Sheet; scenario 1 replay shows file == game.exe == d2d for ST07 base stats (Str 10 Dex 25 Vit 10 Ene 35 for the Sorceress), tolerance from internal/fidprobe/rules.json (exact; life/mana/stamina relative 0.5 %), explained differences only via known.json (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #2 Merc fields (class, level, life, resists, skills) readable on both sides; scenario 6 replay lists no UNREADABLE merc group (ME06) (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #3 Item affix values (IT04) read on both sides for scenario 10 fixture; UNREADABLE share below 5 % (probe design section 6) (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #4 d2d leveler 'unreadable' path (d2d-wire.md, ST07) reads base stats through the d2d source; unit test on a recorded dump (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
<!-- AC:END -->
