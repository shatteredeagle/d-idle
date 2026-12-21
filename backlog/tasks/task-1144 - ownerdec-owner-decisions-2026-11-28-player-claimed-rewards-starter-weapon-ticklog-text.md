---
id: TASK-1144
title: 'ownerdec: owner decisions 2026-11-28 (player-claimed rewards, starter weapon, ticklog text)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T13:53:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 542000
card: "ownerdec"
result: "NOT verified live (offline tests only); see docs/gear-policy.md and docs/questboard.md Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: live Questy passes Akara with the Cain reward pending and does not claim it (not run)."
owns:
  - "internal/bot/"
  - "internal/town/"
  - "cmd/d2bot/"
  - "internal/questspec/"
  - "data/questspec/"
  - "data/darklaunch/bot.tickLogSec.json"
  - "tools/provingground/scenarios/amazon-assassin.json"
  - "tools/provingground/golden/"
  - "docs/gear-policy.md"
  - "docs/questboard.md"
exclusive: []
contracts: []
partial: true
partial_reason: "merged on origin/main (6bffd8966 Merge agent/ownerdec: ownerdec: quest reward claim); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #4 live: Questy passes Akara with the Cain reward pending and does not cl"
merge_hash: "6bffd8966"
lane: "later"
live_check: "sandbox, live Questy: passes Akara with the Cain reward pending; success: no reward claim talk logged ('npc: talk Akara pick reward' absent for that reward), town services still run."
lane_note: "kept in Verify: live check still wanted: the quest-reward hold stays current truth (2026-12-07: a pending reward never blocks town service, the reward stays the player's to claim)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 claim row key: the bot never talks to or shops at the NPC of a player-claimed reward; the status says so
- [x] #2 starter weapon stays bot-managed under gear.decisions=player; amazon.level-1-30 drops resource.gearDecisions
- [x] #3 ticklog criteria text edited, row stays default-on
- [ ] #4 live: Questy passes Akara with the Cain reward pending and does not claim it (not run)
<!-- AC:END -->
