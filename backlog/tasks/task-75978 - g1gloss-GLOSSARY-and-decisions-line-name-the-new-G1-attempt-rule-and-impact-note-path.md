---
id: TASK-75978
title: >-
  g1gloss: GLOSSARY and decisions line name the new G1 attempt rule and impact
  note path
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T16:40:00Z'
updated_date: '2026-12-27T17:30:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69440000
allow-adr: true
result: "docs only: one clause in GLOSSARY.md line 321 and the impact-note path in decisions.md line 273; not a live item"
evidence: "git diff origin/main: 2 files, 2 lines; tools/preflight-local.sh clean"
card: "g1gloss"
no_milestone: "docs only"
branch: agent/g1gloss
lane: next
verified: U
owns:
  - "GLOSSARY.md"
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator brief 2026-12-27 names GLOSSARY.md and docs/decisions.md (allow-adr). Owner confirmed the text.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GLOSSARY.md line 321: only the one-attempt clause replaced with the owner-confirmed text
- [x] #2 docs/decisions.md line 273 names the impact note path convention; nothing else changed
<!-- AC:END -->
