---
id: TASK-76143
title: 'queuespeedflags: review of the queue-speed flags, measured evidence and remaining decisions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-29T14:47:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69510000
card: "queuespeedflags"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/queuespeedflags
lane: later
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
partial: true
partial_reason: 'decision card: the three boxes are open owner or data-gated decisions, the card stays open on purpose'
result: 'not started: card only, records flags and measured evidence; no code, not verified live'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Queue-speed flag review, state on 2026-12-29. No implementation; this card records the flags, the measured evidence and the recommendation.

| Flag | State 2026-12-29 | Note |
|---|---|---|
| MERGE_AUTOPIN | ON since 23:04 on 12-28 | the first hash-moving merge will prove it |
| n4 data-only scoping | active | |
| MERGE_TIMINGS=1 | on | source of the numbers below |
| n1 MERGE_PF_TREE_SKIP | off | leave off (see finding) |
| n3 MERGE_PF_INCR | off | leave off (see finding) |
| n5 MERGE_RACE_PARALLEL | 0 | collided 2026-12-18 |
| n7 MERGEQ_REQUIRE_LOCAL_PF | off | needs pfstamp (TASK-75510) first |
| n8 MERGE_GATE_NOBUILD | off | needs agent/qs-n8-nightly merged in the ops repo and about 20 code merges of go-build-secs |

Measured finding (queue.jsonl, merges 4560 to 4628, 2026-12-28 and 29): a docs-only preflight takes about 150 s after the worktree add (pf-total-after-worktree-secs 117 to 159). Inside it pf-hygiene-secs (about 105) and pf-leakcheck-secs (about 126) run IN PARALLEL (pf-leakcheck-hygiene-wall-secs about 127), so shaving hygiene with n3 would save almost no wall time. Leakcheck is the long pole: a FULL scan on every merge by the owner decision of 2026-12-27 (MERGE_FULL_EVERY=1).

Recommendation: leave n1 and n3 off. The only meaningful lever is an incremental leakcheck for docs-only diffs, which is an owner policy change and has not been made. Revisit n8 once 20 code merges of go-build-secs exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Decide n8: flip MERGE_GATE_NOBUILD or close it with the go-build-secs data (after about 20 code merges)
- [ ] #2 Owner decides: incremental leakcheck for docs-only diffs, yes or no
- [ ] #3 Build pfstamp (TASK-75510) then flip n7 MERGEQ_REQUIRE_LOCAL_PF, or close n7
<!-- AC:END -->
