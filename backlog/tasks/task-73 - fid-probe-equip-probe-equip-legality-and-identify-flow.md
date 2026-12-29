---
id: TASK-73
title: 'fid-probe-equip: probe: equip legality and identify flow'
status: Done
assignee:
  - live-agent
created_date: '2026-11-07T18:03:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - d2d
  - probe
  - d2d-items
  - d2d-ui
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 71000
card: "fid-probe-equip"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-probe-equip.md"
exclusive: []
contracts: []
result: "obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue. The identify flow is answered by docs/probes/fid/fid-identify.md (V read); the equip-requirement check (IT03) is not answered and the decomp lane may take it as a pack if a bot defect points there. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/probes/fid/fid-identify.md; docs/adr/0023-fidelity-by-rule-differentials.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fidelity matrix rows: IT03 IT07. Method/kind: probe. Live game (host time): yes (hidden game.exe instance plus a d2d slot, host time about 1 h). Size: M. Fix: upstream PR if d2d skips requirement checks (world.hpp:808, fight.hpp:819); else none; needs the proof standard docs (differential vs original code) before any upstream PR. Dependencies: TASK-55 (scenarios 3, 4). Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Scenario 4 save: equip an item above Str/Dex/level requirement on both sides; expected both refuse (code,...; Hand/slot rules: two-hand with shield, swap weapon set; expected equal accept/refuse on both sides; Identify: unid item in pack, ID scroll or tome use; expected same item state and same scroll count after... (and 1 more criteria below)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Scenario 4 save: equip an item above Str/Dex/level requirement on both sides; expected both refuse (code, slot, result); tolerance from internal/fidprobe/rules.json (exact; life/mana/stamina relative 0.5 %), explained differences only via known.json (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #2 Hand/slot rules: two-hand with shield, swap weapon set; expected equal accept/refuse on both sides (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #3 Identify: unid item in pack, ID scroll or tome use; expected same item state and same scroll count after (IT07), Cain not used (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
- [x] #4 Each MISMATCH is written to docs/probes/fid/fid-probe-equip.md with the d2d source line; an upstream PR draft only with the differential proof (obsolete: the live same-save game.exe versus d2d probe method is retired by ADR 0023 (per-rule differentials; game.exe is the oracle, not a lane), and per-rule work is the decomp lane's own queue)
<!-- AC:END -->
