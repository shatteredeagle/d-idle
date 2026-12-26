---
id: TASK-75277
title: 'codegraphdeploy: deploy the code-graph helper (pinned install, MCP entry, how-to) for the lane sessions on the worker host'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T14:07:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69161000
card: "codegraphdeploy"
no_milestone: "owner-approved tool rollout 2026-12-21"
branch: agent/codegraphdeploy
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
ship: on
verify: live
verified: U
result: "codegraph 1.6.7 installed on the worker host (npm, pinned, integrity from the registry, telemetry off checked); stdio MCP handshake, two sessions on one index, sync (Go 2.2 s, Dart 9 s), Dart callers 3 of 3 exact, per-worktree index measured; .mcp.json entry, .gitignore, docs/agents/codegraph.md and an AGENTS.md pointer added; not yet used by a lane lead in a live session"
evidence: "no bot behaviour change; after merge a restarted lane session lists the codegraph server and answers codegraph_callers; docs/research/codegraph-deploy-2026-12-21.md; tools/preflight-local.sh last line in the report; merge 043d854d02 of agent/codegraphdeploy on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
live_check: "restart lane-bot or lane-api, confirm the codegraph server is listed, run codegraph-d2 init -y --local-only in its worktree, ask one real who-calls question; success: answer matches grep and the lead says it saved steps"
owns:
  - ".gitignore"
  - ".mcp.json"
  - "AGENTS.md"
  - "docs/agents/codegraph.md"
  - "docs/research/codegraph-deploy-2026-12-21.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner-approved 2026-12-21 wider deployment after the pilot (docs/research/codegraph-pilot-2026-12-21.md). Done when the repo carries the entry and the how-to; the live box stays open until a lane lead has used it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pinned codegraph 1.6.7 installed outside the repo on the worker host, integrity and telemetry-off recorded
- [x] #2 MCP handshake, idle RSS, sync time, worktree sharing, two sessions and Dart accuracy measured on one scratch worktree
- [x] #3 .gitignore, .mcp.json entry, docs/agents/codegraph.md and one AGENTS.md pointer line in the repo, server starts from the entry
- [ ] #4 LIVE: a lane lead (lane-bot or lane-api) used it for a real question in a live session
<!-- AC:END -->
