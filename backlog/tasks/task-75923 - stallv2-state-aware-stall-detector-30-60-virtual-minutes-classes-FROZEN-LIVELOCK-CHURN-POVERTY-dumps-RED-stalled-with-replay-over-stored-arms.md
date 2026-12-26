---
id: TASK-75923
title: >-
  stallv2: state-aware stall detector (30-60 virtual minutes, classes
  FROZEN/LIVELOCK/CHURN/POVERTY, dumps, RED-stalled) with replay over stored
  arms
status: Done
assignee:
  - credit-runner
created_date: '2026-12-26T18:42:00Z'
updated_date: '2026-12-26T20:28:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69415000
card: "stallv2"
no_milestone: "owner 2026-12-26: stallstop v2"
branch: agent/stallv2
lane: next
verified: U
owns:
  - "tools/provingground/stallreplay.py"
  - "tools/provingground/stallreplay_test.py"
  - "cmd/d2scenario/stall.go"
  - "cmd/d2scenario/stall_test.go"
  - "internal/scenario/scenario.go"
  - "tools/provingground/andyrecert.sh"
exclusive: []
contracts: []
result: 'stall v2 (budget stall_v2 + stall_lines 30, wait 180, min 60, silent 8 wall min) in cmd/d2scenario/stall.go; v1 unchanged behind stall_lines alone. Replay on the final code, 131 stored arms: fired 20, true 17, false 0, benign 3, delay median/max 32/185 virtual min, classes CHURN 16 POVERTY 1 (same as stallreplay.py). Widened owns: internal/scenario/scenario.go (Budget fields stall_v2, stall_wait_lines, stall_min_lines, stall_silent_min), tools/provingground/andyrecert.sh (RUN.txt gets "RED-stalled CLASS"). LIVELOCK: not seen in stored data (synthetic test only). min_lines is 120 while clvl <= 5, else 60; replay with that floor: fired 20, true 17, false 0, benign 3, delay median/max 32/280 (SXAM6212 still fires, at row 119, because it stayed stuck at clvl 3 past the floor). Not verified live; no dumps-on-fire yet (follow-up).'
evidence: 'go test -short -count=1 -p 1 ./cmd/d2scenario ./internal/scenario; go test -run TestStallV2ReplayStoredArms ./cmd/d2scenario (not short); python3 -I tools/provingground/stallreplay.py --windows 30 --wait-bound 180'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner request stallstop v2; see brief. Done when phase 1 table reported and phase 2 implemented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Phase 1: stallreplay.py replays stored arms over a window grid and reports fires, false fires, delay, classes
- [x] #2 Phase 2: stall v2 in cmd/d2scenario with unit and replay tests
<!-- AC:END -->
