---
id: TASK-2256
title: 'mercwhen: Hire the merc when Blood Raven is done or at clvl 8'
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
ordinal: 2256000
card: "mercwhen"
no_milestone: "proposed by priorartround2, coordinator picks the milestone"
verified: U
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/research/mercwhen-2026-12.md"
exclusive: []
contracts: []
result: "obsolete: decided by the owner: the free Rogue is claimed automatically at the Blood Raven reward and paid hire stays player-managed (ADR 0039, docs/decisions.md 2026-12-14 line, merc.auto 0); there is no bot hire trigger left to tune. Closed by bclean-todo1 2026-12-20."
evidence: "docs/decisions.md 2026-12-14 ADR 0039 line"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo 2026 `leveling_sequence.go`: merc on once the Blood Raven quest is done or clvl is 8 or more. Done when: the measurement below is run and written up.

Rule: compare our hire trigger to that one; adopt the earlier of the two if gold allows without starving potions.

No-regression check: Pace table clvl 8 to 15: game minutes, deaths and gold per hour with the early hire; no worse than today.

Source: docs/research/priorart/reading-round2-2026-12-05.md. Consumer: the plan data and combat profile owner (coordinator picks the card when the result is in).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The rule is tried in the lab or arena with the no-regression check, writes after start 0, kit recorded (obsolete: decided by the owner: the free Rogue is claimed automatically at the Blood Raven reward and paid hire stays player-managed (ADR 0039, docs/decisions.md 2026-12-14 line, merc.auto 0); there is no bot hire trigger left to tune)
- [x] #2 Result and a proposal for the plan data or profile, not made in this card (obsolete: decided by the owner: the free Rogue is claimed automatically at the Blood Raven reward and paid hire stays player-managed (ADR 0039, docs/decisions.md 2026-12-14 line, merc.auto 0); there is no bot hire trigger left to tune)
<!-- AC:END -->
