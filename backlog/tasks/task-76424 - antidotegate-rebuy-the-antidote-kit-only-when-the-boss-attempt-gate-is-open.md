---
id: TASK-76424
title: 'antidotegate: rebuy the antidote kit only when the boss attempt gate is open'
status: Verify
assignee:
  - credit-runner
created_date: '2027-01-02T17:06:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69612000
card: "antidotegate"
serves: "player:hero stops buying antidotes for a fight it is not attempting"
no_milestone: "knob-freeze deletion card, same as the andarielloop and mercdel cards"
branch: agent/antidotegate
lane: next
verified: U
result: "merged, not verified live; prequeue --prove: proof: fail-before/pass-after. Rebuy rule: internal/bot/loop.go antidotesWanted (bot lane, not internal/town) bought the Andariel kit on every Normal visit from clvl kit-2 until her kill. Now it returns 0 while bossAttemptClosed: the act gate is short of anything but the antidotes and the potion hold (noteKitGate in actgate.go, kept on boardRT), or the Andariel chunk is parked (journal runs). An attempt's own gate chores still buy the kit (task.go AntidotesFor path unchanged). Before/after: log replay (not live, U: uses the logged act gate unmet lines, ignores parks) of seed 129566: 607 antidotes bought, 142 (5112 gold) while the gate was closed, now 0 of those; unit test for Sorceress and Paladin. Knobs 0 added, 0 removed; paths 1 before, 1 after (the unconditional rule gained a condition, no parallel path); lines +51 code, +59 test. Build-specific: none (gate rows are plandata per archetype)."
evidence: "gofmt; go vet + go test -p 1 ./internal/bot; GOOS=windows go vet ./internal/bot; log replay seed 129566"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/actgate.go"
  - "internal/bot/questboard.go"
  - "internal/bot/antidotegate_test.go"
exclusive: []
contracts: []
updated_date: '2027-01-02 18:00'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 antidotesWanted buys the Andariel kit only while the act gate is open but for the antidotes and the chunk is not parked; two-class test
- [x] #2 vet, tests, prequeue green
<!-- AC:END -->
