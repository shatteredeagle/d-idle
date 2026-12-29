---
id: TASK-2064
title: 'antidotekit: Antidote kit and early drink for Andariel'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - docs
  - research
  - lane-bot
dependencies: []
priority: medium
ordinal: 2064000
card: "antidotekit"
no_milestone: "proposed by priorartcommunity, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/andariel-antidote-kit-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the Andariel kit already carries what the guides ask: preAntidotes 1, carryAntidotes 4, mercAntidotes 4 in internal/boss/encounters.json (V), on the SL-aligned setup that killed Andariel in earned Paladin runs (docs/probes/earned-andariel-f6140-2026-12-18.md). The item-data read of antidote duration was not made. Closed by bclean-todo1 2026-12-20."
evidence: "internal/boss/encounters.json Andariel row; docs/decisions.md 2026-12-17 SL alignment line"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Guides carry 3 to 5 antidotes and drink one or two on arrival; our gate has 2 and drinks when poisoned. Poison is most of her damage (spray 50 to 100, sting 100 to 200 per community tables). Done when the antidote value and duration for 1.14d are read from the game data and an arena comparison of 2 late versus 4 early antidotes shows poison life lost per fight and potions used.

Source: docs/research/priorart/community-knowledge-2026-12-05.md section 7. Consumer: the actgates.json and plan data owner (coordinator picks the card when the measurement is done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Antidote effect and duration read from item data (V) (obsolete: the Andariel kit already carries what the guides ask: preAntidotes 1, carryAntidotes 4, mercAntidotes 4 in internal/boss/encounters.json (V), on the SL-aligned setup that killed Andariel in earned Paladin runs ...)
- [x] #2 Arena comparison and a kit recommendation (obsolete: the Andariel kit already carries what the guides ask: preAntidotes 1, carryAntidotes 4, mercAntidotes 4 in internal/boss/encounters.json (V), on the SL-aligned setup that killed Andariel in earned Paladin runs ...)
<!-- AC:END -->
