---
id: TASK-75154
title: >-
  drvspike: log which goroutines send game exchanges off the stepping goroutine
  (T6 stretch pairs)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T20:20:00Z'
updated_date: '2026-12-20T04:52:00Z'
labels:
  - bot
  - probe
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69076000
card: "drvspike"
branch: agent/drvspike
lane: next
verified: live
result: "Closed 2026-12-20 (cleanup TASK-75229): probe done: D2DCTL_OWNER_LOG exists and 8 valid stretched T6 runs produced the off-owner table in docs/probes/drvspike.md (only save and quit at run end are off-owner); headless d2d, not the live game, as the result says. Original result: Owner check D2DCTL_OWNER_LOG added (log-only, off by default, tests). 8 valid T6 runs (seed 23, 60,000 ticks, autoloot on; plain and one core): the only off-owner exchanges are save and quit at the run end (2 per run of about 383,000); 263 guard Watch registrations per run come from a goroutine. Record 169580 is not an off-owner exchange; its shape recurred in 2 of 5 one-core runs and is the guard registration race (S). Headless d2d only, not verified in the live game; estimate in docs/probes/drvspike.md section 5."
evidence: "docs/probes/drvspike.md; go test -p 1 ./internal/d2dctl ./internal/d2dinput; d2ddet compare on ds-*, dt-*, du-* journals in the worker-host run dir det-drvspike; cleanup 2026-12-20: docs/probes/drvspike.md; merge a1bf8db72a (agent/drvspike)"
controls: "1 claim: list exchanges made off the stepping goroutine in a stretched T6, label exploratory; 2 event: all 60000 ticks and 4 game boundaries per run; 3 entry: fresh Sorceress Dety, seed 23, no setup writes; 4 gear: none set, autoloot on; 5 seeds: one seed, 8 valid runs (plain and one core, PAR=1); 6 code: throwaway merge of agent/drvspike, journalfix, keytick; d2d P5 f9178f48; 7 clock: 60000 ticks, nice 19, one d2d at a time; 8 judge: the owner log lines plus d2ddet compare without -ignore; 9 can fail: yes, all 7 valid compares diverged and are reported; 10 rule: count every OFF line, report first divergence"
owns:
  - "internal/d2dctl/client.go"
  - "internal/d2dctl/client_test.go"
  - "internal/d2dinput/pacer.go"
  - "internal/d2dinput/pacer_test.go"
  - "docs/probes/drvspike.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/driver-protocol-2026-12-19.md section 5 (drvproto, Opus). Sizing spike (4 h) for making the bot tick-synchronous: 5 to 7 off-loop goroutines touch the game (questboard hand-in and choice, invdesk, feats, pact, cheat gate). Start after dxstepper merges (pacer.go). Headless d2d on the lab at nice 19, at most 2 at once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a log-only env switch that logs any exchange made from a goroutine other than the stepping one, with verb, tick and stack; off by default; test
- [x] #2 plain and one-core stretched T6 pairs run with it (as sctail ran them); docs/probes/drvspike.md has a table of off-owner call sites with counts
- [x] #3 the record says whether divergence record 169580 (extra debug itemat, one-core run) is one of them
<!-- AC:END -->
