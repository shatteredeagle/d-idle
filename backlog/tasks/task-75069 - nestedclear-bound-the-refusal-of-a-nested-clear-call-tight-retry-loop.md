---
id: TASK-75069
title: 'nestedclear: bound the refusal of a nested clear call (tight retry loop)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T15:59:00Z'
updated_date: '2026-12-18T18:12:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 69020000
card: "nestedclear"
result: "Closed 2026-12-20 (cleanup TASK-75229): nested clear refusal bound: before the fix (pin d6f6c69da, arm GR2) the nested-fight-refused line came 435 times with gaps under 50 ms (min 0.5 ms); after it (arms GA6186 and GC6186) the minimum gap between refusals is 2.0 s and 2.2 s, no burst (V, scanned bot.log.zst). Original result: Merged, not verified live. The caller is bot.PackYield (internal/bot/yield.go), not failFight: at depth 2 Fighter.Clear(Yield) returned an empty success and PackYield re-called it up to StaleRounds times with no time passing. Clear with Yield now returns combat.ErrNestedRefused; PackYield ends the hand-over and holds 2 s before the next Clear. Owns widened to yield.go and nestguard_test.go on the coordinator's word (2026-12-18). Sorceress and Paladin tests in nestedclear_test.go."
evidence: "go vet ./internal/bot ./internal/combat; go test -count=1 -p 1 ./internal/bot ./internal/combat on the worker host at nice 19: ok (222 s, 7 s); tools/preflight-local.sh. Live check: no 'nested fight refused' burst (refused=1,2,3 within 4 ms) in a bot log.; cleanup 2026-12-20: arms GR2 (before) vs GA6186, GC6186 (after) in night-2026-12-18-L; earned, writes after start 0; merge 258f01e0d1 (agent/nestedclear)"
branch: agent/nestedclear
lane: next
verified: live
owns:
  - "internal/bot/failfight.go"
  - "internal/combat/fight.go"
  - "internal/bot/nestedclear_test.go"
  - "internal/bot/yield.go"
  - "internal/combat/nestguard_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot's read-only read of GQ1 (6172) and GQ4 (6175) bot.logs, 2026-12-18 (run dir night-2026-12-18-L). 'a nested fight was refused' log lines: 544 (GQ1) and 272 (GQ4); three hits within 4 ms at 09:41:40 (call=clear depth=2 refused=1,2,3, retreating=false): a caller re-enters clear in a loop with no backoff or yield: log spam and CPU. First step: find the caller (failFight, or clear from within a fight; softleave touches failfight.go and fight.go, merged first). Then make the refusal bounded: one refusal returns the sentinel and the caller does not re-call immediately. Widen owns to the caller's file if it lies elsewhere (say so in the result). Two-build test (Sorceress, Paladin). Result: merged, not verified live; earned-run check: nested-fight-refused count per run falls to a handful.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 caller found, refusal bounded, two-build test
<!-- AC:END -->
