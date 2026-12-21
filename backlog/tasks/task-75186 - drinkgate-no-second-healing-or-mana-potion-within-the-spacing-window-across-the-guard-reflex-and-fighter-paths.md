---
id: TASK-75186
title: >-
  drinkgate: no second healing or mana potion within the spacing window across
  the guard reflex and fighter paths
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-20T21:09:00Z'
updated_date: '2026-12-20T22:26:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69102000
card: "drinkgate"
branch: agent/drinkgate
lane: next
ship: on
evidence: "go test -count=1 -p 1 -run DrinkGate ./internal/combat (failed before the fix, 3 drinks inside the gap, passes after); go vet and go test ./internal/combat ./internal/bot; cleanup 2026-12-20: kept Verify, only the running arms RT6186-RT6188 contain the code."
verified: U
result: "merged, not verified live. Cause (a): drinkMode, the one drink path of the guard reflex and the fighter, had no spacing; combat.potionGapMs was read only by safety() and drinkIfDue, and life under potionEmergencyPct lifted the same-tier wait with no gap, so a second key press followed 76-110 ms after the first (mana had no gate at all). (c) ruled out in the sim (the effect is set; at 45% the second drink was already blocked); (b) not shown offline, AC 5 belt count delta will tell. Fix: Fighter.drinkTooSoon in drinkMode, gap per kind (rejuv: rejuvGapMs), no new knob; the 139 in-window drinks at life >= 30% are not fully explained by it (U)"
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/potioneffect.go"
  - "internal/bot/safetylat.go"
  - "internal/combat/drinkgate_test.go"
exclusive: []
contracts: []
live_check: "RT6186-RT6188 (running): pairs of \"combat potion\" of the same kind less than 0.5 s apart = 0. Baseline on pins without the gate: 519 to 1064 such pairs per arm (RK6172C 867, RK6186 1027, RN6180 615)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner hypothesis 2026-12-20 ('we are probably drinking multiple potions with no benefit'), measured by lane-bot on RN6180 (19 Andariel attempts, 'combat potion' lines, fighter.go:503; life/mana fields are absolute points): 100 of 241 healing drinks (41%) come within 0.5 s of the previous healing drink (pairs 76-110 ms apart), 97 more fall 0.5-7.7 s after the previous one, inside the heal-over-time window (Minor Healing = 30 life over 7.7 s, docs/potions.md); 139 of those 197 happened at life >= 30% where our own rule (potioneffect.go, fighter.go:481 'one is still working, waiting' unless life < combat.potionEmergencyPct 30) says do not drink. Mana: 78 of 99 drinks at mana >= 35%, 19 doubles within 0.5 s. Code: fighter.go:677 drinkIfDue checks combat.potionGapMs 1000 but the 0.1 s doubles beat it; the guard goroutine path loop.go:1277-1281 reflexDrink (safetylat.go:101) -> Fighter.ReflexDrink -> drinkBelt -> drinkMode applies the 'still working' gate only at fighter.go:481-487. Cause is U between: (a) two callers both reading life before either drink landed, (b) a same-column key press when the column holds one potion (second press is a no-op but logged: then the log overstates real consumption: check belt count delta), (c) the effect Rate/End missing for the first drink. SoloLeveling drink loop is in kolbot core (ToolsThread.js, not vendored): U, verify before citing. Reuse knobs combat.potionGapMs and combat.potionEmergencyPct for BOTH paths; no new knob unless the worker shows one is needed. Source: lane-bot analysis 2026-12-20.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unit: the guard reflex drink and the fighter drink called back-to-back at the same life drink ONCE (fails today if the doubles are two callers)
- [x] #2 Unit: a healing drink while a same-tier effect runs and life >= potionEmergencyPct sends no key press (Sorceress and Paladin; class factor differs); mana: same spacing
- [x] #3 The card result states which of (a)/(b)/(c) caused the doubles, with the test that proves it
- [x] #4 go vet + go test -p 1 for internal/combat and internal/bot; GOOS=windows vet line from AGENTS.md; tools/preflight-local.sh clean
- [ ] #5 LIVE (lane-lab, seeds 6186+): 'combat potion' pairs under 0.5 s = 0; potions drunk per Andariel attempt and attempts to first kill vs baseline RN6180 (12.7 heal / 5.2 mana per attempt, 19 attempts); belt count delta matches the log
<!-- AC:END -->
