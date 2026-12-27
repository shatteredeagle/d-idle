---
id: TASK-75605
title: 'slrunewords: bot makes SoloLeveling Normal runewords (M22)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-23T16:32:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69326000
card: "slrunewords"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slrunewords
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
partial: true
partial_reason: "card only, nothing built yet"
result: "not started: card only"
verified: U
owns:
  - "internal/advisor/advisor.go"
  - "internal/town/runewords.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 2. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.2 G8, M22.
Align under owner decision 2026-12-23 item 2 (bot-decided gear): the bot makes Stealth and Ancient's Pledge when it owns the runes and a base (`Runewords.makeRunewords`, Normal stop rule Tal + Eth or Stealth, Globals.js:849). The player lock stays for human players. Advisor only today.
Done when: make path plus test on two bases.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Bot makes Stealth and Ancient's Pledge from owned runes and base, test
- [ ] #2 Human-player lock unchanged
<!-- AC:END -->
