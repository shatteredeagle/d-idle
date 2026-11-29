---
id: TASK-1251
title: 'milestones: one Backlog.md milestone per initiative, backfill, check and status page'
status: In Progress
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
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

The user wants to look a milestone up and see where an initiative stands without asking (2026-11-29). Done when: every card has a milestone, new cards must name one, and docs/MILESTONES.md plus milestones.py show progress and what is dark.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 milestones created for every initiative and older area, map in docs/probes/milestone-map-2026-11-29.md
- [ ] #2 every card carries a milestone (backfill)
- [ ] #3 new_task.py --milestone required (or --no-milestone REASON), check.py fails new cards without one, cardstate warns
- [ ] #4 tools/backlog/milestones.py with --json and --md, docs/MILESTONES.md generated and checked current
- [ ] #5 Dark ledger milestone: one mirror card per ledger row, label dark/by-design, synced by darkcards.py and ledger.py status
- [ ] #6 tests for every new script
<!-- AC:END -->
