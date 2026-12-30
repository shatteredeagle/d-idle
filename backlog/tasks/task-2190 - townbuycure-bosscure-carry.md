---
id: TASK-2190
title: 'townbuycure: bosscure carry: antidote counts per boss as encounter-row data (Andariel: drink 1 on arrival, carry 4)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T22:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 2190000
card: "townbuycure"
no_milestone: "owner priority 2026-12-05: implement the research strategies"
branch: agent/townbuy
lane: now
verified: U
partial: true
partial_reason: "no-regression arena rows not run: the worker hosts refused (busy); seeds registered, commands in the branch handoff"
live_check: "Earned Paladin andyrecert row, registered seed, shipping engine; success: before the Andariel fight the bot log shows the Andariel antidote stock bought (4, or 8 with a merc) and one pre-drink; the no-regression arena arms of box 4 (8 seeds per arm, Paladin and Sorceress clvl 18) are the open box"
board_note: "2026-12-29 E2 run 3610 (Earned): matches the SHIPPED data (preAntidotes 8, carryAntidotes 8 on six Andariel rows): 5 buys, 8 pre-boss drinks, Andariel killed. Card text 'carry 4, drink 1' is stale. Box #4 (no-regression arena rows, 8 seeds per arm) not run, so the card stays Verify."
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/cure_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/hellrules_test.go"
  - "data/seeds/heldout.d/townbuy.json"
result: "Ships ON. Row data: Andariel rows (all four) preAntidotes 1 (same single drink as before, V by reading the runner) and carryAntidotes 4 (was 2). CureFor, runner and bot.antidotesWanted read it; unit tests pass offline (boss, bot). Duriel and Mephisto stubs stay off. Not verified live: see the no-regression line in the branch report. Cleanup 2026-12-20: stays Verify; the antidote purchase is not yet read from an earned log (grep antidote found only merc belt lines)."
evidence: "merged to main, merge commit f32428f0c (board-close sweep 2026-12-17: status from the card and git, no new run)"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: community guides carry 3 to 5 antidotes and drink one on arrival (community-knowledge-2026-12-05 A28); the bot carried 2. Done when: encounter rows hold preAntidotes and carryAntidotes, the runner and the shop read them, tests cover three classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Encounter rows carry preAntidotes and carryAntidotes, CureFor reads them for any enabled row (three classes tested)
- [x] #2 Runner drink count: knob boss.preAntidotes wins, else the row, else one
- [x] #3 Shop buys the row's carry count (4 for Andariel) in Normal before her kill; the gate minimum stays 2
- [ ] #4 No-regression arena rows (Paladin and Sorceress clvl 18, 8 seeds per arm) before and after
<!-- AC:END -->
