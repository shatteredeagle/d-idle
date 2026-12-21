---
id: TASK-75261
title: >-
  codegraph: pilot a local code-graph MCP index (colbymchenry/codegraph),
  read-only, 5 known questions
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T05:04:00Z'
updated_date: '2026-12-21T10:46:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69148000
card: "codegraph"
no_milestone: "owner-approved tool pilot 2026-12-21"
branch: agent/board-1221d
lane: next
fixes: main-red
result: "pilot done, verdict adopt for some lanes (bot, api leads) as optional read-only helper: 47 s index, 2.8 GB peak RSS, 322 MB disk; 3 of 5 questions right or near, 2 misses (layer edges, string knob key); not verified beyond this pilot, MCP server and token savings untested"
verified: U
evidence: "codegraph 1.6.7 via pinned npm in a scratch prefix, telemetry off, index in a throwaway detached worktree at origin/main on the worker host; commands and numbers in docs/research/codegraph-pilot-2026-12-21.md"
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
- [x] #1 pinned version installed in ONE throwaway worktree, telemetry off (codegraph telemetry off), installer script read before it runs, index outside the repo tree or gitignored, nothing committed from it, the small box is not used
- [x] #2 5 questions with known answers asked and timed against grep: the 20 callers of the town trip, the 838 methods on one Runner, the 10 layer-violation edges (docs/archive of the arch review E1/E2), plus 2 of the worker's choice; answers and tool calls compared
- [x] #3 verdict in the doc: adopt for lane sessions, adopt for some lanes, or drop; with cost (index time, RAM, disk) and the gaps (string knob keys, interface calls)
<!-- AC:END -->
