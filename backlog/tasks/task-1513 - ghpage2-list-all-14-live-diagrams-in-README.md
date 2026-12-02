---
id: TASK-1513
title: 'ghpage2: list all 14 live diagrams in README'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T15:23:00Z'
updated_date: '2026-12-02T15:41:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 704000
card: "ghpage2"
no_milestone: "public docs refresh"
branch: agent/ghpage2
lane: next
owns:
  - "README.md"
  - "docs/diagrams/"
exclusive: []
contracts: []
result: "README and docs/diagrams list all 14 live Pages diagrams (12 hand-authored, 2 code analysis), link the Pages index, drop the design-only and not-yet-published wording. Docs only, nothing run live; Pages URLs checked with curl for one page."
evidence: "curl 200 on didle-code-deps.html; tools/ci/check.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 README and docs/diagrams list the 14 live diagrams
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
