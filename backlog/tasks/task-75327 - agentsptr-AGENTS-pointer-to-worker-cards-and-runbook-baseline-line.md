---
id: TASK-75327
title: 'agentsptr: AGENTS pointer to worker cards and runbook baseline line'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T20:16:00Z'
updated_date: '2026-12-22T02:04:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69196000
card: "agentsptr"
no_milestone: "board follow-up cards of the process wave 2026-12-21; no initiative of its own"
branch: agent/agentsptr
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: U
result: "AGENTS.md carries the worker-card pointer; runbook line now says the hygiene check is a delta against the base ref and the baseline file is warn-only; not verified live"
evidence: "tools/preflight-local.sh; diff of AGENTS.md and docs/process/coordinator-runbook.md"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next worker brief follows the pointer: its card is created with new_task.py --worker and closed with finish.py"
owns:
  - "AGENTS.md"
  - "docs/process/coordinator-runbook.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Two small docs fixes after the process wave. AGENTS.md is lane ops, the runbook is commons; both are in owns because the card's owns decides for commons. Evidence: prochyg changed the hygiene check so the baseline claim in the runbook is stale.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md carries the one line: Cards: use new_task.py --worker and finish.py (docs/backlog-howto.md, For agents).
- [x] #2 coordinator-runbook.md (line near 75) no longer says CI fails against the committed baseline (untrue since prochyg); text matches the current hygiene check
- [ ] #3 Live check: the next worker brief follows the pointer: its card is created with new_task.py --worker and closed with finish.py (live check)
<!-- AC:END -->
