---
id: TASK-76202
title: 'reflexdrink: reflex drink policy: no drinks spent when the potion cannot change the fight'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T23:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69538000
card: "reflexdrink"
serves: "player:the hero does not burn its potions on drinks that cannot save it"
branch: agent/reflexdrink
lane: next
ship: on
evidence: "log 'guard: reflex drank' counts per fight in a boss run; go test ./internal/bot -run Reflex"
verified: U
owns:
  - "internal/bot/safetylat.go"
  - "internal/bot/safetylat_test.go"
exclusive: []
contracts: []
result: "not started: card only, scoped by lane-bot; not verified live."
partial: true
partial_reason: "card only; code not started"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
G1 Barbarian seed 129494 (docs/barbswarm.md on agent/barbswarm, lane-hero): the purse stayed about 0 while Minor Healing cost 90k gold; the reflex drink path (Runner.reflexDrink, internal/bot/safetylat.go) sends a drink for every SafetyDrinkLife/Rejuv verdict. Scope: read the study and the run log for what the reflex path wasted (drinks at near-full life, drinks inside a swarm that out-damages the potion, drinks with no escape left), then set a policy (data, per class) that skips a drink that cannot change the outcome and escapes or retreats instead. The first AC is the evidence: the log lines and counts that show the waste, so the policy is fitted to data, not guessed. Two-build tested, config gates alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Evidence section in the card result: per fight counts of 'guard: reflex drank' lines with life percent and the outcome of the fight, from the G1 Barbarian log (seed 129494), plus one Paladin and one Necromancer run for comparison
- [ ] #2 reflexDrink consults a per-class policy value (data) and skips or converts the drink per the evidence; log line names why when it skips
- [ ] #3 Tested for Sorceress and Barbarian (or Paladin); go test -count=1 -short -p 1 ./internal/bot -run 'Reflex|SafetyLat'; preflight clean; result says merged, not verified live
<!-- AC:END -->
