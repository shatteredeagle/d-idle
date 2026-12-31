---
id: TASK-76223
title: 'lanedec-barbalign: Act 1 merc revive spend capped; Barbarian SoloLeveling alignment cards (second weapon first)'
status: Done
assignee:
  - user
created_date: '2026-12-31T14:30:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-16
dependencies: []
priority: high
ordinal: 69546000
card: "barbalign"
serves: "bot-pilot"
branch: agent/board-1231b
lane: next
verified: offline
result: "Owner decisions 2026-12-31 (popup): (a) Act 1 merc revive spend is CAPPED: keep the free Rogue, revive only when the gold left after the revive still covers the potion and TP kit; (b) file the SoloLeveling alignment cards for the Barbarian divergences in ~/.cache/tick/barb-sl-vs-ours-2026-12-31.md (owner said ok); the second weapon / Double Swing card goes FIRST (owner: likely the whole reason Barbarian G1 stayed red); then potion tier, stat order after clvl 13, mana column."
evidence: "owner popup answers in the coordinator chat 2026-12-31; no code, no ADR"
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Barbarian G1 FAIL twice (exp-g1-bar-andgate-6ce4538170: 1 kill, 3 misses at the 4000 vmin cap, never left reach_level, gold 0-300 all run, revives a quarter to a third of spend). Done when: the answers are in result:. Coordinator-owned decision card, no code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date
<!-- AC:END -->
