---
id: TASK-846
title: >-
  allocfix: auto-alloc skills before stats, summoner Vit-first, Points page says
  what is spent
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-23T03:43:00Z'
updated_date: '2026-11-27T02:03:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 384000
card: "allocfix"
board_note: "2026-12-29 Earned runs 129465 (Pal) and 129467 (Sorc): proven AC1 only (skills before stats at every clvl 2..25, 117 auto-alloc lines). Missing: AC2 summoner Vit-first, AC3 Points page (UI), AC4 necro scenario."
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "internal/points"
  - "internal/plandata/build-necromancer_summoner_normal30.json"
  - "docs/plan/data/build-necromancer_summoner_normal30.json"
  - "internal/watch/pointsui.go"
  - "internal/watch/web/points.js"
  - "docs/autoalloc.md"
  - "tools/provingground/scenarios/autoalloc.json"
exclusive: []
contracts: []
result: "Test bed read-only: the allocator was not dead, it spent stats first at calm moments only (10 Energy from the old rows, then Vit; first skill 2 min after the lock). Fixed: skills before stats, summoner rows Vit-first, Points page shows unspent/spent/waiting. Unit tests two classes, -race x20 ok. Scenario points.autoalloc-necro-clvl4 written, NOT run (builder long lane busy); not verified live. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Scenario points.autoalloc-necro-clvl4 run on the builder (live check). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check. The necromancer scenario box is replaced by the Paladin/Sorceress read in live_check."
lane: later
live_check: "earned Paladin or Sorceress run from clvl 1: success = the first skill point is spent before any stat point (points log), Points page shows unspent/spent/waiting; the necro scenario points.autoalloc-necro-clvl4 stays frozen with the third class"
evidence: "2026-12-24 verifybatch1, tip 8c98abb7e5: 0 lines for 'first skill before stat' in P2 and S2 stored logs (that phrase may not be a log line); no points-log read of the first clvls was made; stays Verify"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Skills are planned before stats; test names two classes
- [x] #2 Summoner table rows 2-3 are Vitality first
- [x] #3 Points page shows unspent, spent and waiting
- [ ] #4 Scenario points.autoalloc-necro-clvl4 run on the builder (live check)
<!-- AC:END -->

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): 0 lines for 'first skill before stat' in P2 and S2 stored logs (that phrase may not be a log line); no points-log read of the first clvls was made; stays Verify
