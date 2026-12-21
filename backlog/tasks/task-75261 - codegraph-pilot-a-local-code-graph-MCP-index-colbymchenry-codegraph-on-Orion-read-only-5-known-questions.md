---
id: TASK-75261
title: 'codegraph: pilot a local code-graph MCP index (colbymchenry/codegraph), read-only, 5 known questions'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T05:04:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69148000
card: "codegraph"
no_milestone: "owner-approved tool pilot 2026-12-21"
branch: agent/board-1220q
lane: next
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
verified: U
owns:
  - "docs/research/codegraph-pilot-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the owner's decision whether lane sessions get a code-graph MCP server. Owner go 2026-12-21 for the pilot only. Not adopted: no AGENTS.md, .mcp.json or CI change in this card; credit-runner agents have no MCP, so the lane leads would use it. Vendor benchmark claims (62 percent fewer tokens) are not evidence for our repo. Done when: the pilot doc carries the verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pinned version installed in ONE throwaway worktree, telemetry off (codegraph telemetry off), installer script read before it runs, index outside the repo tree or gitignored, nothing committed from it, the small box is not used
- [ ] #2 5 questions with known answers asked and timed against grep: the 20 callers of the town trip, the 838 methods on one Runner, the 10 layer-violation edges (docs/archive of the arch review E1/E2), plus 2 of the worker's choice; answers and tool calls compared
- [ ] #3 verdict in the doc: adopt for lane sessions, adopt for some lanes, or drop; with cost (index time, RAM, disk) and the gaps (string knob keys, interface calls)
<!-- AC:END -->
