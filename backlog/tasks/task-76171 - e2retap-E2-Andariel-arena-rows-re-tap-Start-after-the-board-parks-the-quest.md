---
id: TASK-76171
title: 'e2retap: E2 Andariel arena rows re-tap Start after the board parks the quest'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T02:10:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 69523000
card: "e2retap"
serves: "evidence"
no_milestone: "harness fix for earned E2 evidence"
branch: agent/e2retap
lane: next
verify: live
verified: offline
result: "arena.andariel.sorceress and .paladin from-earned-save carry tap_retry_min 15 (the tapper presses Try again on a parked Andariel chunk, at most 8 times); merged, not verified live: lane-lab must rerun and show a retry tap in taps.log. The E2 Sorceress 3600 RED is harness-limited (one tap start, quest parked at vmin 220 and closed)."
live_check: "lane-lab reruns arena.andariel.sorceress.from-earned-save: a 'Try again' tap appears in taps.log after the park"
started: 2026-12-29
owns:
  - "tools/provingground/scenarios/earnedsave.json"
exclusive: []
contracts: []
evidence: "lab job lg-01MB2BE91J7MVH59TZXR3QSAYT: go test -p 1 ./internal/scenario ok, d2scenario setup-golden ok; preflight below"
updated_date: '2026-12-30 02:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Sorceress 3600 (pin 5abf9befd2) was parked 'died 2 times on this part' at vmin 220 and closed; taps.log shows one tap start, so the harness never re-tapped and the run was RED by harness limit, not a bot verdict. tap_retry_min makes the tapper press retry on the parked chunk after N virtual minutes (internal/scenario/scenario.go:355).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 arena.andariel.sorceress and .paladin from-earned-save carry tap_retry_min so a parked Andariel chunk is retried after a level-up window
- [x] #2 Scenario tests and setup golden green; preflight clean
- [ ] #3 Live check: lane-lab reruns arena.andariel.sorceress.from-earned-save: a 'Try again' tap appears in taps.log after the park (live check)
<!-- AC:END -->
