---
id: TASK-75702
title: 'sldecisions2: SoloLeveling alignment decisions 2026-12-23 (align, gear, respec, E items)'
status: Done
assignee:
  - user
created_date: '2026-12-23T16:46:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69342000
card: "sldecisions2"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slcards
lane: next
result: "Owner decisions 2026-12-23 (AskUserQuestion popups relayed by the coordinator) on the SoloLeveling alignment audit. (1) ALIGN: the remaining admission and road floors OFF by default and the level 11 Andariel gate (quests.andarielGateLevel) dropped. (2) GEAR: ADR 0004 lifted for BOT-decided gear only: gearScore on by default for the bot, the player lock (earned auto_equip unlock) stays for human players; add vendor gear shopping by tier. (3) RESPEC into the SoloLeveling Leveling build: one earned replication per class before turning it on; FLAT BOSS ARM experiment (staged retreat off) as paired arms on Amazon, Druid and Sorceress, default flips if kills >= the staged arm. (4) The 7 environment items ALIGN; the 4 SoloLeveling-bug items (audit O1 to O4) KEEP ours as recorded exceptions; rule: only patch drift is an accepted disagreement, everything else aligns unless the owner accepted an exception."
evidence: "owner answers relayed by the coordinator 2026-12-23; docs/decisions.md index line; cards sl* cut from the audit"
allow-adr: true
verified: offline
owns:
  - "backlog/tasks/"
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions (popups, relayed by the coordinator) on docs/research/sololeveling-alignment-audit-2026-12-23.md. Coordinator-owned decision card, no code. Cards cut from it carry the sl prefix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner answers written in result: and docs/decisions.md has the one 2026-12-23 line
<!-- AC:END -->
