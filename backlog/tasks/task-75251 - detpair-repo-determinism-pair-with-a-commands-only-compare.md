---
id: TASK-75251
title: 'detpair: repo determinism pair with a commands-only compare'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T01:40:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69142000
card: "detpair"
no_milestone: "architecture review R3 plan, day-1 card (owner approved 2026-12-20)"
branch: agent/detpair
lane: next
partial: true
partial_reason: "script and offline test merged; the seed-23 six-run live box is open"
verified: U
result: "merged, not verified live: tools/d2ddet/pair.sh has the private copy's switches (AUTOLOOT, DELAY_RUN/DELAY_MS, PIN_RUN/PIN_CPU, PAR, ADDR_BASE) and a commands-only verdict (read verbs, reply digests and checkpoints ignored; says so in its header; prints identical/different and the first differing command with its index); offline mode pair.sh --compare A.jnl B.jnl ..., self-test tools/d2ddet/pair_test.sh"
evidence: "tools/d2ddet/pair_test.sh (10 cases ok); bash -n tools/d2ddet/pair.sh"
live_check: "run on the worker host: AUTOLOOT=on DELAY_RUN=C DELAY_MS=8 PIN_RUN=D,E,F PIN_CPU=3 D2DCTL_JOURNAL_CHAIN=1 ADDR_BASE=8700 tools/d2ddet/pair.sh s5 d2bot.det 23 60000 40m 6 (build with tools/d2ddet/build.sh first); expect commands-only IDENTICAL for all five pairs, or the known freeze race (state vs cmd use 7 at the final tick) listed"
owns:
  - "tools/d2ddet/pair.sh"
  - "tools/d2ddet/pair_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 14, Sonnet, size S. No dependency; census cards need it. Owner approved the NOW set 2026-12-20. result: planned, not done.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The repo script has the private copy's switches; compare is commands-only (read verbs ignored) and says so in its output
- [ ] #2 Six runs on seed 23 identical to the last tick, or the known freeze race is listed (the stretch-5 record repeated on main)
<!-- AC:END -->
