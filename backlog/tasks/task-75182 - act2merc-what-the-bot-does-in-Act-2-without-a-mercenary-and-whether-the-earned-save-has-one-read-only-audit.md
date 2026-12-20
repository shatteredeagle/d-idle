---
id: TASK-75182
title: 'act2merc: what the bot does in Act 2 without a mercenary, and whether the earned save has one (read-only audit)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T19:10:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69100000
card: "act2merc"
branch: agent/board-1220f
lane: next
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "docs/research/act2quests-merc-2026-12-20.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Paladin Act 2 (lane-lab 2026-12-20). Read the earned save's merc state (hired, alive, type) with the existing readers; what internal/task/act2.go merc_act2 and internal/bot/actgate.go (ActGate.Short) do with no merc; SoloLeveling's Holy Freeze merc is NOT hireable in Normal (Normal Act 2 rows are Prayer, Defiance, Blessed Aim: docs/act2.md section 8; our hire code defaults to Defiance); the Act 2 merc drill is RED for the Sorceress (act2-rerun 2026-12-14). Recommend a data/knob change for the bot lane, do not implement.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Merc state of pal-earned-act2-entry read and stated, tagged V (read) or U
- [ ] #2 No-merc behaviour of act2.go merc_act2 and actgate.go stated with file:line
- [ ] #3 SoloLeveling vs Normal hire table stated; recommendation written as a proposed change, not implemented
<!-- AC:END -->
