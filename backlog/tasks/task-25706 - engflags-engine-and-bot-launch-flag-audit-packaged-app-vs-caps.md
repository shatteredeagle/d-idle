---
id: TASK-25706
title: 'engflags: engine and bot launch-flag audit, packaged app vs caps'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T01:46:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 25605000
card: "engflags"
result: "Audit doc written, read-only (docs/research/engine-flags-audit-2026-12-08.md). Missing in the packaged app: --vault-pay (gold features), --read-combat (summon census); --respec-gold is not in the pin. Not verified live; every claim tagged V (file:line) or U."
no_milestone: "one-off audit asked by the user 2026-12-08"
branch: agent/engflags
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/engine-flags-audit-2026-12-08.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only audit of d2d flags vs the packaged app's D2DArgs. Done when the research doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Flag map engine and bot sides, with V/U tags
- [x] #2 Cap to feature degradation table cites bot code
- [x] #3 Recommendation table and proposed tests (offline plan test, live caps check)
<!-- AC:END -->
