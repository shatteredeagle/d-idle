---
id: TASK-2258
title: 'palfirezeal: Paladin Holy Fire and Zeal route to the pull level'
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
ordinal: 2258000
card: "palfirezeal"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/palfirezeal-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: the Paladin point order and stats now follow SoloLeveling by owner order (docs/decisions.md 2026-12-17 line) and that setup killed Andariel in earned runs (docs/probes/earned-andariel-f6140-2026-12-18.md); a diff against the Koolo 2023 order would only propose deviations. Closed by bclean-todo1 2026-12-20."
evidence: "docs/decisions.md 2026-12-17 SL alignment line; docs/probes/earned-andariel-f6140-2026-12-18.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2023 `paladin_leveling.go`: Might, Sacrifice, Resist Fire 3, Holy Fire 6, Zeal, then Holy Fire; Dexterity target 25 and Vitality 150 under clvl 21; respec at 21. Done when: the measurement below is run and written up.

Rule: diff our Paladin point order and stat targets against it for clvl 1 to 21 and list the differences with the reason for each.

No-regression check: A table diff, then an arena run at clvl 13 and 15 for both orders; our current gate pass rate must not fall.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: the Paladin point order and stats now follow SoloLeveling by owner order (docs/decisions.md 2026-12-17 line) and that setup killed Andariel in earned runs (docs/probes/earned-andariel-f6140-2026-12-18.md); a diff against the ...)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: the Paladin point order and stats now follow SoloLeveling by owner order (docs/decisions.md 2026-12-17 line) and that setup killed Andariel in earned runs (docs/probes/earned-andariel-f6140-2026-12-18.md); a diff against the ...)
<!-- AC:END -->
