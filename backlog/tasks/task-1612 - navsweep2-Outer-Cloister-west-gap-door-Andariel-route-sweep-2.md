---
id: TASK-1612
title: 'navsweep2: Outer Cloister west gap door, Andariel route sweep 2'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T05:52:00Z'
updated_date: '2026-12-04T08:13:00Z'
labels:
  - bot
  - bot-fix
milestone: m-16
dependencies: []
priority: high
ordinal: 730000
card: "navsweep2"
branch: agent/navsweep2
lane: next
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/exit.go"
  - "internal/nav/navdump.go"
  - "internal/nav/seed207_test.go"
  - "internal/d2dworld/world.go"
  - "internal/d2dworld/testdata/seed207/"
  - "internal/d2dworld/testdata/seed242/"
  - "docs/probes/nav-sweep-2-2026-12-04.md"
exclusive: []
contracts: []
result: "The Outer Cloister west gap to the Barracks is a closed Door object on the proven contact (d2d objpresets class 23 at x 0.1 y 28.1; its room builds when the hero arrives and its collision closes the two edge columns, d2d's own grid agrees with the bot's). contactDoor/openContactDoor (internal/nav/gatedoor.go, called from ExitTo) uses the door beside a closed contact; no class or seed in the code, tests replay the recorded map (seed207_test.go). Verified live on the lab d2d (exploratory, SETUP-EQUIPPED Paladin, writes after start 0): seed 207 now enters the Barracks and kills Andariel; 36 seeds (204 207 216 223 224 228 230-259): 6 min pass reached 34 and killed 33, with 10 min 36 of 36 killed; the rule fired on 13 seeds and no exit 28 from 27 occurred 0 times (91 to 122 times on three seeds that parked before; baseline of the old bot on 12 seeds: reached 9, after 11). Remaining: Cathedral back to Inner Cloister (no exit 32 from 33, recovers), Jail 3 stairs behind a door that stays blocked (seed 242), seed 223 class not reproduced. Tests: go test -p 1 ./internal/nav ./internal/d2dworld ./internal/questboard ./internal/gclock."
evidence: "docs/probes/nav-sweep-2-2026-12-04.md; tests TestSeed207ContactDoor, TestSeed207OpenContact, TestSeed207OldRuleWitness; fixtures internal/d2dworld/testdata/seed207/nav-27-to28-raw-d2d.json.gz, seed242/nav-31-to32.json.gz"
verified: "2026-12-04 live on the lab d2d, exploratory SETUP-EQUIPPED, writes after start 0 (docs/probes/nav-sweep-2-2026-12-04.md)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the Outer Cloister west gap to the Barracks stopped 4 of 29 sweep seeds (nav-sweep-2026-12-03 class 3). Done when: cause recorded from the raw d2d replies, fixed at the root with a replay test, sweep finished, remaining classes listed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The raw d2d replies at the Outer Cloister west gap are recorded and the cause named
- [x] #2 A replay test fails without the fix and passes with it; no seed literal in the fix
- [x] #3 Seeds 204, 207, 216, 224 re-run live after the fix
- [x] #4 Sweep finished for 228, 230-259 with the first failing step per seed
- [x] #5 Class 2 (walking out did not change the level at the Inner Cloister, seed 223) checked
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: go test -p 1 ./internal/nav ./internal/d2dworld ./internal/questboard ./internal/gclock
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
