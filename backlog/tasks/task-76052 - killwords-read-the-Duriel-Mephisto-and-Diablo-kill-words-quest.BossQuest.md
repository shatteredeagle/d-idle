---
id: TASK-76052
title: 'killwords: read the Duriel, Mephisto and Diablo kill words (quest.BossQuest)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T03:19:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69464000
card: "killwords"
serves: "player:unlock ladder"
branch: agent/killwords
lane: next
verified: U
partial: true
partial_reason: "card only: not started, filed in order"
result: "card only, nothing built; not verified live"
evidence: "coordinator brief 2026-12-27, owner pricing (pricerule #4545), ADR 0046"
owns:
  - "internal/quest"
  - "docs/quest-words.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From ladderplaycap: steps for Duriel, Mephisto and Diablo cannot be earned until their kill words are read. Needs a real save or the d2s quest table to verify (U until then).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 BossQuest and BossDead know duriel, mephisto and diablo on Normal, Nightmare and Hell, each tagged V (read on a real save) or U
- [ ] #2 the play-time cap steps for those bosses (ladderplaycap) become earnable; tests on synthetic saves
<!-- AC:END -->
