---
id: TASK-765
title: 'town12: SME review of the supply profile numbers (advice only)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-21T04:54:00Z'
labels:
  - docs
  - research
milestone: m-15
dependencies:
  - TASK-715
priority: medium
parent_task_id: TASK-1332
ordinal: 352000
card: "town12"
owns:
  - "docs/design/fable-review-2026-11-21/town-profiles-sme.md"
exclusive: []
contracts: []
lane: next
result: "NOT DONE (needs a d2-sme run, which is not a worker step): the doc docs/design/fable-review-2026-11-21/town-profiles-sme.md now holds the numbers table of internal/supply/profiles.json (the card named data/supply/ by mistake, fixed in townwire; the file is embedded so it lives under internal/supply) and the exact d2-sme brief in section 2; section 3 (advice) is empty. Run the agent with that brief, then tick the box. No number changed. Remaining (live): AC 1 run the d2-sme brief (section 2 of the doc, in flight on agent/smetown), record the advice in section 3, then tick."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 d2-sme reviews internal/supply/profiles.json numbers (healing, mana, portal, gold_carry per profile) and records advice in the doc; advice only, no numbers changed
<!-- AC:END -->

Deferred 2026-11-29 by tools/backlog/reap_stale.py: no activity for 8 days (limit 3), nothing merged, not in the merge queue. Set it back to In Progress when work restarts.

Why parked: needs a d2-sme run (advice only), not a worker step; the numbers table is already in docs/design/fable-review-2026-11-21/town-profiles-sme.md.
