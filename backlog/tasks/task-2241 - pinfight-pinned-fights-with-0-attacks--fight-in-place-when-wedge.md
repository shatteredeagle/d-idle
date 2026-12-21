---
id: TASK-2241
title: 'pinfight: pinned fights with 0 attacks: fight in place when wedged'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
updated_date: '2026-12-17 03:16'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 802241
card: "pinfight"
no_milestone: "from the trace detector findings (docs/probes/trace-detectors-2026-12-05.md); the coordinator picks the milestone"
branch: agent/pinfight
lane: next
verified: U
partial: true
partial_reason: "AC2 needs a lab replay of a run with the pinned detector (d2why -detect)"
result: "merged, not verified live. pinFight helper (pinfight.go) is wired into the fight loop in fight.go by card pinwire (commit dbffdc9a0); unit tests incl. TestPinFightWiredIntoClear on Sorceress and Paladin pass offline. AC2 (d2why -detect pinned count on a replayed run) not run: needs a lab replay. Cleanup 2026-12-20: stays Verify, with a finding: pinned time is still large on earned logs."
evidence: "go vet ./internal/combat; go test -count=1 -p 1 -run PinFight ./internal/combat ok on origin/main 9f3ed6eb6"
live_check: "d2why -detect over the bot log of an earned Paladin run on a build with pinFight; success: pinned episodes and seconds fall against the same detector on the logs of 2026-12-16 (265 episodes, 13586 s of 21553 s)"
lane_note: "needs-triage finding: d2why -detect on earned runs 6108 (2026-12-16) and 6102 (run1) reports 265 pinned episodes (13586 s without a swing in a 21553 s log) and 123 episodes (1998 s of 6711 s); the pin fix is wired but the pinned count did not fall to the card's target"
owns:
  - "internal/combat/pinfight.go"
  - "internal/combat/pinfight_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: 49 fight records with 0 attacks and hostiles near, 6377 s in all, in 26 Sorceress runs (detector pinned); the walk step away does not move the hero. Done when: a hero with 0 attacks for 5 s and hostiles adjacent attacks in place at once (card 2046 progresswatch carries the ladder; this card is the fight side).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test: wedged by eight monsters swings within 5 s
- [ ] #2 d2why -detect pinned count falls on a replayed run
<!-- AC:END -->
