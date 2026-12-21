---
id: TASK-1577
title: >-
  imbuefix: Charsi imbue proof accepts the item in hand (d2d keeps it on the
  cursor)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T22:25:00Z'
updated_date: '2026-12-03T22:41:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 722000
card: "imbuefix"
branch: agent/imbuefix
owns:
  - "internal/town/imbue.go"
  - "internal/town/socket.go"
  - "internal/town/imbue_test.go"
  - "internal/town/sim/"
  - "docs/town.md"
exclusive: []
contracts: []
result: "Offline: Charsi imbue (and Larzuk socket) proof accepts the served item on the cursor, which is where d2d leaves it (V d2d source: ToCursor then Imbue, held item replaced); the flow then puts it back in the pack. Reproduced as the exact log error with the sim modelling d2d (must-fail checked), Sorceress and Paladin. NOT verified live: the lab Proving Ground rerun of the Smith tap row is the live check. [bclean-verify2 2026-12-20] Verified live: Charsi imbue proof accepts the item in hand: the imbue job served, the item came off to the cursor and went back to the slot with no 'item did not change' error, in andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)."
evidence: "andyrecert night 2026-12-18 row F run level.fresh-andariel-b-recert-6140 (Paladin seed 6140, bot tip 6c033f5d1 on main, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): 'quest board: reward job served service=imbue', 'worn set changed' slot 8 off and back"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Imbue and socket proof accept the served item on the cursor and the flow puts it back in the pack
- [x] #2 Test with two classes, must-fail checked
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
