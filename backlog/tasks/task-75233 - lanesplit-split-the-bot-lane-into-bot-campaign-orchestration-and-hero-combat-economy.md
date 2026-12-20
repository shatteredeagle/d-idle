---
id: TASK-75233
title: 'lanesplit: split the bot lane into bot (campaign, orchestration) and hero (combat, economy)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:39:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69104000
card: "lanesplit"
no_milestone: "owner decision 2026-12-20, lane layout change (ADR 0045)"
branch: agent/lanesplit
lane: next
verified: U
allow-adr: true
owns:
  - "tools/lanes/"
  - "lanes/"
  - "docs/adr/"
  - "docs/decisions.md"
  - "docs/research/"
  - "docs/process/"
  - "tools/backlog/check.py"
  - "tools/backlog/test_check.py"
  - "docs/backlog-howto.md"
  - "backlog/config.yml"
  - "tools/areas/"
  - "tools/ci/test_areascheck.sh"
  - "docs/ci.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-20: start the lane-bot split. The bot lane owns all of internal/ and data/ and is the bottleneck (590 lane-bot cards, goal.go hot file). Done when the new lane exists in the manifest, its role file and ADR are on main, and the relabel script is ready for the coordinator.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Data-driven path map of the split (import graph and 30-day co-change), lane name chosen, straddlers and tie-break rules named
- [ ] #2 tools/lanes/lanes.tsv, check.py and tests, tools/backlog/check.py and backlog/config.yml know the new lane; check.py passes on the whole tree
- [ ] #3 lanes/hero/CLAUDE.md written, lanes/bot/CLAUDE.md reduced; AGENTS.md Lanes replacement text in the report
- [ ] #4 ADR 0045 (accepted, amends 0044) and one decisions.md index line
- [ ] #5 tools/lanes/relabel_cards.py (dry-run default, --write) with tests; dry-run counts in the report, not run with --write
- [ ] #6 leakcheck and tools/preflight-local.sh clean
<!-- AC:END -->
