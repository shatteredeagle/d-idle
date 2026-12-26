---
id: TASK-75920
title: 'holdep: minute line counts hold refusals per episode (refusedHoldEp)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T17:53:00Z'
updated_date: '2026-12-26T18:00:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69414000
card: "holdep"
no_milestone: "small panel readability fix of the minute line"
branch: agent/holdep
lane: next
verified: U
result: 'merged, not verified live: minute line carries refusedHoldEp (hold runs); refusedHold stays ticks. Not build-specific.'
evidence: 'go test -p 1 -run Minute|Refus|Counter ./internal/bot ok (TestMinuteLineRefusals pins ticks vs episodes)'
owns:
  - "internal/bot/counters.go"
  - "internal/bot/minute_signals_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
RN1 panel: refusedHold 691k on the RS arms is hold TICKS (kitTrip runs every field tick), not events. Add refusedHoldEp (episodes). Done when the minute line carries it and a test pins ticks vs episodes.

Finding for card 75803 (baregold, lane-hero), RN1 night 2026-12-26: the three Barbarian town.classSupply=1 arms (RS 6809/6810/6814) show hold:needs_gold_farm 414k-586k and hold:needs_potions 193k-205k ticks vs ~500 on the controls. classSupply makes the kit want 4 healing potions (count trip, beltTrigger 0), so the kit is missing nearly every tick; the hero is poor (gold 76 at the end of 6809), so kitgate.go:202 holds the trip (gold below price), or no way home (kitgate.go:206). The hold has no pause and no failure; the hero fights on. Outcome vs RB: arrivals 4956/4497/5349 vs 6149/5706/5896, potions used 3651/3511/3971 vs 4356/5323/4819, clvl 19-20 both, deaths noise. The lever for E2 is the gold side (potionsFirstGold, noPotionHomePct), not the hold. Source: SXRS6809 bot log, final minute lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 refusedHoldEp on the minute line counts hold runs, refusedHold stays ticks; test with two needs
<!-- AC:END -->
