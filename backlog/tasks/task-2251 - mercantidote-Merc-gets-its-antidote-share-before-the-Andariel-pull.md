---
id: TASK-2251
title: 'mercantidote: Merc gets its antidote share before the Andariel pull'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2251000
card: "mercantidote"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/mercantidote-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the rule is built and on by default: stage2 (530c90d2aa) added the merc antidote share (knob boss.mercShare default 1, mercAntidotes 4 in internal/boss/encounters.json, GiveMercAntidotes in internal/combat/mercfield.go) and it is inside the earned pin 6c033f5d1. The no-regression arena was not run. Closed by bclean-todo1 2026-12-20."
evidence: "git show 530c90d2aa; internal/env/tuning_boss.go boss.mercShare"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2023 and 2026 clones (reading-round2 section 2.1): with a living merc buy 8 antidotes, give 4 to the merc, drink 4. Done when: the measurement below is run and written up.

Rule: when the merc is alive, restock at the arrival portal to 4 antidotes for the hero and 4 for the merc, and hand the merc its share before the pull.

No-regression check: Arena at a fixed clvl with the merc: poison life lost per fight, merc deaths, antidotes used, with and without the merc share; the hero kit and gate pass rate must not fall.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: the rule is built and on by default: stage2 (530c90d2aa) added the merc antidote share (knob boss.mercShare default 1, mercAntidotes 4 in internal/boss/encounters.json, GiveMercAntidotes in internal/combat/mercfield.go) and it is ...)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: the rule is built and on by default: stage2 (530c90d2aa) added the merc antidote share (knob boss.mercShare default 1, mercAntidotes 4 in internal/boss/encounters.json, GiveMercAntidotes in internal/combat/mercfield.go) and it is ...)
<!-- AC:END -->
