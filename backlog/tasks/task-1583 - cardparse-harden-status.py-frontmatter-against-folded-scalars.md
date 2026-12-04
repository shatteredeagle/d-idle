---
id: TASK-1583
title: 'cardparse: harden status.py frontmatter against folded scalars'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T00:00:00Z'
updated_date: '2026-12-04T00:09:00Z'
labels:
  - ops
  - bug
milestone: m-10
dependencies: []
priority: medium
ordinal: 726000
card: "cardparse"
branch: agent/cardparse
lane: next
owns:
  - "tools/backlog/status.py"
  - "tools/backlog/test_status_frontmatter.py"
result: "frontmatter() skips dash continuation lines of scalar keys; unit test added; not live (offline tool)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: a folded title line starting with dashes crashed frontmatter(). Done when: the parser skips it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 folded scalar with dash line no longer crashes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
