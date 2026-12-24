---
id: TASK-75223
title: 'bclean-deferred-dark: backlog cleanup shard deferred-dark (78 cards)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T23:35:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69104000
card: "bcleandeferreddark"
branch: agent/bclean-deferred-dark
lane: next
verified: offline
owns:
  - "backlog/tasks/"
  - "docs/probes/backlog-cleanup-deferred-dark-2026-12-20.md"
exclusive: []
contracts: []
result: "78 cards examined (56 Deferred, 22 Dark ledger mirrors), board only, not verified live. Deferred: 26 Done obsolete, 3 Done duplicate, 1 Done (TASK-765, work merged in db2f6c04fd), 26 kept Deferred with a lane_note naming the unfreeze condition. Mirrors (synced with darkcards.py from data/darklaunch): 6 Done (default-on or retired), 8 Dark (enabled), 5 Deferred by_design parked, 3 Deferred waiting-owner (adaptive save question). 14 lane labels added, 24 cards had dead dependencies removed or replaced. Overdue dark-launch rows listed with recommendations in the doc (respec.planSwitch fails the ledger check from 2026-12-24, loot.rulesEngineLate from 2026-12-26); data/darklaunch not edited."
evidence: "docs/probes/backlog-cleanup-deferred-dark-2026-12-20.md; python3 -I tools/backlog/check.py 0 findings; darkcards.py sync --dry-run lists no change for the shard cards; tools/darklaunch/check.py --today 2026-12-24 and 2026-12-27; merge 1f82e5ceec of agent/bclean-deferred-dark on origin/main (groomapply1224, TASK-75744, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every Deferred and Dark card of shard deferred-dark gets a checked reason, unfreeze condition and ledger match, so the board's parked column is true.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every card of the shard examined with a recorded outcome
<!-- AC:END -->
