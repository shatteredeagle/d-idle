---
id: TASK-765
title: 'town12: SME review of the supply profile numbers (advice only)'
status: Done
assignee:
  - live-agent
created_date: '2026-11-21T04:54:00Z'
labels:
  - docs
  - research
milestone: m-15
dependencies: []
priority: low
parent_task_id: TASK-1332
ordinal: 352000
card: "town12"
owns:
  - "docs/design/fable-review-2026-11-21/town-profiles-sme.md"
exclusive: []
contracts: []
result: "Done: the d2-sme advice is recorded in docs/design/fable-review-2026-11-21/town-profiles-sme.md section 3 (verdict depends, ranked data-only changes, nothing applied), merged as agent/smetown (db2f6c04fd); the earlier NOT DONE line predates that merge. Advice only, not verified live. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "merge db2f6c04fd (agent/smetown); docs/design/fable-review-2026-11-21/town-profiles-sme.md section 3"
verified: offline
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: the supply profile numbers needed a veteran read before town.plan stages graduate. Done when: the d2-sme advice is in the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2-sme reviews internal/supply/profiles.json numbers (healing, mana, portal, gold_carry per profile) and records advice in the doc; advice only, no numbers changed
<!-- AC:END -->

Deferred 2026-11-29 by tools/backlog/reap_stale.py: no activity for 8 days (limit 3), nothing merged, not in the merge queue. Set it back to In Progress when work restarts.

Why parked: needs a d2-sme run (advice only), not a worker step; the numbers table is already in docs/design/fable-review-2026-11-21/town-profiles-sme.md.
