---
id: TASK-98
title: 'fid-adapter-rows: model-check: adapter and policy rows'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T18:04:00Z'
labels:
  - bot
  - model-check
  - d2d-time
  - d2d-town
  - d2d-ui
  - fidelity
  - parked
milestone: m-2
dependencies: []
priority: low
ordinal: 96000
card: "fid-adapter-rows"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/fid/fid-adapter-rows.md"
exclusive: []
contracts: []
result: "obsolete: the card itself says it holds no fidelity question (re-open only if an adapter changes); under ADR 0023 a changed adapter is checked by its own card. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "card text AC2; docs/adr/0023-fidelity-by-rule-differentials.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Fidelity matrix rows: SK14 IT06 VN08 VN09 ME06 EN01. Method/kind: model-check. Live game (host time): no. Size: S. Fix: none; adapter or bot policy, not a fidelity question. Dependencies: none. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Per row, re-read the matrix note against the code once (hotkey bind, pickit policy, vendor tab compaction,...; Re-open only if an adapter changes (parked: no fidelity question) (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per row, re-read the matrix note against the code once (hotkey bind, pickit policy, vendor tab compaction, no gamble code, hire/claim reader, env clock) and confirm it still holds (obsolete: the card itself says it holds no fidelity question (re-open only if an adapter changes); under ADR 0023 a changed adapter is checked by its own card)
- [x] #2 Re-open only if an adapter changes (parked: no fidelity question) (obsolete: the card itself says it holds no fidelity question (re-open only if an adapter changes); under ADR 0023 a changed adapter is checked by its own card)
<!-- AC:END -->
