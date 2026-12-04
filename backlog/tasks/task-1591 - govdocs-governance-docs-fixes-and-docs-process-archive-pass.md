---
id: TASK-1591
title: 'govdocs: governance docs fixes and docs/process archive pass'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T01:11:00Z'
labels:
  - docs
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 728000
card: "govdocs"
branch: agent/govdocs
lane: next
owns:
  - "AGENTS.md"
  - "docs/agents/rules-short.md"
  - "docs/cheats.md"
  - "docs/START-HERE.md"
  - "docs/backlog-howto.md"
  - "docs/process/"
  - "docs/archive/"
  - "tools/ci/check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 AGENTS.md points to tools/preflight-local.sh as the one pre-report command
- [ ] #2 Stale text from the governance review section 3 fixed
- [ ] #3 Agent count unified; docs diet, pre-push hook, Size line, D2d-area labels removed from docs
- [ ] #4 docs/process archive pass done with stubs
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
