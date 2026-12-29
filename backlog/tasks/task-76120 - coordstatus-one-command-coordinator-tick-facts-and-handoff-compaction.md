---
id: TASK-76120
title: 'coordstatus: one-command coordinator tick facts and handoff compaction'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T23:37:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69499000
card: "coordstatus"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/coordstatus
lane: later
verified: U
owns:
  - "tools/coordstatus.sh"
  - "tools/coordstatus_test.sh"
  - "tools/handoff_compact.py"
  - "tools/handoff_compact_test.py"
exclusive: []
result: "tools/coordstatus.sh prints origin/main, merge queue, main CI, load, alerts, plan counts in one block, each source soft-failing; tools/handoff_compact.py keeps tail plus latest HANDOFF block and archives the rest. Tests pass offline with stubs; not verified live in a real tick, shellcheck not installed here."
evidence: "tools/coordstatus_test.sh ok; python3 -I tools/handoff_compact_test.py OK (1000-line file, idempotent, multiset preserved); ran tools/coordstatus.sh once on this host"
contracts: []
updated_date: '2026-12-29 14:15'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): each coordinator tick runs many separate commands (fetch state, mergeq list, main CI, load, labalerts); the handoff file ~/.cache/tick/coordinator-handoff.md is 484 KB because it grows by appends. Fix: tools/coordstatus.sh prints git fetch state, mergeq queued/running/last failures, main CI state, load, labalerts output and, if cheap, the open lane message count in one block; plus a compact mode that keeps the last N headings of the handoff and archives the rest. Done proves: one command replaces the tick checklist and the handoff stays under about 40 lines.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 coordstatus prints the tick facts in one block
- [x] #2 handoff compaction keeps last N headings and archives the rest, with a test
<!-- AC:END -->
