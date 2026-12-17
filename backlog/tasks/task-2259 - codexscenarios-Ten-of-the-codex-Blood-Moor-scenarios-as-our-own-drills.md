---
id: TASK-2259
title: 'codexscenarios: Ten of the codex Blood Moor scenarios as our own drills'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T20:30:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - docs
  - research
  - lane-lab
dependencies: []
priority: medium
ordinal: 2259000
card: "codexscenarios"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
lane: later
verified: U
owns:
  - "docs/research/codexscenarios-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Codex check corpus (reading-round2 section 3): Fallen melee, Fallen hits player, belt potion at 10 life, champion Fallen pack with Fire Bolt, monster missiles, Quill Rat arrows, Andariel spray from 4 tiles, empty Blood Moor, poison cloud trap, Cold Plains waypoint pack. Done when: the measurement below is run and written up.

Rule: rebuild each scenario from the description with our own setup writes (ADR 0014 SETUP, declared) and record outputs; never read the codex files into our code or data.

No-regression check: Each scenario run twice with one seed gives identical output; the set runs under a minute each in the lab.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded
- [ ] #2 Result and a proposal for the plan data or profile, not made in this card
<!-- AC:END -->
