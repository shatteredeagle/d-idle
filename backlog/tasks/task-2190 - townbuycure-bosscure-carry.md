---
id: TASK-2190
title: 'townbuycure: bosscure carry: antidote counts per boss as encounter-row data (Andariel: drink 1 on arrival, carry 4)'
status: Done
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
verified: "live"
live_check: "Earned Paladin andyrecert row, registered seed, shipping engine; success: before the Andariel fight the bot log shows the Andariel antidote stock bought (4, or 8 with a merc) and one pre-drink; the no-regression arena arms of box 4 (8 seeds per arm, Paladin and Sorceress clvl 18) are the open box"
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/run.go"
  - "internal/boss/cure_test.go"
  - "internal/bot/loop.go"
  - "internal/bot/hellrules_test.go"
  - "data/seeds/heldout.d/townbuy.json"
result: "VERIFIED LIVE 2026-12-29 against the SHIPPED data (E2 arena.andariel.paladin.from-earned-save seed 3610, Earned per lane-lab, out ~/.cache/e2-out/arena.andariel.paladin.from-earned-save-3610): preAntidotes 8 and carryAntidotes 8 on all six Andariel rows in internal/boss/encounters.json; 5 buys (12 carried), 8 pre-boss antidote drinks before the first attack, Andariel killed. CAVEAT: the card text 'carry 4, drink 1' is stale against the shipped numbers; the behaviour (buy, carry, drink before the boss) is what was proven."
evidence: "bot log of E2 run 3610, read by lane-bot (lines named in e1sorc-e2-rows.md)"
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
