---
id: TASK-76177
title: 'doortryctx: nav useDoorAt must not spend a door try when the caller ctx cut the walk, and must bound the door wait by ctx'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-30T02:23:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: low
ordinal: 69523000
card: "doortryctx"
serves: "bot-pilot"
no_milestone: "from earned E2 evidence 2026-12-29"
branch: agent/doortryctx
lane: next
verify: live
verified: offline
result: "Verified live (Earned, writes after start 0, pin 03e76d4367): E2 Paladin 3611 GREEN at 6.4 vmin, the gate door (80,135) has 2 'opening it' lines (L802, L820), 1 'gate door walk interrupted context deadline exceeded' (L809) and 1 'door used' (L824), so at most maxDoorTries opens; baseline 3610 opened it 4 times. useDoorAt refunds its door try when the caller ctx ended the attempt (also the extra try of openDoorAtGate/openContactDoor) and the door-open wait stops on ctx; table test with a cancelled ctx (Paladin, Sorceress); merged, not verified live (play-relevant: needs an earned E2 Paladin rerun showing the door opened at most maxDoorTries times)"
live_check: "lane-lab earned E2 Paladin rerun: the gate door (80,135) is opened at most maxDoorTries times in the log"
started: 2026-12-29
owns:
  - "internal/nav/gatedoor.go"
  - "internal/nav/gatedoor_test.go"
exclusive: []
contracts: []
evidence: "go test -count=1 -p 1 ./internal/nav on the lab: ok; go vet ./internal/nav clean; lab E2 Paladin run 3611 (~/.cache/e2-out/c-arena.andariel.paladin.from-earned-save-3611) bot.log L802-L824"
updated_date: '2026-12-30 02:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
E2 Paladin 3610: the gate door (80,135) was opened 4 times though maxDoorTries is 2 (internal/nav/gatedoor.go:19) because the boss runner's 1000 ms Attack slice cut the walk and each cut spent a try. Decision: coordinator accepted 2026-12-29 (TASK-76173 b). No change to the 1000 ms slice.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A ctx cut during the door walk or wait does not count as a door try (maxDoorTries 2); the door-open wait is bounded by ctx
- [x] #2 Test with a cancelled ctx; existing door tests stay green
- [x] #3 Live check: lane-lab earned E2 Paladin rerun: the gate door (80,135) is opened at most maxDoorTries times in the log (live check)
<!-- AC:END -->
