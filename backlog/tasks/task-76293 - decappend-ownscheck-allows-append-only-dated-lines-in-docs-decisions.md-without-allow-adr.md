---
id: TASK-76293
title: 'decappend: ownscheck allows append-only dated lines in docs/decisions.md without allow-adr'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T18:46:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69564000
card: "decappend"
serves: "infra"
no_milestone: "owner decision 2027-01-01 via coordinator"
branch: agent/decappend
lane: next
ship: on
evidence: "ownscheck test: append-only decisions.md passes, a deleted line or ADR/GLOSSARY edit still fails"
verified: U
owns:
  - "tools/ci/ownscheck.py"
  - "tools/ci/test_ownscheck.py"
  - "docs/process/ownscheck.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner allowed the coordinator to append dated lines to docs/decisions.md without an allow-adr card (2027-01-01); ownscheck still denies it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/ci/ownscheck.py accepts a change to docs/decisions.md that only ADDS lines outside the Current-truth block, without allow-adr; a deleted or edited line, a Current-truth edit, docs/adr/* or GLOSSARY.md still need allow-adr
- [ ] #2 tools/ci/test_ownscheck.py covers pass and fail cases; AGENTS.md line on allow-adr is left to a lane-ops AGENTS card if it needs wording (report the proposed text)
- [ ] #3 tools/preflight-local.sh clean
<!-- AC:END -->
