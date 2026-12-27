---
id: TASK-76000
title: 'serveskey: card key ''serves:'' (player:<outcome>, evidence, infra, bot-pilot, upstream), validated for NEW cards only'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T20:42:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: medium
ordinal: 69447000
card: "serveskey"
no_milestone: "owner GO 2026-12-27 via coordinator after the ADR 0036 audit (51% of merged work is bot/lab evidence, 11% player-facing; of 200 open NOW/NEXT cards 147 serve the bot, 9 the player)"
branch: agent/serveskey
lane: next
verified: offline
result: "serves: key added (check.py SERVES_FROM 2026-12-28, closed set, new cards only, INFO count of grandfathered; new_task.py --serves; howto section). Offline tests only, not verified live."
evidence: "python3 -I tools/backlog/test_check.py, test_new_task.py, test_finish.py; python3 -I tools/backlog/check.py clean"
owns:
  - "tools/backlog/check.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/test_new_task.py"
  - "tools/backlog/test_finish.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
updated_date: '2026-12-27 21:04'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
owner GO 2026-12-27 via coordinator after the ADR 0036 audit (51% of merged work is bot/lab evidence, 11% player-facing; of 200 open NOW/NEXT cards 147 serve the bot, 9 the player). Doc+script only; not on the 0.1.11 tag path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check.py validates serves: against the closed set for cards created after the cutover date (existing cards grandfathered; it prints the count of cards missing the key, not a failure); new_task.py gets --serves; docs/backlog-howto.md documents the key and the set; tests for valid, invalid, missing-on-new, grandfathered; preflight clean
<!-- AC:END -->
