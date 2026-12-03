---
id: TASK-1251
title: 'milestones: one Backlog.md milestone per initiative, backfill, check and status page'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:30:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: high
ordinal: 589000
card: "milestones"
branch: agent/milestones
lane: next
ship: on
evidence: python3 -I tools/backlog/milestones.py prints one line per milestone and the DARK NOW section; check.py fails a new card without a milestone
owns:
  - "tools/backlog/"
  - "backlog/config.yml"
  - "backlog/milestones/"
  - "backlog/tasks/"
  - "docs/MILESTONES.md"
  - "docs/probes/"
  - "docs/backlog-howto.md"
  - "tools/darklaunch/ledger.py"
  - "tools/darklaunch/test_ledger_cards.py"
exclusive: []
result: "26 milestones (21 new: 9 initiatives incl. Dark ledger, 12 older-era areas), every card has one (1029 backfilled by milestone_fill.py, 0 unassigned), 25 Dark ledger mirror cards (darkcards.py, ledger.py status syncs them), new_task --milestone/--no-milestone, check.py fails new cards without one, milestones.py status page with DARK NOW and docs/MILESTONES.md regenerated through status.py --write at merge. Offline tests only, not verified live (no live part). Build-specific: nothing."
contracts: []
updated_date: '2026-11-29 17:58'
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

The user wants to look a milestone up and see where an initiative stands without asking (2026-11-29). Done when: every card has a milestone, new cards must name one, and docs/MILESTONES.md plus milestones.py show progress and what is dark.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 milestones created for every initiative and older area, map in docs/probes/milestone-map-2026-11-29.md
- [x] #2 every card carries a milestone (backfill)
- [x] #3 new_task.py --milestone required (or --no-milestone REASON), check.py fails new cards without one, cardstate warns
- [x] #4 tools/backlog/milestones.py with --json and --md, docs/MILESTONES.md generated and checked current
- [x] #5 Dark ledger milestone: one mirror card per ledger row, label dark/by-design, synced by darkcards.py and ledger.py status
- [x] #6 tests for every new script
<!-- AC:END -->
