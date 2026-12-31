---
id: TASK-4
title: "gameexe-retire-soak: game.exe validation paths; becomes the Gate A card"
status: Done
assignee:
  - live-agent
created_date: '2026-11-04T00:00:00Z'
updated_date: '2026-11-04T00:00:00Z'
labels:
  - ops
  - chore
  - gate
milestone: m-25
dependencies: []
priority: low
ordinal: 4000
card: "gameexe-retire-soak"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/gameexe-retire.md"
exclusive: []
branch: "agent/gameexe-retire-soak"
agent: "gameexe-retire-soak"
result: "obsolete: ADR 0023 (2026-11-19) ends planning to play on game.exe; game.exe is the oracle only, so no retire soak is left to run. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark)."
live: ""
merge_hash: ""
overlap: ""
source: "openspec-final:openspec/changes/gameexe-retire-soak"
evidence: "docs/adr/0023-fidelity-by-rule-differentials.md; docs/decisions.md Current truth, Backends bullet"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Retirement of Game.exe and the validation of Game.exe-only paths (kill recovery, failsafe ladder, recycle, Wine/OOM) that d2d cannot test, deferred by the ADR 0009 addendum until original-game work resumes. G2 and the Fresha soak finish as the last baselines. Deferred: user: original-game work is much further down the line.

What changes:
- list the Game.exe-only criteria no d2d run covers
- regression soak on Game.exe when original-game work resumes

Next step: rewrite the text for ADR 0015 (acceptance, not retirement)

Gates (from the card):
- Game.exe G1/G2 criteria re-verified once work resumes

Source: git tag openspec-final, openspec/changes/gameexe-retire-soak/ (this task is the copy).

Done when: list the Game.exe-only criteria no d2d run covers; regression soak on Game.exe when original-game work resumes (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 1.1 list the Game.exe-only criteria no d2d run covers (obsolete: ADR 0023 (2026-11-19) ends planning to play on game.exe; game.exe is the oracle only, so no retire soak is left to run)
- [x] #2 1.2 regression soak on Game.exe when original-game work resumes (obsolete: ADR 0023 (2026-11-19) ends planning to play on game.exe; game.exe is the oracle only, so no retire soak is left to run)
<!-- AC:END -->
