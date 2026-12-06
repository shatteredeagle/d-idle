---
id: TASK-2473
title: 'amazonfull: Amazon gear tiers, seeds, Andariel arena cells'
status: Done
assignee:
  - live-agent
created_date: '2026-12-06T13:05:00Z'
updated_date: '2026-12-06T14:32:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: high
ordinal: 2452000
card: "amazonfull"
no_milestone: "owner decision 2026-12-05: Amazon follows the Barbarian"
branch: agent/amazon
lane: next
verified: U
controls: "1 claim: Andariel kills of 8 per cell at clvl 18 and 22 (direction only, CHEATED setup). 2 event: boss_killed by the runner. 3 hero: fresh clone per seed, dressed T18 or T22 (data/gearTiers/amazon.json, SETUP-EQUIPPED), merc on, retreat on, from town, belt hp1 hp1 mp1 mp1. 4 gear: fixed kit, bow plus quiver, declared as setup. 5 seeds: 8100-8107, 8110-8117, 8120-8127, registered before any run in data/seeds/heldout.d/amazon.json. 6 code: this branch tip f84a9feec, same for all cells. 7 clock: 45 virtual minutes, lockstep. 8 judge: runner. 9 can fail: RED seen in every cell, A/A at 18 gave 0 of 8 against 2 of 8. 10 rule: owner brief 2026-12-06 (Amazon after the Barbarian), writes after start 0 from the ledgers."
evidence: "docs/probes/amazon-andariel-2026-12-06.md; jobs 20261206-081051-13b161-a38ddc, 20261206-085005-1a38a5-028029, 20261206-083203-18c7e8-3e1579 on the M4 lab"
result: "Amazon gear tiers T14/T18/T22 (data/gearTiers/amazon.json) with a two-class test, and the arena seeding takes the other hand off for a two-hander (bow). Andariel from town on the M4 lab, 8 registered seeds per cell, runner-judged, writes after start 0 on all 24 runs: clvl 18 2 of 8, clvl 22 3 of 8, A/A at 18 0 of 8 (noise). No gate row written (proposal in the probe doc). CHEATED setup, mechanics only; verified live on the lab."
owns:
  - "data/gearTiers/amazon.json"
  - "internal/scenario/geartier_amazon_test.go"
  - "data/seeds/heldout.d/amazon.json"
  - "docs/probes/amazon-andariel-2026-12-06.md"
  - "cmd/d2scenario/seed.go"
  - "cmd/d2scenario/seed_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Amazon is the next class after the Barbarian. Done when: one default Normal bow build is audited, fixed kit tiers exist as data, and the Andariel kill rate is measured; a gate row is proposed, not written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Amazon gear tiers (data) with a two-class test
- [x] #2 Andariel from town measured at clvl 18 and 22, 8 registered seeds per cell, A/A control, writes after start 0
<!-- AC:END -->
