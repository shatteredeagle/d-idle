---
id: TASK-75437
title: >-
  runbook: coordinator-runbook updated with what the 2026-12-22 queue,
  ready-list and owner-script work taught
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T20:04:00Z'
updated_date: '2026-12-22T20:51:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69239000
card: "runbook"
no_milestone: "coordinator refill 2026-12-22"
branch: agent/runbook
lane: next
verify: live
verified: offline
result: "coordinator-runbook gains sections: merge queue knobs and holds, owner apply scripts, ready lists and pull rules, queue feeder, honest evidence, hygiene ratchet; facts read from sources, not verified live"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a fresh coordinator session reads it and finds the queue knobs, owner scripts and ready-list rules"
owns:
  - "docs/process/coordinator-runbook.md"
exclusive: []
contracts: []
evidence: "read of tools/mergeq.py header, docs/mergefast.md, probe doc, queue-feeder.md, cache RULES.md; python3 -I tools/backlog/check.py; verified offline 2026-12-25 (verifysprint): docs/process/coordinator-runbook.md sections present: Merge queue knobs/holds, Owner apply scripts, Ready lists and standing pull rules, Queue feeder, Honest evidence, Reconcile; merge on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/coordinator-runbook.md covers: queue batching and caps (BATCH_MAX, NOWAIT_MAX, DOCS_NOWAIT), the CI wait, merge fallback gate host, owner apply scripts under ~/.cache/tick (what they refuse, rollback), ready lists and RULES (pull at load<40, rule 3b preflight once per tip), the queue feeder, hygiene baseline ratchet; each fact tagged V with its source file
- [x] #2 Live check: a fresh coordinator session reads it and finds the queue knobs, owner scripts and ready-list rules (live check)
<!-- AC:END -->
