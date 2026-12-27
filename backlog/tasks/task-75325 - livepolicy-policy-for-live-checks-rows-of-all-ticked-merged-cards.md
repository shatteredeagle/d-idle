---
id: TASK-75325
title: 'livepolicy: policy for live-checks rows of all-ticked merged cards'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T20:14:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: high
ordinal: 69194000
card: "livepolicy"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/livepol
lane: waiting-owner
lane_note: "OWNER DECIDED 2026-12-21: play-change merged cards (bot, combat, nav, town, pickit, plan, game) stay Verify with a docs/live-checks.md row; all other all-ticked cards close Done. The policy doc does not exist yet, so AC #1 stays open until it is written."
verify: live
verified: U
result: "policy doc written (docs/process/live-checks-policy-2026-12-21.md, AC #1, not verified live); AC #2 (ops patch spec) and AC #3 (live check, not verified live) stay open; owner decision 2026-12-21 in lane_note"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next 5 queue merges of all-ticked play-change cards each leave a docs/live-checks.md row (or stay Verify), per the owner's decided rule"
owns:
  - "docs/process/live-checks-policy-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Stage 2 of the process wave needs a policy. A merged card with every box ticked goes to Done (auto_done fold, MERGE_FOLD_DONE=1, MERGEQ_AUTODONE_ALLTICKED_VERIFY off), but about 278 cards in 7 days carried result 'merged, not verified live' (63 of them play changes under internal/bot, combat, nav, town, pickit, plan, game) with no live-checks row; live_rows() writes rows only for OPEN boxes. This contradicts AGENTS.md EARNED EVIDENCE and empties the Verify column. Metric: share of all-ticked play-change merges with a live-checks row (today 0 of 63), measured over the 7 days after the rule. Review at 14 days. Evidence: REVIEW-procq-2 finding 1 and docs/process/queue-changes-2026-12-21.md. Options: (a) Done plus an automatic live-checks row from NOT_VERIFIED or verify:live; (b) stay Verify and exempt in hygiene verify_all_ticked. QUESTION to the owner: play-change cards without a live box stay Verify and get a live-checks row, all other all-ticked cards close Done: OK?
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner answers the QUESTION in lane_note; the policy (which cards need a live-checks row, how the row is written) is a doc here
- [ ] #2 Ops patch spec for auto_done.py (live_rows rule) written as the exact change list, not applied
- [ ] #3 Live check: the next 5 queue merges of all-ticked play-change cards each leave a docs/live-checks.md row (or stay Verify), per the owner's decided rule (live check)
<!-- AC:END -->
