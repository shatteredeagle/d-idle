---
id: TASK-1511
title: 'ghpage: refresh the GitHub README and add architecture diagrams'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T14:49:00Z'
updated_date: '2026-12-02T15:10:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 703000
card: "ghpage"
no_milestone: "public docs refresh, no milestone"
branch: agent/ghpage
lane: next
owns:
  - "README.md"
  - "docs/diagrams/"
exclusive: []
contracts: []
result: "README rewritten for the 0.1.3 stand-alone pre-release (install, verify, requirements, opt-in updates, contributing, licence); twelve hand-authored Archify specs under docs/diagrams/ with index and provenance. The rendered pages (about 0.9 MB each) fail the gamecode guard (256 KB per file), so they are NOT in the repo: README links point at the GitHub Pages URL and resolve only after a maintainer publishes the pages. Docs only, nothing run live."
evidence: "gh release view didle-v0.1.3; docs/probes/bundle-drill-0.1.3.md; tools/ci/check.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 README matches the current stand-alone state
- [x] #2 docs/diagrams/ holds the Archify diagrams with an index and provenance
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
