---
id: TASK-75158
title: >-
  bosstry: count a boss try only when the hero enters the boss area, not at
  chunk accept
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-19T21:26:00Z'
updated_date: '2026-12-20T03:38:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: high
ordinal: 69080000
card: "bosstry"
branch: agent/bosstry
lane: next
verified: U
owns:
  - "internal/questboard/auto.go"
  - "internal/questboard/auto_test.go"
  - "internal/questboard/auto_ready_test.go"
  - "internal/bot/actgate.go"
  - "internal/bot/questboard.go"
  - "internal/bot/questboard_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. A boss try counts toward AutoRetry.Max only once the hero is seen in the boss area (autoInput fills BossHere from rt.bossArea). A restart loses the pending try, so the cap can only be too permissive (boss_failed comes later); retries stay gated by the level/armour/merc rule. AC4 (seed 6186 replay) is lane-lab."
evidence: "go vet + go test -p 1 ./internal/questboard (TestBossTryCountsOnlyInBossArea, Paladin+Sorceress); cleanup 2026-12-20: kept Verify, AC4 open; no completed arm after the merge exists yet (RT6186-RT6188 are running) and the older night logs carry no explicit marker."
live_check: "Seed 6186 replay on a pin containing bosstry (merge 1069e6e966; the running arms RT6186-RT6188 on pin fb48b7cfa have it): the board does not log boss_failed before area 37 is entered; compare RG6186-style logs (3 tries noted without boss-area entry)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
lane-bot confirmed by reading (V): internal/questboard/auto.go noteTry runs at auto-start right after acceptLocked (only when AutoStart is ready) and again in the boss retry; nothing checks that the hero reached the boss area; retryWhy caps at AutoRetry.Max, so three chunk accepts with the hero parked too weak consume the cap (RG6186 and RJ6186: area 37 never seen, boss_failed after 3). Owns may widen to the Try store file if the schema needs a pending or confirmed mark (lane-bot widens its own card). The root of the cap problem; retrycaplab only overrides it in lab arms.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 name where a hero entering the chunk's boss area (area id from quest data) is observable to Exec (the area on autoInput or a run-state event) and show the RG6186 and RJ6186 log lines where 3 tries were noted with no boss-area entry
- [x] #2 a Try is recorded pending at accept or retry but counts toward AutoRetry.Max only after the hero enters the boss area (or the fight starts); a pending try that never entered is replaced by the next attempt, not added; the product default cap (3 real boss fights) is unchanged; retrycaplab's NoRetryCap stays the lab override; old Try records on disk still load and count as real
- [x] #3 tests on Paladin and Sorceress: 3 accepts with no boss-area entry leave the cap unspent; 3 entries spend it; the level, armour and merc change rule still gates each retry
- [ ] #4 seed 6186 replay (lane-lab): the board does not log boss_failed before area 37 is entered, or the card says not verified live
<!-- AC:END -->
