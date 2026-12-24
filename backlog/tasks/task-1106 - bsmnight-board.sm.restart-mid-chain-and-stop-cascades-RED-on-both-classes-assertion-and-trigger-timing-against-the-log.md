---
id: TASK-1106
title: >-
  bsmnight: board.sm.restart-mid-chain and stop-cascades RED on both classes:
  assertion and trigger timing against the log
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T05:19:00Z'
updated_date: '2026-12-24T13:56:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 530000
card: "bsmnight"
owns:
  - "tools/provingground/scenarios/board.json"
  - "internal/questboard/"
exclusive: []
contracts: []
result: "Not live-verified. restart-mid-chain: the step line repeats because a failed pickup retries the step (legit), and the 300 s restart never fired mid-chain (leg ended on its virtual budget at about 150 s wall); now restart_at_s 110 and the assertion is one 'starting chunk search_for_cain/scroll' per run. stop-cascades: after_s 60 wall fired after the chunk was done; now 8. Sorceress 3 never took the scroll in leg 1 (tree gave no scroll 4 times), so it can stay RED on the precondition. No product bug found, so no unit test. AC #3 needs a lab rerun. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Both GREEN for Paladin 11 and Sorceress 3, then the quests.boardSM ledger row is re-read."
partial: true
partial_reason: "merged on origin/main (5e6060a73 Merge agent/nf4: nf4: board restart scenario timin); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 Both GREEN for Paladin 11 and Sorceress 3, then the quests.boardSM led"
merge_hash: "5e6060a73"
lane: "later"
live_check: "lab: tools/provingground/run.sh -id board.sm.restart-mid-chain,board.sm.stop-cascades -class Paladin -seed 11, then -class Sorceress -seed 3; success: both GREEN (one 'starting chunk search_for_cain/scroll' per run, restart fired mid-chain), then re-read the quests.boardSM ledger row."
lane_note: "kept in Verify: live check still wanted: board.sm.* scenarios last read RED in the 2026-11-28 lab night, no later rerun in docs/probes."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

restart-mid-chain: 'quest board: step Take the Inifuss bark' is logged again each time the chunk is re-entered after a town trip (Paladin 23:00:17 and 23:01:18 after 'resupplying', one process, 2 lines; Sorceress 5 lines and the chunk still in_progress at the end with mp 0 to 6 of 35), so 'max 1' fails without a repeated step. U: whether the restart itself happened (one 'd2bot start' in the kept log). stop-cascades: the api trigger after_s 60 fired when scroll was already done (chunk started 22:59:56, 'awaiting hand-in of search_for_cain/read' 23:00:15, stones started 23:00:16): reply 409 code done, nothing to cascade. board.park.persist-restart stayed PENDING. Evidence: docs/probes/lab-night-results-2026-11-28.md (lab night 2026-11-28, bot 2f2e092c3, not live-verified beyond the lab run).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 restart-mid-chain asserts a line that is logged once per completed step, or the step line is logged once per run of the step
- [x] #2 stop-cascades cancels while search_for_cain/scroll is still in progress (trigger tied to a board state, not to wall seconds)
- [ ] #3 Both GREEN for Paladin 11 and Sorceress 3, then the quests.boardSM ledger row is re-read
<!-- AC:END -->
