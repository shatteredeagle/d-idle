---
id: TASK-76052
title: 'killwords: read the Duriel, Mephisto and Diablo kill words (quest.BossQuest)'
status: Done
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
partial_reason: "the three words are U: none was read against a character that killed the boss (a live or real-save check is the open item); the cap steps become earnable once ladderplaycap is on main"
result: "quest.BossQuest now names seven_tombs (Duriel), guardian (Mephisto) and terrors_end (Diablo); BossDead reads them like Andariel (Done or reward-pending, any difficulty 0 to 2), so the catalog validator and Gate.ExtraFeats accept them and the ledger starts keeping those feats. Tags: quest ids V (docs/progression/quests.md rows 14, 22, 27), the kill setting the word U (not read on a real kill, same live check as Baal and Andariel). Test-only fallout: the unknown-boss catalog test uses izual. No hash move (effcfg unchanged). Not verified live."
evidence: "go test -count=1 -p 1 ./internal/quest ./internal/automation ./internal/questboard ./cmd/d2bot ./internal/bot ok (TestBossKillWordsOfTheOtherActBosses)"
owns:
  - "internal/quest"
  - "internal/automation/merc_test.go"
  - "docs/automation-unlocks.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 04:13'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From ladderplaycap: steps for Duriel, Mephisto and Diablo cannot be earned until their kill words are read. Needs a real save or the d2s quest table to verify (U until then).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 BossQuest and BossDead know duriel, mephisto and diablo on Normal, Nightmare and Hell, each tagged V (read on a real save) or U
- [x] #2 the play-time cap steps for those bosses (ladderplaycap) become earnable; tests on synthetic saves
<!-- AC:END -->
